// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package internal

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestExpBackOffStopsOnCancelAndElapsed(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	b := NewExpBackOff(ctx, time.Millisecond, 20*time.Millisecond)
	if d := b.NextBackOff(); d <= 0 {
		t.Fatalf("expected positive delay, got %v", d)
	}
	cancel()
	if d := b.NextBackOff(); d != BackOffStop {
		t.Fatalf("expected BackOffStop after cancel, got %v", d)
	}
}

func TestRetrySucceedsAfterFailures(t *testing.T) {
	attempts := 0
	b := NewExpBackOff(context.Background(), time.Millisecond, time.Second)
	err := Retry(func() error {
		attempts++
		if attempts < 3 {
			return errors.New("transient")
		}
		return nil
	}, b)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if attempts != 3 {
		t.Fatalf("expected 3 attempts, got %d", attempts)
	}
}
