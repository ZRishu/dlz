package downloader

import (
	"fmt"
	"io"
	"net/http"
	"os"

	"github.com/ZRishu/dlz/internal/ui"
)

// handles fetching and saving the file to disk.
// yaha asli kaam hota hai
func DownloadFile(downloadURL, outputPath string) error {
	resp, err := http.Get(downloadURL)
	if err != nil {
		return fmt.Errorf("GET request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected HTTP status: %s", resp.Status)
	}

	tmpPath := outputPath + ".part"
	out, err := os.Create(tmpPath)
	if err != nil {
		return fmt.Errorf("failed to create file %q: %w", tmpPath, err)
	}

	pw := ui.NewProgressWriter(resp.ContentLength)
	_, copyErr := io.Copy(out, io.TeeReader(resp.Body, pw))
	closeErr := out.Close()
	if copyErr != nil {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("failed while saving file: %w", copyErr)
	}
	if closeErr != nil {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("failed to close file: %w", closeErr)
	}

	if err := os.Rename(tmpPath, outputPath); err != nil {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("failed to finalize file: %w", err)
	}

	if resp.ContentLength > 0 {
		fmt.Printf("\r\033[KProgress: 100.00%%\n")
	} else {
		fmt.Printf("\r\033[KDownloaded: %d bytes\n", pw.Downloaded)
	}
	fmt.Printf("Saved to ./%s\n", outputPath)

	return nil
}
