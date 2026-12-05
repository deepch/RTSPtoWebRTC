@REM Cross-compile release binaries. The web UI is embedded, each binary is self-contained.
@SET CGO_ENABLED=0

@SET GOOS=windows
@SET GOARCH=amd64
go build -trimpath -ldflags "-s -w" -o bin/rtsp2webrtc_amd64.exe

@SET GOOS=windows
@SET GOARCH=386
go build -trimpath -ldflags "-s -w" -o bin/rtsp2webrtc_i386.exe

@SET GOOS=linux
@SET GOARCH=386
go build -trimpath -ldflags "-s -w" -o bin/rtsp2webrtc_i386

@SET GOOS=linux
@SET GOARCH=amd64
go build -trimpath -ldflags "-s -w" -o bin/rtsp2webrtc_amd64

@SET GOOS=linux
@SET GOARCH=arm
@SET GOARM=7
go build -trimpath -ldflags "-s -w" -o bin/rtsp2webrtc_armv7

@SET GOOS=linux
@SET GOARCH=arm64
go build -trimpath -ldflags "-s -w" -o bin/rtsp2webrtc_aarch64

@SET GOOS=darwin
@SET GOARCH=arm64
go build -trimpath -ldflags "-s -w" -o bin/rtsp2webrtc_darwin_arm64

@SET GOOS=darwin
@SET GOARCH=amd64
go build -trimpath -ldflags "-s -w" -o bin/rtsp2webrtc_darwin
