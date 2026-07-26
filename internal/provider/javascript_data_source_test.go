package provider

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExecuteJavaScript(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		source      string
		input       []string
		want        string
		wantSummary string
		wantDetail  string
	}{
		"returns final string expression": {
			source: `
if (!Array.isArray(input)) {
	throw new Error("input must be an array");
}
input.join("|");
`,
			input: []string{"one", "two"},
			want:  "one|two",
		},
		"defaults can be represented by an empty input array": {
			source: `input.length.toString();`,
			want:   "0",
		},
		"transforms a string": {
			source: `
const value = input[0];
value.replace(/[A-Za-z]/g, function (character) {
	const codePoint = character.charCodeAt(0);
	const base = codePoint >= "a".charCodeAt(0) ? "a".charCodeAt(0) : "A".charCodeAt(0);
	return String.fromCharCode((codePoint - base + 13) % 26 + base);
});
`,
			input: []string{"Hello world!"},
			want:  "Uryyb jbeyq!",
		},
		"reports compilation errors": {
			source:      `const =;`,
			wantSummary: "JavaScript compilation error",
		},
		"reports runtime errors": {
			source:      `throw new Error("boom");`,
			wantSummary: "JavaScript runtime error",
			wantDetail:  "boom",
		},
		"rejects non-string results": {
			source:      `42;`,
			wantSummary: "JavaScript return type error",
			wantDetail:  "expected string, got int64",
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			path := filepath.Join(t.TempDir(), "script.js")
			if err := os.WriteFile(path, []byte(test.source), 0o600); err != nil {
				t.Fatalf("write JavaScript fixture: %v", err)
			}

			got, executionError := executeJavaScript(context.Background(), path, test.input)
			if test.wantSummary == "" {
				if executionError != nil {
					t.Fatalf("executeJavaScript() error = %s: %s", executionError.summary, executionError.detail)
				}
				if got != test.want {
					t.Fatalf("executeJavaScript() = %q, want %q", got, test.want)
				}
				return
			}

			if executionError == nil {
				t.Fatalf("executeJavaScript() error = nil, want summary %q", test.wantSummary)
			}
			if executionError.summary != test.wantSummary {
				t.Errorf("executeJavaScript() error summary = %q, want %q", executionError.summary, test.wantSummary)
			}
			if test.wantDetail != "" && !strings.Contains(executionError.detail, test.wantDetail) {
				t.Errorf("executeJavaScript() error detail = %q, want it to contain %q", executionError.detail, test.wantDetail)
			}
		})
	}
}

func TestExecuteJavaScriptReportsReadErrors(t *testing.T) {
	t.Parallel()

	_, executionError := executeJavaScript(context.Background(), filepath.Join(t.TempDir(), "missing.js"), nil)
	if executionError == nil {
		t.Fatal("executeJavaScript() error = nil, want a read error")
	}
	if executionError.summary != "JavaScript file read error" {
		t.Fatalf("executeJavaScript() error summary = %q, want %q", executionError.summary, "JavaScript file read error")
	}
}
