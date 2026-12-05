package set_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/tomMoulard/htransformation/pkg/handler/set"
	"github.com/tomMoulard/htransformation/pkg/tests/assert"
	"github.com/tomMoulard/htransformation/pkg/tests/require"
	"github.com/tomMoulard/htransformation/pkg/types"
)

func TestSetHandler(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name                string
		rule                types.Rule
		requestHeaders      map[string]string
		wantOnRequest       map[string]string
		wantOnResponse      map[string]string
		wantAbsentOnRequest []string
		expectedHost        string
	}{
		{
			name: "Set one simple",
			rule: types.Rule{
				Header: "X-Test",
				Value:  "Tested",
			},
			requestHeaders: map[string]string{
				"Foo": "Bar",
			},
			wantOnRequest: map[string]string{
				"Foo":    "Bar",
				"X-Test": "Tested",
			},
			expectedHost: "example.com",
		},
		{
			name: "Set already existing simple",
			rule: types.Rule{
				Header: "X-Test",
				Value:  "Tested",
			},
			requestHeaders: map[string]string{
				"Foo":    "Bar",
				"X-Test": "Bar",
			},
			wantOnRequest: map[string]string{
				"Foo":    "Bar",
				"X-Test": "Tested", // Override
			},
			expectedHost: "example.com",
		},
		{
			name: "Set on response",
			rule: types.Rule{
				Header:        "X-Test",
				Value:         "Tested",
				SetOnResponse: true,
			},
			requestHeaders: map[string]string{
				"Foo": "Bar",
			},
			wantOnRequest: map[string]string{
				"Foo": "Bar",
			},
			wantOnResponse: map[string]string{
				"X-Test": "Tested",
			},
			expectedHost: "example.com",
		},
		{
			name: "Set Host header",
			rule: types.Rule{
				Header: "Host",
				Value:  "example.org",
			},
			expectedHost: "example.org",
		},
		{
			name: "Set X-Real-Ip from X-Forwarded-For (issue 54)",
			rule: types.Rule{
				Header:       "X-Real-Ip",
				HeaderPrefix: "^",
				Value:        "^X-Forwarded-For",
			},
			requestHeaders: map[string]string{
				"X-Forwarded-For": "62.123.23.32:63417, 172.22.0.4",
			},
			wantOnRequest: map[string]string{
				"X-Forwarded-For": "62.123.23.32:63417, 172.22.0.4",
				"X-Real-Ip":       "62.123.23.32:63417, 172.22.0.4",
			},
			expectedHost: "example.com",
		},
		{
			name: "Set from a missing header does nothing",
			rule: types.Rule{
				Header:       "X-Real-Ip",
				HeaderPrefix: "^",
				Value:        "^X-Forwarded-For",
			},
			wantOnRequest: map[string]string{
				"X-Real-Ip": "",
			},
			wantAbsentOnRequest: []string{"X-Real-Ip"},
			expectedHost:        "example.com",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "http://example.com/foo", nil)
			require.NoError(t, err)

			for hName, hVal := range test.requestHeaders {
				req.Header.Add(hName, hVal)
			}

			setHandler, err := set.New(test.rule)
			require.NoError(t, err)

			rw := httptest.NewRecorder()
			setHandler.Handle(rw, req)

			for hName, hVal := range test.wantOnRequest {
				assert.Equal(t, hVal, req.Header.Get(hName))
			}

			for _, hName := range test.wantAbsentOnRequest {
				_, ok := req.Header[http.CanonicalHeaderKey(hName)]
				assert.Equal(t, false, ok)
			}

			for hName, hVal := range test.wantOnResponse {
				assert.Equal(t, hVal, rw.Header().Get(hName))
			}

			assert.Equal(t, test.expectedHost, req.Host)
			assert.Equal(t, "example.com", req.URL.Host)
		})
	}
}

func TestValidation(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		rule    types.Rule
		wantErr bool
	}{
		{
			name:    "no rules",
			wantErr: true,
		},
		{
			name: "missing Header value",
			rule: types.Rule{
				Type: types.Set,
			},
			wantErr: true,
		},
		{
			name: "valid rule",
			rule: types.Rule{
				Header: "not-empty",
				Type:   types.Set,
			},
			wantErr: false,
		},
	}

	for _, test := range testCases {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			setHandler, err := set.New(test.rule)
			require.NoError(t, err)

			err = setHandler.Validate()
			t.Log(err)

			if test.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
