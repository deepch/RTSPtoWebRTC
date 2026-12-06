package server

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/deepch/vdk/av"
	webrtc "github.com/deepch/vdk/format/webrtcv4"
)

// ErrNoTracks means the stream has no codec a browser can play over WebRTC.
var ErrNoTracks = errors.New("no WebRTC compatible track: need H264/H265 video or PCMA, PCMU, Opus audio")

// ErrNoPackets means a viewer received nothing for too long.
var ErrNoPackets = errors.New("no packets for the viewer")

// ErrPeerGone means the WebRTC peer closed or failed.
var ErrPeerGone = errors.New("peer connection closed")

// ErrCodecsChanged means the camera now sends a different set of tracks;
// the browser has to negotiate again.
var ErrCodecsChanged = errors.New("stream codecs changed")

// Supported reports whether the vdk WebRTC muxer can send this codec.
// AAC, MJPEG and others need transcoding, which is out of scope. H.265
// plays only in browsers that offer it; the muxer skips it for the others.
func Supported(c av.CodecData) bool { return webrtc.Supported(c) }

// Tracks returns "video"/"audio" for each supported codec, in the order the
// muxer adds them to the answer. The player adds one transceiver per entry.
func Tracks(codecs []av.CodecData) []string {
	var out []string
	for _, c := range codecs {
		switch {
		case !Supported(c):
		case c.Type().IsVideo():
			out = append(out, "video")
		default:
			out = append(out, "audio")
		}
	}
	return out
}

// Viewer is the stream side of a peer: the packets to send.
type Viewer interface {
	Packets() <-chan av.Packet
	Close()
}

// codecViewer also reports the stream's current codecs and a generation
// that changes with them (stream.Viewer does).
type codecViewer interface {
	Codecs() ([]av.CodecData, uint64)
}

// Forward copies packets of supported codecs from the viewer into the
// muxer until the peer goes away, the source stays silent, the tracks
// change or ctx ends. It always closes both.
func Forward(ctx context.Context, m Muxer, v Viewer, codecs []av.CodecData, timeout time.Duration) error {
	defer v.Close()
	defer m.Close()

	cv, _ := v.(codecViewer)
	var gen uint64
	if cv != nil {
		_, gen = cv.Codecs()
	}
	silence := time.NewTimer(timeout)
	defer silence.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-m.Done():
			return ErrPeerGone
		case <-silence.C:
			return ErrNoPackets
		case pkt := <-v.Packets():
			silence.Reset(timeout)
			if cv != nil {
				if now, g := cv.Codecs(); g != gen && now != nil {
					gen = g
					if err := updateCodecs(m, codecs, now); err != nil {
						return err
					}
					codecs = now
				}
			}
			// Unsupported tracks (AAC, MJPEG) are skipped here (issue #227).
			if int(pkt.Idx) < 0 || int(pkt.Idx) >= len(codecs) || !Supported(codecs[pkt.Idx]) {
				continue
			}
			if err := m.WritePacket(pkt); err != nil {
				return fmt.Errorf("write packet: %w", err)
			}
		}
	}
}

// updateCodecs hands new parameter sets to the muxer. A different track
// layout cannot be changed on a live peer.
func updateCodecs(m Muxer, old, now []av.CodecData) error {
	if len(old) != len(now) {
		return ErrCodecsChanged
	}
	for i, c := range now {
		if !Supported(old[i]) {
			continue
		}
		if c == nil || c.Type() != old[i].Type() {
			return ErrCodecsChanged
		}
		if err := m.UpdateCodec(int8(i), c); err != nil {
			return fmt.Errorf("%w: %w", ErrCodecsChanged, err)
		}
	}
	return nil
}
