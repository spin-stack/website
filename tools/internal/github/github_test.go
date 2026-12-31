package github

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// serve is a client of a server that has one release, v20260101.01, whose asset tool is body.
func serve(t *testing.T, body []byte) *Client {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/repos/o/r/releases/tags/v20260101.01":
			_, _ = w.Write([]byte(`{"assets":[{"id":7,"name":"tool"}]}`))
		case "/repos/o/r/releases/assets/7":
			_, _ = w.Write(body)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	return &Client{Base: srv.URL, HTTP: srv.Client()}
}

// A release's asset arrives whole at the size of spin's CLI, which is past the 32 MiB an answer
// was once cut at with no error.
func TestAnAssetArrivesWhole(t *testing.T) {
	want := bytes.Repeat([]byte("spin"), 10<<20)
	got, err := serve(t, want).ReleaseAsset(context.Background(), "o/r", "v20260101.01", "tool")
	if err != nil || !bytes.Equal(got, want) {
		t.Errorf("ReleaseAsset = %d bytes, %v; want the %d it holds", len(got), err, len(want))
	}
}

// An answer past the limit is an error: its first part is not what was asked for.
func TestAnAnswerPastTheLimitIsAnError(t *testing.T) {
	was := maxBody
	maxBody = 64
	t.Cleanup(func() { maxBody = was })
	for _, c := range []struct {
		size int
		want string
	}{{64, ""}, {65, "over 64 bytes"}} {
		got, err := serve(t, bytes.Repeat([]byte("x"), c.size)).ReleaseAsset(context.Background(), "o/r", "v20260101.01", "tool")
		switch {
		case c.want == "" && (err != nil || len(got) != c.size):
			t.Errorf("%d bytes: got %d, %v", c.size, len(got), err)
		case c.want != "" && (err == nil || !strings.Contains(err.Error(), c.want)):
			t.Errorf("%d bytes: got %d, %v; want an error saying %q", c.size, len(got), err, c.want)
		}
	}
}
