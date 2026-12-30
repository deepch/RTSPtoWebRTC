[English](README.md) · **Русский** · [简体中文](README.zh-CN.md) · [Español](README.es.md) · [Português (Brasil)](README.pt-BR.md) · [Deutsch](README.de.md) · [Français](README.fr.md) · [日本語](README.ja.md)

# RTSPtoWebRTC

[![Go 1.26.0](https://img.shields.io/badge/Go-1.26.0-007d9c)](go.mod) [![MIT](https://img.shields.io/badge/license-MIT-blue)](LICENSE)

[Руководство](doc/guide.md) · [API](doc/api.md) · [Конфигурация](config.json) · [Compose](doc/compose.yaml) · [Сборка из исходников](go.mod)

**Путь медиаданных** · RTSP → WebRTC · H.264 / H.265 · G.711 / Opus

Используйте одно соединение с камерой для нескольких зрителей и встраивайте проигрыватель в страницу.

Смотрите RTSP-камеры в браузере через WebRTC. Один небольшой бинарный файл на
Go, без ffmpeg, без GStreamer и без перекодирования: H.264/H.265 с камеры уходит в
браузер как есть, с задержкой меньше секунды.

> HLS, MSE, REST API и другие протоколы есть в
> [RTSPtoWeb](https://github.com/deepch/RTSPtoWeb).

<p align="center">
  <img src="doc/img/desktop-player.jpg" alt="Player in a desktop browser" width="74%">
  &nbsp;
  <img src="doc/img/mobile-player.jpg" alt="Player on a phone" width="22%">
</p>

## Быстрый старт

Нужен Go 1.26 или новее (официальный тулчейн, не gccgo).

```bash
git clone https://github.com/deepch/RTSPtoWebRTC
cd RTSPtoWebRTC
# put your camera URL into config.json
go run .
```

Откройте <http://127.0.0.1:8083>. Веб-интерфейс встроен в бинарный файл,
поэтому собранный бинарник запускается из любого каталога:

```bash
CGO_ENABLED=0 go build -o rtsptowebrtc .
./rtsptowebrtc -config /etc/rtsptowebrtc.json
```

Docker:

```bash
docker build -t rtsptowebrtc .
docker run --network host -v $PWD/config.json:/app/config.json rtsptowebrtc
```

Медиа WebRTC идёт через UDP-порты, выбираемые во время работы, поэтому в
Docker используйте `--network host` или зафиксируйте диапазон через
`webrtc_port_min`/`webrtc_port_max`, опубликуйте его
(`-p 50000-50100:50000-50100/udp`) и укажите IP хоста в `ice_candidates`.

## Как это работает

```
camera ──RTSP/TCP──▶ stream.Hub ──packets──▶ viewer ──WebRTC──▶ browser
                     one RTSP session        one per browser tab
                     per stream              (vdk webrtcv3 muxer, pion)
```

(Одна RTSP-сессия на поток; один viewer на вкладку браузера.)

1. Страница плеера запрашивает `GET /stream/codec/{name}`, чтобы узнать, какие
   дорожки есть у потока. Это запускает поток по требованию и ждёт его кодеки
   (для H.264 — пока не станут известны SPS и PPS).
2. Браузер отправляет свой SDP offer на `POST /stream/receiver/{name}`. Сервер
   отвечает, подписывает viewer на поток и начинает копировать пакеты в
   WebRTC-пир.
3. Новый viewer начинает со следующего ключевого кадра. Отставший viewer теряет
   пакеты и продолжает со следующего ключевого кадра, поэтому он никогда не
   показывает битую картинку и никогда не тормозит других зрителей.
4. Когда браузер уходит, пир закрывается, а viewer освобождается. Поток по
   требованию отключается от камеры, если 20 с у него не было зрителей;
   постоянный поток переподключается бесконечно.

Код состоит из трёх пакетов:

| Пакет | Задача |
|---|---|
| `internal/config` | `config.json`: разбор, значения по умолчанию, проверка |
| `internal/stream` | RTSP-сессии (vdk `rtspv2`), переподключения, раздача зрителям |
| `internal/server` | страницы, API сигнализации, CORS, пакеты → муксер vdk `webrtcv3` |

`main.go` связывает их вместе и обрабатывает флаги и завершение работы.

## Настройка

```json
{
  "server": {
    "http_port": ":8083",
    "base_path": "/",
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
      "url": "rtsp://127.0.0.1:554/Streaming/Channels/101",
      "on_demand": true,
      "disable_audio": false,
      "debug": false
    }
  }
}
```

| Ключ | Значение |
|---|---|
| `http_port` | адрес для прослушивания, `:8083` или `127.0.0.1:8083` |
| `base_path` | путь для всех страниц и API (по умолчанию `/`). [Nginx · `/anyka/`](doc/guide.md#behind-a-reverse-proxy) |
| `ice_servers` | URL STUN/TURN. Их использует сервер **и** они передаются плееру, поэтому TURN-сервер достаточно указать только здесь |
| `ice_username`, `ice_credential` | учётные данные TURN |
| `ice_candidates` | публичные IP для анонса (Docker bridge, облачная ВМ, NAT 1:1) |
| `webrtc_port_min`, `webrtc_port_max` | диапазон UDP-портов для медиа; оба или ни одного, min < max |
| `cross_origin_domains` | источники, разрешённые CORS. Пусто: любой источник, без учётных данных |
| `url` | URL RTSP или RTSPS. Спецсимволы в пароле кодируйте процентами (`@` → `%40`) |
| `on_demand` | подключаться к камере, только пока кто-то смотрит |
| `disable_audio` | не настраивать аудиодорожку |
| `debug` | писать в лог диалог RTSP |

О неизвестных ключах сообщается при запуске. Без файла конфигурации сервер
запускается с флагами: `-listen :8083 -udp_min 50000 -udp_max 50100
-ice_server stun:...`. `-config path` задаёт файл.

## HTTP API

| Запрос | Ответ |
|---|---|
| `GET /` | перенаправление на плеер первого потока |
| `GET /stream/player/{name}` | страница плеера |
| `GET /stream/codec/{name}` | `[{"Type":"video"},{"Type":"audio"}]`, по одному элементу на воспроизводимую дорожку |
| `POST /stream/receiver/{name}` поле формы `data` = SDP offer в base64 | SDP answer в base64 |
| `POST /stream` поля формы `url`, `sdp64` | `{"tracks":["video"],"sdp64":"..."}` для любого RTSP URL |

Ошибки возвращаются с кодом состояния и сообщением: 404 неизвестный поток,
400 неверный offer, 415 нет воспроизводимой дорожки, 502 камера недоступна (с
ошибкой камеры). Чтобы встроить поток в свою страницу, добавьте по одному
transceiver на каждую дорожку из `/stream/codec`, отправьте offer на
`/stream/receiver` и установите ответ, как это делает
[`web/static/js/app.js`](web/static/js/app.js).

`POST /stream` подключается к любому URL, который пришлёт клиент. Не
открывайте его для недоверенных сетей.

## Ограничения

- **Кодеки.** Видео: H.264 и H.265 при поддержке браузером. Аудио: PCMA (G.711 A-law), PCMU (G.711 µ-law),
  Opus. AAC, MP3, MJPEG требуют перекодирования и пропускаются; поток
  без воспроизводимой дорожки отвечает 415. Переключите камеру на H.264 и
  G.711 или поставьте перед сервером транскодер (mediamtx + ffmpeg).
- **Профиль H.264.** Браузеры декодируют только 4:2:0; кодируйте без B-кадров
  (`-profile:v baseline -bf 0 -pix_fmt yuv420p` в ffmpeg).
- **RTSP только поверх TCP.** Серверы, предлагающие только UDP, отвечают
  `461 Unsupported Transport`.
- **Сеть.** WebRTC нужен UDP-путь между браузером и сервером. Через интернет,
  за NAT или в Docker нужен STUN, часто TURN, или `ice_candidates` с открытым
  диапазоном портов.

В [doc/issues.ru.md](doc/issues.ru.md) перечислены все открытые issues на
GitHub и что с ними делает эта версия, включая то, чего не хватает в
[vdk](https://github.com/deepch/vdk).

## Разработка

```bash
go test -race -short ./...   # unit tests
go test ./...                # plus the WebRTC end-to-end test
```

Сквозной тест запускает настоящий WebRTC-клиент pion против сервера; он
исключён из `-race`, потому что у муксера vdk есть собственные гонки данных.

## Лицензия

MIT. Авторы: [deepch](https://github.com/deepch) (стриминг),
[vdalex25](https://github.com/vdalex25) (веб).

## Локальный запуск · Go 1.26.0+

Используйте свой тестовый источник. Храните пароли вне рабочей копии. Запускайте по одному серверу. Перед совместным использованием замените пример адресом своего источника.

```sh
git clone https://github.com/deepch/RTSPtoWebRTC.git
cd RTSPtoWebRTC
go run . -config config.json
```

### Конфигурация · [config.json](config.json)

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

Откройте страницу ниже. Если нет изображения, проверьте первый ключевой кадр, поддержку кодека и правила брандмауэра.

<http://127.0.0.1:8083/stream/player/H264_AAC> · [API](doc/api.md) `GET /stream/codec/H264_AAC`

Выберите H.264 с коротким интервалом ключевых кадров. Для WebRTC проверьте ICE, даже если HTTP работает.

### Docker Compose · Linux

Соберите образ локально. Пример Compose использует сеть хоста в Linux. Работайте в частной сети.

```sh
docker compose -f doc/compose.yaml up --build
```

В контейнере локальный адрес ведёт в сам контейнер. Для источника на хосте укажите доступный адрес в отдельной копии конфигурации.

Для сети bridge задайте эти поля в server и укажите доступный адрес хоста в ice_candidates. `webrtc_port=8443`.

```sh
docker build -t rtsptowebrtc:local .
docker run --rm -p 8083:8083 -p 8443:8443/udp -p 8443:8443/tcp -v "$PWD/config.json:/app/config.json:ro" rtsptowebrtc:local
```

### Разработка

```sh
go test -short ./...
python3 .github/check_docs.py
```

Связанные проекты · [RTSPtoWeb](https://github.com/deepch/RTSPtoWeb) · [RTSPtoWHEP](https://github.com/deepch/RTSPtoWHEP) · [vdk](https://github.com/deepch/vdk) · [MIT](LICENSE)
