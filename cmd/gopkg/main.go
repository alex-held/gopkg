package main

import (
	"bytes"
	"context"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/alex-held/gopkg"
)

func main() {
	limit := -1
	verbose := false

	flag.IntVar(&limit, "limit", -1, "maximum number of packages to print")
	flag.IntVar(&limit, "l", -1, "maximum number of packages to print")
	flag.BoolVar(&verbose, "verbose", false, "enable verbose logging")
	flag.BoolVar(&verbose, "v", false, "enable verbose logging")
	flag.Usage = func() {
		fmt.Fprintf(flag.CommandLine.Output(), "Usage: %s [flags] <query>\n\n", os.Args[0])
		fmt.Fprintln(flag.CommandLine.Output(), "Searches pkg.go.dev and prints matching import paths.")
		fmt.Fprintln(flag.CommandLine.Output(), "")
		fmt.Fprintln(flag.CommandLine.Output(), "Flags:")
		flag.PrintDefaults()
	}
	flag.Parse()

	if flag.NArg() != 1 {
		flag.Usage()
		os.Exit(2)
	}

	query := flag.Arg(0)
	if verbose {
		fmt.Fprintf(os.Stderr, "searching pkg.go.dev for %q\n", query)
	}

	results, err := gopkg.Search(context.Background(), query)
	if err != nil {
		fmt.Fprintf(os.Stderr, "gopkg: %v\n", err)
		os.Exit(1)
	}

	formatted := gopkg.FormatResults(results, limit)
	if formatted == "" {
		if verbose {
			fmt.Fprintln(os.Stderr, "no matching packages found")
		}
		return
	}

	if hasFZF() {
		selection, err := selectWithFZF(formatted)
		if err == nil && selection != "" {
			fmt.Println(selection)
			return
		}
		if verbose && err != nil {
			fmt.Fprintf(os.Stderr, "fzf unavailable: %v\n", err)
		}
	}

	fmt.Println(formatted)
}

func selectWithFZF(results string) (string, error) {
	cmd := exec.Command("fzf")
	cmd.Stdin = strings.NewReader(results)

	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return "", err
	}

	return strings.TrimSpace(out.String()), nil
}

func hasFZF() bool {
	_, err := exec.LookPath("fzf")
	return err == nil
}
