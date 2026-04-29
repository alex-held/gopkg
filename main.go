package main

import (
	"bytes"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/exec"
	"strconv"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/charmbracelet/log"
)

var limit = -1
var verbose = false

// TIP <p>To run your code, right-click the code and select <b>Run</b>.</p> <p>Alternatively, click
// the <icon src="AllIcons.Actions.Execute"/> icon in the gutter and select the <b>Run</b> menu item from here.</p>
func main() {
	if len(os.Args) < 2 {
		log.Fatal(`
Usage: gopkg <PACKAGE_NAME>
Example: gopkg pflag

Arguments:
-v, --verbose  		verbose logging
-l, --limit			max number of packages to show
`)
	}
	query := parseArgs()

	packages, err := queryPackages(query)
	if err != nil {
		log.Fatal("failed to query packages", "query", query, "error", err)
	}

	out := formatOutput(packages)
	if hasFzf() {
		fmt.Println(fzfed(out))
	} else {
		fmt.Println(out)
	}
}

func parseArgs() string {
	query := os.Args[1]

	limit = getFlagValue("-l", "--limit", -1, strconv.Atoi)
	verbose = getFlagValue("-v", "--verbose", false, strconv.ParseBool)

	if verbose {
		log.SetLevel(log.DebugLevel)
	}

	return query
}

type flagParserFn[T any] func(s string) (out T, err error)

func getFlagValue[T any](flagShort, flagLong string, def T, parser flagParserFn[T]) T {
	args := os.Args[2:]
	for i := 0; i < len(args); i++ {

		if args[i] == flagShort || args[i] == flagLong || len(args) < i {
			v, err := parser(args[i+1])
			log.Debug("flag found", "flag", flagLong, "value", args[i+1])
			if err != nil {
				log.Fatal("failed to parse flag. must be an integer", "failed_value", os.Args[i+1], "error", err)
			}

			return v
		}
	}

	return def
}

func formatOutput(packages []string) string {
	if limit > 0 {
		slog.Debug("applying limit to results", "limit", limit, "original_count", len(packages))
		packages = packages[:min(limit, len(packages))]
	}

	sb := strings.Builder{}
	for _, result := range packages {
		sb.WriteString(result + "\n")
	}

	return strings.TrimSpace(sb.String())
}

func queryPackages(query string) ([]string, error) {
	response, err := http.Get(fmt.Sprintf("https://pkg.go.dev/search?q=%s", query))
	if err != nil {
		log.Fatal("failed to fetch package", "query", query, "error", err)
	}

	var results []string
	doc, _ := goquery.NewDocumentFromReader(response.Body)
	doc.Find(".SearchSnippet-headerContainer a").Each(func(i int, s *goquery.Selection) {
		href, _ := s.Attr("href")
		candidate := strings.TrimLeft(href, "/")
		log.Debug("found package: ", "import", candidate)
		results = append(results, candidate)
	})
	return results, nil
}

func fzfed(results string) string {
	cmd := exec.Command("fzf")
	cmd.Stdin = strings.NewReader(results)

	// Capture fzf's output (the user's selection)
	var out bytes.Buffer
	cmd.Stdout = &out

	if err := cmd.Run(); err != nil {
		// fzf exits with non-zero if user cancels (Ctrl-C) or no input
		fmt.Println("fzf exited or error:", err)
		return ""
	}

	// 3. Process the result
	selection := strings.TrimSpace(out.String())
	return selection
}

func hasFzf() bool {
	path, err := exec.LookPath("fzf")
	if err != nil {
		return false
	}
	slog.Debug("fzf installed", "path", path)
	return true
}
