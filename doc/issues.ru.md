[English](issues.md) · [简体中文](issues.zh-CN.md) · [Español](issues.es.md) · **Русский** · [Português (Brasil)](issues.pt-BR.md) · [日本語](issues.ja.md) · [Deutsch](issues.de.md)

# Открытые issues и что с ними делает эта версия

Все issues, открытые на момент рефакторинга, прочитаны полностью; для каждого
указано, что с ним делает эта версия: исправлено здесь (с тестом, который это
покрывает), оставлено открытым с причиной или не является ошибкой этого
проекта. Некоторые отчёты смешивают несколько проблем и попадают в несколько
групп.

## Исправлено

| Issue | Проблема | Исправление | Тест |
|---|---|---|---|
| [#85], [#120], [#179], [#221] | panic `index out of range` в `SPS()`, когда камера не прислала SPS/PPS | поток можно воспроизвести только тогда, когда SPS и PPS действительно известны; иначе API отвечает 502 с причиной, без паники. Камеру, которая вообще не присылает SPS (#179), по-прежнему нельзя воспроизвести: он нужен декодеру | `TestReady`, `TestCodecsWaitForSPS` |
| [#160] | `concurrent map read and map write` | всё состояние потоков защищено одной блокировкой на хаб и на поток | `TestConcurrentUse`, `TestStreamByURLConcurrent` под `-race` |
| [#224] | nil pointer в `POST /stream` до первой ошибки | ошибка всегда возвращается в JSON с причиной от камеры | `TestStreamByURL` |
| [#91] | горутины продолжают работать после ухода браузера | ошибка муксера завершает viewer, закрывает пир и отписывает его | `TestForwardStopsOnMuxerError`, `TestEndToEndWebRTC` |
| [#249] | RTSP должен быть открыт, только пока кто-то смотрит | `on_demand: true` отключается через 20 с после ухода последнего зрителя и подключается снова для следующего | `TestOnDemandStartsWithViewerAndStopsWhenIdle` |
| [#136] | путь к конфигу зашит | `-config path` | `TestLoadConfigFromFile` |
| [#77], [#109] | учётные данные TURN | `ice_servers`, `ice_username`, `ice_credential` использует сервер, а теперь и страница плеера; раньше в плеере был зашит STUN | `TestPages`, `TestReceiverEndpoint` |
| [#73], [#219] | нет видео из Docker | многоэтапный Dockerfile, `ice_candidates` анонсирует IP хоста, диапазон портов описан в документации; `--network host` работает как раньше | `TestReceiverEndpoint` (опции доходят до муксера) |
| [#142], [#174] | поток сбрасывается как "No Video" / видео останавливается через 10–20 с | источник считается живым, пока приходит любой пакет; старый код переподключался, если 20 с не было ключевого кадра, что убивало камеры с длинным GOP и "H.264+". Таймаут зрителя тоже считается по любому пакету | `TestLongGOPKeepsStreamAlive`, `TestSilentSourceReconnects` |
| [#227], [#234] | `WritePacket WebRTC Codec Not Supported` заваливает лог и убивает пир | пакеты дорожек, которые муксер не умеет отправлять (H.265, AAC), пропускаются; поток без воспроизводимой дорожки отвечает 415 с понятным сообщением | `TestForwardSkipsUnsupportedTracks`, `TestCodecEndpoint` |
| [#146], [#180] | зелёная или застывшая картинка под нагрузкой | отставший зритель отбрасывает пакеты и продолжает со следующего ключевого кадра вместо декодирования битой картинки; он больше не тормозит других зрителей. Очень большие кадры (#180, 5520×2400) всё ещё могут быть слишком тяжёлыми для декодера браузера | `TestSlowViewerResyncsOnKeyFrame` |
| [#182], [#172] | `setRemoteDescription` падает на пустом ответе | сервер отвечает на ошибки кодом состояния и текстом, плеер показывает их и повторяет попытку; локальная сеть без интернета работает, когда `ice_servers` указывает на локальный или недоступный STUN | `TestReceiverRejectsBadOffer`, `TestEndToEndWebRTC` (недоступный STUN) |
| [#71] | зависания при нескольких зрителях | раздача никогда не блокируется: у каждого зрителя своя очередь. Каждый WebRTC-пир по-прежнему шифрует свою копию, поэтому нагрузка на CPU растёт с числом зрителей | `TestAlwaysOnStreamStartsAndFansOut`, `TestEndToEndWebRTC` (два клиента) |
| [#130] | растёт память | зрители освобождаются при сбое пира, потоки, открытые через `POST /stream`, забываются при простое. Про пиры, которые так и не подключились, см. пробел vdk ниже | `TestEphemeralStreamIsRemovedWhenIdle`, `TestForwardStopsOnMuxerError` |
| [#114], [#176], [#238], [#168], [#192], [#216] | `go run *.go` не работает: старый Go, gccgo, `-marm`, `noexec /tmp` | один `go run .`/`go build`, требуется Go 1.25, без cgo (`CGO_ENABLED=0`), сначала собрать, потом запускать бинарник | сборки в CI |
| [#110], [#115], [#223] | Windows, 32-битная Windows | `build.cmd` и CI собирают `windows/386` и `windows/amd64`. Таймаут камеры в Windows (#115) — это файрвол | кросс-компиляция в CI |
| [#113], [#139], [#229] | встроить поток в свою страницу | HTTP API описан в README, плеер — скрипт на 60 строк, который можно скопировать | `TestCodecEndpoint`, `TestReceiverEndpoint` |
| [#157] | миграция конфигурации Renovate | `config:recommended`, `go mod tidy` после обновлений | — |

## Открыто: не хватает в vdk

Здесь нужно изменение в [vdk](https://github.com/deepch/vdk), который этот
проект не меняет.

| Issue | Чего не хватает в vdk |
|---|---|
| [#195] | `rtspv2` умеет только RTP поверх TCP (interleaved). Серверы, предлагающие только UDP, отвечают `461 Unsupported Transport` |
| [#116] | `rtspv2` сообщает `SignalStreamRTPStop` без причины; сервер переподключается через 1 с, но не может сказать, почему камера закрыла соединение |
| [#126] | ключевые кадры определяются только по NAL-единицам IDR; потоки с intra refresh (I-слайсы, без IDR) никогда не стартуют в браузере |
| [#86] | `rtspv2` задаёт каждому пакету Opus фиксированную длительность 20 мс, поэтому кадры по 5 и 10 мс звучат искажённо; полезная нагрузка G.711 проходит через разделитель NAL для H.264 (`SplitNALUs`), который может разрезать звук, случайно похожий на стартовый код |
| [#103] | в `rtspv2` нет MPEG-TS поверх RTP (payload 33). Паника из отчёта находится в старом `format/rtsp`, который здесь не используется |
| [#134], [#194], [#202] | в `webrtcv3` нет дорожки H.265. Браузеры на некоторых платформах уже декодируют H.265 через WebRTC, но муксер добавляет только H.264 |
| [#130], [#87], [#112], [#99] | муксер `webrtcv3` не отдаёт состояние ICE или канал "done". Пир, который так и не подключился, держит своего зрителя, пока поток не перестанет слать данные; сразу освобождается только отключившийся пир |
| [#182] | при пустом `ice_servers` муксер сам добавляет `stun.l.google.com` и ждёт сбора ICE 10 с. Отключить STUN нельзя |
| — | у `pion/dtls/v2` (через `pion/webrtc/v3` в vdk) есть уязвимость GO-2026-4479; исправление есть только в `pion/dtls/v3`, для чего vdk нужен `pion/webrtc/v4` |

## Открыто: нужно перекодирование

Сервер пересылает пакеты камеры как есть. WebRTC в браузерах воспроизводит
H.264 (а также VP8/VP9/AV1, но камеры их не присылают) с PCMA, PCMU или Opus.
Всё остальное требует декодера и кодера, а в Go это возможно только с cgo и
ffmpeg. Поменяйте настройку камеры или поставьте перед сервером
ffmpeg/mediamtx.

[#80] звук MP3 · [#101], [#190] звук AAC · [#89], [#128] VP8/VP9 для
устройств без H.264 · [#134], [#194] H.265 · [#189], [#207] меньшее
разрешение · [#83] `yuv444p` из ffmpeg (браузеры декодируют только 4:2:0;
используйте `-pix_fmt yuv420p`) · [#118] рывки с B-кадрами (используйте
`-bf 0`) · [#143], [#246] устройства, у которых сбоит декодер H.264
(Android TV, Exynos).

## Открыто: функции вне рамок этого проекта

Проект намеренно остаётся небольшим; большую часть этого умеет
[RTSPtoWeb](https://github.com/deepch/RTSPtoWeb).

[#104] доступ по камерам (поставьте перед сервером обратный прокси с
авторизацией) · [#123] ограничение числа зрителей · [#106] запись · [#119],
[#215], [#217] снимки и кадры · [#150] файл как источник · [#191] вход
«голого» RTP · [#196] отправка на удалённый сервер · [#209] двусторонний звук ·
[#208] FPS · [#245] ion-SFU · [#164] несколько потоков на одной странице ·
[#203] Home Assistant.

## Не ошибка этого проекта

| Issue | Ответ |
|---|---|
| [#99], [#87], [#112], [#162], [#163], [#170], [#173], [#241] | WebRTC нужен UDP-путь. Через интернет или за NAT используйте STUN/TURN (`ice_servers`) или `ice_candidates` с открытым диапазоном `webrtc_port_min`–`max`. HTTP-туннели вроде ngrok передают только сигнализацию |
| [#111], [#204] | учётные данные указываются в URL; спецсимволы кодируйте процентами. Камерам Bosch нужен их URL RTSP-туннеля (`h26x=4`) |
| [#178] | путь у Hikvision — `/Streaming/Channels/101`, без `ISAPI` |
| [#200] | сервер не держит буфер; задержка складывается из GOP камеры (зритель начинает с ключевого кадра) и сети |
| [#239], [#221] | «В VLC работает»: VLC перекодирует, WebRTC — нет. Проверьте кодек в логе или ответ 415/502 |
| [#149], [#210], [#241] | вопросы, ответы есть в README |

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
