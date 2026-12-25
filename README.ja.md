[English](README.md) · [简体中文](README.zh-CN.md) · [Español](README.es.md) · [Русский](README.ru.md) · [Português (Brasil)](README.pt-BR.md) · **日本語** · [Deutsch](README.de.md)

# RTSPtoWebRTC

RTSP カメラの映像を WebRTC でブラウザに表示します。小さな Go バイナリひとつで動き、
ffmpeg も GStreamer も不要で、トランスコードもしません。カメラの H.264/H.265 をそのまま
ブラウザへ送るため、遅延は 1 秒未満です。

> HLS、MSE、REST API やその他のプロトコルについては
> [RTSPtoWeb](https://github.com/deepch/RTSPtoWeb) を参照してください。

<p align="center">
  <img src="doc/img/desktop-player.jpg" alt="Player in a desktop browser" width="74%">
  &nbsp;
  <img src="doc/img/mobile-player.jpg" alt="Player on a phone" width="22%">
</p>

詳しいドキュメント（英語）：[ガイド](doc/guide.md) · [アーキテクチャ](doc/architecture.md) · [HTTP API](doc/api.md)

## クイックスタート

Go 1.25 以降が必要です（公式ツールチェーン。gccgo は不可）。

```bash
git clone https://github.com/deepch/RTSPtoWebRTC
cd RTSPtoWebRTC
# put your camera URL into config.json
go run .
```

<http://127.0.0.1:8083> を開きます。Web UI はバイナリに埋め込まれているので、
ビルドしたバイナリはどのディレクトリからでも実行できます。

```bash
CGO_ENABLED=0 go build -o rtsptowebrtc .
./rtsptowebrtc -config /etc/rtsptowebrtc.json
```

Docker:

```bash
docker build -t rtsptowebrtc .
docker run --network host -v $PWD/config.json:/app/config.json rtsptowebrtc
```

WebRTC のメディアは実行時に選ばれる UDP ポートを通るため、Docker では
`--network host` を使うか、`webrtc_port` で全 viewer を 1 つのポートにまとめて
公開し（`-p 8443:8443/udp -p 8443:8443/tcp`）、ホストの IP を `ice_candidates` に
設定してください。

## 仕組み

```
camera ──RTSP/TCP──▶ stream.Hub ──packets──▶ viewer ──WebRTC──▶ browser
                     one RTSP session        one per browser tab
                     per stream              (vdk webrtcv4 muxer, pion)
```

（ストリームごとに RTSP セッションが 1 つ、ブラウザのタブごとに viewer が 1 つ。）

1. プレーヤーページが `GET /stream/codec/{name}` でストリームのトラック構成を
   問い合わせます。これによりオンデマンドストリームが開始され、コーデック情報
   （H.264 の場合は SPS と PPS が判明するまで）を待ちます。
2. ブラウザは SDP offer を `POST /stream/receiver/{name}` に送ります。サーバーは
   応答を返し、ピアが接続されると viewer をストリームに登録して、WebRTC ピアへの
   パケットのコピーを開始します。
3. 常時接続ストリームの viewer は最新のキーフレームから始まる（ストリームは直近の
   GOP を保持する）ため、映像はすぐに表示されます。オンデマンドのストリームは次の
   キーフレームから始まります。遅れた viewer はパケットを
   破棄して次のキーフレームから再開するため、壊れた映像を表示することも、他の
   viewer を遅くすることもありません。
4. ブラウザが離れるとピアが閉じられ、viewer が解放されます。オンデマンド
   ストリームは viewer がいない状態が 20 秒続くとカメラから切断し、常時接続の
   ストリームは無期限に再接続します。

コードは 3 つのパッケージで構成されています。

| パッケージ | 役割 |
|---|---|
| `internal/config` | `config.json`：解析、デフォルト値、検証 |
| vdk `av/relay` | RTSP セッション（vdk `format/rtsp`）、再接続、viewer への配信（vdk `av/pubsub`） |
| `internal/server` | ページ、シグナリング API、CORS、パケット → vdk `webrtcv4` muxer |

`main.go` がこれらを結び付け、フラグとシャットダウンを処理します。

## 設定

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
      "url": "rtsp://user:password@192.168.1.10:554/Streaming/Channels/101",
      "on_demand": true,
      "disable_audio": false,
      "max_viewers": 0,
      "debug": false
    }
  }
}
```

| キー | 意味 |
|---|---|
| `http_port` | 待ち受けアドレス。`:8083` または `127.0.0.1:8083` |
| `base_path` | 全ページと API の HTTP ベースパス（既定値 `/`）. [Nginx · `/anyka/`](doc/guide.md#behind-a-reverse-proxy) |
| `ice_servers` | STUN/TURN の URL。サーバーが使用する**とともに**プレーヤーにも送られるので、TURN サーバーはここで設定するだけで済みます |
| `ice_username`, `ice_credential` | TURN の認証情報 |
| `ice_candidates` | 通知するパブリック IP（Docker bridge、クラウド VM、1:1 NAT） |
| `webrtc_port` | 全 viewer 共通の 1 つのポート、UDP と TCP（UDP を塞ぐネットワーク向けの ICE-TCP）。ルーターで転送する、または Docker で公開するのはこのポートだけ。範囲指定とは併用不可 |
| `webrtc_port_min`, `webrtc_port_max` | メディア用の UDP ポート範囲。両方指定するか両方省略し、min < max |
| `cross_origin_domains` | CORS で許可するオリジン。空の場合：任意のオリジン、認証情報なし |
| `url` | RTSP または RTSPS の URL。パスワード中の特殊文字はパーセントエンコードします（`@` → `%40`） |
| `on_demand` | 誰かが視聴している間だけカメラに接続する |
| `disable_audio` | 音声トラックを設定しない |
| `max_viewers` | 同時に視聴できるブラウザ数。0 で無制限、超えた分には 429 |
| `debug` | RTSP のやり取りをログに出力する |

未知のキーは起動時に報告されます。設定ファイルがない場合、サーバーはフラグで
起動します：`-listen :8083 -udp_min 50000 -udp_max 50100 -ice_server stun:...`。
`-config path` でファイルを指定します。

## HTTP API

| リクエスト | レスポンス |
|---|---|
| `GET /` | 最初のストリームのプレーヤーへリダイレクト |
| `GET /stream/player/{name}` | プレーヤーページ。`?embed=1` は `<iframe>` 用の素のプレーヤー |
| `GET /grid` | 全カメラを 1 ページに表示。`?streams=a,b` で選択 |
| `GET /stream/codec/{name}` | `[{"Type":"video"},{"Type":"audio"}]`。再生可能なトラックごとに 1 要素 |
| `POST /stream/receiver/{name}` フォーム `data` = base64 の SDP offer | base64 の SDP answer |
| `POST /stream` フォーム `url`, `sdp64` | 任意の RTSP URL に対して `{"tracks":["video"],"sdp64":"..."}` |

エラーはステータスコードとメッセージで返ります：404 未知のストリーム、
400 不正な offer、415 再生可能なトラックがない、502 カメラに接続できない
（カメラのエラー付き）。自分のページにストリームを埋め込むには、
`/stream/codec` のトラックごとに transceiver を 1 つ追加し、offer を
`/stream/receiver` に送り、応答を設定します。
[`web/static/js/app.js`](web/static/js/app.js) がその実装例です。

`POST /stream` はクライアントが送った任意の URL に接続します。信頼できない
ネットワークには公開しないでください。

## 制限事項

- **コーデック。** 映像：H.264、H.265。音声：PCMA（G.711 A-law）、PCMU（G.711
  µ-law）、Opus。AAC、MP3、MJPEG はトランスコードが必要なのでスキップされます。
  再生可能なトラックがないストリームは 415 を返します。カメラを H.264 と G.711 に
  切り替えるか、前段にトランスコーダー（mediamtx + ffmpeg）を置いてください。
- **MPEG-TS over RTP**（ペイロードタイプ 33）：H.264 映像を再生します。
  トランスポートストリーム内の他のトラック（AAC 音声など）は捨てます。
- **H.265 はブラウザの対応が必要。** Chrome/Edge（ハードウェアデコーダー）と
  Safari は WebRTC で H.265 を再生できます。Firefox はできず、音声だけ、
  音声がなければエラーになります。すべてのブラウザ向けには H.264 を使ってください。
- **H.264 プロファイル。** ブラウザがデコードできるのは 4:2:0 のみです。B フレーム
  なしでエンコードしてください（ffmpeg では
  `-profile:v baseline -bf 0 -pix_fmt yuv420p`）。
- **RTSP のトランスポート。** まず RTSP 接続（TCP）上の RTP を使います。
  `461 Unsupported Transport` を返すサーバーには RTP over UDP を使いますが、
  カメラからサーバーの UDP ポートに届く必要があります（同じ LAN か、間に NAT がない）。
- **ネットワーク。** WebRTC にはブラウザとサーバー間の UDP 経路が必要です。
  インターネット越し、NAT の内側、Docker 内では STUN、多くの場合 TURN、または
  ルーターで転送した `webrtc_port` と `ice_candidates` の公開 IP が必要です。

[doc/issues.ja.md](doc/issues.ja.md) には、未解決の GitHub issue すべてと、
このバージョンでの対応（[vdk](https://github.com/deepch/vdk) に不足しているものを
含む）をまとめています。

## 開発

```bash
go test -race -short ./...   # unit tests
go test -race ./...          # plus the WebRTC end-to-end tests
```

エンドツーエンドテストは本物の pion WebRTC クライアントをサーバーに対して
実行します。1 つの `webrtc_port` 経由（UDP と TCP）の場合も含みます。

## ライセンス

MIT。作者：[deepch](https://github.com/deepch)（ストリーミング）、
[vdalex25](https://github.com/vdalex25)（Web）。
