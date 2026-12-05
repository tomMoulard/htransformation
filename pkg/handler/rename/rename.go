package rename

import (
	"fmt"
	"net/http"
	"regexp"

	"github.com/tomMoulard/htransformation/pkg/types"
	"github.com/tomMoulard/htransformation/pkg/utils/header"
)

type Rename struct {
	rule *types.Rule
}

func New(rule types.Rule) (types.Handler, error) {
	re, err := regexp.Compile(rule.Header)
	if err != nil {
		return nil, fmt.Errorf("%w: %s", types.ErrInvalidRegexp, rule.Name)
	}

	rule.Regexp = re

	return &Rename{rule: &rule}, nil
}

func (r *Rename) Validate() error {
	if r.rule.Value == "" {
		return types.ErrMissingRequiredFields
	}

	return nil
}

func (r *Rename) Handle(rw http.ResponseWriter, req *http.Request) {
	if r.rule.SetOnResponse {
		r.handleResponse(rw.Header())

		return
	}

	originalHost := req.Header.Get("Host") // Eventually X-Forwarded-Host
	req.Header.Set("Host", req.Host)

	for headerName, headerValues := range req.Header {
		if matched := r.rule.Regexp.Match([]byte(headerName)); !matched {
			continue
		}

		header.Delete(req, headerName)

		for _, val := range headerValues {
			header.Set(req, r.rule.Value, val)
		}
	}

	req.Header.Set("Host", originalHost)
}

// handleResponse renames the response headers that match the rule.
func (r *Rename) handleResponse(headers http.Header) {
	matches := make(map[string][]string)

	for headerName, headerValues := range headers {
		if r.rule.Regexp.MatchString(headerName) {
			matches[headerName] = headerValues
		}
	}

	for headerName, headerValues := range matches {
		headers.Del(headerName)

		for _, val := range headerValues {
			headers.Set(r.rule.Value, val)
		}
	}
}
