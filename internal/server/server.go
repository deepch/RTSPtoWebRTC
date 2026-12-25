// Package server is the HTTP side: the player pages, the WebRTC signalling
// API and the loop that feeds stream packets into a WebRTC peer.
package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"net"
	"net/http"
	"net/url"
	"path"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/deepch/RTSPtoWebRTC/internal/config"

	"github.com/deepch/vdk/av"
	"github.com/deepch/vdk/av/relay"
	webrtc "github.com/deepch/vdk/format/webrtcv4"
	"github.com/pion/ice/v4"
	pion "github.com/pion/webrtc/v4"
)

// Options configure the server.
type Options struct {
	BasePath      string
	ICEServers    []string
	ICEUsername   string
	ICECredential string
	ICECandidates []string
	PortMin       uint16
	PortMax       uint16
	// ICEUDPMux and ICETCPMux, when set, carry every peer on one shared
	// port (config webrtc_port).
	ICEUDPMux ice.UDPMux
	ICETCPMux ice.TCPMux
	// CORSOrigins are the allowed origins. Empty allows any origin without
	// credentials.
	CORSOrigins []string
	// Web holds templates/ and static/. Nil serves the API only.
	Web fs.FS
	// NoPacketTimeout closes a viewer that got nothing for this long, e.g.
	// while the camera cannot be reached. Default 30s.
	NoPacketTimeout time.Duration
	// NewMuxer creates the WebRTC peer. Default is the vdk webrtcv4 muxer.
	NewMuxer func(webrtc.Options) Muxer
}

// Muxer is the part of the vdk webrtcv4 muxer the server uses.
type Muxer interface {
	WriteHeader(codecs []av.CodecData, sdp64 string) (string, error)
	WritePacket(av.Packet) error
	// UpdateCodec takes new SPS/PPS after the camera changed them.
	UpdateCodec(idx int8, c av.CodecData) error
	// Connected fires once media can flow; Done once the peer is gone.
	Connected() <-chan struct{}
	Done() <-chan struct{}
	Close() error
}

// Server serves HTTP. Create it with New.
type Server struct {
	ctx  context.Context
	hub  *relay.Hub
	opts Options
	tmpl *template.Template
	mux  *http.ServeMux

	mu    sync.Mutex
	peers map[*relay.Stream]int // peers per stream, for max_viewers
}

// ErrTooManyViewers is returned when a stream has max_viewers peers.
var ErrTooManyViewers = errors.New("stream has the maximum number of viewers")

// New builds the handler. Viewer sessions end when ctx is cancelled.
func New(ctx context.Context, hub *relay.Hub, opts Options) (*Server, error) {
	base, err := config.NormalizeBasePath(opts.BasePath)
	if err != nil {
		return nil, err
	}
	opts.BasePath = base
	if opts.NoPacketTimeout <= 0 {
		opts.NoPacketTimeout = 30 * time.Second
	}
	if opts.NewMuxer == nil {
		opts.NewMuxer = func(o webrtc.Options) Muxer { return webrtc.NewMuxer(o) }
	}
	s := &Server{ctx: ctx, hub: hub, opts: opts, mux: http.NewServeMux(), peers: map[*relay.Stream]int{}}

	s.mux.HandleFunc("GET "+base+"stream/codec/{uuid}", s.codecs)
	s.mux.HandleFunc("POST "+base+"stream/receiver/{uuid}", s.receiver)
	s.mux.HandleFunc("POST "+base+"stream", s.byURL)
	if opts.Web != nil {
		tmpl, err := template.New("web").Funcs(template.FuncMap{"pathEscape": url.PathEscape}).ParseFS(opts.Web, "templates/*.tmpl")
		if err != nil {
			return nil, err
		}
		static, err := fs.Sub(opts.Web, "static")
		if err != nil {
			return nil, err
		}
		s.tmpl = tmpl
		s.mux.HandleFunc("GET "+base+"{$}", s.index)
		s.mux.HandleFunc("GET "+base+"stream/player/{uuid}", s.player)
		s.mux.HandleFunc("GET "+base+"grid", s.grid)
		s.mux.Handle("GET "+base+"static/", http.StripPrefix(base+"static/", http.FileServerFS(static)))
	}
	return s, nil
}

// ServeHTTP applies CORS and routes the request.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// Check the escaped path before CORS and ServeMux's automatic redirects.
	if base := s.opts.BasePath; base != "/" {
		p := r.URL.EscapedPath()
		if p == strings.TrimSuffix(base, "/") {
			http.Redirect(w, r, base+querySuffix(r.URL), http.StatusPermanentRedirect)
			return
		}
		if !strings.HasPrefix(p, base) || !strings.HasPrefix(path.Clean(p)+"/", base) {
			http.NotFound(w, r)
			return
		}
	}
	h := w.Header()
	if origin := r.Header.Get("Origin"); len(s.opts.CORSOrigins) == 0 {
		h.Set("Access-Control-Allow-Origin", "*")
	} else if origin != "" && (slices.Contains(s.opts.CORSOrigins, origin) || slices.Contains(s.opts.CORSOrigins, "*")) {
		// Credentials are only valid with an explicit origin (PR #242).
		h.Set("Access-Control-Allow-Origin", origin)
		h.Set("Access-Control-Allow-Credentials", "true")
		h.Add("Vary", "Origin")
	}
	h.Set("Access-Control-Allow-Headers", "Origin, X-Requested-With, Content-Type, Accept, Authorization, x-access-token")
	h.Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	s.mux.ServeHTTP(w, r)
}

