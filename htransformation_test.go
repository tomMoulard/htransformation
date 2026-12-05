package htransformation_test

import (
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"testing"

	plug "github.com/tomMoulard/htransformation"
	"github.com/tomMoulard/htransformation/pkg/tests/assert"
	"github.com/tomMoulard/htransformation/pkg/tests/require"
	"github.com/tomMoulard/htransformation/pkg/types"
)

func TestValidation(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		config  *plug.Config
		wantErr bool
	}{
		{
			name:    "no rules",
			config:  &plug.Config{},
			wantErr: false,
		},
		{
			name: "no rules type",
			config: &plug.Config{
				Rules: []types.Rule{
					{
						Name: "no rule",
					},
				},
			},
			wantErr: true,
		},
		{
			name: "invalid rules type",
			config: &plug.Config{
				Rules: []types.Rule{
					{
						Name: "invalid rule",
						Type: "THIS IS NOT A VALID RULE TYPE",
					},
				},
			},
			wantErr: true,
		},
		{
			name: "missing type",
			config: &plug.Config{
				Rules: []types.Rule{
					{
						Name:   "rule with no type",
						Header: "not-empty",
					},
				},
			},
			wantErr: true,
		},
		{
			name: "valid rule",
			config: &plug.Config{
				Rules: []types.Rule{
					{
						Name:   "delete rule",
						Header: "not-empty",
						Type:   types.Delete,
					},
					{
						Name:   "join Rule",
						Header: "not-empty",
						Values: []string{"not-empty"},
						Sep:    "not-empty",
						Type:   types.Join,
					},
					{
						Name:         "rewrite rule",
						Header:       "not-empty",
						ValueReplace: "not-empty",
						Value:        "not-empty",
						Type:         types.RewriteValueRule,
					},
					{
						Name:   "set rule",
						Header: "not-empty",
						Value:  "not-empty",
						Type:   types.Set,
					},
					{
						Name:   "case rule",
						Header: "not-empty",
						Value:  "lower",
						Type:   types.Case,
					},
				},
			},
			wantErr: false,
		},
		{
			name: "invalid case rule value",
			config: &plug.Config{
				Rules: []types.Rule{
					{
						Name:   "case rule",
						Header: "not-empty",
						Value:  "not-a-case",
						Type:   types.Case,
					},
				},
			},
			wantErr: true,
		},
	}

	for _, test := range testCases {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			_, err := plug.New(t.Context(), nil, test.config, "test")
			if test.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestHeaderRules(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name             string
		rule             types.Rule
		wantErr          bool
		additionalHeader map[string]string
	}{
		{
			name: "set rule",
			rule: types.Rule{
				Name:   "set rule",
				Header: "not-empty",
				Value:  "not-empty",
				Type:   types.Set,
			},
			wantErr: false,
		},
		{
			name: "rename rule",
			rule: types.Rule{
				Name:   "rename rule",
				Header: "not-empty",
				Value:  "not-empty",
				Type:   types.Rename,
			},
			additionalHeader: map[string]string{
				"Referer": "http://foo.bar",
			},
			wantErr: false,
		},
		{
			name: "rewrite rule",
			rule: types.Rule{
				Name:         "rewrite rule",
				Header:       "not-empty",
				Value:        "not-empty",
				ValueReplace: "not-empty",
				Type:         types.RewriteValueRule,
			},
			additionalHeader: map[string]string{
				"Referer": "http://foo.bar",
			},
			wantErr: false,
		},
	}

	for _, test := range testCases {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			cfg := plug.CreateConfig()
			cfg.Rules = []types.Rule{test.rule}

			next := http.HandlerFunc(func(http.ResponseWriter, *http.Request) {})

			handler, err := plug.New(t.Context(), next, cfg, "demo-plugin")
			require.NoError(t, err)

			recorder := httptest.NewRecorder()

			req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "http://localhost", nil)
			require.NoError(t, err)

			for key, value := range test.additionalHeader {
				req.Header.Set(key, value)
			}

			handler.ServeHTTP(recorder, req)
			result := recorder.Result()
			statusCode := result.StatusCode
			require.NoError(t, result.Body.Close())

			if test.wantErr {
				assert.Equal(t, http.StatusInternalServerError, statusCode)
			} else {
				assert.Equal(t, http.StatusOK, statusCode)
			}
		})
	}
}

func TestSetOnResponse(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name             string
		headerName       string
		headerValue      string
		rule             types.Rule
		expectedNewValue string
	}{
		{
			name:        "set rule",
			headerName:  "Header-A",
			headerValue: "valueA",
			rule: types.Rule{
				Name:          "set rule",
				Header:        "Header-A",
				Value:         "newValue",
				Type:          types.Set,
				SetOnResponse: true,
			},
			expectedNewValue: "newValue",
		},
		{
			name:        "rewrite rule",
			headerName:  "Header-A",
			headerValue: "valueAA",
			rule: types.Rule{
				Name:          "rewrite rule",
				Header:        "Header-A",
				Value:         `value([\w\W]+)`,
				ValueReplace:  "newValue-$1",
				Type:          types.RewriteValueRule,
				SetOnResponse: true,
			},
			expectedNewValue: "newValue-AA",
		},
		{
			name:        "case rule",
			headerName:  "Header-A",
			headerValue: "MixedCase",
			rule: types.Rule{
				Name:          "case rule",
				Header:        "Header-A",
				Value:         "lower",
				Type:          types.Case,
				SetOnResponse: true,
			},
			expectedNewValue: "mixedcase",
		},
	}

	for _, test := range testCases {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			cfg := plug.CreateConfig()
			cfg.Rules = []types.Rule{test.rule}

			next := http.HandlerFunc(func(rw http.ResponseWriter, _ *http.Request) {
				rw.Header().Add(test.headerName, test.headerValue)
				rw.WriteHeader(http.StatusOK)
			})

			handler, err := plug.New(t.Context(), next, cfg, "demo-plugin")
			require.NoError(t, err)

			recorder := httptest.NewRecorder()

			req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "http://localhost", nil)
			require.NoError(t, err)

			handler.ServeHTTP(recorder, req)
			resp := recorder.Result()
			statusCode := resp.StatusCode
			require.NoError(t, resp.Body.Close())

			assert.Equal(t, http.StatusOK, statusCode)

			assert.Equal(t, test.expectedNewValue, resp.Header.Get(test.rule.Header))
		})
	}
}

