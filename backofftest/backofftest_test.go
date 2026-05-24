package backofftest

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/ciceroverneck/backoff"
)

func TestMock_DoDefault(t *testing.T) {
	ctx := context.Background()
	mock := NewMock(nil)

	var called int
	err := mock.Do(ctx, func(ctx context.Context) error {
		called++
		return nil
	})

	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if called != 1 {
		t.Errorf("expected original function to run 1 time, ran %d times", called)
	}
	if len(mock.Calls()) != 1 {
		t.Errorf("expected 1 recorded call, got %d", len(mock.Calls()))
	}
}

func TestMock_DoDefault_PermanentError(t *testing.T) {
	ctx := context.Background()
	mock := NewMock(nil)
	innerErr := errors.New("something went wrong")
	permErr := backoff.Permanent(innerErr)

	err := mock.Do(ctx, func(ctx context.Context) error {
		return permErr
	})

	if !errors.Is(err, innerErr) {
		t.Fatalf("expected unwrapped inner error %v, got %v", innerErr, err)
	}
}

func TestMock_DoFunc(t *testing.T) {
	ctx := context.Background()
	expectedErr := errors.New("mocked error")

	mock := NewMock(func(ctx context.Context, fn func(context.Context) error) error {
		// Simulates a mock executing the function
		_ = fn(ctx)
		return expectedErr
	})

	var called int
	err := mock.Do(ctx, func(ctx context.Context) error {
		called++
		return nil
	})

	if !errors.Is(err, expectedErr) {
		t.Errorf("expected error %v, got %v", expectedErr, err)
	}
	if called != 1 {
		t.Errorf("expected function to run 1 time, ran %d times", called)
	}
	if len(mock.Calls()) != 1 {
		t.Errorf("expected 1 recorded call, got %d", len(mock.Calls()))
	}
}

func TestZero_Do(t *testing.T) {
	ctx := context.Background()
	zero := NewZero()
	expectedErr := errors.New("zero error")

	var called int
	err := zero.Do(ctx, func(ctx context.Context) error {
		called++
		return expectedErr
	})

	if !errors.Is(err, expectedErr) {
		t.Errorf("expected error %v, got %v", expectedErr, err)
	}
	if called != 1 {
		t.Errorf("expected function to run exactly once, ran %d times", called)
	}
}

func TestZero_Do_PermanentError(t *testing.T) {
	ctx := context.Background()
	zero := NewZero()
	innerErr := errors.New("something went wrong")
	permErr := backoff.Permanent(innerErr)

	err := zero.Do(ctx, func(ctx context.Context) error {
		return permErr
	})

	if !errors.Is(err, innerErr) {
		t.Fatalf("expected unwrapped inner error %v, got %v", innerErr, err)
	}
}

func TestErrHelpers(t *testing.T) {
	innerErr := errors.New("db timeout")

	errRetries := ErrMaxRetries(innerErr)
	if !errors.Is(errRetries, backoff.ErrMaxRetries) {
		t.Errorf("expected ErrMaxRetries, got %v", errRetries)
	}
	if !errors.Is(errRetries, innerErr) {
		t.Errorf("expected inner error to be wrapped, got %v", errRetries)
	}

	errElapsedTime := ErrMaxElapsedTime(innerErr)
	if !errors.Is(errElapsedTime, backoff.ErrMaxElapsedTime) {
		t.Errorf("expected ErrMaxElapsedTime, got %v", errElapsedTime)
	}
	if !errors.Is(errElapsedTime, innerErr) {
		t.Errorf("expected inner error to be wrapped, got %v", errElapsedTime)
	}
}

func TestMockHelpers(t *testing.T) {
	ctx := context.Background()
	innerErr := errors.New("some error")

	t.Run("MaxRetries", func(t *testing.T) {
		mock := NewMockMaxRetries(innerErr)
		var called int
		err := mock.Do(ctx, func(ctx context.Context) error {
			called++
			return innerErr
		})

		if called != 1 {
			t.Errorf("expected operation to run once, got %d", called)
		}
		if !errors.Is(err, backoff.ErrMaxRetries) {
			t.Errorf("expected error to wrap ErrMaxRetries, got %v", err)
		}
		if !errors.Is(err, innerErr) {
			t.Errorf("expected error to wrap innerErr, got %v", err)
		}
		if len(mock.Calls()) != 1 {
			t.Errorf("expected 1 recorded call, got %d", len(mock.Calls()))
		}
	})

	t.Run("MaxElapsedTime", func(t *testing.T) {
		mock := NewMockMaxElapsedTime(innerErr)
		var called int
		err := mock.Do(ctx, func(ctx context.Context) error {
			called++
			return innerErr
		})

		if called != 1 {
			t.Errorf("expected operation to run once, got %d", called)
		}
		if !errors.Is(err, backoff.ErrMaxElapsedTime) {
			t.Errorf("expected error to wrap ErrMaxElapsedTime, got %v", err)
		}
		if !errors.Is(err, innerErr) {
			t.Errorf("expected error to wrap innerErr, got %v", err)
		}
		if len(mock.Calls()) != 1 {
			t.Errorf("expected 1 recorded call, got %d", len(mock.Calls()))
		}
	})
}

func TestMock_Concurrency(t *testing.T) {
	ctx := context.Background()
	mock := NewMock(nil)

	const goroutines = 20
	const callsPerGoroutine = 50
	var wg sync.WaitGroup
	wg.Add(goroutines)

	for i := 0; i < goroutines; i++ {
		go func() {
			defer wg.Done()
			for j := 0; j < callsPerGoroutine; j++ {
				_ = mock.Do(ctx, func(ctx context.Context) error {
					return nil
				})
			}
		}()
	}

	wg.Wait()

	expectedCalls := goroutines * callsPerGoroutine
	recordedCalls := len(mock.Calls())
	if recordedCalls != expectedCalls {
		t.Errorf("expected %d recorded calls, got %d", expectedCalls, recordedCalls)
	}
}
