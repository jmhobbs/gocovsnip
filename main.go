package main

import (
	"bufio"
	"flag"
	"os"
	"strings"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

func main() {
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr})

	var (
		input  = flag.String("input", "", "input filename (default attempts to autodetect)")
		output = flag.String("output", "", "output filename (default stdout)")
		// todo: make this support multiple patterns
		exclude = flag.String("exclude", "", "comma-separated list of patterns to snip")
		verbose = flag.Bool("verbose", false, "enable verbose logging")
	)
	flag.Parse()

	if *verbose {
		zerolog.SetGlobalLevel(zerolog.DebugLevel)
	}

	// find .gocovsnip.[yaml|json]
	cfg, err := loadConfigIfPresent()
	if err != nil {
		log.Fatal().Err(err).Msg("failed to load config")
	}

	// merge flags
	flag.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "input":
			log.Debug().Str("was", cfg.Input).Str("now", *input).Msg("overriding `input` from flag")
			cfg.Input = *input
		case "output":
			log.Debug().Str("was", cfg.Output).Str("now", *output).Msg("overriding `output` from flag")
			cfg.Output = *output
		case "exclude":
			excludePatterns := strings.Split(*exclude, ",")
			log.Debug().Strs("was", cfg.Exclude).Strs("now", excludePatterns).Msg("overriding `exclude` from flag")
			cfg.Exclude = excludePatterns
		}
	})

	// find coverage file if undefined
	if cfg.Input == "" {
		path, err := maybeFindCoverageFile()
		if err != nil {
			log.Fatal().Err(err).Msg("failed to autodetect coverage file")
		}
		cfg.Input = path
	}

	if cfg.Output == "" {
		cfg.Output = cfg.Input + ".snipped"
	}

	// validate & prep config
	if len(cfg.Exclude) == 0 {
		log.Fatal().Msg("no exclude patterns specified; use the -exclude flag or set in a config file")
	}
	err = cfg.compileMatchers()
	if err != nil {
		log.Fatal().Err(err).Msg("failed to compile exclude patterns")
	}

	// snip snip
	src, err := os.Open(cfg.Input)
	if err != nil {
		log.Fatal().Err(err).Str("input", cfg.Input).Msg("failed to open input file")
	}
	defer src.Close()

	sink, err := os.CreateTemp("", "gocovsnip")
	if err != nil {
		log.Fatal().Err(err).Msg("failed to create temp file")
	}

	cleanup := func() {
		if err := sink.Close(); err != nil {
			log.Error().Err(err).Str("path", sink.Name()).Msg("error closing temp file during cleanup")
		}
		if err := os.Remove(sink.Name()); err != nil {
			log.Error().Err(err).Str("path", sink.Name()).Msg("error removing temp file during cleanup")
		}
	}

	scanner := bufio.NewScanner(src)
	for scanner.Scan() {
		if cfg.shouldExclude(scanner.Text()) {
			log.Debug().Str("line", scanner.Text()).Msg("excluding line")
			continue
		}
		_, err = sink.Write(scanner.Bytes())
		if err != nil {
			defer cleanup()
			log.Fatal().Err(err).Msg("error writing to temp file")
		}
		_, err = sink.Write([]byte("\n"))
		if err != nil {
			defer cleanup()
			log.Fatal().Err(err).Msg("error writing to temp file")
		}
	}
	if err := scanner.Err(); err != nil {
		defer cleanup()
		log.Fatal().Err(err).Msg("error reading input file")
	}

	err = sink.Close()
	if err != nil {
		defer os.Remove(sink.Name())
		log.Fatal().Err(err).Msg("error closing temp file")
	}

	os.Rename(sink.Name(), cfg.Output)
	log.Info().Str("output", cfg.Output).Msg("snipping complete!")
}
