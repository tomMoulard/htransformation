package htransformation_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	plug "github.com/tomMoulard/htransformation"
	"github.com/tomMoulard/htransformation/pkg/tests/assert"
	"github.com/tomMoulard/htransformation/pkg/tests/require"
	"github.com/tomMoulard/htransformation/pkg/types"
)

// TestHideAndLogHeaders checks the documented Del, Copy, Del recipe:
// the request keeps the backend values for the access logs, and nobody else gets them.
func TestHideAndLogHeaders(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name       string
		response   string
		wantLogged string
	}{
		{name: "backend value", response: "42", wantLogged: "42"},
		{name: "no backend value"},
	}

	for _, test := range testCases {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			gotBackend := "not called"

			next := http.HandlerFunc(func(rw http.ResponseWriter, req *http.Request) {
				gotBackend = req.Header.Get("X-App-User")

				if test.response != "" {
					rw.Header().Set("X-App-User", test.response)
				}

				rw.WriteHeader(http.StatusOK)
			})

			cfg := plug.CreateConfig()
			cfg.Rules = []types.Rule{
				{Name: "client", Header: "^X-App-", HeaderMatch: types.MatchRegexp, Type: types.Delete},
				{Name: "log", Header: "^X-App-", HeaderMatch: types.MatchRegexp, Type: types.Copy},
				{Name: "hide", Header: "^X-App-", HeaderMatch: types.MatchRegexp, Type: types.Delete, SetOnResponse: true},
			}

			handler, err := plug.New(t.Context(), next, cfg, "copy")
			require.NoError(t, err)

			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
			req.Header.Set("X-App-User", "forged")

			recorder := httptest.NewRecorder()
			handler.ServeHTTP(recorder, req)

			assert.Equal(t, "", gotBackend)
			assert.Equal(t, test.wantLogged, req.Header.Get("X-App-User"))
			assert.Equal(t, "", recorder.Header().Get("X-App-User"))
		})
	}
}

// TestHeaderMatchNotSupported checks that the other rules refuse HeaderMatch instead of ignoring it.
func TestHeaderMatchNotSupported(t *testing.T) {
	t.Parallel()

	for _, ruleType := range []types.RuleType{
		types.Case, types.Join, types.Rename, types.RewriteValueRule, types.Set,
	} {
		t.Run(string(ruleType), func(t *testing.T) {
			t.Parallel()

			cfg := plug.CreateConfig()
			cfg.Rules = []types.Rule{{
				Name: "rule", Header: "A", HeaderMatch: types.MatchExact, Type: ruleType,
				Value: "lower", Sep: ",", Values: []string{"b"},
			}}

			_, err := plug.New(t.Context(), http.NotFoundHandler(), cfg, "match")
			assert.Equal(t, true, errors.Is(err, types.ErrInvalidHeaderMatch))
		})
	}
}
