package backoff

import (
	"time"

	"github.com/ciceroverneck/backoff/internal"
)

// Option configures backoff settings.
type Option interface {
	apply(*internal.BackoffSettings)
}

type optionFunc func(*internal.BackoffSettings)

func (f optionFunc) apply(opts *internal.BackoffSettings) {
	f(opts)
}

// MaxRetries sets the maximum number of retry attempts.
func MaxRetries(v uint) Option {
	return optionFunc(func(args *internal.BackoffSettings) {
		args.MaxRetries = v
	})
}

// Exponential enables exponential backoff behavior.
func Exponential() Option {
	return optionFunc(func(args *internal.BackoffSettings) {
		args.Exponential = true
	})
}

// Notify configures a notification callback triggered on each failed retry.
func Notify(fn func(err error, duration time.Duration, count uint)) Option {
	return optionFunc(func(args *internal.BackoffSettings) {
		args.Notify = fn
	})
}

// MaxElapsedTime sets the maximum total duration allowed for retries.
func MaxElapsedTime(duration time.Duration) Option {
	return optionFunc(func(args *internal.BackoffSettings) {
		args.MaxElapsedTime = duration
	})
}

// RandomizationFactor sets the randomization factor to add jitter to the backoff intervals.
func RandomizationFactor(randomizationFactor float64) Option {
	return optionFunc(func(args *internal.BackoffSettings) {
		args.RandomizationFactor = randomizationFactor
	})
}

// Multiplier sets the multiplier used to increase the backoff interval.
func Multiplier(multiplier float64) Option {
	return optionFunc(func(args *internal.BackoffSettings) {
		args.Multiplier = multiplier
	})
}

// MaxInterval sets the maximum duration for a single backoff interval.
func MaxInterval(duration time.Duration) Option {
	return optionFunc(func(args *internal.BackoffSettings) {
		args.MaxInterval = duration
	})
}

// Interval sets the initial backoff interval.
func Interval(duration time.Duration) Option {
	return optionFunc(func(args *internal.BackoffSettings) {
		args.Interval = duration
	})
}
