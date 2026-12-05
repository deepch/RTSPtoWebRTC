[English](issues.md) · [简体中文](issues.zh-CN.md) · [Español](issues.es.md) · [Русский](issues.ru.md) · **Português (Brasil)** · [日本語](issues.ja.md) · [Deutsch](issues.de.md)

# Issues abertas e o que esta versão faz a respeito

Todas as issues abertas no momento da refatoração, lidas por inteiro, com o
que esta versão faz a respeito de cada uma: corrigida aqui (com o teste que a
cobre), mantida aberta com o motivo, ou não é um bug deste projeto. Alguns
relatos misturam vários problemas e aparecem em mais de um grupo.

## Corrigidas

| Issue | Problema | Correção | Teste |
|---|---|---|---|
| [#85], [#120], [#179], [#221] | panic `index out of range` em `SPS()` quando a câmera não enviava SPS/PPS | um stream só é reproduzível quando SPS e PPS são realmente conhecidos; caso contrário a API responde 502 com o motivo, sem panic. Uma câmera que nunca envia SPS (#179) continua sem poder ser reproduzida: o decodificador precisa dele | `TestReady`, `TestCodecsWaitForSPS` |
| [#160] | `concurrent map read and map write` | todo o estado dos streams fica atrás de um lock por hub e por stream | `TestConcurrentUse`, `TestStreamByURLConcurrent` com `-race` |
| [#224] | ponteiro nil em `POST /stream` antes do primeiro erro | o erro é sempre devolvido como JSON com o motivo da câmera | `TestStreamByURL` |
| [#91] | goroutines continuam rodando depois que o navegador sai | um erro do muxer encerra o viewer, fecha o peer e cancela a inscrição | `TestForwardStopsOnMuxerError`, `TestEndToEndWebRTC` |
| [#249] | o RTSP deveria ficar aberto só enquanto alguém assiste | `on_demand: true` desconecta 20 s depois que o último viewer sai e reconecta para o próximo | `TestOnDemandStartsWithViewerAndStopsWhenIdle` |
| [#136] | o caminho da configuração é fixo | `-config path` | `TestLoadConfigFromFile` |
| [#77], [#109] | credenciais TURN | `ice_servers`, `ice_username` e `ice_credential` são usados pelo servidor e agora também pela página do player; antes, o player tinha um STUN fixo no código | `TestPages`, `TestReceiverEndpoint` |
| [#73], [#219] | sem vídeo a partir do Docker | Dockerfile multiestágio, `ice_candidates` anuncia o IP do host, faixa de portas documentada; `--network host` funciona como antes | `TestReceiverEndpoint` (as opções chegam ao muxer) |
| [#142], [#174] | stream derrubado como "No Video" / o vídeo para após 10–20 s | a fonte é considerada viva enquanto chega qualquer pacote; o código antigo reconectava quando nenhum quadro-chave chegava em 20 s, o que derrubava câmeras com GOP longo e "H.264+". O timeout do viewer também conta qualquer pacote | `TestLongGOPKeepsStreamAlive`, `TestSilentSourceReconnects` |
| [#227], [#234] | `WritePacket WebRTC Codec Not Supported` inunda o log e derruba o peer | pacotes de trilhas que o muxer não consegue enviar (H.265, AAC) são ignorados; um stream sem trilha reproduzível responde 415 com uma mensagem clara | `TestForwardSkipsUnsupportedTracks`, `TestCodecEndpoint` |
| [#146], [#180] | imagem verde ou congelada sob carga | um viewer que fica para trás descarta pacotes e retoma no próximo quadro-chave em vez de decodificar uma imagem corrompida; ele não deixa mais os outros viewers lentos. Quadros muito grandes (#180, 5520×2400) ainda podem ser demais para o decodificador do navegador | `TestSlowViewerResyncsOnKeyFrame` |
| [#182], [#172] | `setRemoteDescription` falha com uma resposta vazia | o servidor responde erros com código de status e texto, o player os mostra e tenta de novo; uma LAN sem internet funciona quando `ice_servers` aponta para um STUN local ou inacessível | `TestReceiverRejectsBadOffer`, `TestEndToEndWebRTC` (STUN inacessível) |
| [#71] | travamentos com vários viewers | a distribuição nunca bloqueia: cada viewer tem sua própria fila. Cada peer WebRTC ainda criptografa sua própria cópia, então o uso de CPU cresce com os viewers | `TestAlwaysOnStreamStartsAndFansOut`, `TestEndToEndWebRTC` (dois clientes) |
| [#130] | a memória cresce | viewers são liberados quando o peer falha, streams abertos por `POST /stream` são descartados quando ociosos. Para peers que nunca conectam, veja a lacuna do vdk abaixo | `TestEphemeralStreamIsRemovedWhenIdle`, `TestForwardStopsOnMuxerError` |
| [#114], [#176], [#238], [#168], [#192], [#216] | `go run *.go` falha: Go antigo, gccgo, `-marm`, `noexec /tmp` | um único `go run .`/`go build`, Go 1.25 obrigatório, sem cgo (`CGO_ENABLED=0`), compilar e depois rodar o binário | builds da CI |
| [#110], [#115], [#223] | Windows, Windows 32 bits | `build.cmd` e a CI compilam `windows/386` e `windows/amd64`. Um timeout da câmera no Windows (#115) é o firewall | compilação cruzada na CI |
| [#113], [#139], [#229] | embutir um stream na minha página | API HTTP documentada no README, o player é um script de 60 linhas para copiar | `TestCodecEndpoint`, `TestReceiverEndpoint` |
| [#157] | migração da configuração do Renovate | `config:recommended`, `go mod tidy` após as atualizações | — |

## Abertas: falta no vdk

Estas precisam de uma mudança no [vdk](https://github.com/deepch/vdk), que este
projeto não modifica.

| Issue | O que falta no vdk |
|---|---|
| [#195] | `rtspv2` só faz RTP sobre TCP (interleaved). Servidores que oferecem só UDP respondem `461 Unsupported Transport` |
| [#116] | `rtspv2` informa `SignalStreamRTPStop` sem motivo; o servidor reconecta após 1 s, mas não consegue dizer por que a câmera fechou |
| [#126] | quadros-chave são detectados apenas por unidades NAL IDR; streams com intra refresh (I-slices, sem IDR) nunca começam no navegador |
| [#86] | `rtspv2` dá a cada pacote Opus uma duração fixa de 20 ms, então quadros de 5 ms e 10 ms soam distorcidos; payloads G.711 passam pelo divisor de NAL do H.264 (`SplitNALUs`), que pode cortar áudio que por acaso pareça um código de início |
| [#103] | `rtspv2` não tem MPEG-TS sobre RTP (payload 33). O panic do relato está no antigo `format/rtsp`, que não é usado aqui |
| [#134], [#194], [#202] | `webrtcv3` não tem trilha H.265. Os navegadores já decodificam H.265 via WebRTC em algumas plataformas, mas o muxer só adiciona H.264 |
| [#130], [#87], [#112], [#99] | o muxer `webrtcv3` não expõe o estado ICE nem um canal "done". Um peer que nunca conecta mantém seu viewer até o stream parar de enviar; só um peer que se desconecta é liberado na hora |
| [#182] | com `ice_servers` vazio o muxer adiciona `stun.l.google.com` por conta própria e espera 10 s pela coleta ICE. Não há como desligar o STUN |
| — | `pion/dtls/v2` (via `pion/webrtc/v3` no vdk) tem o aviso GO-2026-4479; a correção existe apenas em `pion/dtls/v3`, o que exige o vdk em `pion/webrtc/v4` |

## Abertas: precisam de transcodificação

O servidor encaminha os pacotes da câmera como estão. O WebRTC dos navegadores
reproduz H.264 (também VP8/VP9/AV1, mas câmeras não os enviam) com PCMA, PCMU
ou Opus. Qualquer outra coisa precisa de um decodificador e de um
codificador, em Go só com cgo e ffmpeg. Use uma configuração da câmera ou
coloque ffmpeg/mediamtx na frente.

[#80] áudio MP3 · [#101], [#190] áudio AAC · [#89], [#128] VP8/VP9 para
dispositivos sem H.264 · [#134], [#194] H.265 · [#189], [#207] resolução
menor · [#83] `yuv444p` vindo do ffmpeg (navegadores decodificam apenas 4:2:0;
use `-pix_fmt yuv420p`) · [#118] travadas com B-frames (use `-bf 0`) ·
[#143], [#246] dispositivos cujo decodificador H.264 falha (Android TV, Exynos).

## Abertas: recursos fora deste projeto

Mantido pequeno de propósito; o [RTSPtoWeb](https://github.com/deepch/RTSPtoWeb)
cobre a maioria deles.

[#104] controle de acesso por câmera (coloque um proxy reverso com
autenticação na frente) · [#123] limite de viewers · [#106] gravação · [#119],
[#215], [#217] snapshots e quadros · [#150] arquivo como fonte · [#191] entrada
RTP pura · [#196] enviar para um servidor remoto · [#209] áudio bidirecional ·
[#208] FPS · [#245] ion-SFU · [#164] vários streams em uma página ·
[#203] Home Assistant.

## Não é um bug deste projeto

| Issue | Resposta |
|---|---|
| [#99], [#87], [#112], [#162], [#163], [#170], [#173], [#241] | O WebRTC precisa de um caminho UDP. Pela internet ou atrás de NAT use STUN/TURN (`ice_servers`), ou `ice_candidates` com uma faixa `webrtc_port_min`–`max` aberta. Túneis HTTP como o ngrok transportam apenas a sinalização |
| [#111], [#204] | as credenciais vão na URL; codifique com porcentagem os caracteres especiais. Câmeras Bosch precisam da URL de túnel RTSP delas (`h26x=4`) |
| [#178] | o caminho da Hikvision é `/Streaming/Channels/101`, sem `ISAPI` |
| [#200] | o servidor não mantém buffer; o atraso vem do GOP da câmera (um viewer começa em um quadro-chave) e da rede |
| [#239], [#221] | "O VLC reproduz": o VLC transcodifica, o WebRTC não. Verifique o codec no log ou a resposta 415/502 |
| [#149], [#210], [#241] | perguntas, respondidas no README |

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
