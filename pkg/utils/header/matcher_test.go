package header_test

import (
	"errors"
	"net/http"
	"slices"
	"testing"

	"github.com/tomMoulard/htransformation/pkg/tests/assert"
	"github.com/tomMoulard/htransformation/pkg/tests/require"
	"github.com/tomMoulard/htransformation/pkg/types"
	"github.com/tomMoulard/htransformation/pkg/utils/header"
)

func TestMatcher(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		header string
		match  types.HeaderMatch
		want   []string
	}{
		{name: "exact by default", header: "Cookie", want: []string{"Cookie"}},
		{name: "exact", header: "Cookie", match: types.MatchExact, want: []string{"Cookie"}},
		{name: "exact ignores the case", header: "x-app-user", want: []string{"X-App-User"}},
		{name: "exact does not read a regexp", header: "^X-App-"},
		{name: "regexp", header: "^X-App-", match: types.MatchRegexp, want: []string{"X-App-Tenant", "X-App-User"}},
		{name: "regexp is not anchored", header: "Cookie", match: types.MatchRegexp, want: []string{"Cookie", "Set-Cookie"}},
	}

	for _, test := range testCases {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			matcher, err := header.NewMatcher(types.Rule{Header: test.header, HeaderMatch: test.match})
			require.NoError(t, err)

			headers := http.Header{"Cookie": {"a"}, "Set-Cookie": {"b"}, "X-App-User": {"c"}, "X-App-Tenant": {"d"}}

			names := matcher.Names(headers)
			slices.Sort(names)
			assert.Equal(t, test.want, names)

			for name := range headers {
				assert.Equal(t, slices.Contains(test.want, name), matcher.Match(name))
			}
		})
	}
}

func TestMatcherErrors(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		rule types.Rule
		want error
	}{
		{name: "invalid regexp", rule: types.Rule{Header: "(", HeaderMatch: types.MatchRegexp}, want: types.ErrInvalidRegexp},
		{name: "empty regexp", rule: types.Rule{HeaderMatch: types.MatchRegexp}, want: types.ErrMissingRequiredFields},
		{name: "unknown match", rule: types.Rule{Header: "A", HeaderMatch: "Glob"}, want: types.ErrInvalidHeaderMatch},
	}

	for _, test := range testCases {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			_, err := header.NewMatcher(test.rule)
			assert.Equal(t, true, errors.Is(err, test.want))
		})
	}
}