func querySuffix(u *url.URL) string {
	if u.RawQuery != "" || u.ForceQuery {
		return "?" + u.RawQuery
	}
	return ""
}

func (s *Server) index(w http.ResponseWriter, r *http.Request) {
	names := s.hub.Names()
	w.Header().Set("Cache-Control", "no-store")
	u := r.URL.Query().Get("url")
	if len(names) > 0 && u == "" {
		// 302, not 301: browsers cache 301 forever and the list may change.
		http.Redirect(w, r, s.opts.BasePath+"stream/player/"+url.PathEscape(names[0])+querySuffix(r.URL), http.StatusFound)
		return
	}
	// With ?url= the page plays that RTSP URL through POST /stream.
	s.render(w, "index.tmpl", s.page("", u, names))
}

func (s *Server) player(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("uuid")
	st, ok := s.hub.Get(name)
	if !ok {
		http.Error(w, relay.ErrNotFound.Error(), http.StatusNotFound)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	data := s.page(name, "", s.hub.Names())
	data["OnDemand"] = st.OnDemand()
	// ?embed=1 is the bare player for an iframe: the grid page and other
	// sites (issues #113, #164).
	data["Embed"] = r.URL.Query().Has("embed")
	s.render(w, "player.tmpl", data)
}

// grid shows every stream, or those in ?streams=a,b, on one page.
func (s *Server) grid(w http.ResponseWriter, r *http.Request) {
	names := s.hub.Names()
	if want := r.URL.Query().Get("streams"); want != "" {
		var picked []string
		for _, n := range strings.Split(want, ",") {
			if _, ok := s.hub.Get(n); ok {
				picked = append(picked, n)
			}
		}
		names = picked
	}
	w.Header().Set("Cache-Control", "no-store")
	s.render(w, "grid.tmpl", map[string]any{"Streams": names})
}

type iceServer struct {
	URLs       []string `json:"urls"`
	Username   string   `json:"username,omitempty"`
	Credential string   `json:"credential,omitempty"`
}

// page is the data of the player page: a configured stream or an RTSP URL.
func (s *Server) page(name, rtspURL string, names []string) map[string]any {
	// The browser uses the same ICE servers as the server, so TURN works
	// from config.json alone (issues #77, #109, #182).
	ice := []iceServer{}
	if len(s.opts.ICEServers) > 0 {
		ice = append(ice, iceServer{URLs: s.opts.ICEServers, Username: s.opts.ICEUsername, Credential: s.opts.ICECredential})
	}
	return map[string]any{
		"Stream":     name,
		"URL":        rtspURL,
		"Streams":    names,
		"ICEServers": ice,
	}
}

func (s *Server) render(w http.ResponseWriter, name string, data map[string]any) {
	data["BasePath"] = s.opts.BasePath
	if err := s.tmpl.ExecuteTemplate(w, name, data); err != nil {
		log.Printf("http: render %s: %v", name, err)
	}
}

// track is the element of GET /stream/codec/{uuid}.
type track struct {
	Type string `json:"Type"`
}

func (s *Server) codecs(w http.ResponseWriter, r *http.Request) {
	st, ok := s.hub.Get(r.PathValue("uuid"))
	if !ok {
		httpError(w, relay.ErrNotFound)
		return
	}
	codecs, err := st.Codecs(r.Context())
	if err != nil {
		httpError(w, err)
		return
	}
	kinds := Tracks(codecs)
	if len(kinds) == 0 {
		httpError(w, ErrNoTracks)
		return
	}
	out := make([]track, len(kinds))
	for i, k := range kinds {
		out[i] = track{Type: k}
	}
	writeJSON(w, http.StatusOK, out)
}

// receiver answers the browser offer for a configured stream. The form
// carries "data" (base64 SDP offer); the reply is the base64 SDP answer.
func (s *Server) receiver(w http.ResponseWriter, r *http.Request) {
	st, ok := s.hub.Get(r.PathValue("uuid"))
	if !ok {
		httpError(w, relay.ErrNotFound)
		return
	}
	answer, _, err := s.connect(r.Context(), st, r.PostFormValue("data"))
	if err != nil {
		httpError(w, err)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Write([]byte(answer))
}

// byURLResponse is the reply of POST /stream.
type byURLResponse struct {
	Tracks []string `json:"tracks"`
	Sdp64  string   `json:"sdp64"`
}

// byURL plays any RTSP URL given in the form ("url", "sdp64"). The stream
// is created on demand and forgotten when its last viewer leaves.
func (s *Server) byURL(w http.ResponseWriter, r *http.Request) {
	u := r.PostFormValue("url")
	if u == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "url is required"})
		return
	}
	answer, tracks, err := s.connect(r.Context(), s.hub.Ephemeral(u), r.PostFormValue("sdp64"))
	if err != nil {
		// The error is always set, even before the first connection
		// attempt has failed (issue #224).
		writeJSON(w, statusOf(err), map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, byURLResponse{Tracks: tracks, Sdp64: answer})
}

