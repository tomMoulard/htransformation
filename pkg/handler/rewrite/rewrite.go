package rewrite

import (
	"fmt"
	"net/http"
	"regexp"
	"strings"

	"github.com/tomMoulard/htransformation/pkg/types"
	"github.com/tomMoulard/htransformation/pkg/utils/header"
)

type Rewrite struct {
	rule            *types.Rule
	ruleValueRegexp *regexp.Regexp
}

func New(rule types.Rule) (types.Handler, error) {
	reg, err := regexp.Compile(rule.Header)
	if err != nil {
		return nil, fmt.Errorf("%w: %s: %q", types.ErrInvalidRegexp, rule.Name, rule.Header)
	}

	rule.Regexp = reg

	reg, err = regexp.Compile(rule.Value)
	if err != nil {
		return nil, fmt.Errorf("%w: %s: %q", types.ErrInvalidRegexp, rule.Name, rule.Value)
	}

	return &Rewrite{
		rule:            &rule,
		ruleValueRegexp: reg,
	}, nil
}

// Validate requires a Value pattern. An empty ValueReplace is valid: it removes the match.
func (r *Rewrite) Validate() error {
	if r.rule.Value == "" {
		return fmt.Errorf("%w: Value", types.ErrMissingRequiredFields)
	}

	return nil
}

func (r *Rewrite) Handle(rw http.ResponseWriter, req *http.Request) {
	headers := req.Header
	if r.rule.SetOnResponse {
		headers = rw.Header()
	}

	originalHost := req.Header.Get("Host") // Eventually X-Forwarded-Host
	req.Header.Set("Host", req.Host)

	for headerName, headerValues := range headers {
		if matched := r.rule.Regexp.Match([]byte(headerName)); !matched {
			continue
		}

		if r.rule.SetOnResponse {
			rw.Header().Del(headerName)
		} else {
			header.Delete(req, headerName)
		}

		for _, headerValue := range headerValues {
			replacedValue := r.replaceHeaderValue(headerValue)
			if r.rule.SetOnResponse {
				rw.Header().Add(headerName, replacedValue)
			} else {
				header.Add(req, headerName, replacedValue)
			}
		}
	}

	req.Header.Set("Host", originalHost)
}

func (r *Rewrite) replaceHeaderValue(headerValue string) string {
	return r.ruleValueRegexp.ReplaceAllStringFunc(headerValue, func(match string) string {
		captures := r.ruleValueRegexp.FindStringSubmatch(match)
		if len(captures) == 0 || captures[0] == "" {
			return match
		}

		replaced := r.rule.ValueReplace

		for j, capture := range captures[1:] {
			replaced = strings.ReplaceAll(replaced, fmt.Sprintf("$%d", j+1), capture)
		}

		return replaced
	})
}
