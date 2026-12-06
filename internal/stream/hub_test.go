package stream

import (
	"context"
	"encoding/hex"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/deepch/vdk/av"
	"github.com/deepch/vdk/codec"
	"github.com/deepch/vdk/codec/h264parser"
	"github.com/deepch/vdk/codec/h265parser"
)

// Real SPS/PPS of a 640x480 baseline stream.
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

type fakeSource struct {
	mu      sync.Mutex
	codecs  []av.CodecData
	packets chan *av.Packet
	signals chan int
	closed  atomic.Bool
}

func newFake(codecs ...av.CodecData) *fakeSource {
	return &fakeSource{codecs: codecs, packets: make(chan *av.Packet, 64), signals: make(chan int, 8)}
}

func (f *fakeSource) Codecs() []av.CodecData {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]av.CodecData(nil), f.codecs...)
}
func (f *fakeSource) setCodecs(c ...av.CodecData) {
	f.mu.Lock()
	f.codecs = c
	f.mu.Unlock()
	f.signals <- SignalCodecUpdate
}
func (f *fakeSource) Packets() <-chan *av.Packet { return f.packets }
func (f *fakeSource) Signals() <-chan int        { return f.signals }
func (f *fakeSource) Close()                     { f.closed.Store(true) }

// dialer returns sources from a channel and counts dials.
type dialer struct {
	sources chan Source
	errs    chan error
	dials   atomic.Int32
}

func newDialer() *dialer {
	return &dialer{sources: make(chan Source, 8), errs: make(chan error, 8)}
}

func (d *dialer) dial(Config) (Source, error) {
	d.dials.Add(1)
	select {
	case s := <-d.sources:
		return s, nil
	case err := <-d.errs:
		return nil, err
	case <-time.After(20 * time.Millisecond):
		return nil, errors.New("no source")
	}
}

