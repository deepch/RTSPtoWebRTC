[English](issues.md) · [简体中文](issues.zh-CN.md) · **Español** · [Русский](issues.ru.md) · [Português (Brasil)](issues.pt-BR.md) · [日本語](issues.ja.md) · [Deutsch](issues.de.md)

# Issues abiertas y lo que hace esta versión con ellas

Todas las issues abiertas en el momento de la refactorización, leídas por
completo, con lo que esta versión hace con cada una: corregida aquí (con la
prueba que la cubre), dejada abierta con el motivo, o no es un fallo de este
proyecto. Algunos informes mezclan varios problemas y aparecen en más de un
grupo.

## Corregidas

| Issue | Problema | Corrección | Prueba |
|---|---|---|---|
| [#85], [#120], [#179], [#221] | panic `index out of range` en `SPS()` cuando la cámara no enviaba SPS/PPS | un stream solo es reproducible cuando SPS y PPS se conocen de verdad; si no, la API responde 502 con el motivo, sin panic. Una cámara que nunca envía SPS (#179) sigue sin poder reproducirse: el decodificador lo necesita | `TestReady`, `TestCodecsWaitForSPS` |
| [#160] | `concurrent map read and map write` | todo el estado de los streams está protegido por un lock por hub y por stream | `TestConcurrentUse`, `TestStreamByURLConcurrent` con `-race` |
| [#224] | puntero nil en `POST /stream` antes del primer error | el error siempre se devuelve como JSON con el motivo de la cámara | `TestStreamByURL` |
| [#91] | las goroutines siguen corriendo después de que el navegador se va | un error del muxer termina el viewer, cierra el peer y cancela la suscripción | `TestForwardStopsOnMuxerError`, `TestEndToEndWebRTC` |
| [#249] | RTSP debería estar abierto solo mientras alguien mira | `on_demand: true` desconecta 20 s después de que se va el último viewer y vuelve a conectar para el siguiente | `TestOnDemandStartsWithViewerAndStopsWhenIdle` |
| [#136] | la ruta de la configuración es fija | `-config path` | `TestLoadConfigFromFile` |
| [#77], [#109] | credenciales TURN | `ice_servers`, `ice_username` e `ice_credential` los usa el servidor y ahora también la página del reproductor; antes, el reproductor tenía un STUN fijo en el código | `TestPages`, `TestReceiverEndpoint` |
| [#73], [#219] | sin vídeo desde Docker | Dockerfile multietapa, `ice_candidates` anuncia la IP del host, rango de puertos documentado; `--network host` funciona como antes | `TestReceiverEndpoint` (las opciones llegan al muxer) |
| [#142], [#174] | stream descartado por "No Video" / el vídeo se detiene a los 10–20 s | la fuente se considera viva mientras llegue cualquier paquete; el código anterior reconectaba si no llegaba un fotograma clave en 20 s, lo que mataba las cámaras con GOP largo y "H.264+". El timeout del viewer también cuenta cualquier paquete | `TestLongGOPKeepsStreamAlive`, `TestSilentSourceReconnects` |
| [#227], [#234] | `WritePacket WebRTC Codec Not Supported` inunda el log y mata el peer | los paquetes de pistas que el muxer no puede enviar (H.265, AAC) se omiten; un stream sin pista reproducible responde 415 con un mensaje claro | `TestForwardSkipsUnsupportedTracks`, `TestCodecEndpoint` |
| [#146], [#180] | imagen verde o congelada bajo carga | un viewer que se queda atrás descarta paquetes y se reanuda en el siguiente fotograma clave en lugar de decodificar una imagen rota; ya no ralentiza a otros viewers. Los fotogramas muy grandes (#180, 5520×2400) aún pueden ser demasiado para el decodificador del navegador | `TestSlowViewerResyncsOnKeyFrame` |
| [#182], [#172] | `setRemoteDescription` falla con una respuesta vacía | el servidor responde los errores con código de estado y texto, el reproductor los muestra y reintenta; una LAN sin Internet funciona cuando `ice_servers` apunta a un STUN local o inalcanzable | `TestReceiverRejectsBadOffer`, `TestEndToEndWebRTC` (STUN inalcanzable) |
| [#71] | congelaciones con varios viewers | el reparto nunca bloquea: cada viewer tiene su propia cola. Cada peer WebRTC sigue cifrando su propia copia, así que el uso de CPU crece con los viewers | `TestAlwaysOnStreamStartsAndFansOut`, `TestEndToEndWebRTC` (dos clientes) |
| [#130], [#87], [#112], [#99] | la memoria crece; peers que nunca conectan | los viewers se liberan cuando el peer falla, los streams abiertos con `POST /stream` se olvidan cuando quedan inactivos, y un peer que nunca conecta lo cierra el muxer vdk `webrtcv4` (timeout de conexión) y libera su viewer | `TestEphemeralStreamIsRemovedWhenIdle`, `TestForwardStopsOnMuxerError`, `TestForwardStopsWhenPeerLeaves` |
| [#114], [#176], [#238], [#168], [#192], [#216] | `go run *.go` falla: Go antiguo, gccgo, `-marm`, `noexec /tmp` | un único `go run .`/`go build`, Go 1.25 obligatorio, sin cgo (`CGO_ENABLED=0`), compilar y luego ejecutar el binario | compilaciones en CI |
| [#110], [#115], [#223] | Windows, Windows de 32 bits | `build.cmd` y la CI compilan `windows/386` y `windows/amd64`. Un timeout de la cámara en Windows (#115) es el firewall | compilación cruzada en CI |
| [#113], [#139], [#229] | incrustar un stream en mi página | API HTTP documentada en el README, el reproductor es un script de 60 líneas para copiar | `TestCodecEndpoint`, `TestReceiverEndpoint` |
| [#157] | migración de la configuración de Renovate | `config:recommended`, `go mod tidy` tras las actualizaciones | — |
| [#195] | `461 Unsupported Transport` de servidores solo UDP | vdk `format/rtsp` pide RTP sobre TCP y pasa a RTP sobre UDP ante un 461 | vdk `TestUDPAfter461` |
| [#116] | `Stream Exit Rtsp Disconnect` sin motivo | el log dice por qué terminó la sesión con la cámara (EOF, timeout, estado de SETUP, sin RTP sobre UDP) | `TestSilentSourceReconnects` |
| [#86] | Opus distorsionado con tramas de 5 ms/10 ms | las marcas de tiempo RTP salen de los tiempos de paquete de la cámara, no de 20 ms fijos; el audio ya no pasa por el separador de NAL de H.264 | vdk `TestEndToEndTiming`, `TestAudioPassesThrough` |
| [#134], [#194], [#202] | cámaras H.265 | el H.265 va a los navegadores que lo ofrecen (Chrome/Edge con decodificación por hardware, Safari); los demás reciben solo la pista de audio, o 415 sin audio | vdk `TestH265EndToEnd`, `TestH265NotOfferedIsSkipped` |
| [#182] | no se puede desactivar STUN; 10 s de recopilación ICE | sin servidor STUN por defecto; la recopilación está acotada (1 s), un STUN inalcanzable no retrasa la respuesta | vdk `TestAnswerDoesNotWaitForDeadSTUN` |
| [#162], [#163], [#170] | funciona en la LAN, no por Internet | `webrtc_port` pone todos los peers en un puerto UDP y TCP (ICE-TCP donde UDP está bloqueado): redirige ese único puerto y pon la IP pública en `ice_candidates` | `TestEndToEndSinglePort` |
| [#123] | limitar los viewers por stream | `max_viewers`; los viewers de más reciben 429 | `TestMaxViewers` |
| [#164] | varios streams en una página | `/grid` muestra todas las cámaras; `/stream/player/{name}?embed=1` es el reproductor desnudo para un `<iframe>` | `TestPages` |
| [#103] | MPEG-TS sobre RTP (payload 33) | vdk `format/rtsp` demultiplexa el transport stream y reproduce su vídeo H.264; las demás pistas se descartan | vdk `TestMP2T` |
| — | aviso GO-2026-4479 de `pion/dtls/v2` | vdk `webrtcv4` usa `pion/webrtc/v4` con `pion/dtls/v3` | — |

## Abiertas: falta en vdk

Necesitan un cambio en [vdk](https://github.com/deepch/vdk), que este proyecto
no modifica.

| Issue | Qué le falta a vdk |
|---|---|
| [#126] | los fotogramas clave se detectan solo por unidades NAL IDR; los streams con intra refresh (I-slices, sin IDR) nunca arrancan en el navegador |

## Abiertas: necesitan transcodificación

El servidor reenvía los paquetes de la cámara tal cual. El WebRTC de los
navegadores reproduce H.264 (también VP8/VP9/AV1, pero las cámaras no los
envían) con PCMA, PCMU u Opus. Cualquier otra cosa necesita un decodificador y
un codificador, en Go solo con cgo y ffmpeg. Usa un ajuste de la cámara o pon
ffmpeg/mediamtx delante.

[#80] audio MP3 · [#101], [#190] audio AAC · [#89], [#128] VP8/VP9 para
dispositivos sin H.264 · H.265 para navegadores sin H.265 · [#189], [#207] resolución más
baja · [#83] `yuv444p` desde ffmpeg (los navegadores solo decodifican 4:2:0;
usa `-pix_fmt yuv420p`) · [#118] tirones con B-frames (usa `-bf 0`) ·
[#143], [#246] dispositivos cuyo decodificador H.264 falla (Android TV, Exynos).

## Abiertas: funciones fuera de este proyecto

Se mantiene pequeño a propósito; [RTSPtoWeb](https://github.com/deepch/RTSPtoWeb)
cubre la mayoría.

[#104] control de acceso por cámara (pon delante un proxy inverso con
autenticación) · [#106] grabación · [#119], [#215],
[#217] capturas y fotogramas · [#150] archivo como fuente · [#191] entrada RTP
simple · [#196] enviar a un servidor remoto · [#209] audio bidireccional ·
[#208] FPS · [#245] ion-SFU · 
[#203] Home Assistant.

## No es un fallo de este proyecto

| Issue | Respuesta |
|---|---|
| [#99], [#87], [#112], [#173], [#241] | WebRTC necesita una ruta entre el navegador y el servidor. A través de Internet o detrás de NAT usa STUN/TURN (`ice_servers`), o `webrtc_port` más la IP pública en `ice_candidates`. Los túneles HTTP como ngrok solo transportan la señalización |
| [#111], [#204] | las credenciales van en la URL; codifica con porcentaje los caracteres especiales. Las cámaras Bosch necesitan su URL de túnel RTSP (`h26x=4`) |
| [#178] | la ruta de Hikvision es `/Streaming/Channels/101`, sin `ISAPI` |
| [#200] | el servidor no guarda búfer; el retardo viene del GOP de la cámara (un viewer empieza en un fotograma clave) y de la red |
| [#239], [#221] | "VLC lo reproduce": VLC transcodifica, WebRTC no. Comprueba el códec en el log o en la respuesta 415/502 |
| [#149], [#210], [#241] | preguntas, respondidas en el README |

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
