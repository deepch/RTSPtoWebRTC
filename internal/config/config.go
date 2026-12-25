// Package config loads the server settings and the list of RTSP streams.
package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path"
	"regexp"
	"strings"
)

// Config is the content of config.json.
type Config struct {
	Server  Server            `json:"server"`
	Streams map[string]Stream `json:"streams"`
}

// Server holds the HTTP and WebRTC settings.
type Server struct {
	// HTTPPort is the listen address, ":8083" or "127.0.0.1:8083".
	// A bare port such as "8083" is accepted too.
	HTTPPort string `json:"http_port"`
	// BasePath is the HTTP mount point, including the trailing slash.
	BasePath string `json:"base_path"`
	// ICEServers are STUN/TURN URLs used by the server and sent to the player.
	ICEServers    []string `json:"ice_servers"`
	ICEUsername   string   `json:"ice_username"`
	ICECredential string   `json:"ice_credential"`
	// ICECandidates are public IPs announced as host candidates (1:1 NAT,
	// Docker bridge network, cloud VMs).
	ICECandidates []string `json:"ice_candidates"`
	// WebRTCPortMin and WebRTCPortMax limit the UDP ports used for media.
	WebRTCPortMin uint16 `json:"webrtc_port_min"`
	WebRTCPortMax uint16 `json:"webrtc_port_max"`
	// WebRTCPort puts every WebRTC peer on this one port, UDP and TCP
	// (ICE-TCP for networks that block UDP). One port to forward on a
	// router or publish from Docker. Excludes the min/max range.
	WebRTCPort uint16 `json:"webrtc_port"`
	// CrossOriginDomains lists origins allowed by CORS. Empty means any
	// origin, without credentials.
	CrossOriginDomains []string `json:"cross_origin_domains"`
}

// Stream describes one RTSP source.
type Stream struct {
	URL          string `json:"url"`
	OnDemand     bool   `json:"on_demand"`
	DisableAudio bool   `json:"disable_audio"`
	Debug        bool   `json:"debug"`
	// UDP asks the camera for RTP over UDP instead of TCP.
	UDP bool `json:"udp"`
	// InsecureTLS accepts any certificate for rtsps:// (self-signed cameras).
	InsecureTLS bool `json:"insecure_tls"`
	// MaxViewers limits the browsers watching at once; 0 is no limit.
	MaxViewers int `json:"max_viewers"`
}

// DefaultAddr is used when no listen address is configured.
const DefaultAddr = ":8083"

// Load reads and validates a JSON config file. Unknown keys are not an
// error, they are returned as warnings so a typo does not go unnoticed.
func Load(path string) (*Config, []string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, err
	}
	return Parse(data)
}

// Parse decodes and validates config JSON.
func Parse(data []byte) (*Config, []string, error) {
	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, nil, fmt.Errorf("config: %w", err)
	}
	var warnings []string
	strict := json.NewDecoder(bytes.NewReader(data))
	strict.DisallowUnknownFields()
	if err := strict.Decode(&Config{}); err != nil {
		warnings = append(warnings, "config: "+err.Error())
	}
	if err := cfg.Normalize(); err != nil {
		return nil, warnings, err
	}
	return &cfg, warnings, nil
}

// Normalize fills defaults and checks the values.
func (c *Config) Normalize() error {
	c.Server.HTTPPort = NormalizeAddr(c.Server.HTTPPort)
	base, err := NormalizeBasePath(c.Server.BasePath)
	if err != nil {
		return err
	}
	c.Server.BasePath = base
	if c.Streams == nil {
		c.Streams = map[string]Stream{}
	}
	lo, hi := c.Server.WebRTCPortMin, c.Server.WebRTCPortMax
	if (lo == 0) != (hi == 0) || lo > hi || (lo != 0 && lo == hi) {
		return fmt.Errorf("config: webrtc_port_min (%d) and webrtc_port_max (%d) must be set together and min < max", lo, hi)
	}
	if c.Server.WebRTCPort != 0 && lo != 0 {
		return errors.New("config: set either webrtc_port or webrtc_port_min/webrtc_port_max, not both")
	}
	var errs []error
	for name, s := range c.Streams {
		if strings.TrimSpace(name) == "" {
			errs = append(errs, errors.New("config: stream with empty name"))
		}
		if strings.TrimSpace(s.URL) == "" {
			errs = append(errs, fmt.Errorf("config: stream %q has no url", name))
		}
		if s.MaxViewers < 0 {
			errs = append(errs, fmt.Errorf("config: stream %q: max_viewers must not be negative", name))
		}
	}
	return errors.Join(errs...)
}

// NormalizeAddr turns "8083" into ":8083" and "" into DefaultAddr.
func NormalizeAddr(addr string) string {
	addr = strings.TrimSpace(addr)
	if addr == "" {
		return DefaultAddr
	}
	if !strings.Contains(addr, ":") {
		return ":" + addr
	}
	return addr
}

// Restrict segments to unreserved URL characters so the same path can be
// used literally in ServeMux patterns, redirects and browser requests.
var basePathPattern = regexp.MustCompile(`^(/[A-Za-z0-9._~-]+)+$`)

// NormalizeBasePath returns an absolute directory path with a trailing slash.
func NormalizeBasePath(raw string) (string, error) {
	if raw == "" || raw == "/" {
		return "/", nil
	}
	p := strings.TrimSuffix(raw, "/")
	if !basePathPattern.MatchString(p) || path.Clean(p) != p {
		return "", fmt.Errorf("config: invalid base_path %q: expected an absolute path like /cameras/", raw)
	}
	return p + "/", nil
}