func testHub(t *testing.T, d *dialer, mod func(*Options)) *Hub {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	opts := Options{
		Dial:          d.dial,
		RetryDelay:    10 * time.Millisecond,
		IdleTimeout:   80 * time.Millisecond,
		PacketTimeout: time.Second,
		CodecTimeout:  time.Second,
		QueueSize:     4,
	}
	if mod != nil {
		mod(&opts)
	}
	h := NewHub(ctx, opts)
	t.Cleanup(func() { cancel(); h.Wait() })
	return h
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

func recv(t *testing.T, v *Viewer) av.Packet {
	t.Helper()
	select {
	case p := <-v.Packets():
		return p
	case <-time.After(time.Second):
		t.Fatal("no packet")
	}
	return av.Packet{}
}

func noPacket(t *testing.T, v *Viewer) {
	t.Helper()
	select {
	case p := <-v.Packets():
		t.Fatalf("unexpected packet %+v", p)
	case <-time.After(30 * time.Millisecond):
	}
}

func TestReady(t *testing.T) {
	cases := []struct {
		name   string
		codecs []av.CodecData
		want   bool
	}{
		{"empty", nil, false},
		{"nil codec", []av.CodecData{nil}, false},
		// vdk puts an empty H.264 codec when SPS is not in the SDP; SPS()
		// then returns a dummy byte (issues #85, #120, #179, #221).
		{"h264 without sps", []av.CodecData{h264parser.CodecData{}}, false},
		{"h264", []av.CodecData{h264(t)}, true},
		{"audio only", []av.CodecData{codec.NewPCMAlawCodecData()}, true},
		{"h264 and audio", []av.CodecData{h264(t), codec.NewPCMMulawCodecData()}, true},
		{"h265 without parameter sets", []av.CodecData{h265parser.CodecData{}}, false},
		{"h265", []av.CodecData{h265(t)}, true},
	}
	for _, c := range cases {
		if got := Ready(c.codecs); got != c.want {
			t.Errorf("%s: Ready = %v, want %v", c.name, got, c.want)
		}
	}
}

func TestAlwaysOnStreamStartsAndFansOut(t *testing.T) {
	d := newDialer()
	src := newFake(h264(t))
	d.sources <- src
	h := testHub(t, d, nil)
	if err := h.Add("cam", Config{URL: "rtsp://x"}); err != nil {
		t.Fatal(err)
	}
	s, _ := h.Get("cam")
	eventually(t, "always-on stream to dial", func() bool { return d.dials.Load() == 1 })

	codecs, err := s.Codecs(context.Background())
	if err != nil || len(codecs) != 1 {
		t.Fatalf("Codecs = %v, %v", codecs, err)
	}
	// Several viewers of one stream (issues #7, #71).
	a, b := s.Subscribe(), s.Subscribe()
	defer a.Close()
	defer b.Close()

	src.packets <- &av.Packet{Idx: 0, Data: []byte{1}}                   // before key frame: dropped
	src.packets <- &av.Packet{Idx: 0, Data: []byte{2}, IsKeyFrame: true} // starts both viewers
	src.packets <- &av.Packet{Idx: 0, Data: []byte{3}}
	for _, v := range []*Viewer{a, b} {
		if p := recv(t, v); p.Data[0] != 2 {
			t.Fatalf("first packet = %v, want the key frame", p.Data)
		}
		if p := recv(t, v); p.Data[0] != 3 {
			t.Fatalf("second packet = %v", p.Data)
		}
	}
	if h.Add("cam", Config{URL: "rtsp://y"}) == nil {
		t.Fatal("duplicate Add succeeded")
	}
	if got := h.Names(); len(got) != 1 || got[0] != "cam" {
		t.Fatalf("Names = %v", got)
	}
}

func TestCodecsWaitForSPS(t *testing.T) {
	d := newDialer()
	src := newFake(h264parser.CodecData{}) // SPS arrives in-band later
	d.sources <- src
	h := testHub(t, d, nil)
	h.Add("cam", Config{URL: "rtsp://x"})
	s, _ := h.Get("cam")

	done := make(chan []av.CodecData)
	go func() {
		c, err := s.Codecs(context.Background())
		if err != nil {
			t.Error(err)
		}
		done <- c
	}()
	select {
	case <-done:
		t.Fatal("Codecs returned before SPS/PPS were known")
	case <-time.After(50 * time.Millisecond):
	}
	src.setCodecs(h264(t))
	if c := <-done; !Ready(c) {
		t.Fatalf("codecs not ready: %v", c)
	}
}

func TestCodecsTimeoutReportsLastError(t *testing.T) {
	d := newDialer()
	h := testHub(t, d, func(o *Options) { o.CodecTimeout = 100 * time.Millisecond })
	boom := errors.New("401 Unauthorized")
	for range 8 {
		d.errs <- boom
	}
	h.Add("cam", Config{URL: "rtsp://x", OnDemand: true})
	s, _ := h.Get("cam")
	_, err := s.Codecs(context.Background())
	if !errors.Is(err, ErrNotReady) || !errors.Is(err, boom) {
		t.Fatalf("err = %v, want ErrNotReady wrapping the dial error", err)
	}
}

func TestOnDemandStartsWithViewerAndStopsWhenIdle(t *testing.T) {
	d := newDialer()
	h := testHub(t, d, nil)
	h.Add("cam", Config{URL: "rtsp://x", OnDemand: true})
	s, _ := h.Get("cam")
	time.Sleep(30 * time.Millisecond)
	if d.dials.Load() != 0 || s.Running() {
		t.Fatal("on-demand stream connected without viewers")
	}

	src := newFake(h264(t))
	d.sources <- src
	if _, err := s.Codecs(context.Background()); err != nil {
		t.Fatal(err)
	}
	v := s.Subscribe()
	time.Sleep(150 * time.Millisecond) // longer than IdleTimeout
	if !s.Running() {
		t.Fatal("on-demand stream stopped while it had a viewer (issue #82)")
	}

	// Last viewer leaves: the RTSP connection closes (issues #82, #249).
	v.Close()
	eventually(t, "idle stream to stop", func() bool { return !s.Running() })
	if !src.closed.Load() {
		t.Fatal("source was not closed")
	}

	// A new viewer reconnects.
	d.sources <- newFake(h264(t))
	if _, err := s.Codecs(context.Background()); err != nil {
		t.Fatal(err)
	}
	if d.dials.Load() != 2 {
		t.Fatalf("dials = %d, want 2", d.dials.Load())
	}
}

func TestReconnectAfterDisconnect(t *testing.T) {
	d := newDialer()
	first := newFake(h264(t))
	d.sources <- first
	h := testHub(t, d, nil)
	h.Add("cam", Config{URL: "rtsp://x"})
	s, _ := h.Get("cam")
	v := s.Subscribe()
	defer v.Close()
	eventually(t, "first dial", func() bool { return d.dials.Load() >= 1 })

	second := newFake(h264(t))
	d.sources <- second
	first.signals <- SignalStop // "Stream Exit Rtsp Disconnect" (issue #116)
	eventually(t, "reconnect", func() bool { return first.closed.Load() })
	second.packets <- &av.Packet{Idx: 0, Data: []byte{9}, IsKeyFrame: true}
	if p := recv(t, v); p.Data[0] != 9 {
		t.Fatalf("packet = %v", p.Data)
	}
}

func TestSilentSourceReconnects(t *testing.T) {
	d := newDialer()
	src := newFake(h264(t))
	d.sources <- src
	h := testHub(t, d, func(o *Options) { o.PacketTimeout = 40 * time.Millisecond })
	h.Add("cam", Config{URL: "rtsp://x"})
	eventually(t, "silent source to be dropped", func() bool { return src.closed.Load() })
}

func TestLongGOPKeepsStreamAlive(t *testing.T) {
	d := newDialer()
	src := newFake(h264(t))
	d.sources <- src
	h := testHub(t, d, func(o *Options) { o.PacketTimeout = 60 * time.Millisecond })
	h.Add("cam", Config{URL: "rtsp://x"})
	eventually(t, "dial", func() bool { return d.dials.Load() == 1 })
	// P-frames only, for longer than PacketTimeout (issues #142, #174).
	for range 10 {
		src.packets <- &av.Packet{Idx: 0, Data: []byte{1}}
		time.Sleep(20 * time.Millisecond)
	}
	if src.closed.Load() {
		t.Fatal("stream was dropped although packets kept coming")
	}
}

func TestSlowViewerResyncsOnKeyFrame(t *testing.T) {
	d := newDialer()
	src := newFake(h264(t))
	d.sources <- src
	h := testHub(t, d, nil) // QueueSize 4
	h.Add("cam", Config{URL: "rtsp://x"})
	s, _ := h.Get("cam")
	s.Codecs(context.Background())
	v := s.Subscribe()
	defer v.Close()

	// The viewer does not read: its channel fills, then the stream queue
	// (4 packets) overruns while the source keeps going.
	src.packets <- &av.Packet{Idx: 0, Data: []byte{0}, IsKeyFrame: true}
	for i := byte(1); i < viewerBuffer+20; i++ {
		src.packets <- &av.Packet{Idx: 0, Data: []byte{i}}
	}
	src.packets <- &av.Packet{Idx: 0, Data: []byte{200}, IsKeyFrame: true}
	src.packets <- &av.Packet{Idx: 0, Data: []byte{201}}
	time.Sleep(50 * time.Millisecond)

	// The viewer gets a gap-free run from key frame 0; the rest of that
	// GOP was lost, so it resumes at key frame 200 and never sees a
	// P-frame without its key frame.
	var got []byte
	for {
		p := recv(t, v)
		got = append(got, p.Data[0])
		if p.Data[0] == 201 {
			break
		}
	}
	n := len(got)
	// The run from 0 may be empty when the queue overran before the
	// viewer read anything.
	if n < 2 || got[n-2] != 200 {
		t.Fatalf("got %v, want a run from 0, then 200, 201", got)
	}
	for i, b := range got[:n-2] {
		if b != byte(i) {
			t.Fatalf("gap inside the first GOP: %v", got)
		}
	}
	if n-2 >= viewerBuffer+20 {
		t.Fatalf("nothing was skipped: %v", got)
	}
	noPacket(t, v)
}

func TestAudioOnlyStreamNeedsNoKeyFrame(t *testing.T) {
	d := newDialer()
	src := newFake(codec.NewPCMAlawCodecData())
	d.sources <- src
	h := testHub(t, d, nil)
	h.Add("mic", Config{URL: "rtsp://x"})
	s, _ := h.Get("mic")
	s.Codecs(context.Background())
	v := s.Subscribe()
	defer v.Close()
	src.packets <- &av.Packet{Idx: 0, Data: []byte{7}}
	if p := recv(t, v); p.Data[0] != 7 {
		t.Fatalf("got %v", p.Data)
	}
}

func TestEphemeralStreamIsRemovedWhenIdle(t *testing.T) {
	d := newDialer()
	d.sources <- newFake(h264(t))
	h := testHub(t, d, nil)
	s := h.Ephemeral("rtsp://cam/1")
	if h.Ephemeral("rtsp://cam/1") != s {
		t.Fatal("Ephemeral created a second stream for the same url")
	}
	if len(h.Names()) != 0 {
		t.Fatal("ephemeral stream is listed")
	}
	if _, err := s.Codecs(context.Background()); err != nil {
		t.Fatal(err)
	}
	s.Subscribe().Close()
	eventually(t, "ephemeral stream removal", func() bool {
		_, ok := h.Get("rtsp://cam/1")
		return !ok
	})
}

func TestConcurrentUse(t *testing.T) {
	// Run with -race: viewers come and go while packets flow and ephemeral
	// streams are created (issue #160).
	d := newDialer()
	src := newFake(h264(t))
	d.sources <- src
	h := testHub(t, d, nil)
	h.Add("cam", Config{URL: "rtsp://x"})
	s, _ := h.Get("cam")
	stop := make(chan struct{})
	go func() {
		for i := 0; ; i++ {
			select {
			case <-stop:
				return
			case src.packets <- &av.Packet{Idx: 0, Data: []byte{1}, IsKeyFrame: i%5 == 0}:
			}
		}
	}()
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 50 {
				v := s.Subscribe()
				select {
				case <-v.Packets():
				case <-time.After(5 * time.Millisecond):
				}
				v.Close()
				h.Ephemeral("rtsp://other")
				h.Names()
			}
		}()
	}
	wg.Wait()
	close(stop)
	if s.Viewers() != 0 {
		t.Fatalf("viewers = %d after all closed", s.Viewers())
	}
}

