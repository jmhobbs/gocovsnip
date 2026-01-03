package main

import (
	"encoding/json"
	"errors"
	"os"

	"github.com/goccy/go-yaml"
	"github.com/rs/zerolog/log"
)

func loadConfigIfPresent() (*config, error) {
	cfg := &config{Exclude: []string{}}

	// prefer yaml to json
	f, err := os.Open(".gocovsnip.yaml")
	if err == nil {
		defer f.Close()
		log.Debug().Msg("loading config from .gocovsnip.yaml")

		err = yaml.NewDecoder(f).Decode(cfg)
		return cfg, err
	} else if !os.IsNotExist(err) {
		return nil, err
	}

	f, err = os.Open(".gocovsnip.json")
	if err == nil {
		defer f.Close()
		log.Debug().Msg("loading config from .gocovsnip.json")

		err = json.NewDecoder(f).Decode(cfg)
		return cfg, err
	} else if !os.IsNotExist(err) {
		return nil, err
	}

	log.Debug().Msg("no config file found, proceeding with defaults")

	return cfg, nil
}

// todo: more complex detection
func maybeFindCoverageFile() (string, error) {
	for _, path := range []string{"coverage.out", "cover.out", "coverage.txt"} {
		nfo, err := os.Stat(path)
		if err != nil && !os.IsNotExist(err) {
			return "", err
		}
		if err == nil && !nfo.IsDir() {
			log.Debug().Str("path", path).Msg("autodetected coverage file")
			return path, nil
		}
	}
	return "", errors.New("unable to find coverage file")
}
