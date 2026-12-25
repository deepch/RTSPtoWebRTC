# User guide

Everything needed to run RTSPtoWebRTC: install, configure for your
network, use the web UI, embed a camera in your own page and fix common
problems. How it works inside is in [architecture.md](architecture.md),
the HTTP endpoints in [api.md](api.md).

- [Install](#install)
- [First run without a camera](#first-run-without-a-camera)
- [Camera URLs](#camera-urls)
- [Configuration recipes](#configuration-recipes)
- [The web UI](#the-web-ui)
- [Embedding a camera](#embedding-a-camera)
- [Running in production](#running-in-production)
- [Troubleshooting](#troubleshooting)

## Install

### From source

Go 1.25 or newer, the official toolchain (gccgo does not work).

```bash
git clone https://github.com/deepch/RTSPtoWebRTC
cd RTSPtoWebRTC
go run .                      # uses ./config.json
```

The web UI is embedded, so the built binary runs from any directory and
needs nothing next to it:

```bash
CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o rtsptowebrtc .
./rtsptowebrtc -config /etc/rtsptowebrtc/config.json
```

Cross-compile for a Raspberry Pi, a NAS or Windows the usual Go way:

```bash
GOOS=linux   GOARCH=arm64 CGO_ENABLED=0 go build -o rtsptowebrtc-arm64 .
GOOS=linux   GOARCH=arm   GOARM=7 CGO_ENABLED=0 go build -o rtsptowebrtc-armv7 .
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -o rtsptowebrtc.exe .
```

On Windows `build.cmd` builds both `windows/386` and `windows/amd64`.

### Docker

```bash
docker build -t rtsptowebrtc .
docker run -d --name rtsptowebrtc --network host \
  -v $PWD/config.json:/app/config.json rtsptowebrtc
```

`--network host` is the simplest choice: WebRTC picks UDP ports at
runtime. With a bridge network, put all peers on one port instead:

```json
{ "server": { "http_port": ":8083", "webrtc_port": 8443, "ice_candidates": ["192.168.1.20"] } }
```

```bash
docker run -d --name rtsptowebrtc \
  -p 8083:8083 -p 8443:8443/udp -p 8443:8443/tcp \
  -v $PWD/config.json:/app/config.json rtsptowebrtc
```

`ice_candidates` is the address browsers can reach: the Docker host's LAN
IP, or the public IP when watching from the internet.

Docker Compose:

```yaml
services:
  rtsptowebrtc:
    build: .
    restart: unless-stopped
    ports:
      - "8083:8083"
      - "8443:8443/udp"
      - "8443:8443/tcp"
    volumes:
      - ./config.json:/app/config.json:ro
```

### Without a config file

When `config.json` does not exist (and `-config` is not given), the server
starts from flags with no configured cameras; any RTSP URL can still be
played from the URL bar.

```bash
./rtsptowebrtc -listen :8083 -udp_min 50000 -udp_max 50100 -ice_server stun:stun.l.google.com:19302
```

## First run without a camera

[mediamtx](https://github.com/bluenviron/mediamtx) plus ffmpeg make a test
camera in two commands:

```bash
./mediamtx &
ffmpeg -re -f lavfi -i testsrc2=size=1280x720:rate=25 \
  -c:v libx264 -profile:v baseline -bf 0 -g 50 -pix_fmt yuv420p \
  -f rtsp rtsp://127.0.0.1:8554/test
```

```json
{
  "server": { "http_port": "127.0.0.1:8083" },
  "streams": { "test": { "url": "rtsp://127.0.0.1:8554/test" } }
}
```

Open <http://127.0.0.1:8083>.

## Camera URLs

Credentials go into the URL. Percent-encode special characters in the
password: `@` → `%40`, `:` → `%3A`, `#` → `%23`, `/` → `%2F`.

| Vendor | Main stream | Sub stream |
|---|---|---|
| Hikvision, HiLook | `rtsp://user:pass@ip:554/Streaming/Channels/101` | `.../Channels/102` |
| Dahua, Amcrest, Lorex | `rtsp://user:pass@ip:554/cam/realmonitor?channel=1&subtype=0` | `subtype=1` |
| Reolink | `rtsp://user:pass@ip:554/h264Preview_01_main` | `h264Preview_01_sub` |
| Axis | `rtsp://user:pass@ip/axis-media/media.amp` | `?resolution=640x360` |
| TP-Link Tapo | `rtsp://user:pass@ip:554/stream1` | `stream2` |
| Uniview | `rtsp://user:pass@ip:554/media/video1` | `media/video2` |
| ONVIF cameras | ask the camera: ONVIF Device Manager shows the stream URI | |

`rtsps://` works too (TLS, port 322 by default). The certificate is
verified, so the camera needs one issued for its host name; with the
self-signed certificate most cameras ship, use `rtsp://` on a trusted
network instead. NVR channels usually follow the vendor's numbering
(`/Streaming/Channels/201` is channel 2 on Hikvision).

Prefer the **sub stream** for grids and phones: it is smaller, starts
faster and decodes on any device.

## Configuration recipes

The full key reference is in the [README](../README.md#configuration).

### Home LAN

```json
{
  "server": { "http_port": ":8083" },
  "streams": {
    "front-door": { "url": "rtsp://admin:secret@192.168.1.64:554/Streaming/Channels/102" },
    "garage":     { "url": "rtsp://admin:secret@192.168.1.65:554/h264Preview_01_sub", "on_demand": true }
  }
}
```

`front-door` stays connected and opens instantly. `garage` connects only
while someone watches.

### Watching from the internet

1. Forward TCP 8083 (the page) and UDP+TCP 8443 (media) on the router to
   the server. Better: put the page behind a reverse proxy with TLS and a
   password, see [below](#behind-a-reverse-proxy).
2. Configure the one media port and the public address:

```json
{
  "server": {
    "http_port": ":8083",
    "webrtc_port": 8443,
    "ice_candidates": ["203.0.113.7"]
  }
}
```

With a dynamic public IP, use a TURN server instead, or update
`ice_candidates` when it changes.

### Mobile networks and strict firewalls

Some carriers and offices allow neither inbound UDP nor arbitrary TCP.
Run a TURN server ([coturn](https://github.com/coturn/coturn)) reachable
on 443 and add it:

```json
{
  "server": {
    "ice_servers": ["stun:turn.example.com:3478", "turn:turn.example.com:443?transport=tcp"],
    "ice_username": "camera",
    "ice_credential": "long-random-password"
  }
}
```

The same servers are sent to the player, so the TURN server only has to
be configured here.

### Many viewers on a weak uplink

Each viewer receives its own copy of the stream. Limit the busiest
cameras and point them at the sub stream:

```json
{
  "streams": {
    "lobby": {
      "url": "rtsp://admin:secret@10.0.0.12/cam/realmonitor?channel=1&subtype=1",
      "max_viewers": 5
    }
  }
}
```

The sixth browser gets `429` and the player says *Too many viewers*.

### Cameras without useful audio

```json
{ "streams": { "yard": { "url": "rtsp://...", "disable_audio": true } } }
```

The audio track is not even set up, which also avoids AAC cameras being
reported as *no playable track* when video is fine.

## The web UI

<p align="center">
  <img src="img/desktop-player.jpg" alt="Player with the camera list" width="100%">
</p>

**Player** (`/stream/player/{name}`, and `/` redirects to the first
camera). The camera list is on the left (a scrolling row on phones). The
badge shows `CONNECTING`, `LIVE` or `OFFLINE`; under the picture are the
resolution, the tracks, the bitrate and the ICE state. Hovering the
picture shows three buttons: save a snapshot (PNG, taken in the browser),
picture-in-picture and fullscreen. *Connection log* lists every step of
the connection, useful when something fails.

The URL bar plays any RTSP URL without adding it to the config (press
`/` to focus it). Such streams are on-demand and forgotten when closed.

<p align="center">
  <img src="img/desktop-grid.jpg" alt="All cameras on one page" width="100%">
</p>

**Grid** (`/grid`, the *All cameras* link). Every camera at once, two per
row on laptops, three on large screens. `/grid?streams=front-door,garage`
shows only those. Each tile is an independent player; *Open* goes to the
full player.

<p align="center">
  <img src="img/mobile-player.jpg" alt="Player on a phone" width="32%">
  &nbsp;
  <img src="img/mobile-grid.jpg" alt="Grid on a phone" width="32%">
</p>

**Phones.** The layout collapses to one column. The player buttons are
always visible (there is no hover), and the video plays inline, muted, so
mobile browsers allow autoplay.

<p align="center">
  <img src="img/desktop-error.jpg" alt="The player showing a camera error" width="100%">
</p>

**Errors** are shown in the player with the server's message (here: the
camera refused the connection). The player retries every 3 seconds;
*Retry now* skips the wait.

## Embedding a camera

### An iframe

The bare player, without header, list and log:

```html
<iframe src="http://192.168.1.20:8083/stream/player/front-door?embed=1"
        style="width: 640px; aspect-ratio: 16 / 9; border: 0"
        allow="autoplay; fullscreen; picture-in-picture"></iframe>
```

### Your own player

A minimal page that plays a camera with the [HTTP API](api.md). Serve it
from another origin by listing that origin in `cross_origin_domains`.

```html
<video id="v" autoplay muted playsinline controls></video>
<script>
const server = 'http://192.168.1.20:8083'; // or 'https://cams.example.com/anyka'
const name = 'front-door';

async function play() {
  // 1. Which tracks does the camera have?
  const tracks = await (await fetch(`${server}/stream/codec/${name}`)).json();

  // 2. Receive-only peer with one transceiver per track.
  const pc = new RTCPeerConnection();
  for (const t of tracks) pc.addTransceiver(t.Type, { direction: 'recvonly' });
  pc.ontrack = (e) => {
    const v = document.getElementById('v');
    v.srcObject ??= new MediaStream();
    v.srcObject.addTrack(e.track);
  };

  // 3. Offer, wait for ICE gathering, send it base64-encoded.
  await pc.setLocalDescription(await pc.createOffer());
  await new Promise((ok) => {
    if (pc.iceGatheringState === 'complete') return ok();
    pc.onicegatheringstatechange = () => pc.iceGatheringState === 'complete' && ok();
    setTimeout(ok, 2000);
  });
  const res = await fetch(`${server}/stream/receiver/${name}`, {
    method: 'POST',
    body: new URLSearchParams({ data: btoa(pc.localDescription.sdp) }),
  });
  if (!res.ok) throw new Error(`${res.status}: ${await res.text()}`);

  // 4. Apply the answer; media starts flowing.
  await pc.setRemoteDescription({ type: 'answer', sdp: atob(await res.text()) });
}
play().catch(console.error);
</script>
```

[`web/static/js/app.js`](../web/static/js/app.js) is the full version with
retries, statistics and error display.

## Running in production

### systemd

```ini
# /etc/systemd/system/rtsptowebrtc.service
[Unit]
Description=RTSPtoWebRTC
After=network-online.target
Wants=network-online.target

[Service]
ExecStart=/usr/local/bin/rtsptowebrtc -config /etc/rtsptowebrtc/config.json
Restart=always
RestartSec=2
DynamicUser=yes
NoNewPrivileges=yes
ProtectSystem=strict
ProtectHome=yes

[Install]
WantedBy=multi-user.target
```

```bash
sudo systemctl daemon-reload
sudo systemctl enable --now rtsptowebrtc
journalctl -u rtsptowebrtc -f
```

The server shuts down cleanly on `SIGINT`/`SIGTERM`: it stops accepting
requests, closes the peers and the camera sessions within 5 seconds.

### Behind a reverse proxy

RTSPtoWebRTC has no user accounts. To publish it, put it behind a proxy
that adds TLS and authentication, and keep `http_port` on localhost. Only
signalling goes through the proxy; media still uses `webrtc_port`.

To serve the player at `https://cams.example.com/anyka/`, set these
fields in `config.json` and restart the server. Keep your existing streams.

```json
{
  "server": {
    "http_port": "127.0.0.1:8083",
    "base_path": "/anyka/",
    "webrtc_port": 8443
  }
}
```

Omitting `base_path` or setting it to `""` or `"/"` serves the site at
the root. Both `/anyka` and `/anyka/` work, as do nested paths such as
`/home/cameras/`. Use an absolute path with letters (ASCII), digits,
`-`, `_`, `.` or `~` in each segment. Empty segments, `.` and `..` segments,
percent escapes, queries and fragments are invalid in the setting.
Without a config file use `-base_path /anyka/`.

In Nginx, leave the URI off `proxy_pass` (no trailing slash) so the
upstream receives the prefix. The exact match keeps the query string
when adding the slash. Protect the entire location, including signalling.

```nginx
server {
    listen 443 ssl;
    server_name cams.example.com;
    ssl_certificate     /etc/letsencrypt/live/cams.example.com/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/cams.example.com/privkey.pem;

    auth_basic           "Cameras";
    auth_basic_user_file /etc/nginx/cams.htpasswd;

    location = /anyka {
        return 308 /anyka/$is_args$args;
    }

    location ^~ /anyka/ {
        proxy_pass http://127.0.0.1:8083;
        proxy_set_header Host $host;
    }
}
```

Open `/anyka/grid?streams=garage,door` or embed
`/anyka/stream/player/garage?embed=1`. The unprefixed routes are unavailable.

For a **root** deployment with the default `base_path`, Caddy can also
provide TLS and authentication:

```
cams.example.com {
    basicauth { admin <bcrypt-hash> }
    reverse_proxy 127.0.0.1:8083
}
```

`POST /stream` connects to any URL a client sends. Behind a proxy with
authentication that is fine; never expose it on an untrusted network
without one.

## Troubleshooting

Open *Connection log* under the player first: it shows which step
failed. Start the server with `"debug": true` on a stream to log the RTSP
dialogue.

| Symptom | Cause | Fix |
|---|---|---|
| `502` *stream codecs are not ready: dial tcp ... connection refused* | wrong IP or port, camera off | check the URL with `ffprobe rtsp://...` from the server |
| `502` ... `401 Unauthorized` | wrong credentials or unencoded special characters | percent-encode the password |
| `415` *no track a browser can play* | camera sends AAC/MJPEG only, or H.265 to a browser without it | switch the camera to H.264 + G.711, or `disable_audio` if only the audio is AAC |
| `429` *Too many viewers* | `max_viewers` reached | raise the limit or use the sub stream |
| ICE state stays `checking`, then `failed` | no network path for media | LAN: firewall on the server; internet: `webrtc_port` + `ice_candidates`, or TURN |
| works on the LAN, not over the internet or ngrok | media does not go through HTTP tunnels | see [Watching from the internet](#watching-from-the-internet) |
| black picture, audio fine | browser cannot decode the profile (4:4:4, 10-bit) | camera: H.264 Main/High 4:2:0; ffmpeg: `-pix_fmt yuv420p` |
| stutter, frames out of order | B-frames | camera: disable "smart codec"/B-frames; ffmpeg: `-bf 0` |
| long wait before the first picture | on-demand stream plus long GOP | `on_demand: false`, or an I-frame interval of 1–2 s on the camera |
| H.265 camera plays in Chrome, not in Firefox | Firefox has no H.265 over WebRTC | use H.264, or Chrome/Edge/Safari |
| `461 Unsupported Transport` in the debug log, then UDP | the server only offers RTP over UDP | handled automatically; the camera must reach the server's UDP ports |

Still stuck? Open an issue with the *Connection log*, the server log and
the camera model; see [issues.md](issues.md) for the known ones.
