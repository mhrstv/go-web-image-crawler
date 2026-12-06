package config

import (
	"flag"
	"fmt"
	"net/url"
	"time"
)

const defaultMaxGoroutines = 100

type Options struct {
	URLs          []string
	Workers       int
	MaxGoroutines int
	External      bool
	Timeout       time.Duration
}

func ParseFlags() (Options, error) {
	var opts Options
	flag.IntVar(&opts.Workers, "workers", 5, "worker pool size")
	flag.IntVar(&opts.MaxGoroutines, "max-goroutines", defaultMaxGoroutines, "maximum number of goroutines")
	flag.BoolVar(&opts.External, "external", false, "follow external links")
	flag.DurationVar(&opts.Timeout, "timeout", 2*time.Minute, "crawling timeout")
	flag.Parse()
	opts.URLs = flag.Args()

	if opts.Workers < 1 || opts.Workers > opts.MaxGoroutines {
		return opts, fmt.Errorf("workers must be between 1 and %d", opts.MaxGoroutines)
	}
	for _, raw := range opts.URLs {
		parsed, err := url.Parse(raw)
		if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
			return opts, fmt.Errorf("invalid url: %s", raw)
		}
	}
	return opts, nil
}
