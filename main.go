package main

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/ZRishu/dlz/internal/downloader"
	"github.com/ZRishu/dlz/internal/ui"
	"github.com/ZRishu/dlz/internal/urlutils"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "Usage: dlz <url>")
		os.Exit(1)
	}

	rawURL := strings.TrimSpace(os.Args[1])
	if err := run(rawURL); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}

func run(rawURL string) error {
	u, normalizedURL, err := urlutils.ParseURL(rawURL)
	if err != nil {
		return err
	}

	fileName := urlutils.InferFileName(u)
	if fileName == "" {
		return errors.New("could not infer output file name from URL")
	}

	ok, err := ui.AskPermission(normalizedURL, fileName)
	if err != nil {
		return err
	}
	if !ok {
		fmt.Println("Download cancelled.")
		return nil
	}

	return downloader.DownloadFile(normalizedURL, fileName)
}
