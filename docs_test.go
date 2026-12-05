package htransformation_test

import (
	"bytes"
	"fmt"
	"net/http"
	"os"
	"regexp"
	"testing"

	plug "github.com/tomMoulard/htransformation"
	"github.com/tomMoulard/htransformation/pkg/tests/require"
	"gopkg.in/yaml.v3"
)

// yamlBlock matches a fenced YAML code block in a Markdown file.
var yamlBlock = regexp.MustCompile("(?s)```\\s*ya?ml\\s*\n(.*?)```")

// TestDocumentedConfigurations makes sure that every rule shown to users
// builds a working middleware. See https://github.com/tomMoulard/htransformation/issues/38.
func TestDocumentedConfigurations(t *testing.T) {
	t.Parallel()

	readme, err := os.ReadFile("README.md")
	require.NoError(t, err)

	sources := map[string][]byte{
		".traefik.yml":               nil,
		"rules-htransformation.yaml": nil,
	}
	for name := range sources {
		sources[name], err = os.ReadFile(name)
		require.NoError(t, err)
	}

	for i, match := range yamlBlock.FindAllSubmatch(readme, -1) {
		sources[fmt.Sprintf("README.md block %02d", i)] = match[1]
	}

	ruleLists := 0

	for name, content := range sources {
		var doc any

		err := yaml.Unmarshal(content, &doc)
		if err != nil {
			t.Fatalf("%s is not valid YAML: %v\n%s", name, err, content)
		}

		for _, rules := range findRuleLists(doc) {
			ruleLists++

			t.Run(name, func(t *testing.T) {
				t.Parallel()

				raw, err := yaml.Marshal(rules)
				require.NoError(t, err)

				// KnownFields rejects a rule nested under an unknown key, such as "Rule:".
				dec := yaml.NewDecoder(bytes.NewReader(raw))
				dec.KnownFields(true)

				cfg := plug.CreateConfig()

				err = dec.Decode(&cfg.Rules)
				if err != nil {
					t.Fatalf("cannot decode rules: %v\n%s", err, raw)
				}

				for _, rule := range cfg.Rules {
					if rule.Type == "" {
						t.Fatalf("rule %q has no Type in:\n%s", rule.Name, raw)
					}
				}

				_, err = plug.New(t.Context(), http.NotFoundHandler(), cfg, "docs")
				if err != nil {
					t.Fatalf("cannot build the middleware: %v\n%s", err, raw)
				}
			})
		}
	}

	if ruleLists < 10 {
		t.Fatalf("found %d rule lists in the documentation, want at least 10", ruleLists)
	}
}

// findRuleLists returns every list of rules in a decoded YAML document:
// the value of each "Rules" key, or the document itself when it is a list of maps.
func findRuleLists(doc any) [][]any {
	switch node := doc.(type) {
	case []any:
		if len(node) > 0 {
			if _, ok := node[0].(map[string]any); ok {
				return [][]any{node}
			}
		}

		return nil
	case map[string]any:
		var lists [][]any

		for key, value := range node {
			if key == "Rules" {
				if list, ok := value.([]any); ok {
					lists = append(lists, list)
				}

				continue
			}

			lists = append(lists, findRuleLists(value)...)
		}

		return lists
	default:
		return nil
	}
}
