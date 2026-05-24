package backoff

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"
)

type customPermanentError struct {
	err error
}

func (c customPermanentError) Error() string   { return c.err.Error() }
func (c customPermanentError) Permanent() bool { return true }
func (c customPermanentError) Unwrap() error   { return c.err }

func TestBackoff_Do(t *testing.T) {
	ctx := context.Background()
	type args struct {
		fn func(context.Context) error
	}
	spectedErr := errors.New("teste")
	tests := []struct {
		name    string
		args    args
		wantErr bool
	}{
		{
			name: "test Continue",
			args: args{
				fn: func(ctx context.Context) error {
					fmt.Println("teste")
					return Continue(spectedErr)
				},
			},
			wantErr: true,
		},
		{
			name: "test Permanent",
			args: args{
				fn: func(ctx context.Context) error {
					return Permanent(spectedErr)
				},
			},
			wantErr: true,
		},
		{
			name: "test custom PermanentError",
			args: args{
				fn: func(ctx context.Context) error {
					return customPermanentError{err: spectedErr}
				},
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			this := New(Exponential(), MaxRetries(3))
			if err := this.Do(ctx, tt.args.fn); (err != nil) && !errors.Is(err, spectedErr) {
				t.Errorf("Do() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestBackoff_ErrorWrapping(t *testing.T) {
	ctx := context.Background()
	underErr := errors.New("underlying network error")
	b := New(MaxRetries(2), Interval(1*time.Millisecond))

	err := b.Do(ctx, func(ctx context.Context) error {
		return underErr
	})

	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !errors.Is(err, ErrMaxRetries) {
		t.Errorf("expected error to be ErrMaxRetries, got %v", err)
	}
	if !errors.Is(err, underErr) {
		t.Errorf("expected error to wrap underErr, got %v", err)
	}
}

func TestBackoff_Concurrency(t *testing.T) {
	ctx := context.Background()
	b := New(MaxRetries(3), Interval(1*time.Millisecond))

	const goroutines = 10
	var wg sync.WaitGroup
	wg.Add(goroutines)

	for i := 0; i < goroutines; i++ {
		go func() {
			defer wg.Done()
			var count int
			err := b.Do(ctx, func(ctx context.Context) error {
				count++
				if count < 2 {
					return errors.New("temporary error")
				}
				return nil
			})
			if err != nil {
				t.Errorf("expected no error, got %v", err)
			}
		}()
	}
	wg.Wait()
}

func TestGenericDo(t *testing.T) {
	ctx := context.Background()
	b := New(MaxRetries(3), Interval(1*time.Millisecond))

	var attempts int
	val, err := Do(ctx, b, func(ctx context.Context) (string, error) {
		attempts++
		if attempts < 2 {
			return "", errors.New("temp error")
		}
		return "success", nil
	})

	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if val != "success" {
		t.Errorf("expected 'success', got %v", val)
	}
}

func TestBackoff_MaxAttempts(t *testing.T) {
	ctx := context.Background()
	underErr := errors.New("underlying transient error")
	b := New(MaxAttempts(3), Interval(1*time.Millisecond))

	var attempts int
	err := b.Do(ctx, func(ctx context.Context) error {
		attempts++
		return underErr
	})

	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !errors.Is(err, ErrMaxRetries) {
		t.Errorf("expected error to be ErrMaxRetries, got %v", err)
	}
	if !errors.Is(err, underErr) {
		t.Errorf("expected error to wrap underErr, got %v", err)
	}
	if attempts != 3 {
		t.Errorf("expected exactly 3 attempts, got %d", attempts)
	}
}
