package auth

import (
	"context"

	"go.uber.org/zap"
)

type LogOTPDispatcher struct {
	logger *zap.SugaredLogger
}

func NewLogOTPDispatcher(logger *zap.SugaredLogger) *LogOTPDispatcher {
	return &LogOTPDispatcher{logger: logger}
}

func (d *LogOTPDispatcher) DispatchOTP(ctx context.Context, payload OTPDispatchPayload) error {
	_ = ctx

	d.logger.Infow(
		"otp dispatched",
		"phone", payload.Phone,
		"purpose", payload.Purpose,
		"expires_at", payload.ExpiresAt,
		"otp_code", payload.Code,
	)

	return nil
}

type LogEmailVerificationSender struct {
	logger *zap.SugaredLogger
}

func NewLogEmailVerificationSender(logger *zap.SugaredLogger) *LogEmailVerificationSender {
	return &LogEmailVerificationSender{logger: logger}
}

func (d *LogEmailVerificationSender) DispatchEmailVerification(ctx context.Context, payload EmailVerificationPayload) error {
	_ = ctx
	d.logger.Infow("dispatched email verification code",
		"email", payload.Email,
		"code", payload.Code,
		"expires_at", payload.ExpiresAt,
	)

	return nil
}
