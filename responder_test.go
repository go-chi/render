package render

import (
	"bufio"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestEventStreamFlushesHeadersBeforeFirstEvent(t *testing.T) {
	events := make(chan string, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		DefaultResponder(w, r, events)
	}))
	defer server.Close()
	defer close(events)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, server.URL, nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Accept", "text/event-stream")

	resp, err := server.Client().Do(req)
	if err != nil {
		t.Fatalf("waiting for stream headers: %v", err)
	}
	defer resp.Body.Close()
	if got := resp.Header.Get("Content-Type"); got != "text/event-stream; charset=utf-8" {
		t.Fatalf("Content-Type = %q, want text/event-stream; charset=utf-8", got)
	}

	events <- "ready"
	reader := bufio.NewReader(resp.Body)
	for _, want := range []string{"event: data\n", "data: \"ready\"\n", "\n"} {
		if got, err := reader.ReadString('\n'); err != nil || got != want {
			t.Fatalf("stream line = %q, %v; want %q", got, err, want)
		}
	}
}
