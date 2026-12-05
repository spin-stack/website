package main

import (
	"encoding/json"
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
