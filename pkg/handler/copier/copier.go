// Package copier copies headers between the request and the response.
package copier

import (
	"fmt"
	"net/http"

	"github.com/tomMoulard/htransformation/pkg/types"
	"github.com/tomMoulard/htransformation/pkg/utils/header"
)

// Copier copies the headers that the rule selects from the response to the request,
// or from the request to the response with SetOnResponse.
// It must run on the response in both cases.
type Copier struct {
	rule    *types.Rule
	matcher *header.Matcher
}

func New(rule types.Rule) (types.Handler, error) {
	matcher, err := header.NewMatcher(rule)
	if err != nil {
		return nil, fmt.Errorf("header matcher: %w", err)
	}

	return &Copier{rule: &rule, matcher: matcher}, nil
}

func (c *Copier) Validate() error {
	if c.rule.Header == "" {
		return types.ErrMissingRequiredFields
	}

	return nil
}

// Handle copies the headers. They replace the ones with the same name.
func (c *Copier) Handle(rw http.ResponseWriter, req *http.Request) {
	from, dest := rw.Header(), req.Header
	if c.rule.SetOnResponse {
		from, dest = dest, from
	}

	for _, name := range c.matcher.Names(from) {
		dest[name] = append([]string(nil), from[name]...)
	}
}
