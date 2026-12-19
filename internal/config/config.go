// Package config загружает конфигурацию приложения из YAML-файла и переменных окружения.
package config

import (
	"fmt"
	"os"

	"github.com/ilyakaznacheev/cleanenv"
)

// configPathEnv — переменная окружения с путём к YAML-конфигу (необязательна).
const configPathEnv = "CONFIG_PATH"

// Config — корневая конфигурация приложения.
type Config struct {
	HTTP   HTTP   `yaml:"http"`
	Logger Logger `yaml:"logger"`
}

// Load читает конфигурацию. Приоритет: переменные окружения, затем YAML из CONFIG_PATH, затем значения по умолчанию.
func Load() (*Config, error) {
	var cfg Config

	if path := os.Getenv(configPathEnv); path != "" {
		if err := cleanenv.ReadConfig(path, &cfg); err != nil {
			return nil, fmt.Errorf("read config %q: %w", path, err)
		}

		return &cfg, nil
	}

	if err := cleanenv.ReadEnv(&cfg); err != nil {
		return nil, fmt.Errorf("read env: %w", err)
	}

	return &cfg, nil
}
