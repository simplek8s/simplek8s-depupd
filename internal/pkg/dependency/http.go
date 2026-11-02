package dependency

import (
	"fmt"
	"io"
	"net/http"
)

// FetchURL returns the whole body of url. Non-200 responses are errors, so
// a missing checksum file fails loudly instead of feeding garbage to the
// parsers.
func FetchURL(url string) ([]byte, error) {
	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("can not fetch %q: %w", url, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("can not fetch %q: unexpected status code %d", url, resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("can not read %q: %w", url, err)
	}

	return body, nil
}
