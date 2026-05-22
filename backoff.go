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
	err := boff.Do(ctx, func(ctx) error {
		// if fail
		return err
		// if fail but not retry
		return backoff.Continue(err)
		// if ok
		return nil
	})
*/
package backoff

import (
	"context"
	"errors"
	"math/rand"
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
	ErrMaxRetries = errors.New("")
	// ErrMaxElapsedTime is returned when the maximum elapsed time is reached.
	ErrMaxElapsedTime = errors.New("")
)

// Handle is a function representing the operation to be retried.
type Handle func(ctx context.Context) error

// NotifyHandle is a callback function invoked on each failed retry attempt.
type NotifyHandle func(err error, duration time.Duration, count uint)

// Continue wraps an error to indicate that the backoff loop should stop and return this error immediately without further retries.
func Continue(err error) error {
	return &wrapContinueError{err: err}
}

type wrapContinueError struct {
	err error
}

func (w *wrapContinueError) Error() string {
	return w.err.Error()
}

func (w *wrapContinueError) Unwrap() error {
	return w.err
}

// Backoff manages the settings for exponential backoff retries.
type Backoff struct {
	opts *internal.BackoffSettings
}

// New creates a new Backoff instance with the provided options.
func New(opt ...Option) *Backoff {
	args := &internal.BackoffSettings{
		MaxRetries:          defaultMaxRetries,
		MaxElapsedTime:      defaultMaxElapsedTime,
		Multiplier:          defaultMultiplier,
		Interval:            defaultInterval,
		MaxInterval:         defaultMaxInterval,
		RandomizationFactor: defaultRandomizationFactor,
	}
	for _, setter := range opt {
		setter(args)
	}
	return &Backoff{
		opts: args,
	}
}

// Do executes the handler function within the backoff retry loop.
func (b *Backoff) Do(ctx context.Context, fn Handle) error {
	var start = time.Now()
	var currentInterval = b.opts.Interval
	var count uint
	var err error

	for {
		if err = fn(ctx); err == nil {
			return nil
		}
		var errContinue *wrapContinueError
		if errors.As(err, &errContinue) {
			return errContinue.err
		}

		count++
		if b.opts.MaxRetries != 0 && count >= b.opts.MaxRetries {
			return ErrMaxRetries
		}
		if b.opts.MaxElapsedTime != 0 && time.Since(start) > b.opts.MaxElapsedTime {
			return ErrMaxElapsedTime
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

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(currentInterval):
		}
	}
}

func getRandomValueFromInterval(randomizationFactor float64, currentInterval time.Duration) time.Duration {
	delta := randomizationFactor * float64(currentInterval)
	minInterval := float64(currentInterval) - delta
	maxInterval := float64(currentInterval) + delta
	return time.Duration(minInterval + (rand.New(rand.NewSource(time.Now().UnixNano())).Float64() * (maxInterval - minInterval + 1)))
}
