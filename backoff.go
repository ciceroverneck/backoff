/*
Package backoff implements a simple exponential backoff algorithms for retrying operations.

Use Do function for retrying operations that may fail.

Simple example:

	boff := backoff.New(
		backoff.Exponential(),
		backoff.MaxRetries(30),
		backoff.Notify(func(err error, next time.Duration, count uint) {
			log.Println(count, next,  err)
		}),
	)
	err := boff.Do(ctx, func(ctx context.Context) error {
		// if fail
		return err
		// if fail but not retry
		return backoff.Permanent(err)
		// if ok
		return nil
	})

Example using generics to return a value:

	val, err := backoff.Do(ctx, boff, func(ctx context.Context) (string, error) {
		// perform operation that returns (string, error)
		return "result", nil
	})
*/
package backoff

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"time"

	"github.com/ciceroverneck/backoff/internal"
)

const (
	defaultMaxRetries          = 0
	defaultInterval            = 500 * time.Millisecond
	defaultMaxInterval         = 60 * time.Second
	defaultMaxElapsedTime      = 0
	defaultRandomizationFactor = 0.5
	defaultMultiplier          = 1.5
)

var (
	// ErrMaxRetries is returned when the maximum number of retries is reached.
	ErrMaxRetries = errors.New("maximum retries reached")
	// ErrMaxElapsedTime is returned when the maximum elapsed time is reached.
	ErrMaxElapsedTime = errors.New("maximum elapsed time reached")
)

// PermanentError is an interface that errors can implement to indicate that
// the retry loop should stop immediately and return this error.
type PermanentError interface {
	error
	Permanent() bool
}

// Permanent wraps an error to indicate that the retry loop should stop immediately.
func Permanent(err error) error {
	if err == nil {
		return nil
	}
	return &permanentError{err: err}
}

type permanentError struct {
	err error
}

func (e *permanentError) Error() string {
	return e.err.Error()
}

func (e *permanentError) Unwrap() error {
	return e.err
}

func (e *permanentError) Permanent() bool {
	return true
}

// Continue wraps an error to indicate that the backoff loop should stop and return this error immediately without further retries.
//
// Deprecated: use Permanent instead.
func Continue(err error) error {
	return Permanent(err)
}

// Backoff manages the settings for exponential backoff retries.
// A Backoff instance is safe for concurrent use by multiple goroutines.
type Backoff interface {
	Do(ctx context.Context, fn func(context.Context) error) error
}

type exponentialBackoff struct {
	opts *internal.BackoffSettings
}

// New creates a new Backoff instance with the provided options.
func New(opt ...Option) Backoff {
	args := &internal.BackoffSettings{
		MaxRetries:          defaultMaxRetries,
		MaxElapsedTime:      defaultMaxElapsedTime,
		Multiplier:          defaultMultiplier,
		Interval:            defaultInterval,
		MaxInterval:         defaultMaxInterval,
		RandomizationFactor: defaultRandomizationFactor,
	}
	for _, setter := range opt {
		setter.apply(args)
	}
	return &exponentialBackoff{
		opts: args,
	}
}

// Do executes the handler function within the backoff retry loop.
func (b *exponentialBackoff) Do(ctx context.Context, fn func(context.Context) error) error {
	var start = time.Now()
	var currentInterval = b.opts.Interval
	var count uint
	var err error

	for {
		if err = fn(ctx); err == nil {
			return nil
		}
		var permErr PermanentError
		if errors.As(err, &permErr) && permErr.Permanent() {
			if unwrapped := errors.Unwrap(err); unwrapped != nil {
				return unwrapped
			}
			return err
		}

		count++
		if b.opts.MaxRetries != 0 && count >= b.opts.MaxRetries {
			return fmt.Errorf("%w: %w", ErrMaxRetries, err)
		}
		if b.opts.MaxElapsedTime != 0 && time.Since(start) > b.opts.MaxElapsedTime {
			return fmt.Errorf("%w: %w", ErrMaxElapsedTime, err)
		}

		if float64(currentInterval) >= float64(b.opts.MaxInterval)/b.opts.Multiplier {
			currentInterval = b.opts.MaxInterval
		} else if b.opts.Exponential {
			currentInterval = time.Duration(float64(currentInterval) * b.opts.Multiplier)
		}
		currentInterval = getRandomValueFromInterval(b.opts.RandomizationFactor, currentInterval)

		if b.opts.Notify != nil {
			b.opts.Notify(err, currentInterval, count)
		}

		timer := time.NewTimer(currentInterval)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}
}

// Do is a package-level generic function that runs the provided operation within the backoff retry loop
// and returns the value and error from the operation.
func Do[T any](ctx context.Context, b Backoff, fn func(ctx context.Context) (T, error)) (T, error) {
	var result T
	err := b.Do(ctx, func(ctx context.Context) error {
		var runErr error
		result, runErr = fn(ctx)
		return runErr
	})
	if err != nil {
		return result, err
	}
	return result, nil
}

func getRandomValueFromInterval(randomizationFactor float64, currentInterval time.Duration) time.Duration {
	delta := randomizationFactor * float64(currentInterval)
	minInterval := float64(currentInterval) - delta
	maxInterval := float64(currentInterval) + delta
	return time.Duration(minInterval + (rand.Float64() * (maxInterval - minInterval)))
}
