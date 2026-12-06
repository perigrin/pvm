// ABOUTME: Checksum database for Perl source validation
// ABOUTME: Provides known good checksums for Perl releases to ensure integrity

package perl

import (
	"bufio"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"tamarou.com/pvm/internal/xdg"
)

// ChecksumDatabase stores known checksums for Perl releases
type ChecksumDatabase struct {
	checksums map[string]string // version -> sha256 checksum
	mu        sync.RWMutex
}

// NewChecksumDatabase creates a new checksum database
func NewChecksumDatabase() (*ChecksumDatabase, error) {
	db := &ChecksumDatabase{
		checksums: make(map[string]string),
	}

	// Load embedded checksums
	if err := db.loadEmbeddedChecksums(); err != nil {
		return nil, err
	}

	// Load user checksums if available
	if err := db.loadUserChecksums(); err != nil {
		// Non-fatal, just log
		_ = err
	}

	return db, nil
}

// GetChecksum returns the checksum for a version
// First checks embedded checksums, then falls back to CPAN lookup
func (db *ChecksumDatabase) GetChecksum(version string) (string, error) {
	// First try embedded checksums
	db.mu.RLock()
	checksum, ok := db.checksums[version]
	db.mu.RUnlock()

	if ok {
		return checksum, nil
	}

	// Not found in embedded checksums, try CPAN fallback
	checksum, err := db.fetchChecksumFromCPAN(version)
	if err != nil {
		return "", fmt.Errorf("no checksum found for version %s: not in embedded checksums and CPAN lookup failed: %w", version, err)
	}

	// Cache the fetched checksum for future use
	db.mu.Lock()
	db.checksums[version] = checksum
	db.mu.Unlock()

	return checksum, nil
}

// AddChecksum adds a checksum for a version
func (db *ChecksumDatabase) AddChecksum(version, checksum string) {
	db.mu.Lock()
	defer db.mu.Unlock()

	db.checksums[version] = checksum
}

// loadEmbeddedChecksums loads checksums from embedded data
func (db *ChecksumDatabase) loadEmbeddedChecksums() error {
	// Parse embedded checksum data
	scanner := bufio.NewScanner(strings.NewReader(embeddedChecksums))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		parts := strings.Fields(line)
		if len(parts) != 2 {
			continue
		}

		checksum := parts[0]
		filename := parts[1]

		// Extract version from filename
		version := extractVersionFromFilename(filename)
		if version != "" {
			db.checksums[version] = checksum
		}
	}

	return scanner.Err()
}

