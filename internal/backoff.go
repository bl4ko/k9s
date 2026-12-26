// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package internal

import (
	"context"
	"math/rand/v2"
	"time"
)

const BackOffStop time.Duration = -1

const (
	defaultBackOffInitial     = 500 * time.Millisecond
	defaultBackOffMaxInterval = 60 * time.Second
	defaultBackOffMultiplier  = 1.5
	defaultBackOffJitter      = 0.5
)

type ExpBackOff struct {
	InitialInterval time.Duration
	MaxInterval     time.Duration
	MaxElapsedTime  time.Duration

	ctx     context.Context
	current time.Duration
	start   time.Time
}

func NewExpBackOff(ctx context.Context, initial, maxElapsed time.Duration) *ExpBackOff {
	if initial <= 0 {
		initial = defaultBackOffInitial
	}
	b := &ExpBackOff{
		InitialInterval: initial,
		MaxInterval:     defaultBackOffMaxInterval,
		MaxElapsedTime:  maxElapsed,
		ctx:             ctx,
	}
	b.Reset()
	return b
}

func (b *ExpBackOff) Reset() {
	b.current = b.InitialInterval
	b.start = time.Now()
}

func (b *ExpBackOff) NextBackOff() time.Duration {
	if b.ctx != nil && b.ctx.Err() != nil {
		return BackOffStop
	}
	elapsed := time.Since(b.start)
	if b.MaxElapsedTime > 0 && elapsed > b.MaxElapsedTime {
		return BackOffStop
	}

	delta := defaultBackOffJitter * float64(b.current)
	minInterval := float64(b.current) - delta
	maxInterval := float64(b.current) + delta
	next := time.Duration(minInterval + rand.Float64()*(maxInterval-minInterval))

	b.current = min(time.Duration(float64(b.current)*defaultBackOffMultiplier), b.MaxInterval)
	if b.MaxElapsedTime > 0 && elapsed+next > b.MaxElapsedTime {
		return BackOffStop
	}
	return next
}

func Retry(op func() error, b *ExpBackOff) error {
	b.Reset()
	for {
		err := op()
		if err == nil {
			return nil
		}
		delay := b.NextBackOff()
		if delay == BackOffStop {
			return err
		}
		timer := time.NewTimer(delay)
		var ctxDone <-chan struct{}
		if b.ctx != nil {
			ctxDone = b.ctx.Done()
		}
		select {
		case <-ctxDone:
			timer.Stop()
			return b.ctx.Err()
		case <-timer.C:
		}
	}
}
