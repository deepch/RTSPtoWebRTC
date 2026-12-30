[English](README.md) · [Русский](README.ru.md) · [简体中文](README.zh-CN.md) · **Español** · [Português (Brasil)](README.pt-BR.md) · [Deutsch](README.de.md) · [Français](README.fr.md) · [日本語](README.ja.md)

# RTSPtoWebRTC

[![Go 1.26.0](https://img.shields.io/badge/Go-1.26.0-007d9c)](go.mod) [![MIT](https://img.shields.io/badge/license-MIT-blue)](LICENSE)

[Guía](doc/guide.md) · [API](doc/api.md) · [Configuración](config.json) · [Compose](doc/compose.yaml) · [Compilación local](go.mod)

**Flujo multimedia** · RTSP → WebRTC · H.264 / H.265 · G.711 / Opus

Comparte una conexión a la cámara entre espectadores e integra el reproductor en una página.

Mira cámaras RTSP en el navegador mediante WebRTC. Un único binario de Go
pequeño, sin ffmpeg, sin GStreamer y sin transcodificación: el H.264/H.265 de la
cámara llega al navegador tal cual, con una latencia inferior a un segundo.

> Para HLS, MSE, una API REST y más protocolos, consulta
> [RTSPtoWeb](https://github.com/deepch/RTSPtoWeb).

<p align="center">
  <img src="doc/img/desktop-player.jpg" alt="Player in a desktop browser" width="74%">
  &nbsp;
  <img src="doc/img/mobile-player.jpg" alt="Player on a phone" width="22%">
</p>

Documentación completa (en inglés): [guía](doc/guide.md) · [arquitectura](doc/architecture.md) · [API HTTP](doc/api.md)

## Inicio rápido

Requiere Go 1.26 o posterior (la toolchain oficial, no gccgo).

```bash
git clone https://github.com/deepch/RTSPtoWebRTC
cd RTSPtoWebRTC
# put your camera URL into config.json
go run .
```

Abre <http://127.0.0.1:8083>. La interfaz web va incrustada en el binario,
así que un binario compilado funciona desde cualquier directorio:

```bash
CGO_ENABLED=0 go build -o rtsptowebrtc .
./rtsptowebrtc -config /etc/rtsptowebrtc.json
```

Docker:

```bash
docker build -t rtsptowebrtc .
docker run --network host -v $PWD/config.json:/app/config.json rtsptowebrtc
```

Los medios WebRTC viajan por puertos UDP elegidos en tiempo de ejecución, así
que con Docker usa `--network host`, o pon a todos los viewers en un
solo puerto con `webrtc_port`, publícalo (`-p 8443:8443/udp -p 8443:8443/tcp`)
y pon la IP del host en `ice_candidates`.

## Cómo funciona

```
camera ──RTSP/TCP──▶ stream.Hub ──packets──▶ viewer ──WebRTC──▶ browser
                     one RTSP session        one per browser tab
                     per stream              (vdk webrtcv4 muxer, pion)
```

(Una sesión RTSP por stream; un viewer por pestaña del navegador.)

1. La página del reproductor pide `GET /stream/codec/{name}` para saber qué
   pistas tiene el stream. Esto arranca un stream bajo demanda y espera a sus
   códecs (para H.264, hasta que se conocen SPS y PPS).
2. El navegador envía su oferta SDP a `POST /stream/receiver/{name}`. El
   servidor responde; cuando el peer está conectado, suscribe un viewer al
   stream y empieza a copiar paquetes al peer WebRTC.
3. Un viewer de un stream siempre activo empieza en el fotograma clave más
   reciente (el stream guarda su último GOP), así que la imagen aparece al
   instante; un stream bajo demanda empieza en el siguiente fotograma clave.
   Un viewer que se
   queda atrás pierde paquetes y se reanuda en el siguiente fotograma clave,
   de modo que nunca muestra una imagen rota ni ralentiza a los demás viewers.
4. Cuando el navegador se va, el peer se cierra y el viewer se libera. Un
   stream bajo demanda se desconecta de la cámara tras 20 s sin viewers; un
   stream siempre activo se reconecta indefinidamente.

El código tiene tres paquetes:

| Paquete | Función |
|---|---|
| `internal/config` | `config.json`: análisis, valores por defecto, validación |
| vdk `av/relay` | sesiones RTSP (vdk `format/rtsp`), reconexiones, reparto a los viewers (vdk `av/pubsub`) |
| `internal/server` | páginas, API de señalización, CORS, paquetes → muxer vdk `webrtcv4` |

`main.go` los conecta y gestiona los flags y el apagado.

## Configuración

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

| Clave | Significado |
|---|---|
| `http_port` | dirección de escucha, `:8083` o `127.0.0.1:8083` |
| `base_path` | ruta HTTP de las páginas y la API (por defecto `/`). [Nginx · `/anyka/`](doc/guide.md#behind-a-reverse-proxy) |
| `ice_servers` | URLs STUN/TURN. Las usa el servidor **y** se envían al reproductor, así que un servidor TURN solo hay que configurarlo aquí |
| `ice_username`, `ice_credential` | credenciales TURN |
| `ice_candidates` | IPs públicas que anunciar (bridge de Docker, VM en la nube, NAT 1:1) |
| `webrtc_port` | un puerto para todos los viewers, UDP y TCP (ICE-TCP para redes que bloquean UDP). El único puerto que hay que redirigir en el router o publicar desde Docker. No junto con el rango |
| `webrtc_port_min`, `webrtc_port_max` | rango de puertos UDP para los medios; ambos o ninguno, min < max |
| `cross_origin_domains` | orígenes permitidos por CORS. Vacío: cualquier origen, sin credenciales |
| `url` | URL RTSP o RTSPS. Codifica con porcentaje los caracteres especiales de la contraseña (`@` → `%40`) |
| `on_demand` | conectar con la cámara solo mientras alguien mira |
| `disable_audio` | no configurar la pista de audio |
| `max_viewers` | navegadores viendo a la vez, 0 sin límite; los demás reciben 429 |
| `debug` | registrar el diálogo RTSP |

Las claves desconocidas se notifican al arrancar. Sin archivo de configuración
el servidor arranca con flags: `-listen :8083 -udp_min 50000 -udp_max 50100
-ice_server stun:...`. `-config path` selecciona el archivo.

## API HTTP

| Petición | Respuesta |
|---|---|
| `GET /` | redirige al reproductor del primer stream |
| `GET /stream/player/{name}` | página del reproductor; `?embed=1` es el reproductor desnudo para un `<iframe>` |
| `GET /grid` | todas las cámaras en una página; `?streams=a,b` elige algunas |
| `GET /stream/codec/{name}` | `[{"Type":"video"},{"Type":"audio"}]`, una entrada por pista reproducible |
| `POST /stream/receiver/{name}` formulario `data` = oferta SDP en base64 | respuesta SDP en base64 |
| `POST /stream` formulario `url`, `sdp64` | `{"tracks":["video"],"sdp64":"..."}` para cualquier URL RTSP |

Los errores vuelven con un código de estado y un mensaje: 404 stream
desconocido, 400 oferta incorrecta, 415 ninguna pista reproducible, 502 cámara
inalcanzable (con el error de la cámara). Para incrustar un stream en tu propia
página, añade un transceiver por cada pista de `/stream/codec`, envía la oferta
a `/stream/receiver` y establece la respuesta, como hace
[`web/static/js/app.js`](web/static/js/app.js).

`POST /stream` se conecta a cualquier URL que envíe el cliente. No lo expongas
a redes no confiables.

## Limitaciones

- **Códecs.** Vídeo: H.264, H.265. Audio: PCMA (G.711 ley A), PCMU (G.711
  ley µ), Opus. AAC, MP3 y MJPEG necesitan transcodificación y se omiten; un
  stream sin pista reproducible responde 415. Cambia la cámara a H.264 y
  G.711, o pon un transcodificador (mediamtx + ffmpeg) delante.
- **MPEG-TS sobre RTP** (tipo de payload 33): se reproduce su vídeo H.264;
  las demás pistas del transport stream, como el audio AAC, se descartan.
- **H.265 necesita soporte del navegador.** Chrome/Edge (decodificador por
  hardware) y Safari reproducen H.265 por WebRTC; Firefox no, y recibe solo
  el audio, o un error si el stream no tiene audio. Usa H.264 para todos los
  navegadores.
- **Perfil H.264.** Los navegadores solo decodifican 4:2:0; codifica sin
  B-frames (`-profile:v baseline -bf 0 -pix_fmt yuv420p` en ffmpeg).
- **Transporte RTSP.** Primero RTP sobre la conexión RTSP (TCP); un servidor
  que responde `461 Unsupported Transport` recibe RTP sobre UDP, para lo que
  la cámara debe alcanzar los puertos UDP del servidor (misma LAN o sin NAT
  de por medio).
- **Red.** WebRTC necesita una ruta UDP entre el navegador y el servidor. A
  través de Internet, detrás de NAT o en Docker necesitas STUN, a menudo TURN,
  o `webrtc_port` redirigido en el router más la IP pública en
  `ice_candidates`.

[doc/issues.es.md](doc/issues.es.md) enumera todas las issues abiertas de
GitHub y lo que esta versión hace con cada una, incluido lo que falta en
[vdk](https://github.com/deepch/vdk).

## Desarrollo

```bash
go test -race -short ./...   # unit tests
go test -race ./...          # plus the WebRTC end-to-end tests
```

Las pruebas de extremo a extremo ejecutan un cliente WebRTC real de pion
contra el servidor, también sobre el único `webrtc_port`, UDP y TCP.

## Licencia

MIT. Autores: [deepch](https://github.com/deepch) (streaming),
[vdalex25](https://github.com/vdalex25) (web).

## Inicio local · Go 1.26.0+

Usa una fuente de prueba propia. Guarda las credenciales fuera del repositorio. Ejecuta un solo servidor a la vez. Cambia la dirección del ejemplo por tu fuente antes de compartir el servicio.

```sh
git clone https://github.com/deepch/RTSPtoWebRTC.git
cd RTSPtoWebRTC
go run . -config config.json
```

### Configuración · [config.json](config.json)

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

Abre la página indicada. Si no hay imagen, comprueba el primer fotograma clave, el códec y el cortafuegos.

<http://127.0.0.1:8083/stream/player/H264_AAC> · [API](doc/api.md) `GET /stream/codec/H264_AAC`

Usa H.264 con fotogramas clave frecuentes. Con WebRTC comprueba ICE aunque HTTP funcione.

### Docker Compose · Linux

Construye la imagen localmente. El ejemplo de Compose usa la red del anfitrión en Linux. Usa una red privada.

```sh
docker compose -f doc/compose.yaml up --build
```

La dirección de bucle local dentro del contenedor apunta al propio contenedor. Para una fuente del anfitrión, indica una dirección accesible en una copia privada de la configuración.

En la red bridge, añade estos campos a server e indica una dirección accesible del anfitrión en ice_candidates. `webrtc_port=8443`.

```sh
docker build -t rtsptowebrtc:local .
docker run --rm -p 8083:8083 -p 8443:8443/udp -p 8443:8443/tcp -v "$PWD/config.json:/app/config.json:ro" rtsptowebrtc:local
```

### Desarrollo

```sh
go test -short ./...
python3 .github/check_docs.py
```

Proyectos relacionados · [RTSPtoWeb](https://github.com/deepch/RTSPtoWeb) · [RTSPtoWHEP](https://github.com/deepch/RTSPtoWHEP) · [vdk](https://github.com/deepch/vdk) · [MIT](LICENSE)
