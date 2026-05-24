/*
Package backofftest provides utilities for testing code that uses the backoff package.

It exposes an interface-based design to mock the backoff behavior and simulate specific error conditions.

Example using NewZero to bypass delays and retries in tests:

	boff := backofftest.NewZero()
	// Pass boff to the function under test...

Example using NewMock to control custom retry behavior and record calls:

	mock := backofftest.NewMock(func(ctx context.Context, fn func(context.Context) error) error {
		// execute inner function
		_ = fn(ctx)
		// return a specific mock error
		return errors.New("temporary error")
	})
	// Pass mock to the function under test...
	// Later assert recorded calls:
	calls := mock.Calls()

Example using NewMockMaxRetries to simulate reaching maximum retries:

	mock := backofftest.NewMockMaxRetries(errors.New("connection failed"))
	// Pass mock to the function under test...
	// When code calls mock.Do, it returns an error wrapping backoff.ErrMaxRetries
	// and the last error: connection failed
*/
package backofftest

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/ciceroverneck/backoff"
)

// Mock is a mock interface that extends backoff.Backoff and allows
// inspecting the operations passed to Do.
type Mock interface {
	backoff.Backoff
	Calls() []func(context.Context) error
}

type mock struct {
	mu     sync.RWMutex
	doFunc func(ctx context.Context, fn func(context.Context) error) error
	calls  []func(context.Context) error
}

// NewMock creates a new Mock backoff implementation.
// If doFunc is nil, it runs the operation once by default and unwraps permanent errors.
func NewMock(doFunc func(ctx context.Context, fn func(context.Context) error) error) Mock {
	return &mock{
		doFunc: doFunc,
	}
}

func (m *mock) Do(ctx context.Context, fn func(context.Context) error) error {
	m.mu.Lock()
	m.calls = append(m.calls, fn)
	m.mu.Unlock()

	if m.doFunc != nil {
		return m.doFunc(ctx, fn)
	}

	err := fn(ctx)
	var permErr backoff.PermanentError
	if errors.As(err, &permErr) && permErr.Permanent() {
		if unwrapped := errors.Unwrap(err); unwrapped != nil {
			return unwrapped
		}
	}
	return err
}

func (m *mock) Calls() []func(context.Context) error {
	m.mu.RLock()
	defer m.mu.RUnlock()

	calls := make([]func(context.Context) error, len(m.calls))
	copy(calls, m.calls)
	return calls
}

type zero struct{}

// NewZero returns a Backoff that executes the function exactly once with no retries or delays.
func NewZero() backoff.Backoff {
	return zero{}
}

func (z zero) Do(ctx context.Context, fn func(context.Context) error) error {
	err := fn(ctx)
	var permErr backoff.PermanentError
	if errors.As(err, &permErr) && permErr.Permanent() {
		if unwrapped := errors.Unwrap(err); unwrapped != nil {
			return unwrapped
		}
	}
	return err
}

// ErrMaxRetries wraps the given error with backoff.ErrMaxRetries.
func ErrMaxRetries(lastErr error) error {
	return fmt.Errorf("%w: %w", backoff.ErrMaxRetries, lastErr)
}

// ErrMaxElapsedTime wraps the given error with backoff.ErrMaxElapsedTime.
func ErrMaxElapsedTime(lastErr error) error {
	return fmt.Errorf("%w: %w", backoff.ErrMaxElapsedTime, lastErr)
}

// NewMockMaxRetries returns a Mock that runs the operation once and returns a wrapped ErrMaxRetries error.
func NewMockMaxRetries(lastErr error) Mock {
	return NewMock(func(ctx context.Context, fn func(context.Context) error) error {
		_ = fn(ctx)
		return ErrMaxRetries(lastErr)
	})
}

// NewMockMaxElapsedTime returns a Mock that runs the operation once and returns a wrapped ErrMaxElapsedTime error.
func NewMockMaxElapsedTime(lastErr error) Mock {
	return NewMock(func(ctx context.Context, fn func(context.Context) error) error {
		_ = fn(ctx)
		return ErrMaxElapsedTime(lastErr)
	})
}
