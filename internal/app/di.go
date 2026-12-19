package app

import (
	"log/slog"
	"os"

	"github.com/Melikhov-p/go-project-template/internal/config"
	"github.com/Melikhov-p/go-project-template/pkg/closer"
	"github.com/Melikhov-p/go-project-template/pkg/logger"
)

// diContainer лениво собирает зависимости приложения.
//
// Как добавлять слои: на каждый компонент один геттер, который создаёт его при первом
// обращении и берёт нижние слои у этого же контейнера (repository -> service -> api).
// Ресурсы, которые надо закрывать, регистрируйте через c.closer.Add.
type diContainer struct {
	cfg    *config.Config
	closer *closer.Closer

	logger *slog.Logger
}

func newDIContainer(cfg *config.Config) *diContainer {
	return &diContainer{cfg: cfg, closer: closer.New()}
}

// Logger возвращает логгер приложения.
func (c *diContainer) Logger() (*slog.Logger, error) {
	if c.logger != nil {
		return c.logger, nil
	}

	l, err := logger.New(os.Stdout, logger.Config{Level: c.cfg.Logger.Level, Format: c.cfg.Logger.Format})
	if err != nil {
		return nil, err //nolint:wrapcheck // ошибка уже описана в pkg/logger
	}

	c.logger = l

	return c.logger, nil
}
