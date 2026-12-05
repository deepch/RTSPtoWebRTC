package stream

import (
	"time"

	"github.com/deepch/vdk/av"
	"github.com/deepch/vdk/format/rtspv2"
)

// Signals sent by a Source. They are the rtspv2 values.
const (
	SignalStop        = rtspv2.SignalStreamRTPStop
	SignalCodecUpdate = rtspv2.SignalCodecUpdate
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

// DialRTSP connects with the vdk RTSP client.
func DialRTSP(cfg Config) (Source, error) {
	c, err := rtspv2.Dial(rtspv2.RTSPClientOptions{
		URL:              cfg.URL,
		DisableAudio:     cfg.DisableAudio,
		Debug:            cfg.Debug,
		DialTimeout:      3 * time.Second,
		ReadWriteTimeout: 3 * time.Second,
	})
	if err != nil {
		return nil, err
	}
	return rtspSource{c}, nil
}

type rtspSource struct{ c *rtspv2.RTSPClient }

func (s rtspSource) Codecs() []av.CodecData {
	return append([]av.CodecData(nil), s.c.CodecData...)
}
func (s rtspSource) Packets() <-chan *av.Packet { return s.c.OutgoingPacketQueue }
func (s rtspSource) Signals() <-chan int        { return s.c.Signals }
func (s rtspSource) Close()                     { s.c.Close() }
