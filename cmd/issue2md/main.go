package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/bigwhite/issue2md/internal/converter"
	"github.com/bigwhite/issue2md/internal/github"
	"github.com/bigwhite/issue2md/internal/urlparse"
	"github.com/bigwhite/issue2md/pkg/models"
)

func main() {
	os.Exit(run())
}

func run() int {
	enableReactions := flag.Bool("enable-reactions", false, "include reaction counts in output")
	enableUserLinks := flag.Bool("enable-user-links", false, "convert @username to clickable GitHub profile links")
	flag.Parse()

	args := flag.Args()
	if len(args) < 1 {
		fmt.Fprintf(os.Stderr, "Usage: issue2md [flags] <url> [output_file]\n\nFlags:\n")
		flag.PrintDefaults()
		return 1
	}

	rawURL := args[0]
	var outputFile string
	if len(args) >= 2 {
		outputFile = args[1]
	}

	parsed, err := urlparse.Parse(rawURL)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return 1
	}

	token := os.Getenv("GITHUB_TOKEN")
	client := github.NewClient(token)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	data, err := client.Fetch(ctx, parsed)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return 1
	}

	opts := models.ConverterOptions{
		EnableReactions: *enableReactions,
		EnableUserLinks: *enableUserLinks,
	}

	markdown, err := converter.Convert(data, opts)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return 1
	}

	if outputFile != "" {
		if err := os.WriteFile(outputFile, []byte(markdown), 0644); err != nil {
			fmt.Fprintf(os.Stderr, "error: writing %s: %v\n", outputFile, err)
			return 1
		}
	} else {
		fmt.Print(markdown)
	}

	return 0
}
