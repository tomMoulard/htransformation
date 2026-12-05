// Package casing changes the case of header values.
package casing

import (
	"fmt"
	"net/http"
	"regexp"
	"strings"

	"github.com/tomMoulard/htransformation/pkg/types"
)

const (
	lower = "lower"
	upper = "upper"
)

// Casing applies a case conversion to the values of every header matching the rule Header regexp.
type Casing struct {
	rule    *types.Rule
	convert func(string) string
}

// New returns a Casing handler for the rule.
func New(rule types.Rule) (types.Handler, error) {
	reg, err := regexp.Compile(rule.Header)
	if err != nil {
		return nil, fmt.Errorf("%w: %s: %q", types.ErrInvalidRegexp, rule.Name, rule.Header)
	}

	rule.Regexp = reg

	var convert func(string) string

	switch strings.ToLower(rule.Value) {
	case lower:
		convert = strings.ToLower
	case upper:
		convert = strings.ToUpper
	}

	return &Casing{rule: &rule, convert: convert}, nil
}

// Validate checks that the rule has a Header and a known Value.
func (c *Casing) Validate() error {
	if c.rule.Header == "" || c.rule.Value == "" {
		return types.ErrMissingRequiredFields
	}

	if c.convert == nil {
		return fmt.Errorf("%w: %q, want %q or %q", types.ErrInvalidValue, c.rule.Value, lower, upper)
	}

	return nil
}

// Handle converts the matching header values in place.
func (c *Casing) Handle(rw http.ResponseWriter, req *http.Request) {
	if c.rule.SetOnResponse {
		c.convertHeaders(rw.Header())

		return
	}

	c.convertHeaders(req.Header)

	// Go moves the Host header out of req.Header into req.Host.
	if c.rule.Regexp.MatchString("Host") {
		req.Host = c.convert(req.Host)
	}
}

func (c *Casing) convertHeaders(headers http.Header) {
	for name, values := range headers {
		if !c.rule.Regexp.MatchString(name) {
			continue
		}

		for i, value := range values {
			values[i] = c.convert(value)
		}
	}
}
