package gopkg_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"

	"github.com/alex-held/gopkg"
)

func ExampleFormatResults() {
	results := []string{
		"github.com/spf13/cobra",
		"github.com/spf13/pflag",
	}

	fmt.Println(gopkg.FormatResults(results, 1))
	// Output:
	// github.com/spf13/cobra
}

func ExampleClient_Search() {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`
			<div class="SearchSnippet-headerContainer"><a href="/github.com/spf13/cobra">cobra</a></div>
			<div class="SearchSnippet-headerContainer"><a href="/github.com/spf13/pflag">pflag</a></div>
		`))
	}))
	defer server.Close()

	client := gopkg.NewClient()
	client.BaseURL = server.URL

	results, err := client.Search(context.Background(), "cobra")
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	fmt.Println(gopkg.FormatResults(results, -1))
	// Output:
	// github.com/spf13/cobra
	// github.com/spf13/pflag
}
