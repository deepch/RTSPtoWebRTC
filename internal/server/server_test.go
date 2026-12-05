package server

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/deepch/vdk/av"
	"github.com/deepch/vdk/codec"
	"github.com/deepch/vdk/codec/aacparser"
	"github.com/deepch/vdk/codec/h264parser"
	"github.com/deepch/vdk/codec/h265parser"
	webrtc "github.com/deepch/vdk/format/webrtcv3"

	"github.com/deepch/RTSPtoWebRTC/internal/stream"
)

var (
	testSPS = []byte{0x67, 0x42, 0xc0, 0x1e, 0xd9, 0x00, 0xa0, 0x3d, 0xa1, 0x00, 0x00, 0x03, 0x00, 0x01, 0x00, 0x00, 0x03, 0x00, 0x32, 0x0f, 0x16, 0x2e, 0x48}
	testPPS = []byte{0x68, 0xcb, 0x83, 0xcb, 0x20}
)

func h264(t testing.TB) av.CodecData {
	t.Helper()
	c, err := h264parser.NewCodecDataFromSPSAndPPS(testSPS, testPPS)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func aac(t testing.TB) av.CodecData {
	t.Helper()
	c, err := aacparser.NewCodecDataFromMPEG4AudioConfigBytes([]byte{0x12, 0x10})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// source is a fake stream.Source that stays open until closed.
type source struct {
	codecs  []av.CodecData
	packets chan *av.Packet
	signals chan int
}

func newSource(codecs ...av.CodecData) *source {
	return &source{codecs: codecs, packets: make(chan *av.Packet, 64), signals: make(chan int)}
}
func (s *source) Codecs() []av.CodecData     { return s.codecs }
func (s *source) Packets() <-chan *av.Packet { return s.packets }
func (s *source) Signals() <-chan int        { return s.signals }
func (s *source) Close()                     {}

// muxer is a fake Muxer.
type muxer struct {
	mu      sync.Mutex
	opts    webrtc.Options
	header  error
	write   error
	packets []av.Packet
	closed  bool
}

func (m *muxer) WriteHeader(codecs []av.CodecData, sdp64 string) (string, error) {
	if m.header != nil {
		return "", m.header
	}
	return "answer:" + sdp64, nil
}
func (m *muxer) WritePacket(p av.Packet) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.packets = append(m.packets, p)
	return m.write
}
func (m *muxer) Close() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.closed = true
	return nil
}
func (m *muxer) state() (int, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.packets), m.closed
}

type env struct {
	hub     *stream.Hub
	srv     *Server
	muxers  chan *muxer
	sources map[string]*source
}

// newEnv builds a server with fake sources keyed by URL. URLs without a
// source fail to dial.
func newEnv(t *testing.T, opts Options, sources map[string]*source, streams map[string]stream.Config) *env {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	hub := stream.NewHub(ctx, stream.Options{
		Dial: func(c stream.Config) (stream.Source, error) {
			if s, ok := sources[c.URL]; ok {
				return s, nil
			}
			return nil, errors.New("dial " + c.URL + ": connection refused")
		},
		RetryDelay:   10 * time.Millisecond,
		CodecTimeout: 200 * time.Millisecond,
	})
	t.Cleanup(func() { cancel(); hub.Wait() })
	for name, c := range streams {
		if err := hub.Add(name, c); err != nil {
			t.Fatal(err)
		}
	}
	e := &env{hub: hub, muxers: make(chan *muxer, 8), sources: sources}
	if opts.Web == nil {
		opts.Web = os.DirFS("../../web")
	}
	if opts.NewMuxer == nil {
		opts.NewMuxer = func(o webrtc.Options) Muxer {
			m := &muxer{opts: o}
			e.muxers <- m
			return m
		}
	}
	srv, err := New(ctx, hub, opts)
	if err != nil {
		t.Fatal(err)
	}
	e.srv = srv
	return e
}

