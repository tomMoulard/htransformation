package htransformation

import (
	"bufio"
	"context"
	"fmt"
	"net"
	"net/http"

	"github.com/tomMoulard/htransformation/pkg/handler/casing"
	"github.com/tomMoulard/htransformation/pkg/handler/copier"
	"github.com/tomMoulard/htransformation/pkg/handler/deleter"
	"github.com/tomMoulard/htransformation/pkg/handler/join"
	"github.com/tomMoulard/htransformation/pkg/handler/rename"
	"github.com/tomMoulard/htransformation/pkg/handler/rewrite"
	"github.com/tomMoulard/htransformation/pkg/handler/set"
	"github.com/tomMoulard/htransformation/pkg/types"
)

// HeadersTransformation holds the necessary components of a Traefik plugin.
type HeadersTransformation struct {
	name         string
	next         http.Handler
	reqHandlers  []types.Handler
	respHandlers []types.Handler
}

// Config holds configuration to be passed to the plugin.
type Config struct {
	Rules []types.Rule
}

// CreateConfig populates the Config data object.
func CreateConfig() *Config {
	return &Config{
		Rules: []types.Rule{},
	}
}

// New instantiates and returns the required components used to handle an HTTP request.
func New(_ context.Context, next http.Handler, config *Config, name string) (http.Handler, error) {
	handlerBuilder := map[types.RuleType]func(types.Rule) (types.Handler, error){
		types.Case:              casing.New,
		types.Delete:            deleter.New,
		types.Join:              join.New,
		types.Rename:            rename.New,
		types.ResponseToRequest: copier.New,
		types.RewriteValueRule:  rewrite.New,
		types.Set:               set.New,
	}

	reqHandlers := make([]types.Handler, 0, len(config.Rules))
	respHandlers := make([]types.Handler, 0, len(config.Rules))

	for index, rule := range config.Rules {
		// ResponseToRequest works on both sides: it cleans the request, then copies from the response.
		if rule.Type == types.ResponseToRequest {
			rule.SetOnResponse = true

			if !rule.KeepOnRequest {
				cleaner, err := copier.NewCleaner(rule)
				if err != nil {
					return nil, fmt.Errorf("%w: %s", err, rule.Name)
				}

				reqHandlers = append(reqHandlers, cleaner)
			}
		}

		newHandler, ok := handlerBuilder[rule.Type]
		if !ok {
			return nil, invalidRuleTypeError(index, rule)
		}

		handler, err := newHandler(rule)
		if err != nil {
			return nil, fmt.Errorf("%w: %s", err, rule.Name)
		}

		err = handler.Validate()
		if err != nil {
			return nil, fmt.Errorf("%w: %s", err, rule.Name)
		}

		if rule.SetOnResponse {
			respHandlers = append(respHandlers, handler)
		} else {
			reqHandlers = append(reqHandlers, handler)
		}
	}

	return &HeadersTransformation{
		name:         name,
		next:         next,
		reqHandlers:  reqHandlers,
		respHandlers: respHandlers,
	}, nil
}

// invalidRuleTypeError explains why a rule has no known type.
// An empty Type usually means the rule fields sit under a "Rule:" key (issue #107).
func invalidRuleTypeError(index int, rule types.Rule) error {
	if rule.Type == "" {
		return fmt.Errorf(
			"%w: rule %d (%q) has no Type: "+
				"put Name, Header, Type and the other fields directly in each item of Rules, not under a %q key",
			types.ErrInvalidRuleType, index, rule.Name, "Rule:")
	}

	return fmt.Errorf("%w: rule %d (%q) has Type %q: use one of %s, %s, %s, %s, %s, %s",
		types.ErrInvalidRuleType, index, rule.Name, rule.Type,
		types.Delete, types.Join, types.Rename, types.ResponseToRequest, types.RewriteValueRule, types.Set)
}

// ServeHTTP iterates over every header to match the ones specified in the config and
// returns nothing if regexp failed.
func (u *HeadersTransformation) ServeHTTP(responseWriter http.ResponseWriter, request *http.Request) {
	for _, handler := range u.reqHandlers {
		handler.Handle(responseWriter, request)
	}

	wrappedResponseWriter := newWrappedResponseWriter(responseWriter, func(rw http.ResponseWriter) {
		for _, handler := range u.respHandlers {
			handler.Handle(rw, request)
		}
	})

	u.next.ServeHTTP(wrappedResponseWriter, request)

	// The next handler can return without a call to Write or WriteHeader.
	// net/http then sends the header itself, so the response rules must run now.
	wrappedResponseWriter.handleResponseHeader()
}

type wrappedResponseWriter struct {
	rw         http.ResponseWriter
	handler    func(http.ResponseWriter)
	headerSent bool
}

func newWrappedResponseWriter(rw http.ResponseWriter, handler func(http.ResponseWriter)) *wrappedResponseWriter {
	return &wrappedResponseWriter{
		rw:         rw,
		handler:    handler,
		headerSent: false,
	}
}

func (wrw *wrappedResponseWriter) Header() http.Header {
	return wrw.rw.Header()
}

func (wrw *wrappedResponseWriter) Write(p []byte) (int, error) {
	wrw.handleResponseHeader()

	n, err := wrw.rw.Write(p)
	if err != nil {
		return 0, fmt.Errorf("write response: %w", err)
	}

	return n, nil
}

func (wrw *wrappedResponseWriter) WriteHeader(statusCode int) {
	wrw.handleResponseHeader()
	wrw.rw.WriteHeader(statusCode)
}

func (wrw *wrappedResponseWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	hijacker, ok := wrw.rw.(http.Hijacker)
	if !ok {
		return nil, nil, types.ErrNotHTTPHijacker
	}

	conn, rw, err := hijacker.Hijack()
	if err != nil {
		return nil, nil, fmt.Errorf("hijack: %w", err)
	}

	return conn, rw, nil
}

func (wrw *wrappedResponseWriter) handleResponseHeader() {
	if wrw.headerSent {
		return
	}

	wrw.headerSent = true
	wrw.handler(wrw.rw)
}
