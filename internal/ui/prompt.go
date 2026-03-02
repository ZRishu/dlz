package ui

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

// prompts the user for confirmation to start the download.
// kaam shuru kare maalik??
func AskPermission(downloadURL, fileName string) (bool, error) {
	fmt.Printf("Download %q from %q? [y/N]: ", fileName, downloadURL)
	reader := bufio.NewReader(os.Stdin)
	answer, err := reader.ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return false, fmt.Errorf("failed to read input: %w", err)
	}
	answer = strings.TrimSpace(strings.ToLower(answer))
	return answer == "y" || answer == "yes", nil
}