func TestHubStopsWorkersOnCancel(t *testing.T) {
	d := newDialer()
	src := newFake(h264(t))
	d.sources <- src
	ctx, cancel := context.WithCancel(context.Background())
	h := NewHub(ctx, Options{Dial: d.dial})
	h.Add("cam", Config{URL: "rtsp://x"})
	eventually(t, "dial", func() bool { return d.dials.Load() == 1 })
	cancel()
	done := make(chan struct{})
	go func() { h.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("workers did not stop")
	}
	if !src.closed.Load() {
		t.Fatal("source not closed on shutdown")
	}
}

func TestAlwaysOnPrePushesGOP(t *testing.T) {
	d := newDialer()
	src := newFake(h264(t), codec.NewPCMAlawCodecData())
	d.sources <- src
	h := testHub(t, d, func(o *Options) { o.QueueSize = 8 })
	h.Add("cam", Config{URL: "rtsp://x"})
	s, _ := h.Get("cam")
	if _, err := s.Codecs(context.Background()); err != nil {
		t.Fatal(err)
	}
	keep := s.Subscribe() // keeps broadcast observable
	defer keep.Close()

	src.packets <- &av.Packet{Idx: 0, Data: []byte{1}} // before any key frame: not cached
	src.packets <- &av.Packet{Idx: 0, Data: []byte{2}, IsKeyFrame: true}
	src.packets <- &av.Packet{Idx: 1, Data: []byte{3}}
	src.packets <- &av.Packet{Idx: 0, Data: []byte{4}}
	for range 3 {
		recv(t, keep)
	}

	// A late viewer gets the GOP at once, starting with the key frame.
	v := s.Subscribe()
	defer v.Close()
	for _, want := range []byte{2, 3, 4} {
		if p := recv(t, v); p.Data[0] != want {
			t.Fatalf("pre-push packet = %v, want %d", p.Data, want)
		}
	}
	src.packets <- &av.Packet{Idx: 0, Data: []byte{5}}
	if p := recv(t, v); p.Data[0] != 5 {
		t.Fatalf("live packet after pre-push = %v", p.Data)
	}

	// A GOP longer than the queue is dropped: viewers wait for a key frame.
	for i := byte(10); i < 20; i++ {
		src.packets <- &av.Packet{Idx: 0, Data: []byte{i}}
		recv(t, keep)
	}
	late := s.Subscribe()
	defer late.Close()
	noPacket(t, late)
}

