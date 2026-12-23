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

func TestCopierHandler(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name             string
		deleteOnResponse bool
		wantResponse     http.Header
	}{
		{
			name:         "copy",
			wantResponse: http.Header{"X-App-User": {"1", "2"}, "Other": {"kept"}},
		},
		{
			name:             "copy and delete",
			deleteOnResponse: true,
			wantResponse:     http.Header{"Other": {"kept"}},
		},
	}

	for _, test := range testCases {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			handler, err := copier.New(types.Rule{Header: "^X-App-", DeleteOnResponse: test.deleteOnResponse})
			require.NoError(t, err)
			require.NoError(t, handler.Validate())

			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
			req.Header = http.Header{"X-App-User": {"forged"}, "Foo": {"bar"}}

			recorder := httptest.NewRecorder()
			recorder.Header()["X-App-User"] = []string{"1", "2"}
			recorder.Header().Set("Other", "kept")

			handler.Handle(recorder, req)

			assert.Equal(t, http.Header{"X-App-User": {"1", "2"}, "Foo": {"bar"}}, req.Header)
			assert.Equal(t, test.wantResponse, recorder.Header())
		})
	}
}

func TestCleanerHandler(t *testing.T) {
	t.Parallel()

	handler, err := copier.NewCleaner(types.Rule{Header: "^X-App-"})
	require.NoError(t, err)

	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
	req.Header = http.Header{"X-App-User": {"forged"}, "Foo": {"bar"}}

	handler.Handle(httptest.NewRecorder(), req)

	assert.Equal(t, http.Header{"Foo": {"bar"}}, req.Header)
}

func TestValidation(t *testing.T) {
	t.Parallel()

	handler, err := copier.New(types.Rule{})
	require.NoError(t, err)
	assert.Error(t, handler.Validate())

	_, err = copier.New(types.Rule{Header: "("})
	assert.Error(t, err)

	_, err = copier.NewCleaner(types.Rule{Header: "("})
	assert.Error(t, err)
}
