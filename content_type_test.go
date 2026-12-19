package render

import (
	"mime"
	"net/http"
	"net/http/httptest"
	"testing"
)

type acceptTestPayload struct{ Name string }

func TestDefaultResponderIgnoresEmptyAcceptEntries(t *testing.T) {
	tests := []struct {
		name   string
		accept []string
		want   string
	}{
		{"leading empty entries", []string{", , application/xml"}, "application/xml"},
		{"empty header before XML", []string{" , ", "application/xml"}, "application/xml"},
		{"first nonempty entry wins", []string{"", "application/xml, application/json"}, "application/xml"},
		{"no media type", []string{" , ", ""}, "application/json"},
		{"unsupported first media type", []string{"image/png, application/xml"}, "application/json"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			for _, value := range tt.accept {
				req.Header.Add("Accept", value)
			}
			rec := httptest.NewRecorder()
			DefaultResponder(rec, req, acceptTestPayload{Name: "example"})
			got, _, err := mime.ParseMediaType(rec.Header().Get("Content-Type"))
			if err != nil || got != tt.want {
				t.Fatalf("response Content-Type = %q; want %s", rec.Header().Get("Content-Type"), tt.want)
			}
		})
	}
}
