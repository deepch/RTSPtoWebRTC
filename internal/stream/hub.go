// Package stream keeps one RTSP connection per stream and fans its packets
// out to any number of viewers.
package stream

import (
	"context"
	"errors"
	"fmt"
	"log"
	"slices"
	"sync"
	"time"

	"github.com/deepch/vdk/av"
	"github.com/deepch/vdk/codec/h264parser"
)

// Errors reported by streams.
var (
	ErrNotFound     = errors.New("stream not found")
	ErrNotReady     = errors.New("stream codecs are not ready")
	ErrNoViewers    = errors.New("on-demand stream has no viewers")
	ErrNoPackets    = errors.New("no packets from the source")
	ErrDisconnected = errors.New("source disconnected")
)

// Config describes one stream source.
type Config struct {
	URL          string
	OnDemand     bool
	DisableAudio bool
	Debug        bool
}

// Options tune a Hub. Zero values take the defaults.
type Options struct {
	Dial          Dialer        // default DialRTSP
	RetryDelay    time.Duration // pause before reconnecting, default 1s
	IdleTimeout   time.Duration // on-demand stop after no viewers, default 20s
	PacketTimeout time.Duration // reconnect after source silence, default 20s
	CodecTimeout  time.Duration // how long a viewer waits for codecs, default 10s
	QueueSize     int           // packets buffered per viewer, default 256
}

func (o *Options) defaults() {
	if o.Dial == nil {
		o.Dial = DialRTSP
	}
	if o.RetryDelay <= 0 {
		o.RetryDelay = time.Second
	}
	if o.IdleTimeout <= 0 {
		o.IdleTimeout = 20 * time.Second
	}
	if o.PacketTimeout <= 0 {
		o.PacketTimeout = 20 * time.Second
	}
	if o.CodecTimeout <= 0 {
		o.CodecTimeout = 10 * time.Second
	}
	if o.QueueSize <= 0 {
		o.QueueSize = 256
	}
}

// Hub is the registry of streams. It is safe for concurrent use.
type Hub struct {
	ctx  context.Context
	opts Options

	mu      sync.Mutex
	streams map[string]*Stream
	wg      sync.WaitGroup
}

// NewHub creates a hub. Workers stop when ctx is cancelled.
func NewHub(ctx context.Context, opts Options) *Hub {
	opts.defaults()
	return &Hub{ctx: ctx, opts: opts, streams: map[string]*Stream{}}
}

// Add registers a stream. Always-on streams start connecting at once.
func (h *Hub) Add(name string, cfg Config) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	if _, ok := h.streams[name]; ok {
		return fmt.Errorf("stream %q already exists", name)
	}
	s := h.newStream(name, cfg, false)
	if !cfg.OnDemand {
		s.mu.Lock()
		s.start()
		s.mu.Unlock()
	}
	return nil
}

// Ephemeral returns the stream with this name, creating an on-demand stream
// for url if there is none. Such a stream is removed when its last viewer
// leaves, so arbitrary URLs do not pile up in memory.
func (h *Hub) Ephemeral(url string) *Stream {
	h.mu.Lock()
	defer h.mu.Unlock()
	if s, ok := h.streams[url]; ok {
		return s
	}
	return h.newStream(url, Config{URL: url, OnDemand: true}, true)
}

func (h *Hub) newStream(name string, cfg Config, ephemeral bool) *Stream {
	s := &Stream{
		name:      name,
		cfg:       cfg,
		hub:       h,
		ephemeral: ephemeral,
		changed:   make(chan struct{}),
		viewers:   map[*Viewer]struct{}{},
	}
	h.streams[name] = s
	return s
}

// Get returns a stream by name.
func (h *Hub) Get(name string) (*Stream, bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	s, ok := h.streams[name]
	return s, ok
}

// Names returns the configured stream names, sorted. Ephemeral streams are
// not listed.
func (h *Hub) Names() []string {
	h.mu.Lock()
	defer h.mu.Unlock()
	names := make([]string, 0, len(h.streams))
	for name, s := range h.streams {
		if !s.ephemeral {
			names = append(names, name)
		}
	}
	slices.Sort(names)
	return names
}

