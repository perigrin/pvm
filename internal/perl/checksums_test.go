// ABOUTME: Tests that the embedded Perl source checksums match what CPAN publishes
// ABOUTME: and name the archive format the downloader actually fetches

package perl

import (
	"bufio"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"
)

type embeddedChecksumEntry struct {
	checksum string
	filename string
}

func embeddedChecksumEntries(t *testing.T) []embeddedChecksumEntry {
	t.Helper()
	var entries []embeddedChecksumEntry
	scanner := bufio.NewScanner(strings.NewReader(embeddedChecksums))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.Fields(line)
		if len(parts) != 2 {
			t.Fatalf("malformed embedded checksum line: %q", line)
		}
		entries = append(entries, embeddedChecksumEntry{checksum: parts[0], filename: parts[1]})
	}
	if len(entries) == 0 {
		t.Fatal("no embedded checksums found")
	}
	return entries
}

// The checksum database is keyed by version alone, so each entry must be the
// hash of the archive the build downloads: .tar.xz for 5.14.0 and later.
func TestEmbeddedChecksumsNameDownloadedArchive(t *testing.T) {
	for _, e := range embeddedChecksumEntries(t) {
		if !strings.HasSuffix(e.filename, ".tar.xz") {
			t.Errorf("%s: embedded checksum must be for perl-%s.tar.xz, the archive the build downloads",
				e.filename, extractVersionFromFilename(e.filename))
		}
	}
}

func TestEmbeddedChecksumsMatchCPAN(t *testing.T) {
	if testing.Short() || os.Getenv("PVM_SKIP_NETWORK_CALLS") != "" {
		t.Skip("needs network access to www.cpan.org")
	}

	client := &http.Client{Timeout: 30 * time.Second}
	for _, e := range embeddedChecksumEntries(t) {
		t.Run(e.filename, func(t *testing.T) {
			resp, err := client.Get("https://www.cpan.org/src/5.0/" + e.filename + ".sha256.txt")
			if err != nil {
				t.Fatalf("fetching CPAN checksum: %v", err)
			}
			defer func() { _ = resp.Body.Close() }()
			if resp.StatusCode != http.StatusOK {
				t.Fatalf("fetching CPAN checksum: HTTP %d", resp.StatusCode)
			}
			body, err := io.ReadAll(resp.Body)
			if err != nil {
				t.Fatalf("reading CPAN checksum: %v", err)
			}
			fields := strings.Fields(string(body))
			if len(fields) == 0 {
				t.Fatal("CPAN checksum file is empty")
			}
			if fields[0] != e.checksum {
				t.Errorf("embedded %s, CPAN publishes %s", e.checksum, fields[0])
			}
		})
	}
}
