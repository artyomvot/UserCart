package limiter

import (
	"context"
	"sync"
	"time"
)

type Limiter struct {
	tokens   chan struct{}
	stop     chan struct{}
	rate     int
	stopOnce sync.Once
}

func NewLimiter(rate int) *Limiter {
	if rate <= 0 {
		rate = 1
	}
	l := &Limiter{
		tokens: make(chan struct{}, rate),
		stop:   make(chan struct{}),
		rate:   rate,
	}

	for range rate {
		l.tokens <- struct{}{}
	}
	return l
}

func (l *Limiter) Wait(ctx context.Context) error {
	select {
	case <-l.tokens:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (l *Limiter) refill() {
	ticker := time.NewTicker(time.Second / time.Duration(l.rate))
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			select {
			case l.tokens <- struct{}{}:
			default:

			}
		case <-l.stop:
			return
		}
	}
}

func (l *Limiter) Stop() {
	l.stopOnce.Do(func() {
		close(l.stop)
	})
}

func (l *Limiter) Start() {
	go l.refill()
}
