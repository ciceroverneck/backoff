package backoff

import (
	"reflect"
	"testing"
	"time"
)

func TestExponential(t *testing.T) {
	tests := []struct {
		opt  Option
		want bool
	}{
		{
			opt:  Exponential(),
			want: true,
		},
	}

	for _, test := range tests {
		got := backoffSettings{}
		test.opt.apply(&got)
		if got.exponential != test.want {
			t.Errorf("backoffSettings.exponential = %v, want %v", got.exponential, test.want)
		}
	}
}

func TestInterval(t *testing.T) {
	tests := []struct {
		opt  Option
		want time.Duration
	}{
		{
			opt:  Interval(time.Second * 3),
			want: time.Second * 3,
		},
		{
			opt:  Interval(time.Second),
			want: time.Second,
		},
		{
			opt:  Interval(-time.Second),
			want: 0,
		},
	}

	for _, test := range tests {
		got := backoffSettings{}
		test.opt.apply(&got)
		if got.interval != test.want {
			t.Errorf("backoffSettings.interval = %v, want %v", got.interval, test.want)
		}
	}
}

func TestMaxElapsedTime(t *testing.T) {
	tests := []struct {
		opt  Option
		want time.Duration
	}{
		{
			opt:  MaxElapsedTime(time.Second * 3),
			want: time.Second * 3,
		},
		{
			opt:  MaxElapsedTime(time.Second),
			want: time.Second,
		},
		{
			opt:  MaxElapsedTime(-time.Second),
			want: 0,
		},
	}

	for _, test := range tests {
		got := backoffSettings{}
		test.opt.apply(&got)
		if got.maxElapsedTime != test.want {
			t.Errorf("backoffSettings.maxElapsedTime = %v, want %v", got.maxElapsedTime, test.want)
		}
	}
}

func TestMaxInterval(t *testing.T) {
	tests := []struct {
		opt  Option
		want time.Duration
	}{
		{
			opt:  MaxInterval(time.Second * 3),
			want: time.Second * 3,
		},
		{
			opt:  MaxInterval(time.Second),
			want: time.Second,
		},
		{
			opt:  MaxInterval(-time.Second),
			want: 0,
		},
	}

	for _, test := range tests {
		got := backoffSettings{}
		test.opt.apply(&got)
		if got.maxInterval != test.want {
			t.Errorf("backoffSettings.maxInterval = %v, want %v", got.maxInterval, test.want)
		}
	}
}

func TestMaxRetries(t *testing.T) {
	tests := []struct {
		opt  Option
		want uint
	}{
		{
			opt:  MaxRetries(10),
			want: 10,
		},
		{
			opt:  MaxRetries(2220),
			want: 2220,
		},
	}

	for _, test := range tests {
		got := backoffSettings{}
		test.opt.apply(&got)
		if got.maxRetries != test.want {
			t.Errorf("backoffSettings.maxRetries = %v, want %v", got.maxRetries, test.want)
		}
	}
}

func TestMaxAttempts(t *testing.T) {
	tests := []struct {
		opt  Option
		want uint
	}{
		{
			opt:  MaxAttempts(10),
			want: 10,
		},
		{
			opt:  MaxAttempts(2220),
			want: 2220,
		},
	}

	for _, test := range tests {
		got := backoffSettings{}
		test.opt.apply(&got)
		if got.maxAttempts != test.want {
			t.Errorf("backoffSettings.maxAttempts = %v, want %v", got.maxAttempts, test.want)
		}
	}
}

func TestMultiplier(t *testing.T) {
	tests := []struct {
		opt  Option
		want float64
	}{
		{
			opt:  Multiplier(10.0),
			want: 10.0,
		},
		{
			opt:  Multiplier(2.220),
			want: 2.220,
		},
		{
			opt:  Multiplier(0.5),
			want: 1.0,
		},
	}

	for _, test := range tests {
		got := backoffSettings{}
		test.opt.apply(&got)
		if got.multiplier != test.want {
			t.Errorf("backoffSettings.multiplier = %v, want %v", got.multiplier, test.want)
		}
	}
}

func TestNotify(t *testing.T) {
	fn := func(err error, duration time.Duration, count uint) {}
	tests := []struct {
		opt  Option
		want func(error, time.Duration, uint)
	}{
		{
			opt:  Notify(fn),
			want: fn,
		},
		{
			opt:  Notify(nil),
			want: nil,
		},
	}

	for _, test := range tests {
		got := backoffSettings{}
		test.opt.apply(&got)
		if reflect.ValueOf(got.notify).Pointer() != reflect.ValueOf(test.want).Pointer() {
			t.Errorf("backoffSettings.notify = %p, want %p", got.notify, test.want)
		}
	}
}

func TestRandomizationFactor(t *testing.T) {
	tests := []struct {
		opt  Option
		want float64
	}{
		{
			opt:  RandomizationFactor(22.22),
			want: 1.0,
		},
		{
			opt:  RandomizationFactor(-0.5),
			want: 0.0,
		},
		{
			opt:  RandomizationFactor(0.5),
			want: 0.5,
		},
	}

	for _, test := range tests {
		got := backoffSettings{}
		test.opt.apply(&got)
		if got.randomizationFactor != test.want {
			t.Errorf("backoffSettings.randomizationFactor = %v, want %v", got.randomizationFactor, test.want)
		}
	}
}