func TestOnDemandDoesNotPrePush(t *testing.T) {
	d := newDialer()
	src := newFake(h264(t))
	d.sources <- src
	h := testHub(t, d, nil)
	h.Add("cam", Config{URL: "rtsp://x", OnDemand: true})
	s, _ := h.Get("cam")
	a := s.Subscribe()
	defer a.Close()
	if _, err := s.Codecs(context.Background()); err != nil {
		t.Fatal(err)
	}
	src.packets <- &av.Packet{Idx: 0, Data: []byte{1}, IsKeyFrame: true}
	recv(t, a)
	b := s.Subscribe()
	defer b.Close()
	noPacket(t, b)
}

func TestTimeContinuesAcrossReconnect(t *testing.T) {
	d := newDialer()
	first := newFake(h264(t))
	d.sources <- first
	h := testHub(t, d, nil)
	h.Add("cam", Config{URL: "rtsp://x"})
	s, _ := h.Get("cam")
	s.Codecs(context.Background())
	v := s.Subscribe()
	defer v.Close()
	first.packets <- &av.Packet{Idx: 0, Data: []byte{1}, IsKeyFrame: true, Time: 2 * time.Second}
	if p := recv(t, v); p.Time != 2*time.Second {
		t.Fatalf("time = %v", p.Time)
	}

	// The camera reconnects and its clock starts at 0 again; the viewer
	// survives and time keeps going forward.
	second := newFake(h264(t))
	d.sources <- second
	first.signals <- SignalStop
	eventually(t, "reconnect", func() bool { return d.dials.Load() == 2 })
	second.packets <- &av.Packet{Idx: 0, Data: []byte{2}, IsKeyFrame: true, Time: 0}
	p := recv(t, v)
	if p.Data[0] != 2 || p.Time <= 2*time.Second {
		t.Fatalf("after reconnect got %v at %v, want a later time", p.Data, p.Time)
	}
}

