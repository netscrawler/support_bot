package httplib

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type decodeInner struct {
	X int `json:"x"`
}

type decodeTarget struct {
	Name  string        `json:"name"`
	Inner *decodeInner  `json:"inner"`
	Items []decodeInner `json:"items"`
}

func TestDecode(t *testing.T) {
	const ctJSON = "application/json"

	tests := []struct {
		name     string
		body     string
		ct       string
		max      int64
		wantCode int
		wantKind string
	}{
		{"valid", `{"name":"alice"}`, ctJSON, 1024, 0, ""},
		{
			"valid charset",
			`{"name":"alice"}`,
			"application/json; charset=UTF-8",
			1024,
			0,
			"",
		},
		{
			"too large",
			`{"name":"aaaaaaaaaaaaaaaaaaaa"}`,
			ctJSON,
			5,
			413,
			"body_too_large",
		},
		{"empty", ``, ctJSON, 1024, 400, "invalid_json"},
		{"whitespace only", " \n\t", ctJSON, 1024, 400, "invalid_json"},
		{
			"no content type",
			`{"name":"a"}`,
			"",
			1024,
			415,
			"unsupported_media_type",
		},
		{
			"text/plain",
			`{"name":"a"}`,
			"text/plain",
			1024,
			415,
			"unsupported_media_type",
		},
		{
			"latin1 charset",
			`{"name":"a"}`,
			"application/json; charset=latin1",
			1024,
			415,
			"unsupported_media_type",
		},
		{
			"invalid utf8",
			"{\"name\":\"\xff\"}",
			ctJSON,
			1024,
			400,
			"invalid_json",
		},
		{"malformed", `{not json`, ctJSON, 1024, 400, "invalid_json"},
		{
			"trailing value",
			`{"name":"a"}{"name":"b"}`,
			ctJSON,
			1024,
			400,
			"invalid_json",
		},
		{"trailing garbage", `{} x`, ctJSON, 1024, 400, "invalid_json"},
		{
			"duplicate top-level",
			`{"name":"a","name":"b"}`,
			ctJSON,
			1024,
			400,
			"invalid_json",
		},
		{
			"duplicate nested",
			`{"name":"a","inner":{"x":1,"x":2}}`,
			ctJSON,
			1024,
			400,
			"invalid_json",
		},
		{
			"duplicate in array",
			`{"items":[{"x":1,"x":2}]}`,
			ctJSON,
			1024,
			400,
			"invalid_json",
		},
		{
			"same keys in different objects",
			`{"inner":{"x":1},"items":[{"x":1},{"x":2}]}`,
			ctJSON,
			1024,
			0,
			"",
		},
		{"unknown field", `{"nope":1}`, ctJSON, 1024, 400, "unknown_field"},
		{
			"key case smuggling",
			`{"name":"a","NAME":"b"}`,
			ctJSON,
			1024,
			400,
			"unknown_field",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(
				http.MethodPost,
				"/",
				strings.NewReader(tt.body),
			)
			if tt.ct != "" {
				req.Header.Set("Content-Type", tt.ct)
			}

			_, herr := Decode[decodeTarget](req, tt.max)
			if tt.wantCode == 0 {
				if herr != nil {
					t.Fatalf("unexpected error: %v", herr)
				}

				return
			}

			if herr == nil {
				t.Fatal("expected an error, got nil")
			}

			if herr.Code != tt.wantCode || herr.Kind != tt.wantKind {
				t.Fatalf(
					"got %d/%s, want %d/%s",
					herr.Code,
					herr.Kind,
					tt.wantCode,
					tt.wantKind,
				)
			}
		})
	}
}
