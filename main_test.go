package main

import (
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestLoadConfigFromFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cams.json")
	os.WriteFile(path, []byte(`{"server": {"http_port": ":9000"}, "streams": {"cam": {"url": "rtsp://x"}}}`), 0o600)
	// -config points outside the source tree (issue #136).
	cfg, err := loadConfig([]string{"-config", path}, io.Discard)
	if err != nil || cfg.Server.HTTPPort != ":9000" || cfg.Streams["cam"].URL != "rtsp://x" {
		t.Fatalf("loadConfig = %+v, %v", cfg, err)
	}
}

func TestLoadConfigExplicitMissingFile(t *testing.T) {
	if _, err := loadConfig([]string{"-config", filepath.Join(t.TempDir(), "nope.json")}, io.Discard); err == nil {
		t.Fatal("missing -config file accepted")
	}
}

func TestLoadConfigFromFlags(t *testing.T) {
	t.Chdir(t.TempDir()) // no config.json here
	cfg, err := loadConfig([]string{"-listen", "8090", "-base_path", "/anyka", "-udp_min", "50000", "-udp_max", "50010", "-ice_server", "stun:s.example:3478"}, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	s := cfg.Server
	// A bare port used to make the old server fail to listen.
	if s.HTTPPort != ":8090" || s.BasePath != "/anyka/" || s.WebRTCPortMin != 50000 || s.WebRTCPortMax != 50010 || s.ICEServers[0] != "stun:s.example:3478" {
		t.Fatalf("server = %+v", s)
	}
	if len(cfg.Streams) != 0 {
		t.Fatalf("streams = %v", cfg.Streams)
	}
}

func TestEmbeddedWeb(t *testing.T) {
	for _, f := range []string{"web/templates/index.tmpl", "web/templates/player.tmpl", "web/static/js/app.js", "web/static/css/app.css"} {
		if _, err := webFS.Open(f); err != nil {
			t.Errorf("%s not embedded: %v", f, err)
		}
	}
}