func (e *env) do(method, target string, form url.Values, header ...string) *httptest.ResponseRecorder {
	var body io.Reader
	if form != nil {
		body = strings.NewReader(form.Encode())
	}
	r := httptest.NewRequest(method, target, body)
	if form != nil {
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	for i := 0; i+1 < len(header); i += 2 {
		r.Header.Set(header[i], header[i+1])
	}
	w := httptest.NewRecorder()
	e.srv.ServeHTTP(w, r)
	return w
}

func eventually(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("timeout waiting for %s", what)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func TestTracks(t *testing.T) {
	h265 := h265parser.CodecData{}
	cases := []struct {
		name   string
		codecs []av.CodecData
		want   string
	}{
		{"h264 + aac", []av.CodecData{h264(t), aac(t)}, "video"},
		{"h265 + pcma", []av.CodecData{h265, codec.NewPCMAlawCodecData()}, "audio"},
		{"h264 + pcmu", []av.CodecData{h264(t), codec.NewPCMMulawCodecData()}, "video,audio"},
		{"opus", []av.CodecData{codec.NewOpusCodecData(48000, av.CH_STEREO)}, "audio"},
		{"h265 only", []av.CodecData{h265}, ""},
		{"nil", []av.CodecData{nil}, ""},
	}
	for _, c := range cases {
		if got := strings.Join(Tracks(c.codecs), ","); got != c.want {
			t.Errorf("%s: Tracks = %q, want %q", c.name, got, c.want)
		}
	}
}

type fakeViewer struct {
	ch     chan av.Packet
	closed chan struct{}
	once   sync.Once
}

func newViewer() *fakeViewer {
	return &fakeViewer{ch: make(chan av.Packet, 16), closed: make(chan struct{})}
}
func (v *fakeViewer) Packets() <-chan av.Packet { return v.ch }
func (v *fakeViewer) Close()                    { v.once.Do(func() { close(v.closed) }) }

func TestForwardSkipsUnsupportedTracks(t *testing.T) {
	m := &muxer{write: nil}
	v := newViewer()
	codecs := []av.CodecData{h264(t), aac(t)}
	v.ch <- av.Packet{Idx: 1, Data: []byte{1}} // AAC
	v.ch <- av.Packet{Idx: 0, Data: []byte{2}} // H.264
	v.ch <- av.Packet{Idx: 7, Data: []byte{3}} // unknown index
	err := Forward(context.Background(), m, v, codecs, 50*time.Millisecond)
	if !errors.Is(err, ErrNoPackets) {
		t.Fatalf("err = %v, want ErrNoPackets", err)
	}
	if len(m.packets) != 1 || m.packets[0].Data[0] != 2 {
		t.Fatalf("muxer got %+v, want only the H.264 packet", m.packets)
	}
	if !m.closed {
		t.Fatal("muxer not closed")
	}
	select {
	case <-v.closed:
	default:
		t.Fatal("viewer not closed")
	}
}

func TestForwardStopsOnMuxerError(t *testing.T) {
	// A closed peer must release the viewer at once (issues #91, #130).
	m := &muxer{write: webrtc.ErrorClientOffline}
	v := newViewer()
	v.ch <- av.Packet{Idx: 0, Data: []byte{1}}
	err := Forward(context.Background(), m, v, []av.CodecData{h264(t)}, time.Minute)
	if !errors.Is(err, webrtc.ErrorClientOffline) {
		t.Fatalf("err = %v", err)
	}
	<-v.closed
}

func TestForwardStopsOnShutdown(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	m := &muxer{}
	v := newViewer()
	if err := Forward(ctx, m, v, []av.CodecData{h264(t)}, time.Minute); !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v", err)
	}
	if !m.closed {
		t.Fatal("muxer not closed")
	}
}

func TestCodecEndpoint(t *testing.T) {
	e := newEnv(t, Options{},
		map[string]*source{"rtsp://cam": newSource(h264(t), aac(t)), "rtsp://hevc": newSource(h265parser.CodecData{})},
		map[string]stream.Config{
			"cam":  {URL: "rtsp://cam"},
			"hevc": {URL: "rtsp://hevc"},
			"down": {URL: "rtsp://down"},
		})

	w := e.do("GET", "/stream/codec/cam", nil)
	if w.Code != 200 || strings.TrimSpace(w.Body.String()) != `[{"Type":"video"}]` {
		t.Fatalf("cam: %d %s", w.Code, w.Body)
	}
	if ct := w.Header().Get("Content-Type"); ct != "application/json" {
		t.Fatalf("Content-Type = %q", ct)
	}
	if w := e.do("GET", "/stream/codec/nope", nil); w.Code != 404 {
		t.Fatalf("unknown stream: %d", w.Code)
	}
	if w := e.do("GET", "/stream/codec/hevc", nil); w.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("H.265 stream: %d %s", w.Code, w.Body)
	}
	w = e.do("GET", "/stream/codec/down", nil)
	if w.Code != http.StatusBadGateway || !strings.Contains(w.Body.String(), "connection refused") {
		t.Fatalf("unreachable camera: %d %s", w.Code, w.Body)
	}
}

