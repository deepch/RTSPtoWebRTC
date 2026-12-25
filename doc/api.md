# HTTP API

Signalling for your own player. The built-in player
([`web/static/js/app.js`](../web/static/js/app.js)) uses exactly these
endpoints; a complete browser example is in the
[guide](guide.md#your-own-player).

The paths below assume `server.base_path` is `/`. With
[`/anyka/`](guide.md#behind-a-reverse-proxy), use `GET /anyka/stream/codec/garage`,
`POST /anyka/stream/receiver/garage` and `POST /anyka/stream`. Apply the same
prefix to page and iframe URLs. The RTSP URL in the form stays unchanged.

| Request | Answer |
|---|---|
| [`GET /stream/codec/{name}`](#get-streamcodecname) | tracks of a configured stream |
| [`POST /stream/receiver/{name}`](#post-streamreceivername) | SDP answer for a configured stream |
| [`POST /stream`](#post-stream) | tracks and SDP answer for any RTSP URL |
| `GET /` | redirect to the first stream's player |
| `GET /stream/player/{name}` | player page; `?embed=1` for an `<iframe>` |
| `GET /grid` | all cameras; `?streams=a,b` picks some |
| `GET /static/...` | CSS and JS of the pages |

## Flow

```mermaid
sequenceDiagram
    participant P as Your player
    participant S as rtsptowebrtc
    P->>S: GET /stream/codec/garage
    S-->>P: 200 [{"Type":"video"},{"Type":"audio"}]
    Note over P: RTCPeerConnection,<br/>addTransceiver per track (recvonly),<br/>createOffer, wait for ICE gathering
    P->>S: POST /stream/receiver/garage<br/>data=base64(offer.sdp)
    S-->>P: 200 base64(answer.sdp)
    Note over P: setRemoteDescription(answer)
    S-->>P: media over WebRTC
```

The codec request is optional when you already know the tracks, but it
also starts an on-demand stream and waits until it is ready, which makes
the offer step fast.

## GET /stream/codec/{name}

Starts the stream if it is on-demand and waits (up to 10 s) until its
codecs are known.

```bash
curl http://127.0.0.1:8083/stream/codec/garage
```

```json
[{"Type":"video"},{"Type":"audio"}]
```

One entry per track a browser can play, in the order the server adds them
to the answer. Add one `recvonly` transceiver per entry, in this order.
Tracks that need transcoding (AAC, MJPEG) are left out.

## POST /stream/receiver/{name}

Form field `data`: the browser's SDP offer, base64-encoded. The body of
the reply is the SDP answer, base64-encoded, `text/plain`.

```bash
curl -X POST http://127.0.0.1:8083/stream/receiver/garage \
     --data-urlencode "data=$(base64 < offer.sdp)"
```

```js
const res = await fetch('/stream/receiver/garage', {
  method: 'POST',
  body: new URLSearchParams({ data: btoa(pc.localDescription.sdp) }),
});
if (!res.ok) throw new Error(await res.text());
await pc.setRemoteDescription({ type: 'answer', sdp: atob(await res.text()) });
```

Send the offer after ICE gathering has finished (or after a short
timeout): the server does not accept trickled candidates. Its own
candidates are all in the answer.

## POST /stream

Plays any RTSP URL without configuring it. Form fields `url` and `sdp64`
(the base64 offer). The reply is JSON:

```bash
curl -X POST http://127.0.0.1:8083/stream \
     --data-urlencode "url=rtsp://user:pass@192.168.1.10/stream" \
     --data-urlencode "sdp64=$(base64 < offer.sdp)"
```

```json
{"tracks":["video","audio"],"sdp64":"dj0wDQpvPS0g..."}
```

The stream is created on demand and forgotten when its last viewer
leaves. Because the client chooses the URL, the server will connect
wherever it is told: do not expose this endpoint on an untrusted network
without authentication in front.

Errors come back as JSON too: `{"error":"..."}`.

## Errors

Every error has a status code and a one-line reason in the body (plain
text for the first two endpoints, JSON for `POST /stream`). The player
shows the reason as is.

| Status | When | Example body |
|---|---|---|
| 400 | missing or invalid offer, missing `url` | `bad SDP offer` |
| 404 | no stream with this name | `stream not found` |
| 415 | no track a browser can play | `no WebRTC compatible track: need H264/H265 video or PCMA, PCMU, Opus audio` |
| 429 | `max_viewers` reached | `stream has the maximum number of viewers` |
| 502 | the camera is unreachable or sent no usable codecs | `stream codecs are not ready: dial tcp 10.0.0.5:554: connect: connection refused` |
| 503 | the request was cancelled or the server is shutting down | `context canceled` |

## CORS

With `cross_origin_domains` empty, every origin may call the API, without
credentials (`Access-Control-Allow-Origin: *`). Listing origins allows
only those, with credentials, so a page on another domain can send
cookies or HTTP authentication through a reverse proxy:

```json
{ "server": { "cross_origin_domains": ["https://intranet.example.com"] } }
```

Preflight `OPTIONS` requests are answered with `204`.
