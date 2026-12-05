package header_test

import (
	"net/http"
	"testing"

	"github.com/tomMoulard/htransformation/pkg/tests/assert"
	"github.com/tomMoulard/htransformation/pkg/tests/require"
	"github.com/tomMoulard/htransformation/pkg/utils/header"
)

func TestResolveValue(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		value     string
		prefix    string
		wantValue string
		wantFound bool
	}{
		{name: "no prefix", value: "^X-Source", wantValue: "^X-Source", wantFound: true},
		{name: "literal value", value: "Foo", prefix: "^", wantValue: "Foo", wantFound: true},
		{name: "value equal to prefix", value: "^", prefix: "^", wantValue: "^", wantFound: true},
		{name: "other header", value: "^X-Source", prefix: "^", wantValue: "first", wantFound: true},
		{name: "other header case insensitive", value: "^x-source", prefix: "^", wantValue: "first", wantFound: true},
		{name: "host", value: "^Host", prefix: "^", wantValue: "example.com", wantFound: true},
		{name: "missing header", value: "^X-Missing", prefix: "^", wantValue: "", wantFound: false},
		{name: "empty header is found", value: "^X-Empty", prefix: "^", wantValue: "", wantFound: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "http://example.com/", nil)
			require.NoError(t, err)

			req.Header.Add("X-Source", "first")
			req.Header.Add("X-Source", "second")
			req.Header.Set("X-Empty", "")

			gotValue, gotFound := header.ResolveValue(req, test.value, test.prefix)
			assert.Equal(t, test.wantValue, gotValue)
			assert.Equal(t, test.wantFound, gotFound)
		})
	}
}
