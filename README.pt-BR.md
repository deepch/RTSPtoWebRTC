[English](README.md) · [Русский](README.ru.md) · [简体中文](README.zh-CN.md) · [Español](README.es.md) · **Português (Brasil)** · [Deutsch](README.de.md) · [Français](README.fr.md) · [日本語](README.ja.md)

# RTSPtoWebRTC

[![Go 1.26.0](https://img.shields.io/badge/Go-1.26.0-007d9c)](go.mod) [![MIT](https://img.shields.io/badge/license-MIT-blue)](LICENSE)

[Guia](doc/guide.md) · [API](doc/api.md) · [Configuração](config.json) · [Compose](doc/compose.yaml) · [Compilação local](go.mod)

**Fluxo de mídia** · RTSP → WebRTC · H.264 / H.265 · G.711 / Opus

Compartilhe uma conexão com a câmera entre espectadores e incorpore o player na página.

Assista câmeras RTSP no navegador via WebRTC. Um único binário Go pequeno, sem
ffmpeg, sem GStreamer e sem transcodificação: o H.264/H.265 da câmera vai para o
navegador como está, com latência abaixo de um segundo.

> Para HLS, MSE, uma API REST e mais protocolos, veja
> [RTSPtoWeb](https://github.com/deepch/RTSPtoWeb).

<p align="center">
  <img src="doc/img/desktop-player.jpg" alt="Player in a desktop browser" width="74%">
  &nbsp;
  <img src="doc/img/mobile-player.jpg" alt="Player on a phone" width="22%">
</p>

Documentação completa (em inglês): [guia](doc/guide.md) · [arquitetura](doc/architecture.md) · [API HTTP](doc/api.md)

## Início rápido

Requer Go 1.26 ou mais recente (a toolchain oficial, não o gccgo).

```bash
git clone https://github.com/deepch/RTSPtoWebRTC
cd RTSPtoWebRTC
# put your camera URL into config.json
go run .
```

Abra <http://127.0.0.1:8083>. A interface web é embutida no binário, então um
binário compilado roda a partir de qualquer diretório:

```bash
CGO_ENABLED=0 go build -o rtsptowebrtc .
./rtsptowebrtc -config /etc/rtsptowebrtc.json
```

Docker:

```bash
docker build -t rtsptowebrtc .
docker run --network host -v $PWD/config.json:/app/config.json rtsptowebrtc
```

A mídia WebRTC trafega por portas UDP escolhidas em tempo de execução, então
com Docker use `--network host`, ou coloque todos os viewers em uma
única porta com `webrtc_port`, publique-a (`-p 8443:8443/udp -p 8443:8443/tcp`)
e coloque o IP do host em `ice_candidates`.

## Como funciona

```
camera ──RTSP/TCP──▶ stream.Hub ──packets──▶ viewer ──WebRTC──▶ browser
                     one RTSP session        one per browser tab
                     per stream              (vdk webrtcv4 muxer, pion)
```

(Uma sessão RTSP por stream; um viewer por aba do navegador.)

1. A página do player pede `GET /stream/codec/{name}` para saber quais trilhas
   o stream tem. Isso inicia um stream sob demanda e espera pelos codecs dele
   (para H.264, até que SPS e PPS sejam conhecidos).
2. O navegador envia sua oferta SDP para `POST /stream/receiver/{name}`. O
   servidor responde; quando o peer conecta, inscreve um viewer no stream e
   começa a copiar pacotes para o peer WebRTC.
3. Um viewer de um stream sempre ativo começa no quadro-chave mais recente (o
   stream guarda seu último GOP), então a imagem aparece na hora; um stream
   sob demanda começa no próximo quadro-chave. Um viewer que fica para trás
   perde pacotes e retoma no próximo quadro-chave, então nunca mostra uma
   imagem corrompida e nunca deixa os outros viewers mais lentos.
4. Quando o navegador sai, o peer é fechado e o viewer liberado. Um stream sob
   demanda se desconecta da câmera após 20 s sem viewers; um stream sempre
   ativo se reconecta indefinidamente.

O código tem três pacotes:

| Pacote | Função |
|---|---|
| `internal/config` | `config.json`: leitura, valores padrão, validação |
| vdk `av/relay` | sessões RTSP (vdk `format/rtsp`), reconexões, distribuição para os viewers (vdk `av/pubsub`) |
| `internal/server` | páginas, API de sinalização, CORS, pacotes → muxer vdk `webrtcv4` |

`main.go` liga tudo e cuida das flags e do encerramento.

## Configuração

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

| Chave | Significado |
|---|---|
| `http_port` | endereço de escuta, `:8083` ou `127.0.0.1:8083` |
| `base_path` | caminho HTTP das páginas e da API (padrão `/`). [Nginx · `/anyka/`](doc/guide.md#behind-a-reverse-proxy) |
| `ice_servers` | URLs STUN/TURN. São usadas pelo servidor **e** enviadas ao player, então um servidor TURN só precisa ser configurado aqui |
| `ice_username`, `ice_credential` | credenciais TURN |
| `ice_candidates` | IPs públicos a anunciar (bridge do Docker, VM na nuvem, NAT 1:1) |
| `webrtc_port` | uma porta para todos os viewers, UDP e TCP (ICE-TCP para redes que bloqueiam UDP). A única porta a redirecionar no roteador ou publicar no Docker. Não junto com a faixa |
| `webrtc_port_min`, `webrtc_port_max` | faixa de portas UDP para mídia; as duas ou nenhuma, min < max |
| `cross_origin_domains` | origens permitidas pelo CORS. Vazio: qualquer origem, sem credenciais |
| `url` | URL RTSP ou RTSPS. Codifique com porcentagem os caracteres especiais da senha (`@` → `%40`) |
| `on_demand` | conectar à câmera só enquanto alguém está assistindo |
| `disable_audio` | não configurar a trilha de áudio |
| `max_viewers` | navegadores assistindo ao mesmo tempo, 0 sem limite; os demais recebem 429 |
| `debug` | registrar no log o diálogo RTSP |

Chaves desconhecidas são informadas na inicialização. Sem arquivo de
configuração o servidor inicia com flags: `-listen :8083 -udp_min 50000
-udp_max 50100 -ice_server stun:...`. `-config path` escolhe o arquivo.

## API HTTP

| Requisição | Resposta |
|---|---|
| `GET /` | redireciona para o player do primeiro stream |
| `GET /stream/player/{name}` | página do player; `?embed=1` é o player puro para um `<iframe>` |
| `GET /grid` | todas as câmeras em uma página; `?streams=a,b` escolhe algumas |
| `GET /stream/codec/{name}` | `[{"Type":"video"},{"Type":"audio"}]`, uma entrada por trilha reproduzível |
| `POST /stream/receiver/{name}` formulário `data` = oferta SDP em base64 | resposta SDP em base64 |
| `POST /stream` formulário `url`, `sdp64` | `{"tracks":["video"],"sdp64":"..."}` para qualquer URL RTSP |

Erros voltam com um código de status e uma mensagem: 404 stream desconhecido,
400 oferta inválida, 415 nenhuma trilha reproduzível, 502 câmera inacessível
(com o erro da câmera). Para embutir um stream na sua própria página, adicione
um transceiver por trilha de `/stream/codec`, envie a oferta para
`/stream/receiver` e defina a resposta, como faz
[`web/static/js/app.js`](web/static/js/app.js).

`POST /stream` se conecta a qualquer URL que o cliente enviar. Não o exponha a
redes não confiáveis.

## Limitações

- **Codecs.** Vídeo: H.264, H.265. Áudio: PCMA (G.711 lei A), PCMU (G.711
  lei µ), Opus. AAC, MP3 e MJPEG precisam de transcodificação e são ignorados;
  um stream sem trilha reproduzível responde 415. Mude a câmera para H.264 e
  G.711, ou coloque um transcodificador (mediamtx + ffmpeg) na frente.
- **MPEG-TS sobre RTP** (tipo de payload 33): o vídeo H.264 é reproduzido;
  as outras trilhas do transport stream, como áudio AAC, são descartadas.
- **H.265 precisa de suporte do navegador.** Chrome/Edge (decodificador por
  hardware) e Safari reproduzem H.265 via WebRTC; o Firefox não, e recebe só
  o áudio, ou um erro se o stream não tiver áudio. Use H.264 para todos os
  navegadores.
- **Perfil H.264.** Navegadores decodificam apenas 4:2:0; codifique sem
  B-frames (`-profile:v baseline -bf 0 -pix_fmt yuv420p` no ffmpeg).
- **Transporte RTSP.** Primeiro RTP pela conexão RTSP (TCP); um servidor que
  responde `461 Unsupported Transport` recebe RTP sobre UDP, o que exige que
  a câmera alcance as portas UDP do servidor (mesma LAN ou sem NAT no meio).
- **Rede.** O WebRTC precisa de um caminho UDP entre o navegador e o servidor.
  Pela internet, atrás de NAT ou no Docker você precisa de STUN, muitas vezes
  TURN, ou de `webrtc_port` redirecionada no roteador mais o IP público em
  `ice_candidates`.

[doc/issues.pt-BR.md](doc/issues.pt-BR.md) lista todas as issues abertas no
GitHub e o que esta versão faz a respeito de cada uma, incluindo o que falta no
[vdk](https://github.com/deepch/vdk).

## Desenvolvimento

```bash
go test -race -short ./...   # unit tests
go test -race ./...          # plus the WebRTC end-to-end tests
```

Os testes de ponta a ponta rodam um cliente WebRTC real do pion contra o
servidor, também pela única `webrtc_port`, UDP e TCP.

## Licença

MIT. Autores: [deepch](https://github.com/deepch) (streaming),
[vdalex25](https://github.com/vdalex25) (web).

## Início local · Go 1.26.0+

Use uma fonte de teste própria. Guarde as credenciais fora do repositório. Execute um servidor por vez. Substitua o exemplo pela sua fonte antes de compartilhar o serviço.

```sh
git clone https://github.com/deepch/RTSPtoWebRTC.git
cd RTSPtoWebRTC
go run . -config config.json
```

### Configuração · [config.json](config.json)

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

Abra a página abaixo. Se não houver imagem, confira o primeiro quadro-chave, o codec e o firewall.

<http://127.0.0.1:8083/stream/player/H264_AAC> · [API](doc/api.md) `GET /stream/codec/H264_AAC`

Use H.264 com quadros-chave frequentes. Com WebRTC, verifique o ICE mesmo quando o HTTP funcionar.

### Docker Compose · Linux

Crie a imagem localmente. O exemplo do Compose usa a rede do host no Linux. Use uma rede privada.

```sh
docker compose -f doc/compose.yaml up --build
```

Dentro do contêiner, o endereço de loopback aponta para o próprio contêiner. Para uma fonte no host, use um endereço acessível em uma cópia privada da configuração.

Na rede bridge, defina estes campos em server e informe um endereço acessível do host em ice_candidates. `webrtc_port=8443`.

```sh
docker build -t rtsptowebrtc:local .
docker run --rm -p 8083:8083 -p 8443:8443/udp -p 8443:8443/tcp -v "$PWD/config.json:/app/config.json:ro" rtsptowebrtc:local
```

### Desenvolvimento

```sh
go test -short ./...
python3 .github/check_docs.py
```

Projetos relacionados · [RTSPtoWeb](https://github.com/deepch/RTSPtoWeb) · [RTSPtoWHEP](https://github.com/deepch/RTSPtoWHEP) · [vdk](https://github.com/deepch/vdk) · [MIT](LICENSE)
