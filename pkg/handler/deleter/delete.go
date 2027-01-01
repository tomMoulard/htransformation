package deleter

import (
	"fmt"
	"net/http"

	"github.com/tomMoulard/htransformation/pkg/types"
	"github.com/tomMoulard/htransformation/pkg/utils/header"
)

type Deleter struct {
	rule    *types.Rule
	matcher *header.Matcher
}

func New(rule types.Rule) (types.Handler, error) {
	matcher, err := header.NewMatcher(rule)
	if err != nil {
		return nil, fmt.Errorf("header matcher: %w", err)
	}

	return &Deleter{rule: &rule, matcher: matcher}, nil
}

func (d *Deleter) Validate() error {
	return nil
}

func (d *Deleter) Handle(rw http.ResponseWriter, req *http.Request) {
	if d.rule.SetOnResponse {
		for _, name := range d.matcher.Names(rw.Header()) {
			delete(rw.Header(), name)
		}

		return
	}

	// net/http keeps the Host header out of req.Header.
	if d.matcher.Match("Host") {
		header.Delete(req, "Host")
	}

	for _, name := range d.matcher.Names(req.Header) {
		delete(req.Header, name)
	}
}
