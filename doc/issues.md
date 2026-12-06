**English** · [简体中文](issues.zh-CN.md) · [Español](issues.es.md) · [Русский](issues.ru.md) · [Português (Brasil)](issues.pt-BR.md) · [日本語](issues.ja.md) · [Deutsch](issues.de.md)

# Open issues and what this version does about them

Every issue open at the time of the refactoring, read in full, with what
this version does about it: fixed here (with the test that covers it), left
open with the reason, or not a bug in this project. Some reports mix several
problems and appear in more than one group.

## Fixed

| Issue | Problem | Fix | Test |
|---|---|---|---|
| [#85], [#120], [#179], [#221] | panic `index out of range` in `SPS()` when the camera did not send SPS/PPS | a stream is playable only when SPS and PPS are really known; otherwise the API answers 502 with the reason, no panic. A camera that never sends SPS (#179) still cannot be played: a decoder needs it | `TestReady`, `TestCodecsWaitForSPS` |
| [#160] | `concurrent map read and map write` | all stream state is behind one lock per hub and per stream | `TestConcurrentUse`, `TestStreamByURLConcurrent` under `-race` |
| [#224] | nil pointer in `POST /stream` before the first error | the error is always returned as JSON with the camera's reason | `TestStreamByURL` |
| [#91] | goroutines keep running after the browser leaves | a muxer error ends the viewer, closes the peer and unsubscribes | `TestForwardStopsOnMuxerError`, `TestEndToEndWebRTC` |
| [#249] | RTSP should be open only while somebody watches | `on_demand: true` disconnects 20 s after the last viewer leaves, and reconnects for the next one | `TestOnDemandStartsWithViewerAndStopsWhenIdle` |
| [#136] | config path is fixed | `-config path` | `TestLoadConfigFromFile` |
| [#77], [#109] | TURN credentials | `ice_servers`, `ice_username`, `ice_credential` are used by the server and now also by the player page; before, the player had a hard-coded STUN | `TestPages`, `TestReceiverEndpoint` |
| [#73], [#219] | no video from Docker | multi-stage Dockerfile, `ice_candidates` announces the host IP, port range documented; `--network host` works as before | `TestReceiverEndpoint` (options reach the muxer) |
| [#142], [#174] | stream dropped as "No Video" / video stops after 10–20 s | the source is alive while any packet arrives; the old code reconnected when no key frame came for 20 s, which killed long-GOP and "H.264+" cameras. The viewer timeout is also on any packet | `TestLongGOPKeepsStreamAlive`, `TestSilentSourceReconnects` |
| [#227], [#234] | `WritePacket WebRTC Codec Not Supported` floods the log and kills the peer | packets of tracks the muxer cannot send (H.265, AAC) are skipped; a stream with no playable track answers 415 with a clear message | `TestForwardSkipsUnsupportedTracks`, `TestCodecEndpoint` |
| [#146], [#180] | green or frozen picture under load | a viewer that falls behind drops packets and resumes at the next key frame instead of decoding a broken picture; it no longer slows other viewers. Very large frames (#180, 5520×2400) can still be too much for the browser decoder | `TestSlowViewerResyncsOnKeyFrame` |
| [#182], [#172] | `setRemoteDescription` fails on an empty answer | the server answers errors with a status code and text, the player shows them and retries; a LAN without internet works when `ice_servers` points to a local or unreachable STUN | `TestReceiverRejectsBadOffer`, `TestEndToEndWebRTC` (unreachable STUN) |
| [#71] | freezes with several viewers | fan-out never blocks: each viewer has its own queue. Each WebRTC peer still encrypts its own copy, so CPU grows with viewers | `TestAlwaysOnStreamStartsAndFansOut`, `TestEndToEndWebRTC` (two clients) |
| [#130], [#87], [#112], [#99] | memory grows; peers that never connect | viewers are released when the peer fails, streams opened by `POST /stream` are forgotten when idle, and a peer that never connects is closed by the vdk `webrtcv4` muxer (connect timeout) and releases its viewer | `TestEphemeralStreamIsRemovedWhenIdle`, `TestForwardStopsOnMuxerError`, `TestForwardStopsWhenPeerLeaves` |
| [#114], [#176], [#238], [#168], [#192], [#216] | `go run *.go` fails: old Go, gccgo, `-marm`, `noexec /tmp` | one `go run .`/`go build`, Go 1.25 required, no cgo (`CGO_ENABLED=0`), build then run the binary | CI builds |
| [#110], [#115], [#223] | Windows, 32-bit Windows | `build.cmd` and CI build `windows/386` and `windows/amd64`. A camera timeout on Windows (#115) is the firewall | CI cross-compile |
| [#113], [#139], [#229] | embed a stream in my page | HTTP API documented in the README, the player is a 60-line script to copy | `TestCodecEndpoint`, `TestReceiverEndpoint` |
| [#157] | Renovate config migration | `config:recommended`, `go mod tidy` after updates | — |
| [#195] | `461 Unsupported Transport` from UDP-only servers | vdk `format/rtsp` asks for RTP over TCP and switches to RTP over UDP on 461 | vdk `TestUDPAfter461` |
| [#116] | `Stream Exit Rtsp Disconnect` without a reason | the log says why the camera session ended (EOF, timeout, SETUP status, no RTP over UDP) | `TestSilentSourceReconnects` |
| [#86] | garbled Opus with 5 ms/10 ms frames | RTP timestamps come from the camera's packet times, not a fixed 20 ms; audio no longer goes through the H.264 NAL splitter | vdk `TestEndToEndTiming`, `TestAudioPassesThrough` |
| [#134], [#194], [#202] | H.265 cameras | H.265 goes to browsers that offer it (Chrome/Edge with hardware decoding, Safari); others get the audio track only, or 415 without audio | vdk `TestH265EndToEnd`, `TestH265NotOfferedIsSkipped` |
| [#182] | no way to turn STUN off; 10 s ICE gathering | no default STUN server; gathering is bounded (1 s), an unreachable STUN does not delay the answer | vdk `TestAnswerDoesNotWaitForDeadSTUN` |
| [#162], [#163], [#170] | works on the LAN, not over the internet | `webrtc_port` puts every peer on one UDP and TCP port (ICE-TCP where UDP is blocked): forward that one port and put the public IP in `ice_candidates` | `TestEndToEndSinglePort` |
| [#123] | limit viewers per stream | `max_viewers`; more viewers get 429 | `TestMaxViewers` |
| [#164] | several streams on one page | `/grid` shows every camera; `/stream/player/{name}?embed=1` is the bare player for an `<iframe>` | `TestPages` |
| [#103] | MPEG-TS over RTP (payload 33) | vdk `format/rtsp` demuxes the transport stream and plays its H.264 video; other tracks in it are dropped | vdk `TestMP2T` |
| — | `pion/dtls/v2` advisory GO-2026-4479 | vdk `webrtcv4` uses `pion/webrtc/v4` with `pion/dtls/v3` | — |

## Left open: missing in vdk

These need a change in [vdk](https://github.com/deepch/vdk), which this
project does not modify.

| Issue | What vdk is missing |
|---|---|
| [#126] | key frames are detected by IDR NAL units only; streams with intra refresh (I-slices, no IDR) never start in the browser |

## Left open: needs transcoding

The server forwards the camera's packets as is. Browsers' WebRTC plays H.264
(VP8/VP9/AV1 too, but cameras do not send them) with PCMA, PCMU or Opus.
Anything else needs a decoder and an encoder, in Go only with cgo and ffmpeg.
Use a camera setting or put ffmpeg/mediamtx in front.

[#80] MP3 audio · [#101], [#190] AAC audio · [#89], [#128] VP8/VP9 for
devices without H.264 · H.265 for browsers without it · [#189], [#207] lower
resolution · [#83] `yuv444p` from ffmpeg (browsers decode 4:2:0 only; use
`-pix_fmt yuv420p`) · [#118] stuttering with B-frames (use `-bf 0`) ·
[#143], [#246] devices whose H.264 decoder fails (Android TV, Exynos).

## Left open: features outside this project

Kept small on purpose; [RTSPtoWeb](https://github.com/deepch/RTSPtoWeb)
covers most of them.

[#104] per-camera access control (put a reverse proxy with auth in front) ·
[#106] recording · [#119], [#215], [#217] snapshots and
frames · [#150] file as a source · [#191] plain RTP input · [#196] push to a
remote server · [#209] two-way audio · [#208] FPS · [#245] ion-SFU ·
[#203] Home Assistant.

## Not a bug in this project

| Issue | Answer |
|---|---|
| [#99], [#87], [#112], [#173], [#241] | WebRTC needs a path between the browser and the server. Over the internet or behind NAT use STUN/TURN (`ice_servers`), or `webrtc_port` plus the public IP in `ice_candidates`. HTTP tunnels such as ngrok carry signalling only |
| [#111], [#204] | credentials go in the URL; percent-encode special characters. Bosch cameras need their RTSP tunnel URL (`h26x=4`) |
| [#178] | Hikvision path is `/Streaming/Channels/101`, without `ISAPI` |
| [#200] | the server keeps no buffer; delay comes from the camera's GOP (a viewer starts at a key frame) and the network |
| [#239], [#221] | "VLC plays it": VLC transcodes, WebRTC does not. Check the codec in the log or the 415/502 answer |
| [#149], [#210], [#241] | questions, answered in the README |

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
