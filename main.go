package main

import (
	"errors"
	"fmt"
	"io"
	"os"
)

const (
	exitOK    = 0
	exitOver  = 1
	exitError = 2
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	cfg, err := ParseArgs(args)
	if err != nil {
		fmt.Fprintln(stderr, `diskguard:`, err)
		return exitError
	}
	usage, err := Measure(cfg.Path)
	if err != nil {
		fmt.Fprintln(stderr, `diskguard:`, err)
		return exitError
	}
	if err := CheckUsage(usage.Percent, cfg.MaxPercent); err != nil {
		var threshold *ThresholdError
		if errors.As(err, &threshold) {
			line := fmt.Sprintf(`guard %s %.1f%% used exceeds max %.1f%%`, cfg.Path, usage.Percent, cfg.MaxPercent)
			fmt.Fprintln(stdout, line)
			return exitOver
		}
		fmt.Fprintln(stderr, `diskguard:`, err)
		return exitError
	}
	line := fmt.Sprintf(`ok %s %.1f%% used (max %.1f%%)`, cfg.Path, usage.Percent, cfg.MaxPercent)
	fmt.Fprintln(stdout, line)
	return exitOK
}