// loadUserChecksums loads user-provided checksums from XDG_CONFIG_HOME/pvm/checksums.txt
func (db *ChecksumDatabase) loadUserChecksums() error {
	// Get XDG directories
	dirs, err := xdg.GetDirs()
	if err != nil {
		return fmt.Errorf("failed to get XDG directories: %w", err)
	}

	// Build path to user checksums file
	checksumsFile := filepath.Join(dirs.ConfigDir, "checksums.txt")

	// Check if file exists
	if _, err := os.Stat(checksumsFile); os.IsNotExist(err) {
		// File doesn't exist, which is fine - no user checksums
		return nil
	} else if err != nil {
		return fmt.Errorf("failed to stat checksums file %s: %w", checksumsFile, err)
	}

	// Open and read the file
	file, err := os.Open(checksumsFile)
	if err != nil {
		return fmt.Errorf("failed to open checksums file %s: %w", checksumsFile, err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	lineNumber := 0

	for scanner.Scan() {
		lineNumber++
		line := strings.TrimSpace(scanner.Text())

		// Skip empty lines and comments
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		// Parse line format: version algorithm checksum
		parts := strings.Fields(line)
		if len(parts) != 3 {
			return fmt.Errorf("invalid checksum format at line %d in %s: expected 'version algorithm checksum', got: %s",
				lineNumber, checksumsFile, line)
		}

		version := parts[0]
		algorithm := strings.ToLower(parts[1])
		checksum := parts[2]

		// For now, only support sha256 (can be extended later)
		if algorithm != "sha256" {
			return fmt.Errorf("unsupported checksum algorithm '%s' at line %d in %s (currently only sha256 is supported)",
				algorithm, lineNumber, checksumsFile)
		}

		// Validate checksum format (sha256 should be 64 hex characters)
		if len(checksum) != 64 {
			return fmt.Errorf("invalid sha256 checksum length at line %d in %s: expected 64 characters, got %d",
				lineNumber, checksumsFile, len(checksum))
		}

		// Store in database (user checksums override embedded ones)
		db.mu.Lock()
		db.checksums[version] = checksum
		db.mu.Unlock()
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("error reading checksums file %s: %w", checksumsFile, err)
	}

	return nil
}

// extractVersionFromFilename extracts version from perl-X.Y.Z.tar.gz filename
func extractVersionFromFilename(filename string) string {
	// Remove extension
	name := filename
	for _, ext := range []string{".tar.gz", ".tar.xz", ".tgz"} {
		if strings.HasSuffix(name, ext) {
			name = name[:len(name)-len(ext)]
			break
		}
	}

	// Extract version
	if strings.HasPrefix(name, "perl-") {
		return name[5:]
	}

	return ""
}

// embeddedChecksums contains known checksums for Perl releases
// Format: sha256sum  filename
// Source: https://www.cpan.org/src/5.0/CHECKSUMS
const embeddedChecksums = `
# Perl 5.42.x series
73cf6cc1ea2b2b1c110a18c14bbbc73a362073003893ffcedc26d22ebdbdd0c3  perl-5.42.0.tar.xz

# Perl 5.40.x series
0551c717458e703ef7972307ab19385edfa231198d88998df74e12226abf563b  perl-5.40.2.tar.xz
d5325300ad267624cb0b7d512cfdfcd74fa7fe00c455c5b51a6bd53e5e199ef9  perl-5.40.0.tar.xz
dfa20c2eef2b4af133525610bbb65dd13777ecf998c9c5b1ccf0d308e732ee3f  perl-5.40.1.tar.xz

# Perl 5.38.x series
d91115e90b896520e83d4de6b52f8254ef2b70a8d545ffab33200ea9f1cf29e8  perl-5.38.2.tar.xz
6a82c7930563086e78cb84d9c265e6b212ee65d509d19eedcd23ab8c1ba3f046  perl-5.38.1.tar.xz
eca551caec3bc549a4e590c0015003790bdd1a604ffe19cc78ee631d51f7072e  perl-5.38.0.tar.xz

# Perl 5.36.x series
45a228daef66d02fdccc820e71f87e40d8e3df1fc4431f8d4580ec08033866bd  perl-5.36.3.tar.xz
19445f09ea9f6ada33297010d5b76ac46be565568d1a4377a6bc736cd795a128  perl-5.36.2.tar.xz
bd91217ea8a8c8b81f21ebbb6cefdf0d13ae532013f944cdece2cd51aef4b6a7  perl-5.36.1.tar.xz
0f386dccbee8e26286404b2cca144e1005be65477979beb9b1ba272d4819bcf0  perl-5.36.0.tar.xz

# Perl 5.34.x series
0b15c830a9a295c9f9439b6cda389300f0b18092686eaef47fbc9c92f5930ee1  perl-5.34.3.tar.xz
5e2cb14f0af985b1739a55b8f16d2cab9c7a913311bfb4892d1b3bf1034f341c  perl-5.34.2.tar.xz
6d52cf833ff1af27bb5e986870a2c30cec73c044b41e3458cd991f94374039f7  perl-5.34.1.tar.xz
82c2e5e5c71b0e10487a80d79140469ab1f8056349ca8545140a224dbbed7ded  perl-5.34.0.tar.xz

# Perl 5.32.x series
57cc47c735c8300a8ce2fa0643507b44c4ae59012bfdad0121313db639e02309  perl-5.32.1.tar.xz
6f436b447cf56d22464f980fac1916e707a040e96d52172984c5d184c09b859b  perl-5.32.0.tar.xz

# Perl 5.30.x series
6967595f2e3f3a94544c35152f9a25e0cb8ea24ae45f4bf1882f2e33f4a400f4  perl-5.30.3.tar.xz
a1aa88bd6fbbdc2e82938afbb76c408b0ea847317737b712dc196cc7907a5259  perl-5.30.2.tar.xz
7336cd3ed0535eb61b76a71350effcfa7c88b44faf37d64d70952ced5d38cd35  perl-5.30.1.tar.xz
ac501cad4af904d33370a9ea39dbb7a8ad4cb19bc7bc8a9c17d8dc3e81ef6306  perl-5.30.0.tar.xz

# Perl 5.28.x series
77dc1ddf541643af14d585867d3d0741cce45d0dbe8f1467024e63165d9e2fc5  perl-5.28.3.tar.xz
0b0189bfa4b2da20e899b4bdd746ac402e8f746a58e4fcf5516484157f2aab07  perl-5.28.2.tar.xz
fea7162d4cca940a387f0587b93f6737d884bf74d8a9d7cfd978bc12cd0b202d  perl-5.28.1.tar.xz
059b3cb69970d8c8c5964caced0335b4af34ac990c8e61f7e3f90cd1c2d11e49  perl-5.28.0.tar.xz

# Perl 5.26.x series
e0a17cdaed5304aea1783e507e56bb0001dd72c46f211553ead3a580c3f38135  perl-5.26.3.tar.xz
0f8c0fb1b0db4681adb75c3ba0dd77a0472b1b359b9e80efd79fc27b4352132c  perl-5.26.2.tar.xz
fe8208133e73e47afc3251c08d2c21c5a60160165a8ab8b669c43a420e4ec680  perl-5.26.1.tar.xz
9bf2e3d0d72aad77865c3bdbc20d3b576d769c5c255c4ceb30fdb9335266bf55  perl-5.26.0.tar.xz
`

// checksumsFS would be used for external checksum files
// var checksumsFS embed.FS

// fetchChecksumFromCPAN fetches the checksum for a specific version from CPAN
func (db *ChecksumDatabase) fetchChecksumFromCPAN(version string) (string, error) {
	// CPAN CHECKSUMS URL
	checksumsURL := "https://www.cpan.org/src/5.0/CHECKSUMS"

	// Create HTTP client with timeout
	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	// Fetch the CHECKSUMS file
	resp, err := client.Get(checksumsURL)
	if err != nil {
		return "", fmt.Errorf("failed to fetch CHECKSUMS from CPAN: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("CPAN CHECKSUMS request failed with status %d", resp.StatusCode)
	}

	// Read the response
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read CHECKSUMS response: %w", err)
	}

	// Parse the CHECKSUMS file to find our version
	checksum, err := db.parseChecksumFromCPANData(string(body), version)
	if err != nil {
		return "", fmt.Errorf("failed to parse checksum for version %s: %w", version, err)
	}

	return checksum, nil
}

// parseChecksumFromCPANData parses the CPAN CHECKSUMS format to extract checksum for a version
func (db *ChecksumDatabase) parseChecksumFromCPANData(data, version string) (string, error) {
	// The CPAN CHECKSUMS file has entries like:
	// 'perl-5.42.0.tar.xz' => {
	//   'sha256' => 'abc123...',
	//   'size' => 12345,
	// },

	// Create regex to match the perl version entry
	filename := fmt.Sprintf("perl-%s.tar.xz", version)

	// Look for the sha256 entry for this file
	// Pattern matches: 'perl-X.Y.Z.tar.xz' => { ... 'sha256' => 'checksum', ... }
	pattern := fmt.Sprintf(`'%s'\s*=>\s*\{[^}]*'sha256'\s*=>\s*'([a-f0-9]{64})'`, regexp.QuoteMeta(filename))
	re := regexp.MustCompile(pattern)

	matches := re.FindStringSubmatch(data)
	if len(matches) < 2 {
		// Try .tar.gz as fallback
		filenameGz := fmt.Sprintf("perl-%s.tar.gz", version)
		patternGz := fmt.Sprintf(`'%s'\s*=>\s*\{[^}]*'sha256'\s*=>\s*'([a-f0-9]{64})'`, regexp.QuoteMeta(filenameGz))
		reGz := regexp.MustCompile(patternGz)

		matches = reGz.FindStringSubmatch(data)
		if len(matches) < 2 {
			return "", fmt.Errorf("checksum not found in CPAN CHECKSUMS for perl-%s", version)
		}
	}

	return matches[1], nil
}

// UpdateChecksums updates the checksum database from CPAN
func (db *ChecksumDatabase) UpdateChecksums() error {
	// This would fetch the latest CHECKSUMS file from CPAN
	// and update the local database
	// For now, we rely on embedded checksums + fallback
	return fmt.Errorf("bulk checksum updates not yet implemented")
}
