package server

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/deepch/vdk/av"
)

// ErrNoTracks means the stream has no codec a browser can play over WebRTC.
var ErrNoTracks = errors.New("no WebRTC compatible track: need H264 video or PCMA, PCMU, Opus audio")

// ErrNoPackets means a viewer received nothing for too long.
var ErrNoPackets = errors.New("no packets for the viewer")

// Supported reports whether the vdk WebRTC muxer can send this codec.
// H.265, AAC, MJPEG and others need transcoding, which is out of scope.
func Supported(t av.CodecType) bool {
	switch t {
	case av.H264, av.PCM_ALAW, av.PCM_MULAW, av.OPUS:
		return true
	}
	return false
}

// Tracks returns "video"/"audio" for each supported codec, in the order the
// muxer adds them to the answer. The player adds one transceiver per entry.
func Tracks(codecs []av.CodecData) []string {
	var out []string
	for _, c := range codecs {
		switch {
		case c == nil || !Supported(c.Type()):
		case c.Type().IsVideo():
			out = append(out, "video")
		default:
			out = append(out, "audio")
		}
	}
	return out
}

// Forward copies packets of supported codecs from the viewer into the
// muxer until the muxer fails, the source goes silent or ctx ends. It
// always closes both.
func Forward(ctx context.Context, m Muxer, v interface {
	Packets() <-chan av.Packet
	Close()
}, codecs []av.CodecData, timeout time.Duration) error {
	defer v.Close()
	defer m.Close()

	ok := make([]bool, len(codecs))
	for i, c := range codecs {
		ok[i] = c != nil && Supported(c.Type())
	}
	silence := time.NewTimer(timeout)
	defer silence.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-silence.C:
			return ErrNoPackets
		case pkt := <-v.Packets():
			silence.Reset(timeout)
			// Unsupported tracks (H.265, AAC) are skipped here; the vdk muxer
			// would close the peer on them (issue #227).
			if int(pkt.Idx) < 0 || int(pkt.Idx) >= len(ok) || !ok[pkt.Idx] {
				continue
			}
			if err := m.WritePacket(pkt); err != nil {
				return fmt.Errorf("write packet: %w", err)
			}
		}
	}
}