func TestReceiverEndpoint(t *testing.T) {
	src := newSource(h264(t))
	e := newEnv(t, Options{
		ICEServers: []string{"turn:turn.example:3478"}, ICEUsername: "u", ICECredential: "p",
		ICECandidates: []string{"203.0.113.7"}, PortMin: 50000, PortMax: 50010,
	}, map[string]*source{"rtsp://cam": src}, map[string]stream.Config{"cam": {URL: "rtsp://cam"}})
	s, _ := e.hub.Get("cam")

	if w := e.do("POST", "/stream/receiver/cam", url.Values{"suuid": {"cam"}}); w.Code != 400 {
		t.Fatalf("missing offer: %d", w.Code)
	}
	if w := e.do("POST", "/stream/receiver/nope", url.Values{"data": {"x"}}); w.Code != 404 {
		t.Fatalf("unknown stream: %d", w.Code)
	}

	w := e.do("POST", "/stream/receiver/cam", url.Values{"suuid": {"cam"}, "data": {"b2ZmZXI="}})
	if w.Code != 200 || w.Body.String() != "answer:b2ZmZXI=" {
		t.Fatalf("receiver: %d %q", w.Code, w.Body)
	}
	m := <-e.muxers
	if m.opts.ICEUsername != "u" || m.opts.ICECredential != "p" || m.opts.ICECandidates[0] != "203.0.113.7" || m.opts.PortMin != 50000 {
		t.Fatalf("muxer options not passed: %+v", m.opts)
	}
	eventually(t, "viewer", func() bool { return s.Viewers() == 1 })

	src.packets <- &av.Packet{Idx: 0, Data: []byte{1}, IsKeyFrame: true}
	eventually(t, "packet to reach the muxer", func() bool { n, _ := m.state(); return n == 1 })

	// The browser goes away: the muxer reports it, the viewer is released.
	m.mu.Lock()
	m.write = webrtc.ErrorClientOffline
	m.mu.Unlock()
	src.packets <- &av.Packet{Idx: 0, Data: []byte{2}}
	eventually(t, "viewer release", func() bool { return s.Viewers() == 0 })
}

func TestReceiverRejectsBadOffer(t *testing.T) {
	e := newEnv(t, Options{NewMuxer: func(webrtc.Options) Muxer {
		return &muxer{header: errors.New("SetRemoteDescription called with no ice-ufrag")}
	}},
		map[string]*source{"rtsp://cam": newSource(h264(t))}, map[string]stream.Config{"cam": {URL: "rtsp://cam"}})
	s, _ := e.hub.Get("cam")
	w := e.do("POST", "/stream/receiver/cam", url.Values{"data": {"bad"}})
	if w.Code != 400 || !strings.Contains(w.Body.String(), "ice-ufrag") {
		t.Fatalf("bad offer: %d %s", w.Code, w.Body)
	}
	if s.Viewers() != 0 {
		t.Fatal("viewer leaked after a failed offer")
	}
}

func TestStreamByURL(t *testing.T) {
	e := newEnv(t, Options{}, map[string]*source{"rtsp://cam/1": newSource(h264(t), codec.NewPCMAlawCodecData())}, nil)

	w := e.do("POST", "/stream", url.Values{"url": {"rtsp://cam/1"}, "sdp64": {"b2ZmZXI="}})
	var ok struct {
		Tracks []string `json:"tracks"`
		Sdp64  string   `json:"sdp64"`
	}
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &ok) != nil || ok.Sdp64 != "answer:b2ZmZXI=" || strings.Join(ok.Tracks, ",") != "video,audio" {
		t.Fatalf("by url: %d %s", w.Code, w.Body)
	}
	if len(e.hub.Names()) != 0 {
		t.Fatal("URL stream shows up in the player list")
	}

	// The first failure must be a JSON error, not a nil pointer panic
	// (issue #224).
	w = e.do("POST", "/stream", url.Values{"url": {"rtsp://down"}, "sdp64": {"b2ZmZXI="}})
	var bad struct{ Error string }
	if w.Code != http.StatusBadGateway || json.Unmarshal(w.Body.Bytes(), &bad) != nil || !strings.Contains(bad.Error, "connection refused") {
		t.Fatalf("unreachable url: %d %s", w.Code, w.Body)
	}
	if w := e.do("POST", "/stream", url.Values{}); w.Code != 400 {
		t.Fatalf("missing url: %d", w.Code)
	}
}

