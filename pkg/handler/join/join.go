package join

import (
	"net/http"
	"strings"

	"github.com/tomMoulard/htransformation/pkg/types"
)

type Join struct {
	rule *types.Rule
}

func New(rule types.Rule) (types.Handler, error) {
	return &Join{rule: &rule}, nil
}

func (j *Join) Validate() error {
	if len(j.rule.Values) == 0 || j.rule.Sep == "" {
		return types.ErrMissingRequiredFields
	}

	return nil
}

func (j *Join) Handle(rw http.ResponseWriter, req *http.Request) {
	if j.rule.SetOnResponse {
		j.handleResponse(rw.Header())

		return
	}

	var val []string
	if strings.EqualFold(j.rule.Header, "Host") {
		val = []string{req.Host}
	} else {
		var ok bool

		val, ok = req.Header[j.rule.Header]
		if !ok {
			return
		}
	}

	newHeaderVal := j.join(val[0], func(name string) string {
		if strings.EqualFold(name, "Host") {
			return req.Host
		}

		return req.Header.Get(name)
	})

	if strings.EqualFold(j.rule.Header, "Host") {
		req.Host = newHeaderVal
	} else {
		req.Header.Set(j.rule.Header, newHeaderVal)
	}
}

// handleResponse joins the values into the response header named by the rule.
// The header prefix values are read from the response headers.
func (j *Join) handleResponse(headers http.Header) {
	val := headers.Values(j.rule.Header)
	if len(val) == 0 {
		return
	}

	headers.Set(j.rule.Header, j.join(val[0], headers.Get))
}

// join appends every rule value to first, separated by the rule separator.
// lookup reads the header that a prefixed rule value refers to.
func (j *Join) join(first string, lookup func(string) string) string {
	var builder strings.Builder

	builder.WriteString(first)

	for _, value := range j.rule.Values {
		builder.WriteString(j.rule.Sep)
		builder.WriteString(getValue(value, j.rule.HeaderPrefix, lookup))
	}

	return builder.String()
}

// getValue checks if prefix exists, the given prefix is present,
// and then proceeds to read the existing header (after stripping the prefix)
// to return as value.
func getValue(ruleValue, valueIsHeaderPrefix string, lookup func(string) string) string {
	actualValue := ruleValue

	if valueIsHeaderPrefix != "" && strings.HasPrefix(ruleValue, valueIsHeaderPrefix) {
		header := strings.TrimPrefix(ruleValue, valueIsHeaderPrefix)
		// If the resulting value after removing the prefix is empty,
		// we return the actual value,
		// which is the prefix itself.
		// This is because doing a lookup("") would not fly well.
		if header == "" {
			return actualValue
		}

		actualValue = lookup(header)
	}

	return actualValue
}
