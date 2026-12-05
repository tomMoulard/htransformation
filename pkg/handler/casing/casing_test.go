package casing_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/tomMoulard/htransformation/pkg/handler/casing"
	"github.com/tomMoulard/htransformation/pkg/tests/assert"
	"github.com/tomMoulard/htransformation/pkg/tests/require"
	"github.com/tomMoulard/htransformation/pkg/types"
)

func TestCaseHandler(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name            string
		rule            types.Rule
		requestHeaders  http.Header
		expectedHeaders http.Header
		expectedHost    string
	}{
		{
			name:            "lower",
			rule:            types.Rule{Header: "X-Foo", Value: "lower"},
			requestHeaders:  http.Header{"X-Foo": []string{"HeLLo WoRLD"}},
			expectedHeaders: http.Header{"X-Foo": []string{"hello world"}},
			expectedHost:    "example.com",
		},
		{
			name:            "upper",
			rule:            types.Rule{Header: "X-Foo", Value: "upper"},
			requestHeaders:  http.Header{"X-Foo": []string{"HeLLo WoRLD"}},
			expectedHeaders: http.Header{"X-Foo": []string{"HELLO WORLD"}},
			expectedHost:    "example.com",
		},
		{
			name:            "case of the Value field is ignored",
			rule:            types.Rule{Header: "X-Foo", Value: "Upper"},
			requestHeaders:  http.Header{"X-Foo": []string{"abc"}},
			expectedHeaders: http.Header{"X-Foo": []string{"ABC"}},
			expectedHost:    "example.com",
		},
		{
			name:            "every value of a multi value header",
			rule:            types.Rule{Header: "X-Foo", Value: "lower"},
			requestHeaders:  http.Header{"X-Foo": []string{"A", "B"}},
			expectedHeaders: http.Header{"X-Foo": []string{"a", "b"}},
			expectedHost:    "example.com",
		},
		{
			name: "header regexp matches several headers",
			rule: types.Rule{Header: "^X-", Value: "lower"},
			requestHeaders: http.Header{
				"X-Foo": []string{"FOO"},
				"X-Bar": []string{"BAR"},
				"Other": []string{"OTHER"},
			},
			expectedHeaders: http.Header{
				"X-Foo": []string{"foo"},
				"X-Bar": []string{"bar"},
				"Other": []string{"OTHER"},
			},
			expectedHost: "example.com",
		},
		{
			name:            "no matching header",
			rule:            types.Rule{Header: "^X-Missing$", Value: "upper"},
			requestHeaders:  http.Header{"X-Foo": []string{"abc"}},
			expectedHeaders: http.Header{"X-Foo": []string{"abc"}},
			expectedHost:    "example.com",
		},
		{
			name:            "unicode",
			rule:            types.Rule{Header: "X-Foo", Value: "upper"},
			requestHeaders:  http.Header{"X-Foo": []string{"éß"}},
			expectedHeaders: http.Header{"X-Foo": []string{"Éß"}}, // Go maps rune by rune: no special casing.
			expectedHost:    "example.com",
		},
		{
			name:            "Host header",
			rule:            types.Rule{Header: "^Host$", Value: "upper"},
			requestHeaders:  http.Header{},
			expectedHeaders: http.Header{},
			expectedHost:    "EXAMPLE.COM",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "http://example.com/foo", nil)
			req.Header = test.requestHeaders

			handler, err := casing.New(test.rule)
			require.NoError(t, err)
			require.NoError(t, handler.Validate())

			handler.Handle(nil, req)

			assert.Equal(t, test.expectedHeaders, req.Header)
			assert.Equal(t, test.expectedHost, req.Host)
		})
	}
}

func TestCaseHandlerOnResponse(t *testing.T) {
	t.Parallel()

	rule := types.Rule{Header: "X-Foo", Value: "lower", SetOnResponse: true}

	handler, err := casing.New(rule)
	require.NoError(t, err)

	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "http://example.com/foo", nil)
	req.Header.Set("X-Foo", "REQUEST")

	rw := httptest.NewRecorder()
	rw.Header().Set("X-Foo", "RESPONSE")

	handler.Handle(rw, req)

	assert.Equal(t, "response", rw.Header().Get("X-Foo"))
	assert.Equal(t, "REQUEST", req.Header.Get("X-Foo"))
	assert.Equal(t, "example.com", req.Host)
}

func TestValidation(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name            string
		rule            types.Rule
		wantNewErr      bool
		wantValidateErr bool
	}{
		{
			name:            "empty rule",
			wantValidateErr: true,
		},
		{
			name:            "missing Header",
			rule:            types.Rule{Value: "lower"},
			wantValidateErr: true,
		},
		{
			name:            "missing Value",
			rule:            types.Rule{Header: "X-Foo"},
			wantValidateErr: true,
		},
		{
			name:            "unknown Value",
			rule:            types.Rule{Header: "X-Foo", Value: "title"},
			wantValidateErr: true,
		},
		{
			name:       "invalid Header regexp",
			rule:       types.Rule{Header: "(", Value: "lower"},
			wantNewErr: true,
		},
		{
			name: "valid lower",
			rule: types.Rule{Header: "X-Foo", Value: "lower"},
		},
		{
			name: "valid upper",
			rule: types.Rule{Header: "X-Foo", Value: "UPPER"},
		},
	}

	for _, test := range testCases {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			handler, err := casing.New(test.rule)
			if test.wantNewErr {
				assert.Error(t, err)

				return
			}

			require.NoError(t, err)

			err = handler.Validate()
			if test.wantValidateErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