// Wait blocks until all workers have exited. Cancel the hub context first.
func (h *Hub) Wait() { h.wg.Wait() }

func (h *Hub) remove(s *Stream) {
	h.mu.Lock()
	defer h.mu.Unlock()
	s.mu.Lock()
	busy := s.running || len(s.viewers) > 0
	s.mu.Unlock()
	if !busy && h.streams[s.name] == s {
		delete(h.streams, s.name)
	}
}

// Stream is one source and its viewers.
type Stream struct {
	name      string
	cfg       Config
	hub       *Hub
	ephemeral bool

	mu         sync.Mutex
	running    bool
	codecs     []av.CodecData
	lastErr    error
	changed    chan struct{} // closed and replaced when codecs or lastErr change
	viewers    map[*Viewer]struct{}
	lastActive time.Time // last time somebody asked for the stream
}

// Name returns the stream name.
func (s *Stream) Name() string { return s.name }

// Codecs starts an on-demand stream if needed and waits until its codecs
// can be used by a decoder (H.264 needs SPS and PPS).
func (s *Stream) Codecs(ctx context.Context) ([]av.CodecData, error) {
	timeout := time.NewTimer(s.hub.opts.CodecTimeout)
	defer timeout.Stop()
	for {
		s.mu.Lock()
		s.lastActive = time.Now()
		s.start()
		codecs, lastErr, changed := s.codecs, s.lastErr, s.changed
		s.mu.Unlock()
		if Ready(codecs) {
			return codecs, nil
		}
		select {
		case <-changed:
		case <-timeout.C:
			if lastErr != nil {
				return nil, fmt.Errorf("%w: %w", ErrNotReady, lastErr)
			}
			return nil, ErrNotReady
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
}

// Ready reports whether codecs are complete enough to start a viewer.
func Ready(codecs []av.CodecData) bool {
	if len(codecs) == 0 {
		return false
	}
	for _, c := range codecs {
		if c == nil {
			return false
		}
		if h, ok := c.(h264parser.CodecData); ok {
			// SPS() returns a dummy byte when SPS is missing, so look at the
			// record itself (issues #85, #120, #179, #221).
			if len(h.RecordInfo.SPS) == 0 || len(h.RecordInfo.SPS[0]) == 0 ||
				len(h.RecordInfo.PPS) == 0 || len(h.RecordInfo.PPS[0]) == 0 {
				return false
			}
		}
	}
	return true
}

// Subscribe adds a viewer. Video viewers start at the next key frame.
func (s *Stream) Subscribe() *Viewer {
	v := &Viewer{stream: s, ch: make(chan av.Packet, s.hub.opts.QueueSize), waitKey: true}
	s.mu.Lock()
	s.viewers[v] = struct{}{}
	s.lastActive = time.Now()
	s.start()
	s.mu.Unlock()
	return v
}

// Viewers returns the number of viewers.
func (s *Stream) Viewers() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.viewers)
}

// Running reports whether a worker is connected or connecting.
func (s *Stream) Running() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.running
}

// start launches the worker. Caller holds s.mu.
func (s *Stream) start() {
	if s.running || s.hub.ctx.Err() != nil {
		return
	}
	s.running = true
	s.hub.wg.Add(1)
	go s.run()
}

func (s *Stream) run() {
	defer s.hub.wg.Done()
	ctx := s.hub.ctx
	for {
		log.Printf("stream %q: connecting", s.name)
		err := s.session(ctx)
		if ctx.Err() != nil {
			s.stop()
			return
		}
		if errors.Is(err, ErrNoViewers) {
			log.Printf("stream %q: stopped, no viewers", s.name)
		} else {
			log.Printf("stream %q: %v", s.name, err)
			s.setError(err)
		}
		if s.cfg.OnDemand && s.idle() {
			s.stop()
			return
		}
		select {
		case <-ctx.Done():
			s.stop()
			return
		case <-time.After(s.hub.opts.RetryDelay):
		}
	}
}

