**English** · [简体中文](README.zh-CN.md) · [Español](README.es.md) · [Русский](README.ru.md) · [Português (Brasil)](README.pt-BR.md) · [日本語](README.ja.md) · [Deutsch](README.de.md)

# RTSPtoWebRTC

Watch RTSP cameras in a browser over WebRTC. One small Go binary, no ffmpeg,
no GStreamer, no transcoding: H.264/H.265 from the camera goes to the browser as is,
with sub-second latency.

> For HLS, MSE, a REST API and more protocols see
> [RTSPtoWeb](https://github.com/deepch/RTSPtoWeb).

<p align="center">
  <img src="doc/img/desktop-player.jpg" alt="Player in a desktop browser" width="74%">
  &nbsp;
  <img src="doc/img/mobile-player.jpg" alt="Player on a phone" width="22%">
</p>

- **Instant start.** Always-on cameras keep their last GOP, so a new
  viewer gets a picture in a fraction of a second.
- **H.264 and H.265** video, **G.711 and Opus** audio, passed through
  without transcoding. RTSP over TCP, UDP or TLS, MPEG-TS over RTP.
- **One port for the internet.** `webrtc_port` puts all media on one UDP
  and TCP port; TURN for the strictest networks.
- **Grid, embed, mobile.** All cameras on one page, a bare player for
  iframes, a layout that works on phones.
- **Small.** One static binary with the UI inside, no cgo, no ffmpeg.

| Guide | Architecture | API |
|---|---|---|
| [install, network recipes, UI, embedding, troubleshooting](doc/guide.md) | [diagrams of the data flow, lifecycle and timeouts](doc/architecture.md) | [signalling endpoints with examples](doc/api.md) |

## Quick start

Requires Go 1.25 or newer (the official toolchain, not gccgo).

```bash
git clone https://github.com/deepch/RTSPtoWebRTC
cd RTSPtoWebRTC
# put your camera URL into config.json
go run .
```

Open <http://127.0.0.1:8083>. The web UI is embedded into the binary, so a
built binary runs from any directory:

```bash
CGO_ENABLED=0 go build -o rtsptowebrtc .
./rtsptowebrtc -config /etc/rtsptowebrtc.json
```

Docker:

```bash
docker build -t rtsptowebrtc .
docker run --network host -v $PWD/config.json:/app/config.json rtsptowebrtc
```

WebRTC media goes over UDP ports picked at runtime, so with Docker use
`--network host`, or put every viewer on one port with `webrtc_port`, publish
it (`-p 8443:8443/udp -p 8443:8443/tcp`) and put the host's IP into
`ice_candidates`.

## How it works

```mermaid
flowchart LR
    cam["camera"] -- "RTSP" --> hub["stream.Hub<br/>one session per camera"]
    hub --> gop[("GOP cache")]
    gop --> p1["WebRTC peer"] -- "SRTP" --> b1["browser"]
    gop --> p2["WebRTC peer"] -- "SRTP" --> b2["browser"]
```

1. The player page asks `GET /stream/codec/{name}` which tracks the stream
   has. This starts an on-demand stream and waits for its codecs (for H.264,
   until SPS and PPS are known).
2. The browser sends its SDP offer to `POST /stream/receiver/{name}`. The
   server answers; once the peer is connected it subscribes a viewer to the
   stream and starts copying packets into the WebRTC peer.
3. A viewer of an always-on stream starts at the newest key frame (the
   stream keeps its last GOP), so the picture shows at once; an on-demand
   stream starts at the next key frame. A viewer that falls behind
   loses packets and resumes at the next key frame, so it never shows a
   broken picture and never slows down other viewers.
4. When the browser goes away the peer is closed and the viewer released.
   An on-demand stream disconnects from the camera when it has had no
   viewers for 20 s; an always-on stream reconnects forever.

[doc/architecture.md](doc/architecture.md) has the sequence, lifecycle and
network diagrams.

The code is three packages:

| Package | Job |
|---|---|
| `internal/config` | `config.json`: parse, defaults, validation |
| vdk `av/relay` | RTSP sessions (vdk `format/rtsp`), reconnects, fan-out to viewers (vdk `av/pubsub`) |
| `internal/server` | pages, signalling API, CORS, packets → vdk `webrtcv4` muxer |

`main.go` wires them together and handles flags and shutdown.

## Configuration

```json
{
  "server": {
    "http_port": ":8083",
    "base_path": "/",
    "ice_servers": ["stun:stun.l.google.com:19302"],
    "ice_username": "",
    "ice_credential": "",
    "ice_candidates": [],
    "webrtc_port": 0,
    "webrtc_port_min": 0,
    "webrtc_port_max": 0,
    "cross_origin_domains": []
  },
  "streams": {
    "garage": {
      "url": "rtsp://user:password@192.168.1.10:554/Streaming/Channels/101",
      "on_demand": true,
      "disable_audio": false,
      "max_viewers": 0,
      "debug": false
    }
  }
}
```

| Key | Meaning |
|---|---|
| `http_port` | listen address, `:8083` or `127.0.0.1:8083` |
| `base_path` | HTTP path for all pages and API calls (default `/`). [Nginx · `/anyka/`](doc/guide.md#behind-a-reverse-proxy) |
| `ice_servers` | STUN/TURN URLs. They are used by the server **and** sent to the player, so a TURN server only has to be set here |
| `ice_username`, `ice_credential` | TURN credentials |
| `ice_candidates` | public IPs to announce (Docker bridge, cloud VM, 1:1 NAT) |
| `webrtc_port` | one port for every viewer, UDP and TCP (ICE-TCP, for networks that block UDP). The one port to forward on a router or publish from Docker. Not together with the range |
| `webrtc_port_min`, `webrtc_port_max` | UDP port range for media, both or none, min < max |
| `cross_origin_domains` | origins allowed by CORS. Empty: any origin, without credentials |
| `url` | `rtsp://` or `rtsps://` URL (the RTSPS certificate must be valid). Percent-encode special characters in the password (`@` → `%40`). Vendor URLs: [guide](doc/guide.md#camera-urls) |
| `on_demand` | connect to the camera only while somebody watches |
| `disable_audio` | do not set up the audio track |
| `max_viewers` | browsers watching at once, 0 for no limit; more get 429 |
| `udp` | ask the camera for RTP over UDP instead of TCP |
| `insecure_tls` | `rtsps://`: accept the camera's self-signed certificate |
| `debug` | log the RTSP dialogue |

Unknown keys are reported at start-up. Without a config file the server
starts with flags: `-listen :8083 -udp_min 50000 -udp_max 50100
-ice_server stun:...`. `-config path` selects the file.

## HTTP API

| Request | Answer |
|---|---|
| `GET /` | redirect to the first stream's player |
| `GET /stream/player/{name}` | player page; `?embed=1` is the bare player for an `<iframe>` |
| `GET /grid` | every camera on one page; `?streams=a,b` picks some |

Details, error codes and a browser example: [doc/api.md](doc/api.md).
| `GET /stream/codec/{name}` | `[{"Type":"video"},{"Type":"audio"}]`, one entry per playable track |
| `POST /stream/receiver/{name}` form `data` = base64 SDP offer | base64 SDP answer |
| `POST /stream` form `url`, `sdp64` | `{"tracks":["video"],"sdp64":"..."}` for any RTSP URL |

Errors come back with a status code and a message: 404 unknown stream,
400 bad offer, 415 no playable track, 502 camera not reachable (with the
camera error). To embed a stream in your own page, add one transceiver per
track from `/stream/codec`, send the offer to `/stream/receiver` and set the
answer, as [`web/static/js/app.js`](web/static/js/app.js) does.

`POST /stream` connects to whatever URL the client sends. Do not expose it to
untrusted networks.

## Limitations

- **Codecs.** Video: H.264, H.265. Audio: PCMA (G.711 A-law), PCMU (G.711
  µ-law), Opus. AAC, MP3, MJPEG need transcoding and are skipped; a stream
  without a playable track answers 415. Switch the camera to H.264 and
  G.711, or put a transcoder (mediamtx + ffmpeg) in front.
- **MPEG-TS over RTP** (payload type 33): its H.264 video is played; other
  tracks inside the transport stream, such as AAC audio, are dropped.
- **H.265 needs browser support.** Chrome/Edge (hardware decoder) and
  Safari play H.265 over WebRTC; Firefox does not and gets audio only, or
  an error if the stream has no audio. Use H.264 for every browser.
- **H.264 profile.** Browsers decode 4:2:0 only; encode without B-frames
  (`-profile:v baseline -bf 0 -pix_fmt yuv420p` in ffmpeg).
- **RTSP transport.** RTP over the RTSP connection (TCP) first; a server
  that answers `461 Unsupported Transport` gets RTP over UDP, which needs
  the camera to reach the server's UDP ports (same LAN or no NAT between).
- **Network.** WebRTC needs a UDP path between the browser and the server.
  Over the internet, behind NAT or in Docker you need STUN, often TURN, or
  `webrtc_port` forwarded on the router plus the public IP in
  `ice_candidates`.

[doc/issues.md](doc/issues.md) lists every open GitHub issue and what this
version does about it, including what is missing in
[vdk](https://github.com/deepch/vdk).

## Development

```bash
go test -race -short ./...   # unit tests
go test -race ./...          # plus the WebRTC end-to-end tests
```

The end-to-end tests run a real pion WebRTC client against the server,
also over the single `webrtc_port`, UDP and TCP.

## License

MIT. Authors: [deepch](https://github.com/deepch) (streaming),
[vdalex25](https://github.com/vdalex25) (web).
