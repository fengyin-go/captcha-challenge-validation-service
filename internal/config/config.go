// Package config 负责从环境变量加载服务配置。
package config

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	Addr           string
	MaxPageSize    int
	DefaultTTL     int
	DefaultLength  int
	DefaultCharSet string
}

func Load() *Config {
	cfg := &Config{
		Addr:           ":" + getenv("PORT", "8080"),
		MaxPageSize:    getenvInt("MAX_PAGE_SIZE", 100),
		DefaultTTL:     getenvInt("CAPTCHA_TTL", 300),
		DefaultLength:  getenvInt("CAPTCHA_LENGTH", 6),
		DefaultCharSet: getenv("CAPTCHA_CHARSET", "23456789ABCDEFGHJKLMNPQRSTUVWXYZ"),
	}
	if v := os.Getenv("ADDR"); v != "" {
		cfg.Addr = v
	}
	return cfg
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func getenvInt(key string, def int) int {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil || n <= 0 {
		return def
	}
	return n
}

func (c *Config) String() string {
	return fmt.Sprintf("addr=%s max_page_size=%d default_ttl=%d default_length=%d", c.Addr, c.MaxPageSize, c.DefaultTTL, c.DefaultLength)
}
