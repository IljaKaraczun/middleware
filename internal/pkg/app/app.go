package app

import (
	"middleware/internal/app/endpoint"
	"middleware/internal/app/mw"
	"middleware/internal/app/service"
	"middleware/internal/pkg/app/config"
	"os"

	"github.com/labstack/echo/v4"
	"github.com/rs/zerolog"
)

type App struct {
	e      *endpoint.Endpoint
	s      *service.Service
	echo   *echo.Echo
	logger zerolog.Logger
}

func New() (*App, error) {
	a := &App{}
	a.logger = zerolog.New(os.Stdout).With().Timestamp().Logger()

	a.s = service.New()

	a.e = endpoint.New(a.s, a.logger)

	a.echo = echo.New()

	a.echo.Use(mw.RoleCheck)

	a.echo.GET("/status", a.e.Status)

	return a, nil
}

func (a *App) Run() error {
	a.logger.Info().Msg("Server running")
	Port := config.Load().Port

	// No graceful shutdown
	err := a.echo.Start(Port)
	if err != nil {
		a.logger.Error().Err(err).Msg("server error")
	}
	return nil
}
