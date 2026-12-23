package htransformation_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	plug "github.com/tomMoulard/htransformation"
	"github.com/tomMoulard/htransformation/pkg/tests/assert"
	"github.com/tomMoulard/htransformation/pkg/tests/require"
	"github.com/tomMoulard/htransformation/pkg/types"
)

// TestResponseToRequest checks what the service gets, and the request headers
// that remain for the access logs, when the client forges a header.
func TestResponseToRequest(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name          string
		keepOnRequest bool
		response      string
		wantService   string
		wantLogged    string
	}{
		{name: "response value", response: "real", wantLogged: "real"},
		{name: "no response value"},
		{name: "keep, response value", keepOnRequest: true, response: "real", wantService: "forged", wantLogged: "real"},
		{name: "keep, no response value", keepOnRequest: true, wantService: "forged", wantLogged: "forged"},
	}

	for _, test := range testCases {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			var gotService string

			next := http.HandlerFunc(func(rw http.ResponseWriter, req *http.Request) {
				gotService = req.Header.Get("X-App-User")

				if test.response != "" {
					rw.Header().Set("X-App-User", test.response)
				}

				rw.WriteHeader(http.StatusOK)
			})

			cfg := plug.CreateConfig()
			cfg.Rules = []types.Rule{{
				Name:             "log",
				Header:           "^X-App-",
				Type:             types.ResponseToRequest,
				DeleteOnResponse: true,
				KeepOnRequest:    test.keepOnRequest,
			}}

			handler, err := plug.New(t.Context(), next, cfg, "response-to-request")
			require.NoError(t, err)

			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
			req.Header.Set("X-App-User", "forged")

			recorder := httptest.NewRecorder()
			handler.ServeHTTP(recorder, req)

			assert.Equal(t, test.wantService, gotService)
			assert.Equal(t, test.wantLogged, req.Header.Get("X-App-User"))
			assert.Equal(t, "", recorder.Header().Get("X-App-User"))
		})
	}
}
