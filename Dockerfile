FROM --platform=$BUILDPLATFORM golang:1.27 AS build
ARG TARGETOS TARGETARCH TARGETVARIANT
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH GOARM=${TARGETVARIANT#v} go build -trimpath -ldflags "-s -w" -o /rtsptowebrtc .

FROM gcr.io/distroless/static-debian12
WORKDIR /app
COPY --from=build /rtsptowebrtc /app/rtsptowebrtc
COPY config.json /app/config.json
EXPOSE 8083
ENTRYPOINT ["/app/rtsptowebrtc"]
CMD ["-config", "/app/config.json"]
