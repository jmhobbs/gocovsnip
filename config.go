package main

import (
	"fmt"
	"regexp"
	"strings"
)

type config struct {
	// input coverage file, if empty we will attempt to autodetect
	Input string
	// output file, if empty we write to <input>.snipped
	Output string
	// package patterns to exclude from the coverage file, * is wildcard
	Exclude []string
	// internal, compiled versions of the above
	matchers []*regexp.Regexp
}

func (c *config) compileMatchers() error {
	for _, pattern := range c.Exclude {
		// : is not allowed
		rePattern := strings.ReplaceAll(pattern, ":", "")
		// allow wildcards but nothing else
		rePattern = "^" + strings.ReplaceAll(regexp.QuoteMeta(pattern), `\*`, ".*") + ":"
		matcher, err := regexp.Compile(rePattern)
		if err != nil {
			return fmt.Errorf("error compiling exclude pattern %q: %w", pattern, err)
		}
		c.matchers = append(c.matchers, matcher)
	}
	return nil
}

func (c *config) shouldExclude(line string) bool {
	for _, matcher := range c.matchers {
		if matcher.MatchString(line) {
			return true
		}
	}
	return false
}