// stop marks the worker as finished. A viewer that arrives in the meantime
// restarts it.
func (s *Stream) stop() {
	s.mu.Lock()
	s.running = false
	s.codecs = nil
	s.notify()
	restart := len(s.viewers) > 0 && s.hub.ctx.Err() == nil
	if restart {
		s.start()
	}
	s.mu.Unlock()
	if !restart && s.ephemeral {
		s.hub.remove(s)
	}
}

func (s *Stream) session(ctx context.Context) error {
	src, err := s.hub.opts.Dial(s.cfg)
	if err != nil {
		return err
	}
	defer src.Close()
	s.setCodecs(src.Codecs())

	silence := time.NewTimer(s.hub.opts.PacketTimeout)
	defer silence.Stop()
	idle := time.NewTicker(s.hub.opts.IdleTimeout / 4)
	defer idle.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-idle.C:
			if s.cfg.OnDemand && s.idle() {
				return ErrNoViewers
			}
		case <-silence.C:
			return ErrNoPackets
		case sig, ok := <-src.Signals():
			if !ok || sig == SignalStop {
				return ErrDisconnected
			}
			if sig == SignalCodecUpdate {
				s.setCodecs(src.Codecs())
			}
		case pkt, ok := <-src.Packets():
			if !ok {
				return ErrDisconnected
			}
			if pkt == nil {
				continue
			}
			// Any packet proves the source is alive. Waiting for key frames
			// here killed cameras with a long GOP (issues #142, #174).
			silence.Reset(s.hub.opts.PacketTimeout)
			s.broadcast(*pkt)
		}
	}
}

// idle reports whether an on-demand stream has had no viewers for
// IdleTimeout.
func (s *Stream) idle() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.viewers) == 0 && time.Since(s.lastActive) >= s.hub.opts.IdleTimeout
}

func (s *Stream) setCodecs(codecs []av.CodecData) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.codecs = slices.Clone(codecs)
	if Ready(codecs) {
		s.lastErr = nil
	}
	s.notify()
}

func (s *Stream) setError(err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lastErr = err
	s.notify()
}

// notify wakes everybody waiting in Codecs. Caller holds s.mu.
func (s *Stream) notify() {
	close(s.changed)
	s.changed = make(chan struct{})
}

func (s *Stream) isVideo(idx int8) bool {
	return int(idx) >= 0 && int(idx) < len(s.codecs) && s.codecs[idx] != nil && s.codecs[idx].Type().IsVideo()
}

func (s *Stream) hasVideo() bool {
	for _, c := range s.codecs {
		if c != nil && c.Type().IsVideo() {
			return true
		}
	}
	return false
}

// broadcast hands a packet to every viewer without blocking. A viewer whose
// queue is full loses the packet and then waits for the next key frame, so
// it never decodes a broken picture (issues #146, #180).
func (s *Stream) broadcast(pkt av.Packet) {
	s.mu.Lock()
	defer s.mu.Unlock()
	video := s.isVideo(pkt.Idx)
	gate := s.hasVideo()
	for v := range s.viewers {
		if gate && v.waitKey {
			if !video || !pkt.IsKeyFrame {
				continue
			}
			v.waitKey = false
		}
		select {
		case v.ch <- pkt:
		default:
			v.waitKey = gate
		}
	}
}

// Viewer receives the packets of one stream.
type Viewer struct {
	stream  *Stream
	ch      chan av.Packet
	waitKey bool // guarded by stream.mu
	once    sync.Once
}

// Packets returns the packet channel. It is never closed; stop with Close.
func (v *Viewer) Packets() <-chan av.Packet { return v.ch }

// Close removes the viewer from its stream. It is idempotent.
func (v *Viewer) Close() {
	v.once.Do(func() {
		s := v.stream
		s.mu.Lock()
		delete(s.viewers, v)
		s.lastActive = time.Now()
		s.mu.Unlock()
	})
}
