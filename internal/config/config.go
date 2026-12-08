package config

import (
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Port         int
	MusicDir     string
	DataDir      string
	CoverDir     string
	ScanOnStart  bool
	ScanInterval time.Duration
	FFmpeg       string
	FFprobe      string
	AdminUser    string
	AdminPass    string
	TrustProxy   bool
}

func Load() Config {
	dataDir := env("LYRA_DATA_DIR", "/data")
	return Config{
		Port:         envInt("LYRA_PORT", 4533),
		MusicDir:     env("LYRA_MUSIC_DIR", "/music"),
		DataDir:      dataDir,
		CoverDir:     dataDir + "/covers",
		ScanOnStart:  envBool("LYRA_SCAN_ON_START", true),
		ScanInterval: time.Duration(envInt("LYRA_SCAN_INTERVAL", 0)) * time.Minute,
		FFmpeg:       env("LYRA_FFMPEG", "ffmpeg"),
		FFprobe:      env("LYRA_FFPROBE", "ffprobe"),
		AdminUser:    env("LYRA_ADMIN_USER", "admin"),
		AdminPass:    env("LYRA_ADMIN_PASSWORD", ""),
		TrustProxy:   envBool("LYRA_TRUST_PROXY", false),
	}
}

func env(k, def string) string {
	if v := strings.TrimSpace(os.Getenv(k)); v != "" {
		return v
	}
	return def
}

func envInt(k string, def int) int {
	if v, err := strconv.Atoi(strings.TrimSpace(os.Getenv(k))); err == nil {
		return v
	}
	return def
}

func envBool(k string, def bool) bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv(k))) {
	case "1", "true", "yes", "on":
		return true
	case "0", "false", "no", "off":
		return false
	}
	return def
}
