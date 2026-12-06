package stream

import (
	"errors"
	"fmt"
	"net/url"
	"slices"
	"sync"
	"time"

	"github.com/deepch/vdk/av"
	"github.com/deepch/vdk/format/rtsp"
)

// Signals sent by a Source.
const (
	SignalStop        = 1 // the source ended; reconnect
	SignalCodecUpdate = 2 // Codecs changed (new SPS/PPS)
)

// Source is a connected media source: an RTSP session in production and a
// fake in tests.
type Source interface {
	// Codecs returns the current codec list. Packet.Idx indexes it.
	Codecs() []av.CodecData
	Packets() <-chan *av.Packet
	Signals() <-chan int
	Close()
}

// Dialer opens a Source for a stream.
type Dialer func(cfg Config) (Source, error)

// RTSP timeouts.
const (
	rtspDialTimeout  = 3 * time.Second
	rtspSetupTimeout = 10 * time.Second // DESCRIBE..PLAY and SPS/PPS
	rtspReadTimeout  = 10 * time.Second
	rtspKeepAlive    = 10 * time.Second
)

// DialRTSP connects with the vdk format/rtsp client. It returns once the
// codecs are known; video packets are whole access units.
func DialRTSP(cfg Config) (Source, error) {
	c, err := rtsp.DialTimeout(cfg.URL, rtspDialTimeout)
	if err != nil {
		return nil, err
	}
	c.RtspTimeout = rtspReadTimeout
	c.RtpKeepAliveTimeout = rtspKeepAlive
	c.DisableAudio = cfg.DisableAudio
	c.DebugRtsp = cfg.Debug
	// A malformed RTP block is skipped instead of dropping the session.
	c.SkipErrRtpBlock = true

	// Streams waits for SPS/PPS, which may never come; bound the setup.
	type result struct {
		codecs []av.CodecData
		err    error
	}
	done := make(chan result, 1)
	go func() {
		codecs, err := c.Streams()
		done <- result{codecs, err}
	}()
	var r result
	select {
	case r = <-done:
	case <-time.After(rtspSetupTimeout):
		c.Close()
		<-done
		r.err = errors.New("rtsp: setup timed out")
	}
	if r.err != nil {
		c.Close()
		return nil, fmt.Errorf("rtsp %s: %w", redact(cfg.URL), r.err)
	}

	s := &rtspSource{
		c:       c,
		codecs:  r.codecs,
		packets: make(chan *av.Packet, 64),
		signals: make(chan int, 4),
		done:    make(chan struct{}),
	}
	go s.read()
	return s, nil
}

type rtspSource struct {
	mu     sync.Mutex
	c      *rtsp.Client
	codecs []av.CodecData

	packets chan *av.Packet
	signals chan int
	done    chan struct{}
	once    sync.Once
}

func (s *rtspSource) read() {
	for {
		s.mu.Lock()
		c := s.c
		s.mu.Unlock()
		pkt, err := c.ReadPacket()
		if errors.Is(err, rtsp.ErrCodecDataChange) {
			// New SPS/PPS: rebuild the codecs and keep reading.
			nc, err := c.HandleCodecDataChange()
			if err == nil {
				var codecs []av.CodecData
				if codecs, err = nc.Streams(); err == nil {
					s.mu.Lock()
					s.c, s.codecs = nc, codecs
					s.mu.Unlock()
					s.signal(SignalCodecUpdate)
					continue
				}
			}
		}
		if err != nil {
			s.signal(SignalStop)
			return
		}
		select {
		case s.packets <- &pkt:
		case <-s.done:
			return
		}
	}
}

func (s *rtspSource) signal(sig int) {
	select {
	case s.signals <- sig:
	case <-s.done:
	}
}

func (s *rtspSource) Codecs() []av.CodecData {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.codecs)
}

func (s *rtspSource) Packets() <-chan *av.Packet { return s.packets }
func (s *rtspSource) Signals() <-chan int        { return s.signals }

// Close ends the session; the reader goroutine exits on the closed
// connection.
func (s *rtspSource) Close() {
	s.once.Do(func() {
		close(s.done)
		s.mu.Lock()
		c := s.c
		s.mu.Unlock()
		c.Close()
	})
}

// redact hides the password of an RTSP URL for logs and errors.
func redact(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return "rtsp URL"
	}
	return u.Redacted()
}
