[English](README.md) · [简体中文](README.zh-CN.md) · [Español](README.es.md) · [Русский](README.ru.md) · [Português (Brasil)](README.pt-BR.md) · [日本語](README.ja.md) · **Deutsch**

# RTSPtoWebRTC

RTSP-Kameras per WebRTC im Browser ansehen. Ein kleines Go-Binary, kein
ffmpeg, kein GStreamer, kein Transcoding: H.264 von der Kamera geht
unverändert an den Browser, mit einer Latenz unter einer Sekunde.

> Für HLS, MSE, eine REST-API und weitere Protokolle siehe
> [RTSPtoWeb](https://github.com/deepch/RTSPtoWeb).

![player](doc/demo4.png)

## Schnellstart

Benötigt Go 1.25 oder neuer (die offizielle Toolchain, nicht gccgo).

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
Docker daher `--network host` verwenden, oder den Bereich mit
`webrtc_port_min`/`webrtc_port_max` festlegen, ihn veröffentlichen
(`-p 50000-50100:50000-50100/udp`) und die IP des Hosts in `ice_candidates`
eintragen.

## Funktionsweise

```
camera ──RTSP/TCP──▶ stream.Hub ──packets──▶ viewer ──WebRTC──▶ browser
                     one RTSP session        one per browser tab
                     per stream              (vdk webrtcv3 muxer, pion)
```

(Eine RTSP-Sitzung pro Stream; ein Viewer pro Browser-Tab.)

1. Die Player-Seite fragt mit `GET /stream/codec/{name}` ab, welche Spuren der
   Stream hat. Das startet einen On-Demand-Stream und wartet auf seine Codecs
   (bei H.264, bis SPS und PPS bekannt sind).
2. Der Browser schickt sein SDP-Offer an `POST /stream/receiver/{name}`. Der
   Server antwortet, meldet einen Viewer für den Stream an und beginnt, Pakete
   in den WebRTC-Peer zu kopieren.
3. Ein neuer Viewer beginnt beim nächsten Keyframe. Ein Viewer, der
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
| `internal/stream` | RTSP-Sitzungen (vdk `rtspv2`), Neuverbindungen, Verteilung an die Viewer |
| `internal/server` | Seiten, Signalisierungs-API, CORS, Pakete → vdk-`webrtcv3`-Muxer |

`main.go` verbindet sie und kümmert sich um Flags und das Herunterfahren.

## Konfiguration

```json
{
  "server": {
    "http_port": ":8083",
    "ice_servers": ["stun:stun.l.google.com:19302"],
    "ice_username": "",
    "ice_credential": "",
    "ice_candidates": [],
    "webrtc_port_min": 0,
    "webrtc_port_max": 0,
    "cross_origin_domains": []
  },
  "streams": {
    "garage": {
      "url": "rtsp://user:password@192.168.1.10:554/Streaming/Channels/101",
      "on_demand": true,
      "disable_audio": false,
      "debug": false
    }
  }
}
```

| Schlüssel | Bedeutung |
|---|---|
| `http_port` | Listen-Adresse, `:8083` oder `127.0.0.1:8083` |
| `ice_servers` | STUN/TURN-URLs. Sie werden vom Server verwendet **und** an den Player geschickt, ein TURN-Server muss also nur hier eingetragen werden |
| `ice_username`, `ice_credential` | TURN-Zugangsdaten |
| `ice_candidates` | öffentliche IPs, die angekündigt werden (Docker-Bridge, Cloud-VM, 1:1-NAT) |
| `webrtc_port_min`, `webrtc_port_max` | UDP-Portbereich für Medien; beide oder keiner, min < max |
| `cross_origin_domains` | per CORS erlaubte Origins. Leer: jede Origin, ohne Credentials |
| `url` | RTSP- oder RTSPS-URL. Sonderzeichen im Passwort prozentkodieren (`@` → `%40`) |
| `on_demand` | nur mit der Kamera verbinden, solange jemand zuschaut |
| `disable_audio` | keine Audiospur einrichten |
| `debug` | den RTSP-Dialog protokollieren |

Unbekannte Schlüssel werden beim Start gemeldet. Ohne Konfigurationsdatei
startet der Server mit Flags: `-listen :8083 -udp_min 50000 -udp_max 50100
-ice_server stun:...`. `-config path` wählt die Datei.

## HTTP-API

| Anfrage | Antwort |
|---|---|
| `GET /` | Weiterleitung zum Player des ersten Streams |
| `GET /stream/player/{name}` | Player-Seite |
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

- **Codecs.** Video: H.264. Audio: PCMA (G.711 A-law), PCMU (G.711 µ-law),
  Opus. H.265, AAC, MP3, MJPEG brauchen Transcoding und werden übersprungen;
  ein Stream ohne abspielbare Spur antwortet mit 415. Die Kamera auf H.264
  und G.711 umstellen oder einen Transcoder (mediamtx + ffmpeg) davorsetzen.
- **H.264-Profil.** Browser dekodieren nur 4:2:0; ohne B-Frames kodieren
  (`-profile:v baseline -bf 0 -pix_fmt yuv420p` in ffmpeg).
- **RTSP nur über TCP.** Server, die nur UDP anbieten, antworten mit
  `461 Unsupported Transport`.
- **Netzwerk.** WebRTC braucht einen UDP-Pfad zwischen Browser und Server.
  Über das Internet, hinter NAT oder in Docker braucht man STUN, oft TURN,
  oder `ice_candidates` mit einem offenen Portbereich.

[doc/issues.de.md](doc/issues.de.md) listet jedes offene GitHub-Issue und was
diese Version damit macht, einschließlich dessen, was in
[vdk](https://github.com/deepch/vdk) fehlt.

## Entwicklung

```bash
go test -race -short ./...   # unit tests
go test ./...                # plus the WebRTC end-to-end test
```

Der End-to-End-Test lässt einen echten pion-WebRTC-Client gegen den Server
laufen; er ist von `-race` ausgenommen, weil der vdk-Muxer eigene Data Races
hat.

## Lizenz

MIT. Autoren: [deepch](https://github.com/deepch) (Streaming),
[vdalex25](https://github.com/vdalex25) (Web).
