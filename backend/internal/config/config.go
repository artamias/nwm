// Package config loads runtime configuration from environment variables.
package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

type Config struct {
	ListenAddr    string
	DatabasePath  string
	WhitelistDir  string // the only directory the backend may write include files to
	StaticDir     string // built frontend (frontend/dist)
	AdminUsername string
	AdminPassword string // only used to create the first admin when the users table is empty
	SessionTTL    time.Duration
	CookieSecure  bool

	NginxBin     string
	SystemctlBin string
	SudoBin      string
	UseSudo      bool
}

func Load() (*Config, error) {
	c := &Config{
		ListenAddr:    env("LISTEN_ADDR", "127.0.0.1:8080"),
		DatabasePath:  env("DATABASE_PATH", "./data/nwm.db"),
		WhitelistDir:  env("WHITELIST_DIR", "/etc/nginx/whitelist.d"),
		StaticDir:     env("STATIC_DIR", "../frontend/dist"),
		AdminUsername: env("ADMIN_USERNAME", "admin"),
		AdminPassword: os.Getenv("ADMIN_PASSWORD"),
		NginxBin:      env("NGINX_BIN", "/usr/sbin/nginx"),
		SystemctlBin:  env("SYSTEMCTL_BIN", "/usr/bin/systemctl"),
		SudoBin:       env("SUDO_BIN", "/usr/bin/sudo"),
	}
	hours, err := strconv.Atoi(env("SESSION_TTL_HOURS", "12"))
	if err != nil || hours < 1 {
		return nil, fmt.Errorf("SESSION_TTL_HOURS must be a positive integer")
	}
	c.SessionTTL = time.Duration(hours) * time.Hour
	if c.CookieSecure, err = strconv.ParseBool(env("COOKIE_SECURE", "true")); err != nil {
		return nil, fmt.Errorf("COOKIE_SECURE must be true or false")
	}
	if c.UseSudo, err = strconv.ParseBool(env("USE_SUDO", "true")); err != nil {
		return nil, fmt.Errorf("USE_SUDO must be true or false")
	}
	if c.WhitelistDir, err = filepath.Abs(c.WhitelistDir); err != nil {
		return nil, err
	}
	c.WhitelistDir = filepath.Clean(c.WhitelistDir)
	return c, nil
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
