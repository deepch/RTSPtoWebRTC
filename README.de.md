[English](README.md) · [Русский](README.ru.md) · [简体中文](README.zh-CN.md) · [Español](README.es.md) · [Português (Brasil)](README.pt-BR.md) · **Deutsch** · [Français](README.fr.md) · [日本語](README.ja.md)

# RTSPtoWebRTC

[![Go 1.26.0](https://img.shields.io/badge/Go-1.26.0-007d9c)](go.mod) [![MIT](https://img.shields.io/badge/license-MIT-blue)](LICENSE)

[Anleitung](doc/guide.md) · [API](doc/api.md) · [Konfiguration](config.json) · [Compose](doc/compose.yaml) · [Aus Quellcode bauen](go.mod)

**Medienfluss** · RTSP → WebRTC · H.264 / H.265 · G.711 / Opus

Mehrere Zuschauer teilen eine Kameraverbindung. Der Player lässt sich einbetten.

RTSP-Kameras per WebRTC im Browser ansehen. Ein kleines Go-Binary, kein
ffmpeg, kein GStreamer, kein Transcoding: H.264/H.265 von der Kamera geht
unverändert an den Browser, mit einer Latenz unter einer Sekunde.

> Für HLS, MSE, eine REST-API und weitere Protokolle siehe
> [RTSPtoWeb](https://github.com/deepch/RTSPtoWeb).

<p align="center">
  <img src="doc/img/desktop-player.jpg" alt="Player in a desktop browser" width="74%">
  &nbsp;
  <img src="doc/img/mobile-player.jpg" alt="Player on a phone" width="22%">
</p>

Ausführliche Dokumentation (Englisch): [Anleitung](doc/guide.md) · [Architektur](doc/architecture.md) · [HTTP-API](doc/api.md)

## Schnellstart

Benötigt Go 1.26 oder neuer (die offizielle Toolchain, nicht gccgo).

```bash
git clone https://github.com/deepch/RTSPtoWebRTC
cd RTSPtoWebRTC
# put your camera URL into config.json
go run .
```

Öffne <http://127.0.0.1:8083>. Die Weboberfläche ist in das Binary
eingebettet, daher läuft ein gebautes Binary aus jedem Verzeichnis:

```bash
CGO_ENABLED=0 go build -o rtsptowebrtc .
./rtsptowebrtc -config /etc/rtsptowebrtc.json
```

Docker:

```bash
docker build -t rtsptowebrtc .
docker run --network host -v $PWD/config.json:/app/config.json rtsptowebrtc
```

WebRTC-Medien laufen über UDP-Ports, die zur Laufzeit gewählt werden. Mit
Docker daher `--network host` verwenden, oder alle Viewer mit `webrtc_port`
auf einen Port legen, ihn veröffentlichen
(`-p 8443:8443/udp -p 8443:8443/tcp`) und die IP des Hosts in
`ice_candidates` eintragen.

## Funktionsweise

```
camera ──RTSP/TCP──▶ stream.Hub ──packets──▶ viewer ──WebRTC──▶ browser
                     one RTSP session        one per browser tab
                     per stream              (vdk webrtcv4 muxer, pion)
```

(Eine RTSP-Sitzung pro Stream; ein Viewer pro Browser-Tab.)

1. Die Player-Seite fragt mit `GET /stream/codec/{name}` ab, welche Spuren der
   Stream hat. Das startet einen On-Demand-Stream und wartet auf seine Codecs
   (bei H.264, bis SPS und PPS bekannt sind).
2. Der Browser schickt sein SDP-Offer an `POST /stream/receiver/{name}`. Der
   Server antwortet; sobald der Peer verbunden ist, meldet er einen Viewer für
   den Stream an und beginnt, Pakete in den WebRTC-Peer zu kopieren.
3. Ein Viewer eines dauerhaft aktiven Streams beginnt beim neuesten Keyframe
   (der Stream hält seine letzte GOP), daher erscheint das Bild sofort; ein
   On-Demand-Stream beginnt beim nächsten Keyframe. Ein Viewer, der
   zurückfällt, verliert Pakete und macht beim nächsten Keyframe weiter. So
   zeigt er nie ein kaputtes Bild und bremst nie andere Viewer aus.
4. Wenn der Browser verschwindet, wird der Peer geschlossen und der Viewer
   freigegeben. Ein On-Demand-Stream trennt die Verbindung zur Kamera, wenn er
   20 s lang keine Viewer hatte; ein dauerhaft aktiver Stream verbindet sich
   endlos neu.

Der Code besteht aus drei Paketen:

| Paket | Aufgabe |
|---|---|
| `internal/config` | `config.json`: Einlesen, Standardwerte, Validierung |
| vdk `av/relay` | RTSP-Sitzungen (vdk `format/rtsp`), Neuverbindungen, Verteilung an die Viewer (vdk `av/pubsub`) |
| `internal/server` | Seiten, Signalisierungs-API, CORS, Pakete → vdk-`webrtcv4`-Muxer |

`main.go` verbindet sie und kümmert sich um Flags und das Herunterfahren.

## Konfiguration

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
      "url": "rtsp://127.0.0.1:554/Streaming/Channels/101",
      "on_demand": true,
      "disable_audio": false,
      "max_viewers": 0,
      "debug": false
    }
  }
}
```

| Schlüssel | Bedeutung |
|---|---|
| `http_port` | Listen-Adresse, `:8083` oder `127.0.0.1:8083` |
| `base_path` | HTTP-Pfad für alle Seiten und API-Aufrufe (Standard `/`). [Nginx · `/anyka/`](doc/guide.md#behind-a-reverse-proxy) |
| `ice_servers` | STUN/TURN-URLs. Sie werden vom Server verwendet **und** an den Player geschickt, ein TURN-Server muss also nur hier eingetragen werden |
| `ice_username`, `ice_credential` | TURN-Zugangsdaten |
| `ice_candidates` | öffentliche IPs, die angekündigt werden (Docker-Bridge, Cloud-VM, 1:1-NAT) |
| `webrtc_port` | ein Port für alle Viewer, UDP und TCP (ICE-TCP für Netze, die UDP blockieren). Der eine Port, der im Router weitergeleitet oder aus Docker veröffentlicht wird. Nicht zusammen mit dem Bereich |
| `webrtc_port_min`, `webrtc_port_max` | UDP-Portbereich für Medien; beide oder keiner, min < max |
| `cross_origin_domains` | per CORS erlaubte Origins. Leer: jede Origin, ohne Credentials |
| `url` | RTSP- oder RTSPS-URL. Sonderzeichen im Passwort prozentkodieren (`@` → `%40`) |
| `on_demand` | nur mit der Kamera verbinden, solange jemand zuschaut |
| `disable_audio` | keine Audiospur einrichten |
| `max_viewers` | gleichzeitig zuschauende Browser, 0 ohne Limit; weitere bekommen 429 |
| `debug` | den RTSP-Dialog protokollieren |

Unbekannte Schlüssel werden beim Start gemeldet. Ohne Konfigurationsdatei
startet der Server mit Flags: `-listen :8083 -udp_min 50000 -udp_max 50100
-ice_server stun:...`. `-config path` wählt die Datei.

## HTTP-API

| Anfrage | Antwort |
|---|---|
| `GET /` | Weiterleitung zum Player des ersten Streams |
| `GET /stream/player/{name}` | Player-Seite; `?embed=1` ist der nackte Player für ein `<iframe>` |
| `GET /grid` | alle Kameras auf einer Seite; `?streams=a,b` wählt einige aus |
| `GET /stream/codec/{name}` | `[{"Type":"video"},{"Type":"audio"}]`, ein Eintrag pro abspielbarer Spur |
| `POST /stream/receiver/{name}` Formularfeld `data` = SDP-Offer in Base64 | SDP-Answer in Base64 |
| `POST /stream` Formularfelder `url`, `sdp64` | `{"tracks":["video"],"sdp64":"..."}` für eine beliebige RTSP-URL |

Fehler kommen mit Statuscode und Meldung zurück: 404 unbekannter Stream,
400 fehlerhaftes Offer, 415 keine abspielbare Spur, 502 Kamera nicht
erreichbar (mit dem Fehler der Kamera). Um einen Stream in eine eigene Seite
einzubetten, pro Spur aus `/stream/codec` einen Transceiver hinzufügen, das
Offer an `/stream/receiver` schicken und die Antwort setzen, so wie es
[`web/static/js/app.js`](web/static/js/app.js) tut.

`POST /stream` verbindet sich mit jeder URL, die der Client schickt. Nicht in
nicht vertrauenswürdigen Netzen erreichbar machen.

## Einschränkungen

- **Codecs.** Video: H.264, H.265. Audio: PCMA (G.711 A-law), PCMU (G.711
  µ-law), Opus. AAC, MP3, MJPEG brauchen Transcoding und werden übersprungen;
  ein Stream ohne abspielbare Spur antwortet mit 415. Die Kamera auf H.264
  und G.711 umstellen oder einen Transcoder (mediamtx + ffmpeg) davorsetzen.
- **MPEG-TS über RTP** (Payload-Typ 33): sein H.264-Video wird abgespielt;
  andere Spuren im Transportstrom, etwa AAC-Audio, werden verworfen.
- **H.265 braucht Browser-Unterstützung.** Chrome/Edge (Hardware-Decoder) und
  Safari spielen H.265 über WebRTC ab; Firefox nicht und bekommt nur Audio,
  oder einen Fehler, wenn der Stream kein Audio hat. H.264 für alle Browser
  verwenden.
- **H.264-Profil.** Browser dekodieren nur 4:2:0; ohne B-Frames kodieren
  (`-profile:v baseline -bf 0 -pix_fmt yuv420p` in ffmpeg).
- **RTSP-Transport.** Zuerst RTP über die RTSP-Verbindung (TCP); ein Server,
  der mit `461 Unsupported Transport` antwortet, bekommt RTP über UDP. Dafür
  muss die Kamera die UDP-Ports des Servers erreichen (gleiches LAN oder kein
  NAT dazwischen).
- **Netzwerk.** WebRTC braucht einen UDP-Pfad zwischen Browser und Server.
  Über das Internet, hinter NAT oder in Docker braucht man STUN, oft TURN,
  oder `webrtc_port`, im Router weitergeleitet, plus die öffentliche IP in
  `ice_candidates`.

[doc/issues.de.md](doc/issues.de.md) listet jedes offene GitHub-Issue und was
diese Version damit macht, einschließlich dessen, was in
[vdk](https://github.com/deepch/vdk) fehlt.

## Entwicklung

```bash
go test -race -short ./...   # unit tests
go test -race ./...          # plus the WebRTC end-to-end tests
```

Die End-to-End-Tests lassen einen echten pion-WebRTC-Client gegen den Server
laufen, auch über den einen `webrtc_port`, UDP und TCP.

## Lizenz

MIT. Autoren: [deepch](https://github.com/deepch) (Streaming),
[vdalex25](https://github.com/vdalex25) (Web).

## Lokaler Start · Go 1.26.0+

Verwenden Sie eine eigene Testquelle. Speichern Sie Zugangsdaten außerhalb des Repositorys. Starten Sie jeweils nur einen Server. Ersetzen Sie die Beispieladresse vor der Freigabe durch Ihre eigene Quelle.

```sh
git clone https://github.com/deepch/RTSPtoWebRTC.git
cd RTSPtoWebRTC
go run . -config config.json
```

### Konfiguration · [config.json](config.json)

```json
{
  "server": {
    "http_port": ":8083",
    "base_path": "/",
    "ice_servers": [
      "stun:stun.l.google.com:19302"
    ]
  },
  "streams": {
    "H264_AAC": {
      "on_demand": false,
      "disable_audio": true,
      "url": "rtsp://127.0.0.1:8554/demo"
    }
  }
}
```

[MediaMTX](https://github.com/bluenviron/mediamtx) + FFmpeg · localhost

```sh
ffmpeg -re -f lavfi -i testsrc2=size=640x360:rate=25 -c:v libx264 -bf 0 -g 25 -f rtsp -rtsp_transport tcp rtsp://127.0.0.1:8554/demo
```

Öffnen Sie die unten angegebene Seite. Prüfen Sie bei fehlendem Bild das erste Schlüsselbild, die Codec-Unterstützung und die Firewall.

<http://127.0.0.1:8083/stream/player/H264_AAC> · [API](doc/api.md) `GET /stream/codec/H264_AAC`

Verwenden Sie H.264 mit kurzen Schlüsselbildabständen. Prüfen Sie bei WebRTC auch dann ICE, wenn HTTP funktioniert.

### Docker Compose · Linux

Bauen Sie das Image lokal. Das Compose-Beispiel nutzt unter Linux das Hostnetzwerk. Verwenden Sie ein privates Netz.

```sh
docker compose -f doc/compose.yaml up --build
```

Im Container verweist die Loopback-Adresse auf den Container selbst. Für eine Quelle auf dem Host tragen Sie eine erreichbare Adresse in eine private Konfigurationskopie ein.

Setzen Sie im Bridge-Modus diese Felder unter server und tragen Sie eine erreichbare Hostadresse in ice_candidates ein. `webrtc_port=8443`.

```sh
docker build -t rtsptowebrtc:local .
docker run --rm -p 8083:8083 -p 8443:8443/udp -p 8443:8443/tcp -v "$PWD/config.json:/app/config.json:ro" rtsptowebrtc:local
```

### Entwicklung

```sh
go test -short ./...
python3 .github/check_docs.py
```

Verwandte Projekte · [RTSPtoWeb](https://github.com/deepch/RTSPtoWeb) · [RTSPtoWHEP](https://github.com/deepch/RTSPtoWHEP) · [vdk](https://github.com/deepch/vdk) · [MIT](LICENSE)
