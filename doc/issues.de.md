[English](issues.md) · [简体中文](issues.zh-CN.md) · [Español](issues.es.md) · [Русский](issues.ru.md) · [Português (Brasil)](issues.pt-BR.md) · [日本語](issues.ja.md) · **Deutsch**

# Offene Issues und was diese Version damit macht

Jedes zum Zeitpunkt des Refactorings offene Issue, vollständig gelesen, mit
dem, was diese Version damit macht: hier behoben (mit dem Test, der es
abdeckt), mit Begründung offen gelassen oder kein Fehler dieses Projekts.
Manche Berichte vermischen mehrere Probleme und tauchen in mehr als einer
Gruppe auf.

## Behoben

| Issue | Problem | Lösung | Test |
|---|---|---|---|
| [#85], [#120], [#179], [#221] | panic `index out of range` in `SPS()`, wenn die Kamera kein SPS/PPS geschickt hat | ein Stream ist nur abspielbar, wenn SPS und PPS wirklich bekannt sind; sonst antwortet die API mit 502 und dem Grund, ohne panic. Eine Kamera, die nie SPS schickt (#179), lässt sich weiterhin nicht abspielen: ein Decoder braucht es | `TestReady`, `TestCodecsWaitForSPS` |
| [#160] | `concurrent map read and map write` | der gesamte Stream-Zustand liegt hinter einem Lock pro Hub und pro Stream | `TestConcurrentUse`, `TestStreamByURLConcurrent` unter `-race` |
| [#224] | nil pointer in `POST /stream` vor dem ersten Fehler | der Fehler wird immer als JSON mit dem Grund der Kamera zurückgegeben | `TestStreamByURL` |
| [#91] | Goroutinen laufen weiter, nachdem der Browser gegangen ist | ein Muxer-Fehler beendet den Viewer, schließt den Peer und meldet ihn ab | `TestForwardStopsOnMuxerError`, `TestEndToEndWebRTC` |
| [#249] | RTSP sollte nur offen sein, solange jemand zuschaut | `on_demand: true` trennt 20 s nachdem der letzte Viewer gegangen ist und verbindet für den nächsten neu | `TestOnDemandStartsWithViewerAndStopsWhenIdle` |
| [#136] | Konfigurationspfad ist fest | `-config path` | `TestLoadConfigFromFile` |
| [#77], [#109] | TURN-Zugangsdaten | `ice_servers`, `ice_username`, `ice_credential` werden vom Server und jetzt auch von der Player-Seite verwendet; vorher hatte der Player einen fest eingebauten STUN | `TestPages`, `TestReceiverEndpoint` |
| [#73], [#219] | kein Video aus Docker | mehrstufiges Dockerfile, `ice_candidates` kündigt die Host-IP an, Portbereich dokumentiert; `--network host` funktioniert wie bisher | `TestReceiverEndpoint` (Optionen erreichen den Muxer) |
| [#142], [#174] | Stream wird als "No Video" verworfen / Video stoppt nach 10–20 s | die Quelle gilt als lebendig, solange irgendein Paket ankommt; der alte Code hat neu verbunden, wenn 20 s lang kein Keyframe kam, was Kameras mit langem GOP und "H.264+" abgewürgt hat. Auch das Viewer-Timeout zählt jedes Paket | `TestLongGOPKeepsStreamAlive`, `TestSilentSourceReconnects` |
| [#227], [#234] | `WritePacket WebRTC Codec Not Supported` flutet das Log und beendet den Peer | Pakete von Spuren, die der Muxer nicht senden kann (H.265, AAC), werden übersprungen; ein Stream ohne abspielbare Spur antwortet mit 415 und einer klaren Meldung | `TestForwardSkipsUnsupportedTracks`, `TestCodecEndpoint` |
| [#146], [#180] | grünes oder eingefrorenes Bild unter Last | ein Viewer, der zurückfällt, verwirft Pakete und macht beim nächsten Keyframe weiter, statt ein kaputtes Bild zu dekodieren; er bremst andere Viewer nicht mehr aus. Sehr große Frames (#180, 5520×2400) können für den Decoder des Browsers weiterhin zu viel sein | `TestSlowViewerResyncsOnKeyFrame` |
| [#182], [#172] | `setRemoteDescription` scheitert an einer leeren Antwort | der Server beantwortet Fehler mit Statuscode und Text, der Player zeigt sie an und versucht es erneut; ein LAN ohne Internet funktioniert, wenn `ice_servers` auf einen lokalen oder nicht erreichbaren STUN zeigt | `TestReceiverRejectsBadOffer`, `TestEndToEndWebRTC` (nicht erreichbarer STUN) |
| [#71] | Hänger bei mehreren Viewern | die Verteilung blockiert nie: jeder Viewer hat seine eigene Queue. Jeder WebRTC-Peer verschlüsselt weiterhin seine eigene Kopie, daher wächst die CPU-Last mit der Zahl der Viewer | `TestAlwaysOnStreamStartsAndFansOut`, `TestEndToEndWebRTC` (zwei Clients) |
| [#130], [#87], [#112], [#99] | Speicher wächst; Peers, die nie verbinden | Viewer werden freigegeben, wenn der Peer fehlschlägt, per `POST /stream` geöffnete Streams werden im Leerlauf verworfen, und ein Peer, der nie verbindet, wird vom vdk-`webrtcv4`-Muxer geschlossen (Verbindungs-Timeout) und gibt seinen Viewer frei | `TestEphemeralStreamIsRemovedWhenIdle`, `TestForwardStopsOnMuxerError`, `TestForwardStopsWhenPeerLeaves` |
| [#114], [#176], [#238], [#168], [#192], [#216] | `go run *.go` schlägt fehl: altes Go, gccgo, `-marm`, `noexec /tmp` | ein einziges `go run .`/`go build`, Go 1.25 erforderlich, kein cgo (`CGO_ENABLED=0`), erst bauen, dann das Binary starten | CI-Builds |
| [#110], [#115], [#223] | Windows, 32-Bit-Windows | `build.cmd` und die CI bauen `windows/386` und `windows/amd64`. Ein Kamera-Timeout unter Windows (#115) liegt an der Firewall | CI-Cross-Compile |
| [#113], [#139], [#229] | einen Stream in meine Seite einbetten | HTTP-API im README dokumentiert, der Player ist ein 60-Zeilen-Skript zum Kopieren | `TestCodecEndpoint`, `TestReceiverEndpoint` |
| [#157] | Migration der Renovate-Konfiguration | `config:recommended`, `go mod tidy` nach Updates | — |
| [#195] | `461 Unsupported Transport` von Servern, die nur UDP können | vdk `format/rtsp` fragt nach RTP über TCP und wechselt bei 461 zu RTP über UDP | vdk `TestUDPAfter461` |
| [#116] | `Stream Exit Rtsp Disconnect` ohne Grund | das Log sagt, warum die Kamera-Sitzung endete (EOF, Timeout, SETUP-Status, kein RTP über UDP) | `TestSilentSourceReconnects` |
| [#86] | verzerrtes Opus mit 5-ms-/10-ms-Frames | RTP-Zeitstempel kommen aus den Paketzeiten der Kamera statt fester 20 ms; Audio läuft nicht mehr durch den H.264-NAL-Splitter | vdk `TestEndToEndTiming`, `TestAudioPassesThrough` |
| [#134], [#194], [#202] | H.265-Kameras | H.265 geht an Browser, die es anbieten (Chrome/Edge mit Hardware-Dekodierung, Safari); andere bekommen nur die Audiospur, oder 415 ohne Audio | vdk `TestH265EndToEnd`, `TestH265NotOfferedIsSkipped` |
| [#182] | STUN lässt sich nicht abschalten; 10 s ICE-Gathering | kein Standard-STUN-Server; das Gathering ist begrenzt (1 s), ein nicht erreichbarer STUN verzögert die Antwort nicht | vdk `TestAnswerDoesNotWaitForDeadSTUN` |
| [#162], [#163], [#170] | funktioniert im LAN, nicht über das Internet | `webrtc_port` legt jeden Peer auf einen UDP- und TCP-Port (ICE-TCP, wo UDP blockiert ist): diesen einen Port weiterleiten und die öffentliche IP in `ice_candidates` eintragen | `TestEndToEndSinglePort` |
| [#123] | Viewer pro Stream begrenzen | `max_viewers`; weitere Viewer bekommen 429 | `TestMaxViewers` |
| [#164] | mehrere Streams auf einer Seite | `/grid` zeigt alle Kameras; `/stream/player/{name}?embed=1` ist der nackte Player für ein `<iframe>` | `TestPages` |
| [#103] | MPEG-TS über RTP (Payload 33) | vdk `format/rtsp` demultiplext den Transportstrom und spielt sein H.264-Video ab; andere Spuren darin werden verworfen | vdk `TestMP2T` |
| — | `pion/dtls/v2`-Advisory GO-2026-4479 | vdk `webrtcv4` nutzt `pion/webrtc/v4` mit `pion/dtls/v3` | — |

## Offen: fehlt in vdk

Diese brauchen eine Änderung in [vdk](https://github.com/deepch/vdk), das
dieses Projekt nicht verändert.

| Issue | Was vdk fehlt |
|---|---|
| [#126] | Keyframes werden nur an IDR-NAL-Einheiten erkannt; Streams mit Intra Refresh (I-Slices, kein IDR) starten im Browser nie |

## Offen: braucht Transcoding

Der Server leitet die Pakete der Kamera unverändert weiter. WebRTC im Browser
spielt H.264 (auch VP8/VP9/AV1, aber Kameras senden diese nicht) mit PCMA,
PCMU oder Opus. Alles andere braucht einen Decoder und einen Encoder, in Go
nur mit cgo und ffmpeg. Eine Kameraeinstellung nutzen oder ffmpeg/mediamtx
davorsetzen.

[#80] MP3-Audio · [#101], [#190] AAC-Audio · [#89], [#128] VP8/VP9 für Geräte
ohne H.264 · H.265 für Browser ohne H.265 · [#189], [#207] niedrigere Auflösung ·
[#83] `yuv444p` aus ffmpeg (Browser dekodieren nur 4:2:0; `-pix_fmt yuv420p`
verwenden) · [#118] Ruckeln mit B-Frames (`-bf 0` verwenden) ·
[#143], [#246] Geräte, deren H.264-Decoder versagt (Android TV, Exynos).

## Offen: Funktionen außerhalb dieses Projekts

Bewusst klein gehalten; [RTSPtoWeb](https://github.com/deepch/RTSPtoWeb)
deckt die meisten davon ab.

[#104] Zugriffskontrolle pro Kamera (einen Reverse Proxy mit Authentifizierung
davorsetzen) · [#106] Aufzeichnung · [#119], [#215],
[#217] Schnappschüsse und Einzelbilder · [#150] Datei als Quelle ·
[#191] reiner RTP-Eingang · [#196] Push zu einem entfernten Server ·
[#209] Zwei-Wege-Audio · [#208] FPS · [#245] ion-SFU · [#203] Home Assistant.

## Kein Fehler dieses Projekts

| Issue | Antwort |
|---|---|
| [#99], [#87], [#112], [#173], [#241] | WebRTC braucht einen Pfad zwischen Browser und Server. Über das Internet oder hinter NAT STUN/TURN (`ice_servers`) verwenden, oder `webrtc_port` plus die öffentliche IP in `ice_candidates`. HTTP-Tunnel wie ngrok transportieren nur die Signalisierung |
| [#111], [#204] | Zugangsdaten gehören in die URL; Sonderzeichen prozentkodieren. Bosch-Kameras brauchen ihre RTSP-Tunnel-URL (`h26x=4`) |
| [#178] | der Hikvision-Pfad ist `/Streaming/Channels/101`, ohne `ISAPI` |
| [#200] | der Server hält keinen Puffer; die Verzögerung kommt vom GOP der Kamera (ein Viewer startet an einem Keyframe) und vom Netzwerk |
| [#239], [#221] | "VLC spielt es ab": VLC transkodiert, WebRTC nicht. Den Codec im Log oder die Antwort 415/502 prüfen |
| [#149], [#210], [#241] | Fragen, im README beantwortet |

[#71]: https://github.com/deepch/RTSPtoWebRTC/issues/71
[#73]: https://github.com/deepch/RTSPtoWebRTC/issues/73
[#77]: https://github.com/deepch/RTSPtoWebRTC/issues/77
[#80]: https://github.com/deepch/RTSPtoWebRTC/issues/80
[#83]: https://github.com/deepch/RTSPtoWebRTC/issues/83
[#85]: https://github.com/deepch/RTSPtoWebRTC/issues/85
[#86]: https://github.com/deepch/RTSPtoWebRTC/issues/86
[#87]: https://github.com/deepch/RTSPtoWebRTC/issues/87
[#89]: https://github.com/deepch/RTSPtoWebRTC/issues/89
[#91]: https://github.com/deepch/RTSPtoWebRTC/issues/91
[#99]: https://github.com/deepch/RTSPtoWebRTC/issues/99
[#101]: https://github.com/deepch/RTSPtoWebRTC/issues/101
[#103]: https://github.com/deepch/RTSPtoWebRTC/issues/103
[#104]: https://github.com/deepch/RTSPtoWebRTC/issues/104
[#106]: https://github.com/deepch/RTSPtoWebRTC/issues/106
[#109]: https://github.com/deepch/RTSPtoWebRTC/issues/109
[#110]: https://github.com/deepch/RTSPtoWebRTC/issues/110
[#111]: https://github.com/deepch/RTSPtoWebRTC/issues/111
[#112]: https://github.com/deepch/RTSPtoWebRTC/issues/112
[#113]: https://github.com/deepch/RTSPtoWebRTC/issues/113
[#114]: https://github.com/deepch/RTSPtoWebRTC/issues/114
[#115]: https://github.com/deepch/RTSPtoWebRTC/issues/115
[#116]: https://github.com/deepch/RTSPtoWebRTC/issues/116
[#118]: https://github.com/deepch/RTSPtoWebRTC/issues/118
[#119]: https://github.com/deepch/RTSPtoWebRTC/issues/119
[#120]: https://github.com/deepch/RTSPtoWebRTC/issues/120
[#123]: https://github.com/deepch/RTSPtoWebRTC/issues/123
[#126]: https://github.com/deepch/RTSPtoWebRTC/issues/126
[#128]: https://github.com/deepch/RTSPtoWebRTC/issues/128
[#130]: https://github.com/deepch/RTSPtoWebRTC/issues/130
[#134]: https://github.com/deepch/RTSPtoWebRTC/issues/134
[#136]: https://github.com/deepch/RTSPtoWebRTC/issues/136
[#139]: https://github.com/deepch/RTSPtoWebRTC/issues/139
[#142]: https://github.com/deepch/RTSPtoWebRTC/issues/142
[#143]: https://github.com/deepch/RTSPtoWebRTC/issues/143
[#146]: https://github.com/deepch/RTSPtoWebRTC/issues/146
[#149]: https://github.com/deepch/RTSPtoWebRTC/issues/149
[#150]: https://github.com/deepch/RTSPtoWebRTC/issues/150
[#157]: https://github.com/deepch/RTSPtoWebRTC/issues/157
[#160]: https://github.com/deepch/RTSPtoWebRTC/issues/160
[#162]: https://github.com/deepch/RTSPtoWebRTC/issues/162
[#163]: https://github.com/deepch/RTSPtoWebRTC/issues/163
[#164]: https://github.com/deepch/RTSPtoWebRTC/issues/164
[#168]: https://github.com/deepch/RTSPtoWebRTC/issues/168
[#170]: https://github.com/deepch/RTSPtoWebRTC/issues/170
[#172]: https://github.com/deepch/RTSPtoWebRTC/issues/172
[#173]: https://github.com/deepch/RTSPtoWebRTC/issues/173
[#174]: https://github.com/deepch/RTSPtoWebRTC/issues/174
[#176]: https://github.com/deepch/RTSPtoWebRTC/issues/176
[#178]: https://github.com/deepch/RTSPtoWebRTC/issues/178
[#179]: https://github.com/deepch/RTSPtoWebRTC/issues/179
[#180]: https://github.com/deepch/RTSPtoWebRTC/issues/180
[#182]: https://github.com/deepch/RTSPtoWebRTC/issues/182
[#189]: https://github.com/deepch/RTSPtoWebRTC/issues/189
[#190]: https://github.com/deepch/RTSPtoWebRTC/issues/190
[#191]: https://github.com/deepch/RTSPtoWebRTC/issues/191
[#192]: https://github.com/deepch/RTSPtoWebRTC/issues/192
[#194]: https://github.com/deepch/RTSPtoWebRTC/issues/194
[#195]: https://github.com/deepch/RTSPtoWebRTC/issues/195
[#196]: https://github.com/deepch/RTSPtoWebRTC/issues/196
[#200]: https://github.com/deepch/RTSPtoWebRTC/issues/200
[#202]: https://github.com/deepch/RTSPtoWebRTC/issues/202
[#203]: https://github.com/deepch/RTSPtoWebRTC/issues/203
[#204]: https://github.com/deepch/RTSPtoWebRTC/issues/204
[#207]: https://github.com/deepch/RTSPtoWebRTC/issues/207
[#208]: https://github.com/deepch/RTSPtoWebRTC/issues/208
[#209]: https://github.com/deepch/RTSPtoWebRTC/issues/209
[#210]: https://github.com/deepch/RTSPtoWebRTC/issues/210
[#215]: https://github.com/deepch/RTSPtoWebRTC/issues/215
[#216]: https://github.com/deepch/RTSPtoWebRTC/issues/216
[#217]: https://github.com/deepch/RTSPtoWebRTC/issues/217
[#219]: https://github.com/deepch/RTSPtoWebRTC/issues/219
[#221]: https://github.com/deepch/RTSPtoWebRTC/issues/221
[#223]: https://github.com/deepch/RTSPtoWebRTC/issues/223
[#224]: https://github.com/deepch/RTSPtoWebRTC/issues/224
[#227]: https://github.com/deepch/RTSPtoWebRTC/issues/227
[#229]: https://github.com/deepch/RTSPtoWebRTC/issues/229
[#234]: https://github.com/deepch/RTSPtoWebRTC/issues/234
[#238]: https://github.com/deepch/RTSPtoWebRTC/issues/238
[#239]: https://github.com/deepch/RTSPtoWebRTC/issues/239
[#241]: https://github.com/deepch/RTSPtoWebRTC/issues/241
[#245]: https://github.com/deepch/RTSPtoWebRTC/issues/245
[#246]: https://github.com/deepch/RTSPtoWebRTC/issues/246
[#249]: https://github.com/deepch/RTSPtoWebRTC/issues/249