func TestViewerSeesCodecChange(t *testing.T) {
	d := newDialer()
	src := newFake(h264(t))
	d.sources <- src
	h := testHub(t, d, nil)
	h.Add("cam", Config{URL: "rtsp://x"})
	s, _ := h.Get("cam")
	s.Codecs(context.Background())
	v := s.Subscribe()
	defer v.Close()
	_, gen := v.Codecs()
	src.packets <- &av.Packet{Idx: 0, Data: []byte{1}, IsKeyFrame: true}
	recv(t, v)

	src.setCodecs(h264(t))
	src.packets <- &av.Packet{Idx: 0, Data: []byte{2}} // P-frame of the new codecs
	src.packets <- &av.Packet{Idx: 0, Data: []byte{3}, IsKeyFrame: true}
	if p := recv(t, v); p.Data[0] != 3 {
		t.Fatalf("after codec change got %v, want the key frame", p.Data)
	}
	if _, g := v.Codecs(); g == gen {
		t.Fatal("codec generation did not change")
	}
}

func TestPrepushSkipsOldGOP(t *testing.T) {
	d := newDialer()
	src := newFake(h264(t))
	d.sources <- src
	h := testHub(t, d, func(o *Options) { o.PrepushMaxAge = 30 * time.Millisecond })
	h.Add("cam", Config{URL: "rtsp://x"})
	s, _ := h.Get("cam")
	s.Codecs(context.Background())
	src.packets <- &av.Packet{Idx: 0, Data: []byte{1}, IsKeyFrame: true}
	src.packets <- &av.Packet{Idx: 0, Data: []byte{2}}
	eventually(t, "packets to reach the queue", func() bool { return s.lastKey.Load() != 0 })
	time.Sleep(60 * time.Millisecond)

	// The cached GOP is too old to replay: wait for the next key frame.
	v := s.Subscribe()
	defer v.Close()
	noPacket(t, v)
	src.packets <- &av.Packet{Idx: 0, Data: []byte{3}}
	src.packets <- &av.Packet{Idx: 0, Data: []byte{4}, IsKeyFrame: true}
	if p := recv(t, v); p.Data[0] != 4 {
		t.Fatalf("got %v, want the next key frame", p.Data)
	}
}

func h265(t *testing.T) h265parser.CodecData {
	t.Helper()
	unhex := func(s string) []byte { b, _ := hex.DecodeString(s); return b }
	c, err := h265parser.NewCodecDataFromVPSAndSPSAndPPS(
		unhex("40010c01ffff01600000030090000003000003005dba0240"),
		unhex("42010101600000030090000003000003005da00280802d165ba924caf0168080000003008000000c84"),
		unhex("4401c172b44240"))
	if err != nil {
		t.Fatal(err)
	}
	return c
}
