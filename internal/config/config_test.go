package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	cfg, warnings, err := Parse([]byte(`{
	  "server": {
	    "http_port": "8083",
	    "ice_servers": ["turn:turn.example:3478"],
	    "ice_username": "u",
	    "ice_credential": "p",
	    "ice_candidates": ["203.0.113.7"],
	    "webrtc_port_min": 50000,
	    "webrtc_port_max": 50100,
	    "cross_origin_domains": ["https://app.example"]
	  },
	  "streams": {
	    "cam": {"url": "rtsp://user:pass@10.0.0.2/stream1", "on_demand": true, "disable_audio": true, "debug": true}
	  }
	}`))
	if err != nil || len(warnings) != 0 {
		t.Fatalf("Parse: %v %v", err, warnings)
	}
	if cfg.Server.HTTPPort != ":8083" {
		t.Errorf("bare port not normalized: %q", cfg.Server.HTTPPort)
	}
	s := cfg.Server
	if s.ICEUsername != "u" || s.ICECredential != "p" || s.ICECandidates[0] != "203.0.113.7" ||
		s.WebRTCPortMin != 50000 || s.WebRTCPortMax != 50100 || s.CrossOriginDomains[0] != "https://app.example" {
		t.Errorf("server = %+v", s)
	}
	if c := cfg.Streams["cam"]; !c.OnDemand || !c.DisableAudio || !c.Debug || c.URL == "" {
		t.Errorf("stream = %+v", c)
	}
}

func TestParseWarnsOnUnknownKeys(t *testing.T) {
	// "audio": true is a common guess that does nothing (issue #202).
	_, warnings, err := Parse([]byte(`{"streams": {"cam": {"url": "rtsp://x", "audio": true}}}`))
	if err != nil {
		t.Fatal(err)
	}
	if len(warnings) != 1 || !strings.Contains(warnings[0], `"audio"`) {
		t.Fatalf("warnings = %v", warnings)
	}
}

func TestParseErrors(t *testing.T) {
	for name, data := range map[string]string{
		"syntax":         `{"streams": }`,
		"no url":         `{"streams": {"cam": {}}}`,
		"one port":       `{"server": {"webrtc_port_min": 50000}}`,
		"reversed ports": `{"server": {"webrtc_port_min": 50010, "webrtc_port_max": 50000}}`,
		"equal ports":    `{"server": {"webrtc_port_min": 50000, "webrtc_port_max": 50000}}`,
		"port and range": `{"server": {"webrtc_port": 8443, "webrtc_port_min": 50000, "webrtc_port_max": 50100}}`,
		"max_viewers":    `{"streams": {"cam": {"url": "rtsp://x", "max_viewers": -1}}}`,
	} {
		if _, _, err := Parse([]byte(data)); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}

func TestSinglePortAndViewerLimit(t *testing.T) {
	cfg, warnings, err := Parse([]byte(`{"server": {"webrtc_port": 8443}, "streams": {"cam": {"url": "rtsp://x", "max_viewers": 2}}}`))
	if err != nil || len(warnings) != 0 {
		t.Fatalf("Parse: %v %v", err, warnings)
	}
	if cfg.Server.WebRTCPort != 8443 || cfg.Streams["cam"].MaxViewers != 2 {
		t.Fatalf("config = %+v", cfg)
	}
}

func TestDefaults(t *testing.T) {
	cfg, _, err := Parse([]byte(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Server.HTTPPort != DefaultAddr || cfg.Streams == nil {
		t.Fatalf("defaults = %+v", cfg)
	}
	for in, want := range map[string]string{"": ":8083", "9000": ":9000", ":9000": ":9000", "127.0.0.1:80": "127.0.0.1:80"} {
		if got := NormalizeAddr(in); got != want {
			t.Errorf("NormalizeAddr(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "c.json")
	os.WriteFile(path, []byte(`{"streams": {"cam": {"url": "rtsp://x"}}}`), 0o600)
	cfg, _, err := Load(path)
	if err != nil || cfg.Streams["cam"].URL != "rtsp://x" {
		t.Fatalf("Load = %+v, %v", cfg, err)
	}
	if _, _, err := Load(filepath.Join(t.TempDir(), "missing.json")); !os.IsNotExist(err) {
		t.Fatalf("missing file: %v", err)
	}
}

func TestShippedConfigIsValid(t *testing.T) {
	_, warnings, err := Load("../../config.json")
	if err != nil || len(warnings) != 0 {
		t.Fatalf("config.json: %v %v", err, warnings)
	}
}

func TestBasePath(t *testing.T) {
	for input, want := range map[string]string{"": "/", "/": "/", "/anyka": "/anyka/", "/anyka/": "/anyka/", "/house-1/cam_2.v3~": "/house-1/cam_2.v3~/"} {
		cfg, warnings, err := Parse([]byte(`{"server":{"base_path":"` + input + `"}}`))
		if err != nil || len(warnings) != 0 || cfg.Server.BasePath != want {
			t.Errorf("%q: got %+v, %v, %v; want %q", input, cfg, warnings, err, want)
		}
	}
	for _, bad := range []string{"cam", "//host", "https://host/cam", "/a//b", "/a//", "/a/..", "/./a", "/a?x", "/a#x", "/a b", "/a%2fb", `/a\b`, "/{name}", "/a\n"} {
		if _, err := NormalizeBasePath(bad); err == nil {
			t.Errorf("accepted %q", bad)
		}
	}
}
