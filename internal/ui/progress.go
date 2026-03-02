package ui

import (
	"fmt"
	"time"
)

// ProgressWriter tracks download progress and prints it to the console.
// sabko pata chalna chahiye ki kya download ho raha hai
type ProgressWriter struct {
	Total       int64
	Downloaded  int64
	lastPrinted time.Time
}

// NewProgressWriter creates a new ProgressWriter.
func NewProgressWriter(total int64) *ProgressWriter {
	return &ProgressWriter{Total: total}
}

func (pw *ProgressWriter) Write(p []byte) (int, error) {
	n := len(p)
	pw.Downloaded += int64(n)
	pw.printProgress()
	return n, nil
}

func (pw *ProgressWriter) printProgress() {
	if pw.Total <= 0 {
		if time.Since(pw.lastPrinted) > 500*time.Millisecond {
			fmt.Printf("\r\033[KDownloaded: %d bytes", pw.Downloaded)
			pw.lastPrinted = time.Now()
		}
		return
	}

	if time.Since(pw.lastPrinted) < 120*time.Millisecond && pw.Downloaded != pw.Total {
		return
	}

	percent := float64(pw.Downloaded) / float64(pw.Total) * 100
	if percent > 100 {
		percent = 100
	}

	fmt.Printf("\r\033[KProgress: %6.2f%%", percent)
	pw.lastPrinted = time.Now()
}
