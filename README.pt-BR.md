[English](README.md) · [简体中文](README.zh-CN.md) · [Español](README.es.md) · [Русский](README.ru.md) · **Português (Brasil)** · [日本語](README.ja.md) · [Deutsch](README.de.md)

# RTSPtoWebRTC

Assista câmeras RTSP no navegador via WebRTC. Um único binário Go pequeno, sem
ffmpeg, sem GStreamer e sem transcodificação: o H.264 da câmera vai para o
navegador como está, com latência abaixo de um segundo.

> Para HLS, MSE, uma API REST e mais protocolos, veja
> [RTSPtoWeb](https://github.com/deepch/RTSPtoWeb).

![player](doc/demo4.png)

## Início rápido

Requer Go 1.25 ou mais recente (a toolchain oficial, não o gccgo).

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
com Docker use `--network host`, ou fixe a faixa com
`webrtc_port_min`/`webrtc_port_max`, publique-a
(`-p 50000-50100:50000-50100/udp`) e coloque o IP do host em `ice_candidates`.

## Como funciona

```
camera ──RTSP/TCP──▶ stream.Hub ──packets──▶ viewer ──WebRTC──▶ browser
                     one RTSP session        one per browser tab
                     per stream              (vdk webrtcv3 muxer, pion)
```

(Uma sessão RTSP por stream; um viewer por aba do navegador.)

1. A página do player pede `GET /stream/codec/{name}` para saber quais trilhas
   o stream tem. Isso inicia um stream sob demanda e espera pelos codecs dele
   (para H.264, até que SPS e PPS sejam conhecidos).
2. O navegador envia sua oferta SDP para `POST /stream/receiver/{name}`. O
   servidor responde, inscreve um viewer no stream e começa a copiar pacotes
   para o peer WebRTC.
3. Um novo viewer começa no próximo quadro-chave. Um viewer que fica para trás
   perde pacotes e retoma no próximo quadro-chave, então nunca mostra uma
   imagem corrompida e nunca deixa os outros viewers mais lentos.
4. Quando o navegador sai, o peer é fechado e o viewer liberado. Um stream sob
   demanda se desconecta da câmera após 20 s sem viewers; um stream sempre
   ativo se reconecta indefinidamente.

O código tem três pacotes:

| Pacote | Função |
|---|---|
| `internal/config` | `config.json`: leitura, valores padrão, validação |
| `internal/stream` | sessões RTSP (vdk `rtspv2`), reconexões, distribuição para os viewers |
| `internal/server` | páginas, API de sinalização, CORS, pacotes → muxer vdk `webrtcv3` |

`main.go` liga tudo e cuida das flags e do encerramento.

## Configuração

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

| Chave | Significado |
|---|---|
| `http_port` | endereço de escuta, `:8083` ou `127.0.0.1:8083` |
| `ice_servers` | URLs STUN/TURN. São usadas pelo servidor **e** enviadas ao player, então um servidor TURN só precisa ser configurado aqui |
| `ice_username`, `ice_credential` | credenciais TURN |
| `ice_candidates` | IPs públicos a anunciar (bridge do Docker, VM na nuvem, NAT 1:1) |
| `webrtc_port_min`, `webrtc_port_max` | faixa de portas UDP para mídia; as duas ou nenhuma, min < max |
| `cross_origin_domains` | origens permitidas pelo CORS. Vazio: qualquer origem, sem credenciais |
| `url` | URL RTSP ou RTSPS. Codifique com porcentagem os caracteres especiais da senha (`@` → `%40`) |
| `on_demand` | conectar à câmera só enquanto alguém está assistindo |
| `disable_audio` | não configurar a trilha de áudio |
| `debug` | registrar no log o diálogo RTSP |

Chaves desconhecidas são informadas na inicialização. Sem arquivo de
configuração o servidor inicia com flags: `-listen :8083 -udp_min 50000
-udp_max 50100 -ice_server stun:...`. `-config path` escolhe o arquivo.

## API HTTP

| Requisição | Resposta |
|---|---|
| `GET /` | redireciona para o player do primeiro stream |
| `GET /stream/player/{name}` | página do player |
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

- **Codecs.** Vídeo: H.264. Áudio: PCMA (G.711 lei A), PCMU (G.711 lei µ),
  Opus. H.265, AAC, MP3 e MJPEG precisam de transcodificação e são ignorados;
  um stream sem trilha reproduzível responde 415. Mude a câmera para H.264 e
  G.711, ou coloque um transcodificador (mediamtx + ffmpeg) na frente.
- **Perfil H.264.** Navegadores decodificam apenas 4:2:0; codifique sem
  B-frames (`-profile:v baseline -bf 0 -pix_fmt yuv420p` no ffmpeg).
- **RTSP apenas sobre TCP.** Servidores que oferecem só UDP respondem
  `461 Unsupported Transport`.
- **Rede.** O WebRTC precisa de um caminho UDP entre o navegador e o servidor.
  Pela internet, atrás de NAT ou no Docker você precisa de STUN, muitas vezes
  TURN, ou de `ice_candidates` com uma faixa de portas aberta.

[doc/issues.pt-BR.md](doc/issues.pt-BR.md) lista todas as issues abertas no
GitHub e o que esta versão faz a respeito de cada uma, incluindo o que falta no
[vdk](https://github.com/deepch/vdk).

## Desenvolvimento

```bash
go test -race -short ./...   # unit tests
go test ./...                # plus the WebRTC end-to-end test
```

O teste de ponta a ponta roda um cliente WebRTC real do pion contra o
servidor; ele fica fora do `-race` porque o muxer do vdk tem suas próprias
condições de corrida.

## Licença

MIT. Autores: [deepch](https://github.com/deepch) (streaming),
[vdalex25](https://github.com/vdalex25) (web).
