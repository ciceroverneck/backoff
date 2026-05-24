package backoff

import (
	"time"
)

// Option configures backoff settings.
type Option interface {
	apply(*backoffSettings)
}

type optionFunc func(*backoffSettings)

func (f optionFunc) apply(opts *backoffSettings) {
	f(opts)
}

// MaxAttempts sets the maximum number of attempts (including the initial one).
// If set to 0, there is no attempt limit.
// Default is 0 (unlimited attempts).
func MaxAttempts(v uint) Option {
	return optionFunc(func(args *backoffSettings) {
		args.maxAttempts = v
	})
}

// MaxRetries sets the maximum number of retry attempts.
// If set to 0, there is no retry limit.
// Default is 0 (unlimited retries).
//
// Deprecated: Use MaxAttempts instead to specify the total number of attempts.
func MaxRetries(v uint) Option {
	return optionFunc(func(args *backoffSettings) {
		args.maxRetries = v
	})
}

// Exponential enables exponential backoff behavior.
// If not specified, the backoff interval remains constant at the initial interval.
// Default is false (constant backoff interval).
func Exponential() Option {
	return optionFunc(func(args *backoffSettings) {
		args.exponential = true
	})
}

// Notify configures a notification callback triggered on each failed retry.
// The callback receives the error of the failed attempt, the sleep duration before
// the next attempt, and the attempt count (starting from 1).
// Default is nil (no notification).
func Notify(fn func(err error, duration time.Duration, count uint)) Option {
	return optionFunc(func(args *backoffSettings) {
		args.notify = fn
	})
}

// MaxElapsedTime sets the maximum total duration allowed for retries, starting from
// the initial attempt. If exceeded, retries halt immediately.
// If set to 0, there is no time limit.
// Values less than 0 will be clamped to 0.
// Default is 0 (no time limit).
func MaxElapsedTime(duration time.Duration) Option {
	return optionFunc(func(args *backoffSettings) {
		if duration < 0 {
			duration = 0
		}
		args.maxElapsedTime = duration
	})
}

// RandomizationFactor sets the randomization factor to add jitter to the backoff intervals.
// The jitter adds a random variance between -factor and +factor to each base interval duration.
// The value must be between 0.0 and 1.0. Values outside this range will be clamped to 0.0 or 1.0.
// Default is 0.5 (adding up to ±50% jitter to the interval).
func RandomizationFactor(factor float64) Option {
	return optionFunc(func(args *backoffSettings) {
		if factor < 0 {
			factor = 0
		} else if factor > 1 {
			factor = 1
		}
		args.randomizationFactor = factor
	})
}

// Multiplier sets the multiplier used to increase the backoff interval exponentially.
// The value must be at least 1.0. Values less than 1.0 will be clamped to 1.0.
// Default is 1.5.
func Multiplier(multiplier float64) Option {
	return optionFunc(func(args *backoffSettings) {
		if multiplier < 1.0 {
			multiplier = 1.0
		}
		args.multiplier = multiplier
	})
}

// MaxInterval sets the maximum duration for a single backoff interval.
// Once reached, the interval will not grow any further.
// Values less than 0 will be clamped to 0.
// Default is 60 seconds.
func MaxInterval(duration time.Duration) Option {
	return optionFunc(func(args *backoffSettings) {
		if duration < 0 {
			duration = 0
		}
		args.maxInterval = duration
	})
}

// Interval sets the initial backoff interval.
// Values less than 0 will be clamped to 0.
// Default is 500 milliseconds.
func Interval(duration time.Duration) Option {
	return optionFunc(func(args *backoffSettings) {
		if duration < 0 {
			duration = 0
		}
		args.interval = duration
	})
}
