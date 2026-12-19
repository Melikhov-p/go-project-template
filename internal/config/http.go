package config

import (
	"net"
	"time"
)

// HTTP — настройки HTTP-сервера.
type HTTP struct {
	Host              string        `yaml:"host"                env:"HTTP_HOST"                env-default:"0.0.0.0"`
	Port              string        `yaml:"port"                env:"HTTP_PORT"                env-default:"8080"`
	ReadHeaderTimeout time.Duration `yaml:"read_header_timeout" env:"HTTP_READ_HEADER_TIMEOUT" env-default:"5s"` // защита от Slowloris
	ReadTimeout       time.Duration `yaml:"read_timeout"        env:"HTTP_READ_TIMEOUT"        env-default:"15s"`
	WriteTimeout      time.Duration `yaml:"write_timeout"       env:"HTTP_WRITE_TIMEOUT"       env-default:"15s"`
	IdleTimeout       time.Duration `yaml:"idle_timeout"        env:"HTTP_IDLE_TIMEOUT"        env-default:"60s"`
	ShutdownTimeout   time.Duration `yaml:"shutdown_timeout"    env:"HTTP_SHUTDOWN_TIMEOUT"    env-default:"5s"`
}

// Address возвращает адрес в формате host:port.
func (h HTTP) Address() string {
	return net.JoinHostPort(h.Host, h.Port)
}
