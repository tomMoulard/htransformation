package header

import (
	"net/http"
	"strings"
)

// ResolveValue returns the value a rule must use.
// If prefix is not empty and value starts with it, value names another
// header (or "Host"), and ResolveValue returns the value of that header.
// found is false when the named header is not present on the request.
// Otherwise, ResolveValue returns value as is, and found is true.
func ResolveValue(req *http.Request, value, prefix string) (string, bool) {
	if prefix == "" || !strings.HasPrefix(value, prefix) {
		return value, true
	}

	name := strings.TrimPrefix(value, prefix)
	// A value equal to the prefix names no header: keep it as a literal.
	if name == "" {
		return value, true
	}

	if strings.EqualFold(name, "Host") {
		return req.Host, true
	}

	values := req.Header.Values(name)
	if len(values) == 0 {
		return "", false
	}

	return values[0], true
}
