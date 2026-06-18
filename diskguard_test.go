package main

import (
	"errors"
	"math"
	"testing"
)

func TestParseArgs(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		want    Config
		wantErr bool
	}{
		{name: `path and max`, args: []string{`/var`, `--max`, `85`}, want: Config{Path: `/var`, MaxPercent: 85}},
		{name: `equals form`, args: []string{`/var`, `--max=90.5`}, want: Config{Path: `/var`, MaxPercent: 90.5}},
		{name: `default max`, args: []string{`/`}, want: Config{Path: `/`, MaxPercent: defaultMaxPercent}},
		{name: `missing path`, args: []string{`--max`, `70`}, wantErr: true},
		{name: `bad max`, args: []string{`/var`, `--max`, `101`}, wantErr: true},
		{name: `two paths`, args: []string{`/var`, `/home`}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseArgs(tt.args)
			if tt.wantErr {
				if err == nil {
					t.Fatalf(`expected error`)
				}
				return
			}
			if err != nil {
				t.Fatalf(`unexpected error: %v`, err)
			}
			if got != tt.want {
				t.Fatalf(`got %+v, want %+v`, got, tt.want)
			}
		})
	}
}

func TestPercentUsed(t *testing.T) {
	tests := []struct {
		name    string
		total   uint64
		used    uint64
		want    float64
		wantErr bool
	}{
		{name: `half`, total: 100, used: 50, want: 50},
		{name: `quarter`, total: 200, used: 50, want: 25},
		{name: `zero total`, total: 0, used: 1, wantErr: true},
		{name: `used over total`, total: 10, used: 11, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := PercentUsed(tt.total, tt.used)
			if tt.wantErr {
				if err == nil {
					t.Fatalf(`expected error`)
				}
				return
			}
			if err != nil {
				t.Fatalf(`unexpected error: %v`, err)
			}
			if math.Abs(got-tt.want) > 0.0001 {
				t.Fatalf(`got %.4f, want %.4f`, got, tt.want)
			}
		})
	}
}

func TestCheckUsage(t *testing.T) {
	tests := []struct {
		name    string
		percent float64
		max     float64
		wantErr bool
	}{
		{name: `below`, percent: 50, max: 85},
		{name: `equal`, percent: 85, max: 85},
		{name: `above`, percent: 86, max: 85, wantErr: true},
		{name: `decimal`, percent: 90.5, max: 90, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := CheckUsage(tt.percent, tt.max)
			if tt.wantErr {
				if err == nil {
					t.Fatalf(`expected threshold error`)
				}
				var threshold *ThresholdError
				if !errors.As(err, &threshold) {
					t.Fatalf(`got %T, want *ThresholdError`, err)
				}
				return
			}
			if err != nil {
				t.Fatalf(`unexpected error: %v`, err)
			}
		})
	}
}