// TestSetOnResponseUpstreamHeaders covers issue #51: the response rules must
// see the headers that the upstream response brings, not only the ones that
// exist before the next handler runs.
func TestSetOnResponseUpstreamHeaders(t *testing.T) {
	t.Parallel()

	rule := types.Rule{
		Name:          "rewrite location",
		Header:        "Location",
		Value:         `^http://backend\.internal(.*)$`,
		ValueReplace:  "https://public.example$1",
		Type:          types.RewriteValueRule,
		SetOnResponse: true,
	}

	testCases := []struct {
		name string
		next func(t *testing.T) http.Handler
	}{
		{
			name: "reverse proxy forwards an upstream redirect",
			next: func(t *testing.T) http.Handler {
				t.Helper()

				upstream := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, _ *http.Request) {
					rw.Header().Set("Location", "http://backend.internal/login")
					rw.WriteHeader(http.StatusFound)
				}))
				t.Cleanup(upstream.Close)

				upstreamURL, err := url.Parse(upstream.URL)
				require.NoError(t, err)

				return httputil.NewSingleHostReverseProxy(upstreamURL)
			},
		},
		{
			name: "next handler sets the header and never writes",
			next: func(t *testing.T) http.Handler {
				t.Helper()

				return http.HandlerFunc(func(rw http.ResponseWriter, _ *http.Request) {
					rw.Header().Set("Location", "http://backend.internal/login")
				})
			},
		},
	}

	for _, test := range testCases {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			cfg := plug.CreateConfig()
			cfg.Rules = []types.Rule{rule}

			handler, err := plug.New(t.Context(), test.next(t), cfg, "demo-plugin")
			require.NoError(t, err)

			front := httptest.NewServer(handler)
			t.Cleanup(front.Close)

			client := &http.Client{
				CheckRedirect: func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse },
			}

			req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, front.URL, nil)
			require.NoError(t, err)

			resp, err := client.Do(req)
			require.NoError(t, err)
			require.NoError(t, resp.Body.Close())

			assert.Equal(t, "https://public.example/login", resp.Header.Get("Location"))
		})
	}
}

// TestSetRealIPFromForwardedFor runs the two README rules for issue 54 in order.
func TestSetRealIPFromForwardedFor(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name          string
		forwardedFor  []string
		wantRealIP    string
		wantRealIPSet bool
	}{
		{
			name:          "ip and port first",
			forwardedFor:  []string{"62.123.23.32:63417, 172.22.0.4"},
			wantRealIP:    "62.123.23.32",
			wantRealIPSet: true,
		},
		{
			name:          "ip only",
			forwardedFor:  []string{"62.123.23.32, 172.22.0.4"},
			wantRealIP:    "62.123.23.32",
			wantRealIPSet: true,
		},
		{name: "single ip", forwardedFor: []string{"62.123.23.32"}, wantRealIP: "62.123.23.32", wantRealIPSet: true},
		{name: "no header", wantRealIPSet: false},
	}

	cfg := plug.CreateConfig()
	cfg.Rules = []types.Rule{
		{
			Name:         "Set X-Real-Ip",
			Header:       "X-Real-Ip",
			HeaderPrefix: "^",
			Value:        "^X-Forwarded-For",
			Type:         types.Set,
		},
		{
			Name:         "Keep the first IP in X-Real-Ip",
			Header:       "X-Real-Ip",
			Value:        `^\s*([^,:\s]+).*$`,
			ValueReplace: "$1",
			Type:         types.RewriteValueRule,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			var gotReq *http.Request

			next := http.HandlerFunc(func(_ http.ResponseWriter, req *http.Request) { gotReq = req })

			handler, err := plug.New(t.Context(), next, cfg, "issue-54")
			require.NoError(t, err)

			req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "http://localhost/", nil)
			require.NoError(t, err)

			for _, v := range test.forwardedFor {
				req.Header.Add("X-Forwarded-For", v)
			}

			handler.ServeHTTP(httptest.NewRecorder(), req)

			_, ok := gotReq.Header["X-Real-Ip"]
			assert.Equal(t, test.wantRealIPSet, ok)
			assert.Equal(t, test.wantRealIP, gotReq.Header.Get("X-Real-IP"))

			if len(test.forwardedFor) > 0 {
				assert.Equal(t, test.forwardedFor[0], gotReq.Header.Get("X-Forwarded-For"))
			}
		})
	}
}
