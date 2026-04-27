package adminauth

import (
	"context"

	"go.uber.org/zap"
)

type LogLoginOTPDispatcher struct {
	logger *zap.SugaredLogger
}

func NewLogLoginOTPDispatcher(logger *zap.SugaredLogger) *LogLoginOTPDispatcher {
	return &LogLoginOTPDispatcher{logger: logger}
}

func (d *LogLoginOTPDispatcher) DispatchLoginOTP(ctx context.Context, payload LoginOTPDispatchPayload) error {
	_ = ctx

	d.logger.Infow(
		"admin login otp dispatched",
		"email", payload.Email,
		"expires_at", payload.ExpiresAt,
		"otp_code", payload.Code,
	)

	return nil
}
