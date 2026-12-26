package copier_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/tomMoulard/htransformation/pkg/handler/copier"
	"github.com/tomMoulard/htransformation/pkg/tests/assert"
	"github.com/tomMoulard/htransformation/pkg/tests/require"
	"github.com/tomMoulard/htransformation/pkg/types"
)

func TestCopyHandler(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name         string
		rule         types.Rule
		wantRequest  http.Header
		wantResponse http.Header
	}{
		{
			name:         "response to request",
			rule:         types.Rule{Header: "X-App-User"},
			wantRequest:  http.Header{"X-App-User": {"1", "2"}, "X-Req": {"req"}},
			wantResponse: http.Header{"X-App-User": {"1", "2"}, "X-App-Tenant": {"acme"}},
		},
		{
			name:         "response to request with a regexp",
			rule:         types.Rule{Header: "^X-App-", HeaderMatch: types.MatchRegexp},
			wantRequest:  http.Header{"X-App-User": {"1", "2"}, "X-App-Tenant": {"acme"}, "X-Req": {"req"}},
			wantResponse: http.Header{"X-App-User": {"1", "2"}, "X-App-Tenant": {"acme"}},
		},
		{
			name:         "request to response",
			rule:         types.Rule{Header: "X-App-User", SetOnResponse: true},
			wantRequest:  http.Header{"X-App-User": {"client"}, "X-Req": {"req"}},
			wantResponse: http.Header{"X-App-User": {"client"}, "X-App-Tenant": {"acme"}},
		},
		{
			name:         "missing header",
			rule:         types.Rule{Header: "X-Req"},
			wantRequest:  http.Header{"X-App-User": {"client"}, "X-Req": {"req"}},
			wantResponse: http.Header{"X-App-User": {"1", "2"}, "X-App-Tenant": {"acme"}},
		},
	}

	for _, test := range testCases {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			handler, err := copier.New(test.rule)
			require.NoError(t, err)
			require.NoError(t, handler.Validate())

			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
			req.Header = http.Header{"X-App-User": {"client"}, "X-Req": {"req"}}

			recorder := httptest.NewRecorder()
			recorder.Header()["X-App-User"] = []string{"1", "2"}
			recorder.Header()["X-App-Tenant"] = []string{"acme"}

			handler.Handle(recorder, req)

			assert.Equal(t, test.wantRequest, req.Header)
			assert.Equal(t, test.wantResponse, recorder.Header())
		})
	}
}

func TestValidation(t *testing.T) {
	t.Parallel()

	handler, err := copier.New(types.Rule{})
	require.NoError(t, err)
	assert.Error(t, handler.Validate())

	_, err = copier.New(types.Rule{Header: "(", HeaderMatch: types.MatchRegexp})
	assert.Error(t, err)
}
