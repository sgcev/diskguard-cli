package main

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"syscall"
)

const defaultMaxPercent = 85.0

type Config struct {
	Path       string
	MaxPercent float64
}

type Usage struct {
	TotalBytes uint64
	FreeBytes  uint64
	UsedBytes  uint64
	Percent    float64
}

type ThresholdError struct {
	Percent float64
	Max     float64
}

func (e *ThresholdError) Error() string {
	return fmt.Sprintf(`usage %.1f%% exceeds max %.1f%%`, e.Percent, e.Max)
}

func ParseArgs(args []string) (Config, error) {
	cfg := Config{MaxPercent: defaultMaxPercent}
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == `--max` || arg == `-max`:
			if i+1 >= len(args) {
				return Config{}, errors.New(`--max needs a value`)
			}
			i++
			v, err := parseMax(args[i])
			if err != nil {
				return Config{}, err
			}
			cfg.MaxPercent = v
		case strings.HasPrefix(arg, `--max=`):
			v, err := parseMax(strings.TrimPrefix(arg, `--max=`))
			if err != nil {
				return Config{}, err
			}
			cfg.MaxPercent = v
		case strings.HasPrefix(arg, `-max=`):
			v, err := parseMax(strings.TrimPrefix(arg, `-max=`))
			if err != nil {
				return Config{}, err
			}
			cfg.MaxPercent = v
		case arg == `-h` || arg == `--help`:
			return Config{}, errors.New(`usage: diskguard <path> [--max percent]`)
		case strings.HasPrefix(arg, `-`):
			return Config{}, fmt.Errorf(`unknown flag %q`, arg)
		default:
			if cfg.Path != `` {
				return Config{}, errors.New(`expected one mount path`)
			}
			cfg.Path = arg
		}
	}
	if cfg.Path == `` {
		return Config{}, errors.New(`mount path is required`)
	}
	return cfg, nil
}

func parseMax(raw string) (float64, error) {
	v, err := strconv.ParseFloat(raw, 64)
	if err != nil || v <= 0 || v > 100 {
		return 0, errors.New(`max must be between 0 and 100`)
	}
	return v, nil
}

func Measure(path string) (Usage, error) {
	var stat syscall.Statfs_t
	if err := syscall.Statfs(path, &stat); err != nil {
		return Usage{}, fmt.Errorf(`statfs %s: %w`, path, err)
	}
	blockSize := uint64(stat.Bsize)
	total := stat.Blocks * blockSize
	used := (stat.Blocks - stat.Bfree) * blockSize
	free := stat.Bavail * blockSize
	percent, err := PercentUsed(total, used)
	if err != nil {
		return Usage{}, err
	}
	return Usage{
		TotalBytes: total,
		FreeBytes:  free,
		UsedBytes:  used,
		Percent:    percent,
	}, nil
}

func PercentUsed(total, used uint64) (float64, error) {
	if total == 0 {
		return 0, errors.New(`total size is zero`)
	}
	if used > total {
		return 0, errors.New(`used size exceeds total`)
	}
	return (float64(used) / float64(total)) * 100, nil
}

func CheckUsage(percent, max float64) error {
	if percent > max {
		return &ThresholdError{Percent: percent, Max: max}
	}
	return nil
}
