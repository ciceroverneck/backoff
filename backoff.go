/*
Package backoff implements a simple exponential backoff algorithm for retrying operations.

Use Do function for retrying operations that may fail.

Simple example:

	boff := backoff.New(
		backoff.Exponential(),
		backoff.MaxAttempts(5),
		backoff.Notify(func(err error, next time.Duration, count uint) {
			log.Println(count, next, err)
		}),
	)
	err := boff.Do(ctx, func(ctx context.Context) error {
		err := performAction()
		if isUnrecoverable(err) {
			return backoff.Permanent(err)
		}
		return err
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

type backoffSettings struct {
	maxRetries          uint
	maxAttempts         uint
	exponential         bool
	notify              func(err error, duration time.Duration, count uint)
	multiplier          float64
	randomizationFactor float64
	maxElapsedTime      time.Duration
	interval            time.Duration
	maxInterval         time.Duration
}

type exponentialBackoff struct {
	opts *backoffSettings
}

// New creates a new Backoff instance with the provided options.
func New(opt ...Option) Backoff {
	args := &backoffSettings{
		maxRetries:          defaultMaxRetries,
		maxAttempts:         0,
		maxElapsedTime:      defaultMaxElapsedTime,
		multiplier:          defaultMultiplier,
		interval:            defaultInterval,
		maxInterval:         defaultMaxInterval,
		randomizationFactor: defaultRandomizationFactor,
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
	var currentInterval = b.opts.interval
	var count uint
	var err error

	var maxAttempts = b.opts.maxAttempts
	if maxAttempts == 0 && b.opts.maxRetries != 0 {
		maxAttempts = b.opts.maxRetries
	}

	var timer *time.Timer

	for {
		if err = fn(ctx); err == nil {
			return nil
		}
		var permErr PermanentError
		if errors.As(err, &permErr) && permErr.Permanent() {
			var wrapper *permanentError
			if errors.As(err, &wrapper) {
				return wrapper.err
			}
			return err
		}

		count++
		if maxAttempts != 0 && count >= maxAttempts {
			return fmt.Errorf("%w: %w", ErrMaxRetries, err)
		}
		if b.opts.maxElapsedTime != 0 && time.Since(start) > b.opts.maxElapsedTime {
			return fmt.Errorf("%w: %w", ErrMaxElapsedTime, err)
		}

		sleepInterval := getRandomValueFromInterval(b.opts.randomizationFactor, currentInterval)

		if b.opts.notify != nil {
			b.opts.notify(err, sleepInterval, count)
		}

		if timer == nil {
			timer = time.NewTimer(sleepInterval)
		} else {
			timer.Reset(sleepInterval)
		}

		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}

		if b.opts.exponential {
			if float64(currentInterval) >= float64(b.opts.maxInterval)/b.opts.multiplier {
				currentInterval = b.opts.maxInterval
			} else {
				currentInterval = time.Duration(float64(currentInterval) * b.opts.multiplier)
			}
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
	if randomizationFactor <= 0 {
		return currentInterval
	}
	delta := randomizationFactor * float64(currentInterval)
	minInterval := float64(currentInterval) - delta
	maxInterval := float64(currentInterval) + delta
	return time.Duration(minInterval + (rand.Float64() * (maxInterval - minInterval)))
}
