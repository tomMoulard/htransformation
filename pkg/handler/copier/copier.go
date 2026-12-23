// Package copier moves response headers to the request.
// The client does not get them, but they appear in the Traefik access logs.
package copier

import (
	"fmt"
	"net/http"
	"regexp"

	"github.com/tomMoulard/htransformation/pkg/types"
)

// Copier copies every response header matching the rule Header regexp to the request.
// It then deletes them from the response, unless the rule has KeepOnResponse.
type Copier struct {
	rule *types.Rule
}

// New returns the handler that copies the headers. It must run on the response.
func New(rule types.Rule) (types.Handler, error) {
	return newCopier(rule)
}

func newCopier(rule types.Rule) (*Copier, error) {
	reg, err := regexp.Compile(rule.Header)
	if err != nil {
		return nil, fmt.Errorf("%w: %s: %q", types.ErrInvalidRegexp, rule.Name, rule.Header)
	}

	rule.Regexp = reg

	return &Copier{rule: &rule}, nil
}

// Validate checks that the rule has a Header. An empty regexp would match every header.
func (c *Copier) Validate() error {
	if c.rule.Header == "" {
		return types.ErrMissingRequiredFields
	}

	return nil
}

// Handle copies the matching response headers. They replace the request headers with the same name.
func (c *Copier) Handle(rw http.ResponseWriter, req *http.Request) {
	headers := rw.Header()

	for name, values := range headers {
		if !c.rule.Regexp.MatchString(name) {
			continue
		}

		req.Header[name] = append([]string(nil), values...)

		if !c.rule.KeepOnResponse {
			delete(headers, name)
		}
	}
}

// Cleaner deletes the request headers that a Copier could write.
// Without it, a client could send these headers and forge the logged values.
type Cleaner struct {
	*Copier
}

// NewCleaner returns the handler that deletes the headers. It must run on the request.
func NewCleaner(rule types.Rule) (types.Handler, error) {
	copier, err := newCopier(rule)
	if err != nil {
		return nil, err
	}

	return &Cleaner{Copier: copier}, nil
}

// Handle deletes the matching request headers.
func (c *Cleaner) Handle(_ http.ResponseWriter, req *http.Request) {
	for name := range req.Header {
		if c.rule.Regexp.MatchString(name) {
			delete(req.Header, name)
		}
	}
}
