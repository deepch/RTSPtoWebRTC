package server

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/deepch/vdk/av"
	"github.com/pion/webrtc/v4"

	"github.com/deepch/RTSPtoWebRTC/internal/stream"
)

// client is a browser stand-in built on pion.
type client struct {
	pc  *webrtc.PeerConnection
	got chan struct{}
}

func dialPlayer(t *testing.T, base, name string) *client {
	t.Helper()
	return dialPlayerWith(t, webrtc.NewAPI(), base, name)
}

func dialPlayerWith(t *testing.T, api *webrtc.API, base, name string) *client {
	t.Helper()
	res, err := http.Get(base + "/stream/codec/" + url.PathEscape(name))
	if err != nil {
		t.Fatal(err)
	}
	var tracks []struct{ Type string }
	json.NewDecoder(res.Body).Decode(&tracks)
	res.Body.Close()
	if len(tracks) != 1 || tracks[0].Type != "video" {
		t.Fatalf("tracks = %+v", tracks)
	}

	pc, err := api.NewPeerConnection(webrtc.Configuration{})
	if err != nil {
		t.Fatal(err)
	}
	c := &client{pc: pc, got: make(chan struct{})}
	t.Cleanup(func() { pc.Close() })
	pc.AddTransceiverFromKind(webrtc.RTPCodecTypeVideo, webrtc.RTPTransceiverInit{Direction: webrtc.RTPTransceiverDirectionSendrecv})
	pc.OnTrack(func(tr *webrtc.TrackRemote, _ *webrtc.RTPReceiver) {
		if _, _, err := tr.ReadRTP(); err == nil {
			close(c.got)
		}
	})
	offer, err := pc.CreateOffer(nil)
	if err != nil {
		t.Fatal(err)
	}
	gathered := webrtc.GatheringCompletePromise(pc)
	pc.SetLocalDescription(offer)
	<-gathered

	res, err = http.PostForm(base+"/stream/receiver/"+url.PathEscape(name), url.Values{
		"suuid": {name},
		"data":  {base64.StdEncoding.EncodeToString([]byte(pc.LocalDescription().SDP))},
	})
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != 200 {
		t.Fatalf("receiver: %d %s", res.StatusCode, body)
	}
	answer, err := base64.StdEncoding.DecodeString(string(body))
	if err != nil {
		t.Fatal(err)
	}
	if err := pc.SetRemoteDescription(webrtc.SessionDescription{Type: webrtc.SDPTypeAnswer, SDP: string(answer)}); err != nil {
		t.Fatal(err)
	}
	return c
}

