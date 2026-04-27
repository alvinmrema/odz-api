package purchases

import (
	"context"
	"time"

	"go.uber.org/zap"
)

type Reconciler struct {
	logger   *zap.SugaredLogger
	service  *Service
	interval time.Duration
	limit    int
}

func NewReconciler(logger *zap.SugaredLogger, service *Service, interval time.Duration, limit int) *Reconciler {
	if limit <= 0 {
		limit = defaultReconciliationLimit
	}
	return &Reconciler{
		logger:   logger,
		service:  service,
		interval: interval,
		limit:    limit,
	}
}

func (r *Reconciler) Start(ctx context.Context) {
	if r.interval <= 0 {
		return
	}

	ticker := time.NewTicker(r.interval)
	defer ticker.Stop()

	r.run(ctx)
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			r.run(ctx)
		}
	}
}

func (r *Reconciler) run(ctx context.Context) {
	result, err := r.service.ReconcilePending(ctx, r.limit)
	if err != nil {
		r.logger.Errorw("payment reconciliation failed", "error", err)
		return
	}
	if result.Checked == 0 {
		return
	}
	r.logger.Infow("payment reconciliation completed",
		"checked", result.Checked,
		"confirmed", result.Confirmed,
		"failed", result.Failed,
		"pending", result.Pending,
		"errored", result.Errored,
	)
}
