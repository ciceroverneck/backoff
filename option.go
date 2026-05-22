package backoff

import (
	"time"

	"github.com/ciceroverneck/backoff/internal"
)

// Option defines a functional option for configuring BackoffSettings.
type Option func(*internal.BackoffSettings)

// MaxRetries sets the maximum number of retry attempts.
func MaxRetries(v uint) Option {
	return func(args *internal.BackoffSettings) {
		args.MaxRetries = v
	}
}

// Exponential enables exponential backoff behavior.
func Exponential() Option {
	return func(args *internal.BackoffSettings) {
		args.Exponential = true
	}
}

// Notify configures a notification callback triggered on each failed retry.
func Notify(fn NotifyHandle) Option {
	return func(args *internal.BackoffSettings) {
		args.Notify = fn
	}
}

// MaxElapsedTime sets the maximum total duration allowed for retries.
func MaxElapsedTime(duration time.Duration) Option {
	return func(args *internal.BackoffSettings) {
		args.MaxElapsedTime = duration
	}
}

// RandomizationFactor sets the randomization factor to add jitter to the backoff intervals.
func RandomizationFactor(randomizationFactor float64) Option {
	return func(args *internal.BackoffSettings) {
		args.RandomizationFactor = randomizationFactor
	}
}

// Multiplier sets the multiplier used to increase the backoff interval.
func Multiplier(multiplier float64) Option {
	return func(args *internal.BackoffSettings) {
		args.Multiplier = multiplier
	}
}

// MaxInterval sets the maximum duration for a single backoff interval.
func MaxInterval(duration time.Duration) Option {
	return func(args *internal.BackoffSettings) {
		args.MaxInterval = duration
	}
}

// Interval sets the initial backoff interval.
func Interval(duration time.Duration) Option {
	return func(args *internal.BackoffSettings) {
		args.Interval = duration
	}
}
