package tldp_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/tamnd/tldp-cli/tldp"
)

const testHTML = `
<UL>
<LI><P><A HREF="../3-Button-Mouse.html" TARGET="_top">3-Button-Mouse</A>,
<I CLASS="CITETITLE">The 3 Button Serial Mouse mini-HOWTO</I></P></LI>
<LI><P><A HREF="../Bash-Beginners-Guide/index.html" TARGET="_top">Bash-Beginners-Guide</A>,
<I CLASS="CITETITLE">Bash Guide for Beginners</I></P></LI>
<LI><P><A HREF="../C-HOWTO.html" TARGET="_top">C-HOWTO</A>,
<I CLASS="CITETITLE">C Programming HOWTO</I></P></LI>
</UL>
`

func newTestServer(t *testing.T) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/HOWTO/HOWTO-INDEX/howtos.html" {
			_, _ = w.Write([]byte(testHTML))
			return
		}
		http.NotFound(w, r)
	}))
}

func newTestClient(srv *httptest.Server) *tldp.Client {
	cfg := tldp.DefaultConfig()
	cfg.BaseURL = srv.URL
	cfg.Rate = 0
	return tldp.NewClient(cfg)
}

func TestList(t *testing.T) {
	srv := newTestServer(t)
	defer srv.Close()

	c := newTestClient(srv)
	howtos, err := c.List(context.Background(), 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(howtos) != 3 {
		t.Fatalf("got %d HOWTOs, want 3", len(howtos))
	}
	first := howtos[0]
	if first.Name != "3-Button-Mouse" {
		t.Errorf("Name = %q, want %q", first.Name, "3-Button-Mouse")
	}
	if first.Title != "The 3 Button Serial Mouse mini-HOWTO" {
		t.Errorf("Title = %q, want %q", first.Title, "The 3 Button Serial Mouse mini-HOWTO")
	}
	wantURL := "https://tldp.org/HOWTO/3-Button-Mouse.html"
	if first.URL != wantURL {
		t.Errorf("URL = %q, want %q", first.URL, wantURL)
	}
}

func TestListLimit(t *testing.T) {
	srv := newTestServer(t)
	defer srv.Close()

	c := newTestClient(srv)
	howtos, err := c.List(context.Background(), 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(howtos) != 2 {
		t.Fatalf("got %d HOWTOs, want 2", len(howtos))
	}
}

func TestSearch(t *testing.T) {
	srv := newTestServer(t)
	defer srv.Close()

	c := newTestClient(srv)
	howtos, err := c.Search(context.Background(), "bash", 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(howtos) != 1 {
		t.Fatalf("got %d results, want 1", len(howtos))
	}
	if howtos[0].Name != "Bash-Beginners-Guide" {
		t.Errorf("Name = %q, want %q", howtos[0].Name, "Bash-Beginners-Guide")
	}
}
