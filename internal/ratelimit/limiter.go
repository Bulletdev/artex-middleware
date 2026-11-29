package ratelimit

import (
	"context"

	"golang.org/x/time/rate"
)

type ScanLimiter struct {
	perSecond *rate.Limiter
	perMinute *rate.Limiter
}

func NewScanLimiter(rps float64, burst, perMin int) *ScanLimiter {
	return &ScanLimiter{
		perSecond: rate.NewLimiter(rate.Limit(rps), burst),
		perMinute: rate.NewLimiter(rate.Limit(float64(perMin)/60.0), perMin),
	}
}

func (sl *ScanLimiter) Wait(ctx context.Context) error {
	if err := sl.perSecond.Wait(ctx); err != nil {
		return err
	}
	return sl.perMinute.Wait(ctx)
}
