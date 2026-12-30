[English](README.md) · [Русский](README.ru.md) · **简体中文** · [Español](README.es.md) · [Português (Brasil)](README.pt-BR.md) · [Deutsch](README.de.md) · [Français](README.fr.md) · [日本語](README.ja.md)

# RTSPtoWebRTC

[![Go 1.26.0](https://img.shields.io/badge/Go-1.26.0-007d9c)](go.mod) [![MIT](https://img.shields.io/badge/license-MIT-blue)](LICENSE)

[指南](doc/guide.md) · [API](doc/api.md) · [配置](config.json) · [Compose](doc/compose.yaml) · [源码构建](go.mod)

**媒体路径** · RTSP → WebRTC · H.264 / H.265 · G.711 / Opus

多个观众共用一个摄像头连接，可将播放器嵌入网页。

通过 WebRTC 在浏览器中观看 RTSP 摄像头。一个小巧的 Go 二进制文件，无需 ffmpeg，
无需 GStreamer，不做转码：摄像头的 H.264/H.265 原样送到浏览器，延迟低于一秒。

> 如需 HLS、MSE、REST API 和更多协议，请参阅
> [RTSPtoWeb](https://github.com/deepch/RTSPtoWeb)。

<p align="center">
  <img src="doc/img/desktop-player.jpg" alt="Player in a desktop browser" width="74%">
  &nbsp;
  <img src="doc/img/mobile-player.jpg" alt="Player on a phone" width="22%">
</p>

完整文档（英文）：[使用指南](doc/guide.md) · [架构](doc/architecture.md) · [HTTP API](doc/api.md)

## 快速开始

需要 Go 1.26 或更新版本（官方工具链，不是 gccgo）。

```bash
git clone https://github.com/deepch/RTSPtoWebRTC
cd RTSPtoWebRTC
# put your camera URL into config.json
go run .
```

打开 <http://127.0.0.1:8083>。网页界面已嵌入二进制文件，因此构建好的二进制文件
可以在任意目录下运行：

```bash
CGO_ENABLED=0 go build -o rtsptowebrtc .
./rtsptowebrtc -config /etc/rtsptowebrtc.json
```

Docker：

```bash
docker build -t rtsptowebrtc .
docker run --network host -v $PWD/config.json:/app/config.json rtsptowebrtc
```

WebRTC 媒体通过运行时选定的 UDP 端口传输，因此在 Docker 中请使用
`--network host`，或者用 `webrtc_port` 让所有 viewer 共用一个端口，
将其发布出去（`-p 8443:8443/udp -p 8443:8443/tcp`），并把宿主机的 IP 填入
`ice_candidates`。

## 工作原理

```
camera ──RTSP/TCP──▶ stream.Hub ──packets──▶ viewer ──WebRTC──▶ browser
                     one RTSP session        one per browser tab
                     per stream              (vdk webrtcv4 muxer, pion)
```

（每个流一个 RTSP 会话；每个浏览器标签页一个 viewer。）

1. 播放页面请求 `GET /stream/codec/{name}`，询问该流有哪些轨道。这会启动按需
   流并等待其编解码器信息（对于 H.264，等到 SPS 和 PPS 已知）。
2. 浏览器把 SDP offer 发送到 `POST /stream/receiver/{name}`。服务器返回应答；
   对端连接后，为该流订阅一个 viewer，并开始把数据包复制到 WebRTC 对端。
3. 常开流的 viewer 从最新的关键帧开始（流会保留最近一个 GOP），因此画面立即
   出现；按需流从下一个关键帧开始。落后的 viewer 会丢包并在下一个关键帧
   处恢复，因此它永远不会显示破损的画面，也不会拖慢其他 viewer。
4. 浏览器离开后，对端被关闭，viewer 被释放。按需流在 20 秒内没有任何 viewer
   时断开与摄像头的连接；常开流会无限重连。

代码分为三个包：

| 包 | 职责 |
|---|---|
| `internal/config` | `config.json`：解析、默认值、校验 |
| vdk `av/relay` | RTSP 会话（vdk `format/rtsp`）、重连、向 viewer 分发（vdk `av/pubsub`） |
| `internal/server` | 页面、信令 API、CORS、数据包 → vdk `webrtcv4` muxer |

`main.go` 把它们连接在一起，并处理命令行参数和关闭流程。

## 配置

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

| 键 | 含义 |
|---|---|
| `http_port` | 监听地址，`:8083` 或 `127.0.0.1:8083` |
| `base_path` | 页面和 API 的 HTTP 基础路径（默认 `/`）. [Nginx · `/anyka/`](doc/guide.md#behind-a-reverse-proxy) |
| `ice_servers` | STUN/TURN URL。服务器会使用它们，**并且**会发送给播放器，因此 TURN 服务器只需在这里设置 |
| `ice_username`, `ice_credential` | TURN 凭据 |
| `ice_candidates` | 要通告的公网 IP（Docker bridge、云虚拟机、1:1 NAT） |
| `webrtc_port` | 所有 viewer 共用的一个端口，UDP 和 TCP（为封锁 UDP 的网络提供 ICE-TCP）。路由器上转发或 Docker 发布的只有这一个端口。不能与端口范围同时使用 |
| `webrtc_port_min`, `webrtc_port_max` | 媒体使用的 UDP 端口范围，要么都设置要么都不设置，且 min < max |
| `cross_origin_domains` | CORS 允许的来源。为空：允许任意来源，但不带凭据 |
| `url` | RTSP 或 RTSPS URL。密码中的特殊字符需要百分号编码（`@` → `%40`） |
| `on_demand` | 仅在有人观看时连接摄像头 |
| `disable_audio` | 不建立音频轨道 |
| `max_viewers` | 同时观看的浏览器数，0 表示不限；超出的收到 429 |
| `debug` | 记录 RTSP 对话日志 |

未知的键会在启动时报告。没有配置文件时，服务器使用命令行参数启动：
`-listen :8083 -udp_min 50000 -udp_max 50100 -ice_server stun:...`。
`-config path` 用于指定配置文件。

## HTTP API

| 请求 | 应答 |
|---|---|
| `GET /` | 重定向到第一个流的播放页面 |
| `GET /stream/player/{name}` | 播放页面；`?embed=1` 是用于 `<iframe>` 的纯播放器 |
| `GET /grid` | 在一个页面上显示所有摄像头；`?streams=a,b` 选择其中几个 |
| `GET /stream/codec/{name}` | `[{"Type":"video"},{"Type":"audio"}]`，每个可播放轨道一项 |
| `POST /stream/receiver/{name}` 表单 `data` = base64 编码的 SDP offer | base64 编码的 SDP answer |
| `POST /stream` 表单 `url`, `sdp64` | 对任意 RTSP URL 返回 `{"tracks":["video"],"sdp64":"..."}` |

错误会带状态码和消息返回：404 未知的流，400 无效的 offer，415 没有可播放的
轨道，502 无法连接摄像头（附带摄像头的错误）。要在自己的页面中嵌入流，请按
`/stream/codec` 返回的每个轨道添加一个 transceiver，把 offer 发送到
`/stream/receiver` 并设置应答，就像
[`web/static/js/app.js`](web/static/js/app.js) 所做的那样。

`POST /stream` 会连接客户端发送的任何 URL。不要把它暴露给不受信任的网络。

## 限制

- **编解码器。** 视频：H.264、H.265。音频：PCMA（G.711 A-law）、PCMU（G.711
  µ-law）、Opus。AAC、MP3、MJPEG 需要转码，会被跳过；没有可播放轨道的流返回
  415。请把摄像头切换到 H.264 和 G.711，或在前面加一个转码器（mediamtx + ffmpeg）。
- **MPEG-TS over RTP**（payload 类型 33）：播放其中的 H.264 视频；传输流中的
  其他轨道（例如 AAC 音频）会被丢弃。
- **H.265 需要浏览器支持。** Chrome/Edge（硬件解码器）和 Safari 可以通过 WebRTC
  播放 H.265；Firefox 不行，只能收到音频，流中没有音频时则报错。要兼容所有浏览器
  请使用 H.264。
- **H.264 profile。** 浏览器只解码 4:2:0；编码时不要使用 B 帧
  （ffmpeg 中使用 `-profile:v baseline -bf 0 -pix_fmt yuv420p`）。
- **RTSP 传输。** 首先通过 RTSP 连接（TCP）传输 RTP；返回
  `461 Unsupported Transport` 的服务器改用 RTP over UDP，这要求摄像头能访问
  服务器的 UDP 端口（同一局域网或中间没有 NAT）。
- **网络。** WebRTC 需要浏览器与服务器之间有 UDP 通路。在互联网上、NAT 之后
  或 Docker 中，你需要 STUN，通常还需要 TURN，或者在路由器上转发 `webrtc_port`
  并把公网 IP 填入 `ice_candidates`。

[doc/issues.zh-CN.md](doc/issues.zh-CN.md) 列出了所有未关闭的 GitHub issue，
以及此版本对它们的处理，包括 [vdk](https://github.com/deepch/vdk) 中缺少的功能。

## 开发

```bash
go test -race -short ./...   # unit tests
go test -race ./...          # plus the WebRTC end-to-end tests
```

端到端测试使用真实的 pion WebRTC 客户端访问服务器，也包括通过单个
`webrtc_port`（UDP 和 TCP）的情况。

## 许可证

MIT。作者：[deepch](https://github.com/deepch)（流媒体），
[vdalex25](https://github.com/vdalex25)（网页）。

## 本地运行 · Go 1.26.0+

请使用自己的测试源。将凭据保存在仓库之外，每次只启动一个服务器。 共享服务前请改用自己的媒体源地址。

```sh
git clone https://github.com/deepch/RTSPtoWebRTC.git
cd RTSPtoWebRTC
go run . -config config.json
```

### 配置 · [config.json](config.json)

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

打开下方页面。若没有画面，请检查首个关键帧、编解码器支持和防火墙规则。

<http://127.0.0.1:8083/stream/player/H264_AAC> · [API](doc/api.md) `GET /stream/codec/H264_AAC`

使用关键帧间隔较短的 H.264。使用 WebRTC 时，即使 HTTP 正常也要检查 ICE 连接。

### Docker Compose · Linux

在本地构建镜像。Compose 示例使用 Linux 主机网络，请在私有网络中运行。

```sh
docker compose -f doc/compose.yaml up --build
```

容器中的回环地址指向容器自身。若媒体源在宿主机，请在私有配置副本中使用可达的地址。

使用桥接网络时，在 server 下设置以下字段，并在 ice_candidates 中填写可达的宿主机地址。 `webrtc_port=8443`.

```sh
docker build -t rtsptowebrtc:local .
docker run --rm -p 8083:8083 -p 8443:8443/udp -p 8443:8443/tcp -v "$PWD/config.json:/app/config.json:ro" rtsptowebrtc:local
```

### 开发

```sh
go test -short ./...
python3 .github/check_docs.py
```

相关项目 · [RTSPtoWeb](https://github.com/deepch/RTSPtoWeb) · [RTSPtoWHEP](https://github.com/deepch/RTSPtoWHEP) · [vdk](https://github.com/deepch/vdk) · [MIT](LICENSE)
