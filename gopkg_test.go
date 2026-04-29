package gopkg_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/alex-held/gopkg"
)

func TestSearchExtractsImportPaths(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Query().Get("q"); got != "cobra" {
			t.Fatalf("unexpected query: %q", got)
		}

		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`
			<div class="SearchSnippet-headerContainer"><a href="/github.com/spf13/cobra">cobra</a></div>
			<div class="SearchSnippet-headerContainer"><a href="/github.com/spf13/pflag">pflag</a></div>
			<div class="SearchSnippet-headerContainer"><a href="/github.com/spf13/cobra">cobra duplicate</a></div>
		`))
	}))
	defer server.Close()

	client := gopkg.NewClient()
	client.BaseURL = server.URL

	results, err := client.Search(context.Background(), "cobra")
	if err != nil {
		t.Fatalf("Search() error = %v", err)
	}

	want := []string{"github.com/spf13/cobra", "github.com/spf13/pflag"}
	if !reflect.DeepEqual(results, want) {
		t.Fatalf("Search() = %v, want %v", results, want)
	}
}

func TestSearchRejectsEmptyQuery(t *testing.T) {
	t.Parallel()

	_, err := gopkg.Search(context.Background(), "   ")
	if !errors.Is(err, gopkg.ErrEmptyQuery) {
		t.Fatalf("Search() error = %v, want %v", err, gopkg.ErrEmptyQuery)
	}
}

func TestSearchReportsUnexpectedStatus(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "bad gateway", http.StatusBadGateway)
	}))
	defer server.Close()

	client := &gopkg.Client{BaseURL: server.URL}
	_, err := client.Search(context.Background(), "cobra")
	if err == nil {
		t.Fatal("Search() error = nil, want non-nil")
	}
}

func TestFormatResults(t *testing.T) {
	t.Parallel()

	results := []string{"a", "b", "c"}
	tests := []struct {
		name  string
		limit int
		want  string
	}{
		{name: "no limit", limit: -1, want: "a\nb\nc"},
		{name: "zero limit means all", limit: 0, want: "a\nb\nc"},
		{name: "positive limit", limit: 2, want: "a\nb"},
		{name: "oversized limit", limit: 10, want: "a\nb\nc"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := gopkg.FormatResults(results, tt.limit); got != tt.want {
				t.Fatalf("FormatResults(%v, %d) = %q, want %q", results, tt.limit, got, tt.want)
			}
		})
	}
}
