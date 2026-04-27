package httpbase

import (
	"github.com/go-playground/validator/v10"
	"go.uber.org/zap"
)

type Base struct {
	Logger    *zap.SugaredLogger
	Validator *validator.Validate
}

func New(logger *zap.SugaredLogger, validator *validator.Validate) *Base {
	return &Base{
		Logger:    logger,
		Validator: validator,
	}
}
