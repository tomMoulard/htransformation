package header

import (
	"fmt"
	"net/http"
	"regexp"

	"github.com/tomMoulard/htransformation/pkg/types"
)

// Matcher finds the headers that a rule selects, by exact name or by regexp.
type Matcher struct {
	name   string
	regexp *regexp.Regexp
}

// NewMatcher returns the matcher for the Header and HeaderMatch fields of the rule.
// The match is exact when HeaderMatch is empty.
func NewMatcher(rule types.Rule) (*Matcher, error) {
	switch rule.HeaderMatch {
	case "", types.MatchExact:
		return &Matcher{name: http.CanonicalHeaderKey(rule.Header), regexp: nil}, nil
	case types.MatchRegexp:
		// An empty regexp would match every header.
		if rule.Header == "" {
			return nil, types.ErrMissingRequiredFields
		}

		reg, err := regexp.Compile(rule.Header)
		if err != nil {
			return nil, fmt.Errorf("%w: %q", types.ErrInvalidRegexp, rule.Header)
		}

		return &Matcher{name: "", regexp: reg}, nil
	default:
		return nil, fmt.Errorf("%w: %q: use %s or %s",
			types.ErrInvalidHeaderMatch, rule.HeaderMatch, types.MatchExact, types.MatchRegexp)
	}
}

// Match tells if the rule selects the header with this canonical name.
func (m *Matcher) Match(name string) bool {
	if m.regexp == nil {
		return name == m.name
	}

	return m.regexp.MatchString(name)
}

// Names returns the names of the headers that the rule selects.
func (m *Matcher) Names(headers http.Header) []string {
	if m.regexp == nil {
		if _, ok := headers[m.name]; ok {
			return []string{m.name}
		}

		return nil
	}

	var names []string

	for name := range headers {
		if m.regexp.MatchString(name) {
			names = append(names, name)
		}
	}

	return names
}
