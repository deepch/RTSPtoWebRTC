[English](issues.md) · [简体中文](issues.zh-CN.md) · [Español](issues.es.md) · [Русский](issues.ru.md) · [Português (Brasil)](issues.pt-BR.md) · **日本語** · [Deutsch](issues.de.md)

# 未解決の issue とこのバージョンでの対応

リファクタリング時点で未解決だったすべての issue を全文読み、このバージョンでの
対応をまとめました：ここで修正済み（それを検証するテスト付き）、理由を添えて
未解決のまま、またはこのプロジェクトのバグではない、のいずれかです。複数の問題が
混在している報告は、複数のグループに登場します。

## 修正済み

| Issue | 問題 | 修正内容 | テスト |
|---|---|---|---|
| [#85], [#120], [#179], [#221] | カメラが SPS/PPS を送らないと `SPS()` で panic `index out of range` | SPS と PPS が実際に判明したときだけストリームを再生可能とし、それ以外は API が理由付きで 502 を返す。panic はしない。SPS をまったく送らないカメラ（#179）は依然として再生できない：デコーダーに必要なため | `TestReady`, `TestCodecsWaitForSPS` |
| [#160] | `concurrent map read and map write` | ストリームの状態はすべて hub ごと・ストリームごとのロックで保護 | `-race` 下の `TestConcurrentUse`, `TestStreamByURLConcurrent` |
| [#224] | 最初のエラーの前に `POST /stream` で nil ポインタ | エラーは常にカメラ側の理由を含む JSON で返す | `TestStreamByURL` |
| [#91] | ブラウザが離れた後も goroutine が動き続ける | muxer のエラーで viewer を終了し、ピアを閉じて購読を解除する | `TestForwardStopsOnMuxerError`, `TestEndToEndWebRTC` |
| [#249] | RTSP は誰かが視聴している間だけ開いているべき | `on_demand: true` は最後の viewer が離れて 20 秒後に切断し、次の viewer のために再接続する | `TestOnDemandStartsWithViewerAndStopsWhenIdle` |
| [#136] | 設定ファイルのパスが固定 | `-config path` | `TestLoadConfigFromFile` |
| [#77], [#109] | TURN の認証情報 | `ice_servers`、`ice_username`、`ice_credential` をサーバーが使い、今はプレーヤーページも使う。以前はプレーヤーに STUN がハードコードされていた | `TestPages`, `TestReceiverEndpoint` |
| [#73], [#219] | Docker から映像が出ない | マルチステージ Dockerfile、`ice_candidates` でホストの IP を通知、ポート範囲をドキュメント化。`--network host` は従来どおり動作 | `TestReceiverEndpoint`（オプションが muxer に届く） |
| [#142], [#174] | "No Video" としてストリームが切られる／10〜20 秒で映像が止まる | 何らかのパケットが届いている限りソースは生存とみなす。旧コードは 20 秒間キーフレームが来ないと再接続しており、長い GOP や "H.264+" のカメラを落としていた。viewer のタイムアウトも任意のパケットで判定 | `TestLongGOPKeepsStreamAlive`, `TestSilentSourceReconnects` |
| [#227], [#234] | `WritePacket WebRTC Codec Not Supported` がログを埋め尽くしピアが落ちる | muxer が送れないトラック（H.265、AAC）のパケットはスキップ。再生可能なトラックがないストリームは明確なメッセージとともに 415 を返す | `TestForwardSkipsUnsupportedTracks`, `TestCodecEndpoint` |
| [#146], [#180] | 負荷時に映像が緑色になる・固まる | 遅れた viewer は壊れた映像をデコードせず、パケットを破棄して次のキーフレームから再開する。他の viewer を遅くすることもなくなった。非常に大きなフレーム（#180、5520×2400）はブラウザのデコーダーには依然として重すぎる場合がある | `TestSlowViewerResyncsOnKeyFrame` |
| [#182], [#172] | 空の応答で `setRemoteDescription` が失敗する | サーバーはエラーをステータスコードとテキストで返し、プレーヤーはそれを表示して再試行する。`ice_servers` がローカルまたは到達不能な STUN を指していれば、インターネットのない LAN でも動作する | `TestReceiverRejectsBadOffer`, `TestEndToEndWebRTC`（到達不能な STUN） |
| [#71] | 複数の viewer で固まる | 配信は決してブロックしない：viewer ごとに専用のキューがある。各 WebRTC ピアはそれぞれ自分のコピーを暗号化するので、CPU 使用量は viewer 数に比例して増える | `TestAlwaysOnStreamStartsAndFansOut`, `TestEndToEndWebRTC`（クライアント 2 つ） |
| [#130], [#87], [#112], [#99] | メモリが増え続ける；接続に至らないピア | ピアが失敗すると viewer を解放し、`POST /stream` で開いたストリームはアイドル時に破棄する。接続に至らないピアは vdk `webrtcv4` マクサーが閉じ（接続タイムアウト）、その viewer を解放する | `TestEphemeralStreamIsRemovedWhenIdle`, `TestForwardStopsOnMuxerError`, `TestForwardStopsWhenPeerLeaves` |
| [#114], [#176], [#238], [#168], [#192], [#216] | `go run *.go` が失敗する：古い Go、gccgo、`-marm`、`noexec /tmp` | `go run .`/`go build` ひとつで済み、Go 1.25 必須、cgo なし（`CGO_ENABLED=0`）、ビルドしてからバイナリを実行 | CI ビルド |
| [#110], [#115], [#223] | Windows、32 ビット Windows | `build.cmd` と CI で `windows/386` と `windows/amd64` をビルド。Windows でのカメラのタイムアウト（#115）はファイアウォールが原因 | CI クロスコンパイル |
| [#113], [#139], [#229] | 自分のページにストリームを埋め込みたい | HTTP API を README に記載。プレーヤーはコピーして使える 60 行のスクリプト | `TestCodecEndpoint`, `TestReceiverEndpoint` |
| [#157] | Renovate の設定移行 | `config:recommended`、更新後に `go mod tidy` | — |
| [#195] | UDP のみのサーバーが `461 Unsupported Transport` を返す | vdk `format/rtsp` は RTP over TCP を要求し、461 なら RTP over UDP に切り替える | vdk `TestUDPAfter461` |
| [#116] | 理由なしの `Stream Exit Rtsp Disconnect` | カメラセッションが終わった理由（EOF、タイムアウト、SETUP のステータス、RTP over UDP が来ない）をログに出す | `TestSilentSourceReconnects` |
| [#86] | 5 ms/10 ms フレームの Opus が乱れる | RTP タイムスタンプは固定の 20 ms ではなくカメラのパケット時刻から取る。音声はもう H.264 の NAL 分割を通らない | vdk `TestEndToEndTiming`, `TestAudioPassesThrough` |
| [#134], [#194], [#202] | H.265 カメラ | H.265 は対応を提示したブラウザ（ハードウェアデコードの Chrome/Edge、Safari）に送る。それ以外は音声トラックだけ、音声がなければ 415 | vdk `TestH265EndToEnd`, `TestH265NotOfferedIsSkipped` |
| [#182] | STUN を無効にできない；ICE 収集に 10 秒 | デフォルトの STUN サーバーはなし。収集は 1 秒で打ち切り、到達できない STUN が応答を遅らせない | vdk `TestAnswerDoesNotWaitForDeadSTUN` |
| [#162], [#163], [#170] | LAN では動くがインターネット越しでは動かない | `webrtc_port` で全ピアを 1 つの UDP・TCP ポートにまとめる（UDP が塞がれた環境では ICE-TCP）。そのポートだけを転送し、`ice_candidates` に公開 IP を入れる | `TestEndToEndSinglePort` |
| [#123] | ストリームごとの視聴者数制限 | `max_viewers`。超えた視聴者には 429 | `TestMaxViewers` |
| [#164] | 1 ページに複数のストリーム | `/grid` で全カメラを表示。`/stream/player/{name}?embed=1` は `<iframe>` 用の素のプレーヤー | `TestPages` |
| [#103] | MPEG-TS over RTP（ペイロード 33） | vdk `format/rtsp` がトランスポートストリームを分離し、H.264 映像を再生する。その中の他のトラックは捨てる | vdk `TestMP2T` |
| — | `pion/dtls/v2` のアドバイザリ GO-2026-4479 | vdk `webrtcv4` は `pion/dtls/v3` を使う `pion/webrtc/v4` を利用 | — |

## 未解決：vdk に不足

これらは [vdk](https://github.com/deepch/vdk) の変更が必要ですが、このプロジェクトは
vdk を変更しません。

| Issue | vdk に不足しているもの |
|---|---|
| [#126] | キーフレームは IDR NAL ユニットでのみ検出される。イントラリフレッシュ（I スライス、IDR なし）のストリームはブラウザで再生が始まらない |

## 未解決：トランスコードが必要

サーバーはカメラのパケットをそのまま転送します。ブラウザの WebRTC が再生できるのは
H.264（VP8/VP9/AV1 も可能だが、カメラはこれらを送らない）と PCMA、PCMU、Opus です。
それ以外はデコーダーとエンコーダーが必要で、Go では cgo と ffmpeg を使うしかありません。
カメラの設定を変えるか、前段に ffmpeg/mediamtx を置いてください。

[#80] MP3 音声 · [#101], [#190] AAC 音声 · [#89], [#128] H.264 非対応デバイス向けの
VP8/VP9 · H.265 非対応ブラウザ向けの H.265 · [#189], [#207] 低解像度化 · [#83] ffmpeg からの
`yuv444p`（ブラウザは 4:2:0 しかデコードできない。`-pix_fmt yuv420p` を使う）·
[#118] B フレームによるカクつき（`-bf 0` を使う）· [#143], [#246] H.264 デコーダーが
失敗するデバイス（Android TV、Exynos）。

## 未解決：このプロジェクトの範囲外の機能

意図的に小さく保っています。その多くは
[RTSPtoWeb](https://github.com/deepch/RTSPtoWeb) がカバーしています。

[#104] カメラごとのアクセス制御（前段に認証付きリバースプロキシを置く）·
[#106] 録画 · [#119], [#215], [#217] スナップショットと
フレーム · [#150] ファイルをソースにする · [#191] 素の RTP 入力 · [#196] リモート
サーバーへのプッシュ · [#209] 双方向音声 · [#208] FPS · [#245] ion-SFU ·
[#203] Home Assistant。

## このプロジェクトのバグではない

| Issue | 回答 |
|---|---|
| [#99], [#87], [#112], [#173], [#241] | WebRTC にはブラウザとサーバーの間の経路が必要。インターネット越しや NAT の内側では STUN/TURN（`ice_servers`）を使うか、`webrtc_port` と `ice_candidates` の公開 IP を使う。ngrok などの HTTP トンネルが運ぶのはシグナリングだけ |
| [#111], [#204] | 認証情報は URL に含める。特殊文字はパーセントエンコードする。Bosch のカメラは RTSP トンネル用 URL（`h26x=4`）が必要 |
| [#178] | Hikvision のパスは `/Streaming/Channels/101`。`ISAPI` は付けない |
| [#200] | サーバーはバッファを持たない。遅延はカメラの GOP（viewer はキーフレームから始まる）とネットワークによるもの |
| [#239], [#221] | 「VLC では再生できる」：VLC はトランスコードするが、WebRTC はしない。ログのコーデックか 415/502 の応答を確認する |
| [#149], [#210], [#241] | 質問。README で回答済み |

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