func TestStreamByURLConcurrent(t *testing.T) {
	// Concurrent requests for new URLs used to write the shared map without
	// a lock (issue #160). Run with -race.
	sources := map[string]*source{}
	for _, u := range []string{"rtsp://a", "rtsp://b", "rtsp://c"} {
		sources[u] = newSource(h264(t))
	}
	e := newEnv(t, Options{}, sources, nil)
	go func() {
		for range e.muxers {
		}
	}()
	var wg sync.WaitGroup
	for i := range 12 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			u := []string{"rtsp://a", "rtsp://b", "rtsp://c"}[i%3]
			if w := e.do("POST", "/stream", url.Values{"url": {u}, "sdp64": {"eA=="}}); w.Code != 200 {
				t.Errorf("%s: %d %s", u, w.Code, w.Body)
			}
		}()
	}
	wg.Wait()
}

func TestCORS(t *testing.T) {
	open := newEnv(t, Options{}, nil, nil)
	w := open.do("GET", "/stream/codec/x", nil, "Origin", "https://a.example")
	if w.Header().Get("Access-Control-Allow-Origin") != "*" || w.Header().Get("Access-Control-Allow-Credentials") != "" {
		t.Fatalf("default CORS: %v", w.Header())
	}
	if w := open.do("OPTIONS", "/stream", nil); w.Code != http.StatusNoContent {
		t.Fatalf("preflight: %d", w.Code)
	}

	strict := newEnv(t, Options{CORSOrigins: []string{"https://a.example"}}, nil, nil)
	w = strict.do("GET", "/stream/codec/x", nil, "Origin", "https://a.example")
	if w.Header().Get("Access-Control-Allow-Origin") != "https://a.example" || w.Header().Get("Access-Control-Allow-Credentials") != "true" {
		t.Fatalf("allowed origin: %v", w.Header())
	}
	w = strict.do("GET", "/stream/codec/x", nil, "Origin", "https://evil.example")
	if w.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Fatalf("foreign origin allowed: %v", w.Header())
	}
}

func TestPages(t *testing.T) {
	empty := newEnv(t, Options{}, nil, nil)
	if w := empty.do("GET", "/", nil); w.Code != 200 || !strings.Contains(w.Body.String(), "No streams") {
		t.Fatalf("index without streams: %d", w.Code)
	}

	e := newEnv(t, Options{ICEServers: []string{"turn:t.example"}, ICEUsername: "u", ICECredential: "p"}, nil,
		map[string]stream.Config{"b cam": {URL: "rtsp://b", OnDemand: true}, "a<cam>": {URL: "rtsp://a", OnDemand: true}})

	w := e.do("GET", "/", nil)
	if w.Code != http.StatusFound || w.Header().Get("Location") != "/stream/player/a%3Ccam%3E" {
		t.Fatalf("index redirect: %d %q", w.Code, w.Header().Get("Location"))
	}

	w = e.do("GET", "/stream/player/b%20cam", nil)
	body := w.Body.String()
	if w.Code != 200 {
		t.Fatalf("player: %d", w.Code)
	}
	for _, want := range []string{
		`"turn:t.example"`, `"username":"u"`, `"credential":"p"`, // TURN reaches the browser (#77)
		`href="/stream/player/b%20cam"`, // names with spaces work (#174)
		`a&lt;cam&gt;`,                  // and are escaped
	} {
		if !strings.Contains(body, want) {
			t.Errorf("player page lacks %s", want)
		}
	}
	if strings.Contains(body, "<cam>") {
		t.Error("stream name not escaped")
	}
	if w := e.do("GET", "/stream/player/nope", nil); w.Code != 404 {
		t.Fatalf("unknown player: %d", w.Code)
	}
	if w := e.do("GET", "/static/js/app.js", nil); w.Code != 200 || !strings.Contains(w.Body.String(), "RTCPeerConnection") {
		t.Fatalf("static: %d", w.Code)
	}
	if s, _ := e.hub.Get("b cam"); s.Running() {
		t.Fatal("opening the player page must not connect an on-demand camera")
	}
}

func TestAPIOnlyWithoutWeb(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	srv, err := New(ctx, stream.NewHub(ctx, stream.Options{}), Options{})
	if err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	srv.ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
	if w.Code != 404 {
		t.Fatalf("index without web: %d", w.Code)
	}
}
