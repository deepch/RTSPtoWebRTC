[English](README.md) · [Русский](README.ru.md) · [简体中文](README.zh-CN.md) · [Español](README.es.md) · [Português (Brasil)](README.pt-BR.md) · [Deutsch](README.de.md) · **Français** · [日本語](README.ja.md)

# RTSPtoWebRTC

[![Go 1.26.0](https://img.shields.io/badge/Go-1.26.0-007d9c)](go.mod) [![MIT](https://img.shields.io/badge/license-MIT-blue)](LICENSE)

[Guide](doc/guide.md) · [API](doc/api.md) · [Configuration](config.json) · [Compose](doc/compose.yaml) · [Compilation locale](go.mod)

**Flux multimédia** · RTSP → WebRTC · H.264 / H.265 · G.711 / Opus

Partagez une connexion à la caméra et intégrez le lecteur dans une page.

<p align="center">
  <img src="doc/img/desktop-player.jpg" alt="Player in a desktop browser" width="74%">
  &nbsp;
  <img src="doc/img/mobile-player.jpg" alt="Player on a phone" width="22%">
</p>

## Démarrage local · Go 1.26.0+

Utilisez votre propre source de test. Conservez les identifiants hors du dépôt. Lancez un seul serveur à la fois. Remplacez l’adresse d’exemple par celle de votre source avant de partager le service.

```sh
git clone https://github.com/deepch/RTSPtoWebRTC.git
cd RTSPtoWebRTC
go run . -config config.json
```

### Configuration · [config.json](config.json)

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

Ouvrez la page ci-dessous. Si l’image reste noire, vérifiez la première image clé, le codec et le pare-feu.

<http://127.0.0.1:8083/stream/player/H264_AAC> · [API](doc/api.md) `GET /stream/codec/H264_AAC`

Utilisez H.264 avec des images clés fréquentes. Pour WebRTC, vérifiez ICE même si HTTP fonctionne.

### Docker Compose · Linux

Construisez l’image localement. L’exemple Compose utilise le réseau de l’hôte sous Linux. Utilisez un réseau privé.

```sh
docker compose -f doc/compose.yaml up --build
```

Dans un conteneur, l’adresse de bouclage désigne le conteneur lui-même. Pour une source sur l’hôte, indiquez une adresse accessible dans une copie privée de la configuration.

En mode bridge, ajoutez ces champs dans server et indiquez une adresse accessible de l’hôte dans ice_candidates. `webrtc_port=8443`.

```sh
docker build -t rtsptowebrtc:local .
docker run --rm -p 8083:8083 -p 8443:8443/udp -p 8443:8443/tcp -v "$PWD/config.json:/app/config.json:ro" rtsptowebrtc:local
```

### Développement

```sh
go test -short ./...
python3 .github/check_docs.py
```

Projets associés · [RTSPtoWeb](https://github.com/deepch/RTSPtoWeb) · [RTSPtoWHEP](https://github.com/deepch/RTSPtoWHEP) · [vdk](https://github.com/deepch/vdk) · [MIT](LICENSE)
