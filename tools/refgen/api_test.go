package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTypeOf(t *testing.T) {
	link := map[string]string{"#/components/schemas/spin.v1.Host": "/reference/api/hostservice/#gethost"}
	for name, tc := range map[string]struct{ schema, want string }{
		"a reference":            {`{"$ref": "#/components/schemas/spin.v1.Host"}`, "[Host](/reference/api/hostservice/#gethost)"},
		"a reference in allOf":   {`{"allOf": [{"$ref": "#/components/schemas/spin.v1.Host"}]}`, "[Host](/reference/api/hostservice/#gethost)"},
		"a float":                {`{"type": "number", "format": "double"}`, "number (double)"},
		"a float or its strings": {`{"oneOf": [{"type": "number", "format": "double"}, {"type": "string", "enum": ["NaN", "Infinity", "-Infinity"]}]}`, "number (double) or one of `NaN`, `Infinity`, `-Infinity`"},
		"nothing said":           {`{}`, "any"},
	} {
		t.Run(name, func(t *testing.T) {
			var s apiSchema
			if err := json.Unmarshal([]byte(tc.schema), &s); err != nil {
				t.Fatal(err)
			}
			if got := typeOf(&s, link); got != tc.want {
				t.Errorf("typeOf(%s) = %q, want %q", tc.schema, got, tc.want)
			}
		})
	}
}

// A streaming procedure has no plain-JSON body, and its page still says what it takes and
// returns, and that it is a stream.
func TestAStreamingProcedureIsDocumentedFromItsConnectBody(t *testing.T) {
	spin := t.TempDir()
	body := func(name string) string {
		return `{"content": {"application/connect+json": {"schema": {"$ref": "#/components/schemas/spin.v1.` + name + `"}}}}`
	}
	doc := `{
		"tags": [{"name": "ChangeService"}],
		"paths": {"/spin.v1.ChangeService/WatchChanges": {"post": {
			"tags": ["ChangeService"], "summary": "WatchChanges",
			"requestBody": ` + body("WatchChangesRequest") + `,
			"responses": {"200": ` + body("WatchChangesResponse") + `}}}},
		"components": {"schemas": {
			"spin.v1.WatchChangesRequest": {"type": "object", "properties": {"since": {"type": "string"}}},
			"spin.v1.WatchChangesResponse": {"type": "object", "properties": {"change": {"type": "string"}}}}}}`
	if err := os.MkdirAll(filepath.Join(spin, filepath.Dir(openAPIPath)), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(spin, openAPIPath), []byte(doc), 0o644); err != nil {
		t.Fatal(err)
	}
	pages, err := apiPages(spin)
	if err != nil {
		t.Fatal(err)
	}
	page := string(pages[filepath.Join("api", "changeservice.md")])
	for _, want := range []string{"`since`", "`change`", "`application/connect+json`"} {
		if !strings.Contains(page, want) {
			t.Errorf("the WatchChanges page does not say %s:\n%s", want, page)
		}
	}
}
