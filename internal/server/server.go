// Package server is the HTTP side: the player pages, the WebRTC signalling
// API and the loop that feeds stream packets into a WebRTC peer.
package server

import (
	"context"
	"encoding/json"
	"errors"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"net/url"
	"slices"
	"time"

	"github.com/deepch/vdk/av"
	webrtc "github.com/deepch/vdk/format/webrtcv3"

	"github.com/deepch/RTSPtoWebRTC/internal/stream"
)

// Options configure the server.
type Options struct {
	ICEServers    []string
	ICEUsername   string
	ICECredential string
	ICECandidates []string
	PortMin       uint16
	PortMax       uint16
	// CORSOrigins are the allowed origins. Empty allows any origin without
	// credentials.
	CORSOrigins []string
	// Web holds templates/ and static/. Nil serves the API only.
	Web fs.FS
	// NoPacketTimeout closes a viewer that got nothing for this long.
	// Default 10s.
	NoPacketTimeout time.Duration
	// NewMuxer creates the WebRTC peer. Default is the vdk webrtcv3 muxer.
	NewMuxer func(webrtc.Options) Muxer
}

// Muxer is the part of the vdk webrtcv3 muxer the server uses.
type Muxer interface {
	WriteHeader(codecs []av.CodecData, sdp64 string) (string, error)
	WritePacket(av.Packet) error
	Close() error
}

// Server serves HTTP. Create it with New.
type Server struct {
	ctx  context.Context
	hub  *stream.Hub
	opts Options
	tmpl *template.Template
	mux  *http.ServeMux
}

// New builds the handler. Viewer sessions end when ctx is cancelled.
func New(ctx context.Context, hub *stream.Hub, opts Options) (*Server, error) {
	if opts.NoPacketTimeout <= 0 {
		opts.NoPacketTimeout = 10 * time.Second
	}
	if opts.NewMuxer == nil {
		opts.NewMuxer = func(o webrtc.Options) Muxer { return webrtc.NewMuxer(o) }
	}
	s := &Server{ctx: ctx, hub: hub, opts: opts, mux: http.NewServeMux()}

	s.mux.HandleFunc("GET /stream/codec/{uuid}", s.codecs)
	s.mux.HandleFunc("POST /stream/receiver/{uuid}", s.receiver)
	s.mux.HandleFunc("POST /stream", s.byURL)
	if opts.Web != nil {
		tmpl, err := template.ParseFS(opts.Web, "templates/*.tmpl")
		if err != nil {
			return nil, err
		}
		static, err := fs.Sub(opts.Web, "static")
		if err != nil {
			return nil, err
		}
		s.tmpl = tmpl
		s.mux.HandleFunc("GET /{$}", s.index)
		s.mux.HandleFunc("GET /stream/player/{uuid}", s.player)
		s.mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServerFS(static)))
	}
	return s, nil
}

// ServeHTTP applies CORS and routes the request.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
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

func (s *Server) index(w http.ResponseWriter, r *http.Request) {
	names := s.hub.Names()
	w.Header().Set("Cache-Control", "no-store")
	if len(names) > 0 {
		// 302, not 301: browsers cache 301 forever and the list may change.
		http.Redirect(w, r, "/stream/player/"+url.PathEscape(names[0]), http.StatusFound)
		return
	}
	s.render(w, "index.tmpl", nil)
}

type iceServer struct {
	URLs       []string `json:"urls"`
	Username   string   `json:"username,omitempty"`
	Credential string   `json:"credential,omitempty"`
}

func (s *Server) player(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("uuid")
	if _, ok := s.hub.Get(name); !ok {
		http.Error(w, stream.ErrNotFound.Error(), http.StatusNotFound)
		return
	}
	// The browser uses the same ICE servers as the server, so TURN works
	// from config.json alone (issues #77, #109, #182).
	ice := []iceServer{}
	if len(s.opts.ICEServers) > 0 {
		ice = append(ice, iceServer{URLs: s.opts.ICEServers, Username: s.opts.ICEUsername, Credential: s.opts.ICECredential})
	}
	w.Header().Set("Cache-Control", "no-store")
	s.render(w, "player.tmpl", map[string]any{
		"Stream":     name,
		"Streams":    s.hub.Names(),
		"ICEServers": ice,
	})
}

func (s *Server) render(w http.ResponseWriter, name string, data any) {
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
		httpError(w, stream.ErrNotFound)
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
		httpError(w, stream.ErrNotFound)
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
func (s *Server) connect(ctx context.Context, st *stream.Stream, offer64 string) (string, []string, error) {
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
	m := s.opts.NewMuxer(webrtc.Options{
		ICEServers:    s.opts.ICEServers,
		ICEUsername:   s.opts.ICEUsername,
		ICECredential: s.opts.ICECredential,
		ICECandidates: s.opts.ICECandidates,
		PortMin:       s.opts.PortMin,
		PortMax:       s.opts.PortMax,
	})
	// The viewer subscribes before the answer is sent so the first key
	// frame after connection is not missed.
	v := st.Subscribe()
	answer, err := m.WriteHeader(codecs, offer64)
	if err != nil {
		v.Close()
		m.Close()
		return "", nil, errors.Join(errBadOffer, err)
	}
	go func() {
		err := Forward(s.ctx, m, v, codecs, s.opts.NoPacketTimeout)
		log.Printf("stream %q: viewer left: %v", st.Name(), err)
	}()
	return answer, tracks, nil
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
	case errors.Is(err, stream.ErrNotFound):
		return http.StatusNotFound
	case errors.Is(err, errBadOffer):
		return http.StatusBadRequest
	case errors.Is(err, ErrNoTracks):
		return http.StatusUnsupportedMediaType
	case errors.Is(err, stream.ErrNotReady):
		return http.StatusBadGateway
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		return http.StatusServiceUnavailable
	}
	return http.StatusInternalServerError
}