// connect negotiates WebRTC for one viewer and starts feeding it. It
// returns the base64 SDP answer and the kinds of the offered tracks.
func (s *Server) connect(ctx context.Context, st *relay.Stream, offer64 string) (string, []string, error) {
	if offer64 == "" {
		return "", nil, errBadOffer
	}
	codecs, err := st.Codecs(ctx)
	if err != nil {
		return "", nil, err
	}
	tracks := Tracks(codecs)
	if len(tracks) == 0 {
		return "", nil, ErrNoTracks
	}
	if !s.acquire(st) {
		return "", nil, ErrTooManyViewers
	}
	m := s.opts.NewMuxer(webrtc.Options{
		ICEServers:    s.opts.ICEServers,
		ICEUsername:   s.opts.ICEUsername,
		ICECredential: s.opts.ICECredential,
		ICECandidates: s.opts.ICECandidates,
		PortMin:       s.opts.PortMin,
		PortMax:       s.opts.PortMax,
		Configure:     s.configureICE,
	})
	answer, err := m.WriteHeader(codecs, offer64)
	if err != nil {
		m.Close()
		s.release(st)
		return "", nil, errors.Join(errBadOffer, err)
	}
	go func() {
		defer s.release(st)
		s.serve(st, m, codecs)
	}()
	return answer, tracks, nil
}

// ListenICE opens the single WebRTC port (config webrtc_port): UDP on every
// interface, and TCP for ICE-TCP, so a browser can connect where UDP is
// blocked. Close both when done.
func ListenICE(port int) (ice.UDPMux, ice.TCPMux, error) {
	udp, err := ice.NewMultiUDPMuxFromPort(port)
	if err != nil {
		return nil, nil, fmt.Errorf("webrtc_port %d/udp: %w", port, err)
	}
	ln, err := net.ListenTCP("tcp", &net.TCPAddr{Port: port})
	if err != nil {
		udp.Close()
		return nil, nil, fmt.Errorf("webrtc_port %d/tcp: %w", port, err)
	}
	return udp, pion.NewICETCPMux(nil, ln, 32), nil
}

// configureICE puts the peer on the shared port, if there is one.
func (s *Server) configureICE(se *pion.SettingEngine) {
	if s.opts.ICEUDPMux == nil && s.opts.ICETCPMux == nil {
		return
	}
	var nets []pion.NetworkType
	if s.opts.ICEUDPMux != nil {
		se.SetICEUDPMux(s.opts.ICEUDPMux)
		nets = append(nets, pion.NetworkTypeUDP4, pion.NetworkTypeUDP6)
	}
	if s.opts.ICETCPMux != nil {
		se.SetICETCPMux(s.opts.ICETCPMux)
		nets = append(nets, pion.NetworkTypeTCP4, pion.NetworkTypeTCP6)
	}
	se.SetNetworkTypes(nets)
}

// acquire counts a peer against the stream's max_viewers. Peers count
// from the offer on, so a burst of offers cannot overshoot the limit.
func (s *Server) acquire(st *relay.Stream) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if limit := st.MaxViewers(); limit > 0 && s.peers[st] >= limit {
		return false
	}
	s.peers[st]++
	return true
}

func (s *Server) release(st *relay.Stream) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.peers[st]--; s.peers[st] <= 0 {
		delete(s.peers, st)
	}
}

// serve feeds one peer. It subscribes only once the peer is connected:
// packets sent earlier would be dropped, and an always-on stream's cached
// GOP then starts the picture at once.
func (s *Server) serve(st *relay.Stream, m Muxer, codecs []av.CodecData) {
	select {
	case <-m.Connected():
	case <-m.Done():
		m.Close()
		log.Printf("stream %q: peer did not connect", st.Name())
		return
	case <-s.ctx.Done():
		m.Close()
		return
	}
	v := st.Subscribe()
	err := Forward(s.ctx, m, v, codecs, s.opts.NoPacketTimeout)
	log.Printf("stream %q: viewer left: %v", st.Name(), err)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func httpError(w http.ResponseWriter, err error) {
	http.Error(w, err.Error(), statusOf(err))
}

var errBadOffer = errors.New("bad SDP offer")

func statusOf(err error) int {
	switch {
	case errors.Is(err, relay.ErrNotFound):
		return http.StatusNotFound
	case errors.Is(err, errBadOffer):
		return http.StatusBadRequest
	case errors.Is(err, ErrNoTracks):
		return http.StatusUnsupportedMediaType
	case errors.Is(err, ErrTooManyViewers):
		return http.StatusTooManyRequests
	case errors.Is(err, relay.ErrNotReady):
		return http.StatusBadGateway
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		return http.StatusServiceUnavailable
	}
	return http.StatusInternalServerError
}
