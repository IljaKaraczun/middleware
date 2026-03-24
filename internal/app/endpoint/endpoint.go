package endpoint

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/rs/zerolog"
)

type Service interface {
	DaysLeft() int64
}

type Endpoint struct {
	s Service
	logger zerolog.Logger
}

func New(svc Service, logger zerolog.Logger) *Endpoint {
	return &Endpoint{
		s: svc,
		logger: logger,
	}
}

func (e *Endpoint) Status(ctx echo.Context) error {
	d := e.s.DaysLeft()

	e.logger.Info().Int64("days", d).Msg("Days before January 2027")

	err := ctx.String(http.StatusOK, "test")
	if err != nil {
		return err
	}

	return nil
}
