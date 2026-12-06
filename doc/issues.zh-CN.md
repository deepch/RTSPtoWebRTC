[English](issues.md) · **简体中文** · [Español](issues.es.md) · [Русский](issues.ru.md) · [Português (Brasil)](issues.pt-BR.md) · [日本語](issues.ja.md) · [Deutsch](issues.de.md)

# 未关闭的 issue 以及此版本的处理

重构时所有未关闭的 issue 都已完整阅读，下面列出此版本对每一个的处理：已在此修复
（附覆盖它的测试）、保持未关闭并说明原因，或者不属于本项目的 bug。有些报告混合
了多个问题，因此会出现在多个分组中。

## 已修复

| Issue | 问题 | 修复 | 测试 |
|---|---|---|---|
| [#85], [#120], [#179], [#221] | 摄像头未发送 SPS/PPS 时，`SPS()` 中出现 panic `index out of range` | 只有在 SPS 和 PPS 确实已知时，流才可播放；否则 API 返回 502 并说明原因，不再 panic。从不发送 SPS 的摄像头（#179）仍然无法播放：解码器需要它 | `TestReady`, `TestCodecsWaitForSPS` |
| [#160] | `concurrent map read and map write` | 所有流状态都由每个 hub 和每个流各自的一把锁保护 | 在 `-race` 下运行的 `TestConcurrentUse`, `TestStreamByURLConcurrent` |
| [#224] | `POST /stream` 在第一个错误之前出现空指针 | 错误始终以 JSON 返回，并带有摄像头给出的原因 | `TestStreamByURL` |
| [#91] | 浏览器离开后 goroutine 仍在运行 | muxer 出错会结束 viewer、关闭对端并取消订阅 | `TestForwardStopsOnMuxerError`, `TestEndToEndWebRTC` |
| [#249] | RTSP 应只在有人观看时打开 | `on_demand: true` 在最后一个 viewer 离开 20 秒后断开，下一个 viewer 到来时重新连接 | `TestOnDemandStartsWithViewerAndStopsWhenIdle` |
| [#136] | 配置文件路径固定 | `-config path` | `TestLoadConfigFromFile` |
| [#77], [#109] | TURN 凭据 | `ice_servers`、`ice_username`、`ice_credential` 由服务器使用，现在也由播放页面使用；以前播放器里硬编码了一个 STUN | `TestPages`, `TestReceiverEndpoint` |
| [#73], [#219] | Docker 中没有视频 | 多阶段 Dockerfile，`ice_candidates` 通告宿主机 IP，端口范围已写入文档；`--network host` 照常可用 | `TestReceiverEndpoint`（选项传到了 muxer） |
| [#142], [#174] | 流因 "No Video" 被断开 / 视频在 10–20 秒后停止 | 只要有任何数据包到达，源就被视为存活；旧代码在 20 秒内没有关键帧时就重连，这会杀掉长 GOP 和 "H.264+" 摄像头。viewer 超时同样基于任意数据包 | `TestLongGOPKeepsStreamAlive`, `TestSilentSourceReconnects` |
| [#227], [#234] | `WritePacket WebRTC Codec Not Supported` 刷屏日志并杀掉对端 | muxer 无法发送的轨道（H.265、AAC）的数据包会被跳过；没有可播放轨道的流返回 415 并附带清晰的消息 | `TestForwardSkipsUnsupportedTracks`, `TestCodecEndpoint` |
| [#146], [#180] | 负载高时画面发绿或卡住 | 落后的 viewer 会丢包并在下一个关键帧恢复，而不是解码破损的画面；它也不再拖慢其他 viewer。非常大的帧（#180，5520×2400）仍可能超出浏览器解码器的能力 | `TestSlowViewerResyncsOnKeyFrame` |
| [#182], [#172] | 应答为空时 `setRemoteDescription` 失败 | 服务器用状态码和文本返回错误，播放器会显示并重试；当 `ice_servers` 指向本地或不可达的 STUN 时，没有互联网的局域网也能工作 | `TestReceiverRejectsBadOffer`, `TestEndToEndWebRTC`（不可达的 STUN） |
| [#71] | 多个 viewer 时卡顿 | 分发从不阻塞：每个 viewer 有自己的队列。每个 WebRTC 对端仍各自加密一份副本，所以 CPU 占用随 viewer 数增长 | `TestAlwaysOnStreamStartsAndFansOut`, `TestEndToEndWebRTC`（两个客户端） |
| [#130], [#87], [#112], [#99] | 内存增长；从未连接上的对端 | 对端失败时释放 viewer，由 `POST /stream` 打开的流在空闲时被清除，从未连接上的对端由 vdk `webrtcv4` muxer 关闭（连接超时）并释放其 viewer | `TestEphemeralStreamIsRemovedWhenIdle`, `TestForwardStopsOnMuxerError`, `TestForwardStopsWhenPeerLeaves` |
| [#114], [#176], [#238], [#168], [#192], [#216] | `go run *.go` 失败：旧版 Go、gccgo、`-marm`、`noexec /tmp` | 只需 `go run .`/`go build`，要求 Go 1.25，不使用 cgo（`CGO_ENABLED=0`），先构建再运行二进制文件 | CI 构建 |
| [#110], [#115], [#223] | Windows、32 位 Windows | `build.cmd` 和 CI 构建 `windows/386` 和 `windows/amd64`。Windows 上的摄像头超时（#115）是防火墙导致的 | CI 交叉编译 |
| [#113], [#139], [#229] | 在我的页面中嵌入流 | HTTP API 已写入 README，播放器是一个 60 行的脚本，可直接复制 | `TestCodecEndpoint`, `TestReceiverEndpoint` |
| [#157] | Renovate 配置迁移 | `config:recommended`，更新后执行 `go mod tidy` | — |
| [#195] | 仅支持 UDP 的服务器返回 `461 Unsupported Transport` | vdk `format/rtsp` 先请求 RTP over TCP，收到 461 后改用 RTP over UDP | vdk `TestUDPAfter461` |
| [#116] | `Stream Exit Rtsp Disconnect` 没有原因 | 日志会说明摄像头会话结束的原因（EOF、超时、SETUP 状态、收不到 RTP over UDP） | `TestSilentSourceReconnects` |
| [#86] | 5 ms/10 ms 帧的 Opus 声音失真 | RTP 时间戳取自摄像头的包时间，而不是固定的 20 ms；音频不再经过 H.264 NAL 分割 | vdk `TestEndToEndTiming`, `TestAudioPassesThrough` |
| [#134], [#194], [#202] | H.265 摄像头 | H.265 发给支持它的浏览器（硬件解码的 Chrome/Edge、Safari）；其他浏览器只收到音频轨，没有音频时返回 415 | vdk `TestH265EndToEnd`, `TestH265NotOfferedIsSkipped` |
| [#182] | 无法关闭 STUN；ICE 收集要 10 秒 | 没有默认 STUN 服务器；收集时间有上限（1 秒），不可达的 STUN 不会拖慢应答 | vdk `TestAnswerDoesNotWaitForDeadSTUN` |
| [#162], [#163], [#170] | 局域网可用，互联网不行 | `webrtc_port` 让所有对端使用同一个 UDP 和 TCP 端口（UDP 被封时用 ICE-TCP）：只需转发这一个端口，并把公网 IP 填入 `ice_candidates` | `TestEndToEndSinglePort` |
| [#123] | 限制每路流的观看人数 | `max_viewers`；超出的观看者收到 429 | `TestMaxViewers` |
| [#164] | 一个页面显示多路流 | `/grid` 显示所有摄像头；`/stream/player/{name}?embed=1` 是用于 `<iframe>` 的纯播放器 | `TestPages` |
| [#103] | MPEG-TS over RTP（payload 33） | vdk `format/rtsp` 解复用传输流并播放其中的 H.264 视频；其中的其他轨道被丢弃 | vdk `TestMP2T` |
| — | `pion/dtls/v2` 安全公告 GO-2026-4479 | vdk `webrtcv4` 使用基于 `pion/dtls/v3` 的 `pion/webrtc/v4` | — |

## 保持未关闭：vdk 中缺少

这些需要修改 [vdk](https://github.com/deepch/vdk)，而本项目不修改 vdk。

| Issue | vdk 缺少什么 |
|---|---|
| [#126] | 关键帧仅通过 IDR NAL 单元识别；使用帧内刷新（I-slice，无 IDR）的流在浏览器中永远无法开始播放 |

## 保持未关闭：需要转码

服务器原样转发摄像头的数据包。浏览器的 WebRTC 可播放 H.264（也支持 VP8/VP9/AV1，
但摄像头不发送这些）以及 PCMA、PCMU 或 Opus。其他格式都需要解码器和编码器，在
Go 中只能借助 cgo 和 ffmpeg 实现。请调整摄像头设置，或在前面放置 ffmpeg/mediamtx。

[#80] MP3 音频 · [#101], [#190] AAC 音频 · [#89], [#128] 为不支持 H.264 的设备
提供 VP8/VP9 · 面向不支持 H.265 的浏览器的 H.265 · [#189], [#207] 更低分辨率 · [#83] ffmpeg
输出的 `yuv444p`（浏览器只解码 4:2:0；请使用 `-pix_fmt yuv420p`）· [#118] B 帧
导致卡顿（请使用 `-bf 0`）· [#143], [#246] H.264 解码器出错的设备（Android TV、
Exynos）。

## 保持未关闭：超出本项目范围的功能

本项目有意保持精简；[RTSPtoWeb](https://github.com/deepch/RTSPtoWeb) 涵盖了其中
大部分功能。

[#104] 按摄像头的访问控制（在前面放一个带认证的反向代理）· [#106] 录制 · [#119], [#215], [#217] 快照和帧 · [#150] 以文件作为源 ·
[#191] 纯 RTP 输入 · [#196] 推送到远程服务器 · [#209] 双向音频 · [#208] FPS ·
[#245] ion-SFU · [#203] Home Assistant。

## 不属于本项目的 bug

| Issue | 回答 |
|---|---|
| [#99], [#87], [#112], [#173], [#241] | WebRTC 需要浏览器和服务器之间的通路。在互联网上或 NAT 之后，请使用 STUN/TURN（`ice_servers`），或使用 `webrtc_port` 并把公网 IP 填入 `ice_candidates`。ngrok 之类的 HTTP 隧道只承载信令 |
| [#111], [#204] | 凭据放在 URL 中；特殊字符需要百分号编码。Bosch 摄像头需要使用其 RTSP 隧道 URL（`h26x=4`） |
| [#178] | Hikvision 的路径是 `/Streaming/Channels/101`，不带 `ISAPI` |
| [#200] | 服务器不保留缓冲；延迟来自摄像头的 GOP（viewer 从关键帧开始）和网络 |
| [#239], [#221] | "VLC 能播放"：VLC 会转码，WebRTC 不会。请查看日志中的编解码器或 415/502 应答 |
| [#149], [#210], [#241] | 问题类 issue，README 中已有解答 |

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
