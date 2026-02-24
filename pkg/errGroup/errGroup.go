package errgroup

import (
	"context"
	"sync"
)

type Group struct {
	wg      sync.WaitGroup
	ctx     context.Context
	cancel  context.CancelFunc
	err     error
	errOnce sync.Once
}

func WithContext(ctx context.Context) (*Group, context.Context) {
	if ctx == nil {
		ctx = context.Background()
	}
	ctxGr, cancel := context.WithCancel(ctx)
	return &Group{
		wg:      sync.WaitGroup{},
		ctx:     ctxGr,
		cancel:  cancel,
		err:     nil,
		errOnce: sync.Once{},
	}, ctxGr
}

func (g *Group) Go(f func() error) {
	g.wg.Add(1)

	go func() {
		defer g.wg.Done()
		err := f()
		if err != nil {
			g.errOnce.Do(func() {
				g.err = err
				if g.cancel != nil {
					g.cancel()
				}
			})
		}

	}()
}

func (g *Group) Wait() error {
	g.wg.Wait()
	if g.cancel != nil {
		g.cancel()
	}
	return g.err
}