func TestEndToEndWebRTC(t *testing.T) {
	if testing.Short() {
		t.Skip("WebRTC end-to-end test")
	}
	src := newSource(h264(t))
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	hub := stream.NewHub(ctx, stream.Options{Dial: func(stream.Config) (stream.Source, error) { return src, nil }})
	hub.Add("cam 1", stream.Config{URL: "rtsp://cam"})
	// An unreachable STUN server: the LAN must work without internet
	// (issue #182).
	srv, err := New(ctx, hub, Options{ICEServers: []string{"stun:127.0.0.1:9"}, NoPacketTimeout: 30 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(srv)
	defer ts.Close()

	// Feed key frames (AVCC, one IDR slice) like an RTSP camera would.
	idr := []byte{0, 0, 0, 5, 0x65, 0x88, 0x84, 0x00, 0x33}
	go func() {
		tick := time.NewTicker(20 * time.Millisecond)
		defer tick.Stop()
		var pts time.Duration
		for {
			select {
			case <-ctx.Done():
				return
			case <-tick.C:
				pts += 40 * time.Millisecond
				src.packets <- &av.Packet{Idx: 0, Data: idr, IsKeyFrame: true, Time: pts}
			}
		}
	}()

	// Two browsers watch the same stream (issues #7, #71).
	a := dialPlayer(t, ts.URL, "cam 1")
	b := dialPlayer(t, ts.URL, "cam 1")
	for i, c := range []*client{a, b} {
		select {
		case <-c.got:
		case <-time.After(15 * time.Second):
			t.Fatalf("client %d got no RTP", i)
		}
	}
	s, _ := hub.Get("cam 1")
	if n := s.Viewers(); n != 2 {
		t.Fatalf("viewers = %d, want 2", n)
	}

	// Closing a browser releases its viewer on the server (issue #91).
	a.pc.Close()
	deadline := time.Now().Add(20 * time.Second)
	for s.Viewers() != 1 {
		if time.Now().After(deadline) {
			t.Fatalf("viewers = %d after a client left, want 1", s.Viewers())
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// freePort finds a port that is free for both UDP and TCP.
func freePort(t *testing.T) int {
	t.Helper()
	for i := 0; i < 20; i++ {
		u, err := net.ListenUDP("udp", &net.UDPAddr{})
		if err != nil {
			t.Fatal(err)
		}
		port := u.LocalAddr().(*net.UDPAddr).Port
		u.Close()
		if l, err := net.ListenTCP("tcp", &net.TCPAddr{Port: port}); err == nil {
			l.Close()
			return port
		}
	}
	t.Fatal("no free port")
	return 0
}

// With webrtc_port every peer uses that one port, over UDP, or over TCP
// when the browser cannot use UDP (issues #162, #163, #170).
func TestEndToEndSinglePort(t *testing.T) {
	if testing.Short() {
		t.Skip("WebRTC end-to-end test")
	}
	port := freePort(t)
	udpMux, tcpMux, err := ListenICE(port)
	if err != nil {
		t.Fatal(err)
	}
	defer udpMux.Close()
	defer tcpMux.Close()

	src := newSource(h264(t))
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	hub := stream.NewHub(ctx, stream.Options{Dial: func(stream.Config) (stream.Source, error) { return src, nil }})
	hub.Add("cam", stream.Config{URL: "rtsp://cam"})
	srv, err := New(ctx, hub, Options{ICEUDPMux: udpMux, ICETCPMux: tcpMux})
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(srv)
	defer ts.Close()
	idr := []byte{0, 0, 0, 5, 0x65, 0x88, 0x84, 0x00, 0x33}
	go func() {
		tick := time.NewTicker(20 * time.Millisecond)
		defer tick.Stop()
		var pts time.Duration
		for {
			select {
			case <-ctx.Done():
				return
			case <-tick.C:
				pts += 40 * time.Millisecond
				src.packets <- &av.Packet{Idx: 0, Data: idr, IsKeyFrame: true, Time: pts}
			}
		}
	}()

	for _, tc := range []struct {
		name  string
		nets  []webrtc.NetworkType
		proto string
	}{
		{"udp", []webrtc.NetworkType{webrtc.NetworkTypeUDP4}, "udp"},
		{"tcp only", []webrtc.NetworkType{webrtc.NetworkTypeTCP4}, "tcp"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			se := webrtc.SettingEngine{}
			se.SetNetworkTypes(tc.nets)
			c := dialPlayerWith(t, webrtc.NewAPI(webrtc.WithSettingEngine(se)), ts.URL, "cam")
			select {
			case <-c.got:
			case <-time.After(15 * time.Second):
				t.Fatal("no RTP")
			}
			pair, err := c.pc.SCTP().Transport().ICETransport().GetSelectedCandidatePair()
			if err != nil || pair == nil {
				t.Fatalf("selected pair: %v %v", pair, err)
			}
			if int(pair.Remote.Port) != port || pair.Remote.Protocol.String() != tc.proto {
				t.Fatalf("server candidate %s:%d/%s, want port %d/%s", pair.Remote.Address, pair.Remote.Port, pair.Remote.Protocol, port, tc.proto)
			}
		})
	}
}
