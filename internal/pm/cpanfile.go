// ABOUTME: cpanfile manipulation and management functionality
// ABOUTME: Provides functions to read, write, and modify cpanfile format

package pm

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"tamarou.com/pvm/internal/config"
	"tamarou.com/pvm/internal/cpan"
)

// CpanfileManager handles cpanfile operations
type CpanfileManager struct {
	Path          string
	backupManager *BackupManager
	logger        *log.Logger
}

// NewCpanfileManager creates a new cpanfile manager for the given path
func NewCpanfileManager(path string) *CpanfileManager {
	return &CpanfileManager{
		Path:          path,
		backupManager: nil,
		logger:        log.New(os.Stderr, "[PVI] ", log.LstdFlags),
	}
}

// NewCpanfileManagerWithConfig creates a new cpanfile manager with backup configuration
func NewCpanfileManagerWithConfig(path string, backupConfig *config.PMBackupConfig, logger *log.Logger) (*CpanfileManager, error) {
	if logger == nil {
		logger = log.New(os.Stderr, "[PVI] ", log.LstdFlags)
	}

	var backupManager *BackupManager
	if backupConfig != nil {
		bm, err := NewBackupManager(backupConfig, logger)
		if err != nil {
			return nil, fmt.Errorf("failed to create backup manager: %w", err)
		}
		backupManager = bm
	}

	return &CpanfileManager{
		Path:          path,
		backupManager: backupManager,
		logger:        logger,
	}, nil
}

// SetBackupMode temporarily overrides the backup mode (for CLI flag support)
func (cm *CpanfileManager) SetBackupMode(mode string) error {
	if cm.backupManager != nil {
		return cm.backupManager.SetBackupMode(mode)
	}
	return fmt.Errorf("backup manager not initialized")
}

// GetBackupMode returns the current backup mode
func (cm *CpanfileManager) GetBackupMode() string {
	if cm.backupManager != nil {
		return cm.backupManager.GetBackupMode()
	}
	return "off"
}

// AddDependency adds a new dependency to the cpanfile
func (cm *CpanfileManager) AddDependency(moduleName, versionConstraint string, isDev, isTest bool) error {
	// Read existing cpanfile if it exists
	var cpanfile *cpan.CPANFile

	if fileExists(cm.Path) {
		content, err := os.ReadFile(cm.Path)
		if err != nil {
			return fmt.Errorf("failed to read cpanfile: %w", err)
		}
		cpanfile, err = cpan.ParseCPANFile(string(content))
		if err != nil {
			return fmt.Errorf("failed to parse cpanfile: %w", err)
		}
	} else {
		// Create new cpanfile
		cpanfile = &cpan.CPANFile{
			Requirements: []cpan.Requirement{},
			Features:     make(map[string][]cpan.Requirement),
			Platforms:    make(map[string][]cpan.Requirement),
		}
	}

	// Determine phase
	phase := "runtime"
	if isDev {
		phase = "develop"
	} else if isTest {
		phase = "test"
	}

	// Create new requirement
	req := cpan.Requirement{
		Module:       moduleName,
		Version:      versionConstraint,
		Phase:        phase,
		Relationship: "requires",
	}

	// Check if dependency already exists
	for i, existingReq := range cpanfile.Requirements {
		if existingReq.Module == moduleName && existingReq.Phase == phase {
			// Update existing dependency
			cpanfile.Requirements[i] = req
			return cm.writeCpanfile(cpanfile)
		}
	}

	// Add the new requirement
	cpanfile.Requirements = append(cpanfile.Requirements, req)

	// Write back to file
	return cm.writeCpanfile(cpanfile)
}

// RemoveDependency removes a dependency from the cpanfile
func (cm *CpanfileManager) RemoveDependency(moduleName string) error {
	if !fileExists(cm.Path) {
		return fmt.Errorf("cpanfile does not exist: %s", cm.Path)
	}

	content, err := os.ReadFile(cm.Path)
	if err != nil {
		return fmt.Errorf("failed to read cpanfile: %w", err)
	}

	cpanfile, err := cpan.ParseCPANFile(string(content))
	if err != nil {
		return fmt.Errorf("failed to parse cpanfile: %w", err)
	}

	// Remove from all lists
	removed := cm.removeDependencyFromList(&cpanfile.Requirements, moduleName)

	for featureName, reqs := range cpanfile.Features {
		if cm.removeDependencyFromList(&reqs, moduleName) {
			cpanfile.Features[featureName] = reqs
			removed = true
		}
	}

	for platformName, reqs := range cpanfile.Platforms {
		if cm.removeDependencyFromList(&reqs, moduleName) {
			cpanfile.Platforms[platformName] = reqs
			removed = true
		}
	}

	if !removed {
		return fmt.Errorf("dependency %s not found in cpanfile", moduleName)
	}

	return cm.writeCpanfile(cpanfile)
}

// ListDependencies returns all dependencies from the cpanfile
func (cm *CpanfileManager) ListDependencies() (*cpan.CPANFile, error) {
	if !fileExists(cm.Path) {
		return &cpan.CPANFile{
			Requirements: []cpan.Requirement{},
			Features:     make(map[string][]cpan.Requirement),
			Platforms:    make(map[string][]cpan.Requirement),
		}, nil
	}

	content, err := os.ReadFile(cm.Path)
	if err != nil {
		return nil, fmt.Errorf("failed to read cpanfile: %w", err)
	}

	return cpan.ParseCPANFile(string(content))
}

// removeDependencyFromList removes a dependency from a list of requirements
func (cm *CpanfileManager) removeDependencyFromList(reqs *[]cpan.Requirement, moduleName string) bool {
	for i, req := range *reqs {
		if req.Module == moduleName {
			*reqs = append((*reqs)[:i], (*reqs)[i+1:]...)
			return true
		}
	}
	return false
}

// writeCpanfile writes a CPANFile structure back to the cpanfile
func (cm *CpanfileManager) writeCpanfile(cpanfile *cpan.CPANFile) error {
	// Create backup before making changes
	if cm.backupManager != nil {
		if err := cm.backupManager.BackupCpanfile(cm.Path); err != nil {
			cm.logger.Printf("Warning: failed to create backup: %v", err)
			// Continue with the operation - backup failure shouldn't block cpanfile updates
		}
	}

	// Ensure the directory exists
	dir := filepath.Dir(cm.Path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create directory %s: %w", dir, err)
	}

	// Read existing content to preserve formatting and comments if possible
	var lines []string
	var existingContent string

	if fileExists(cm.Path) {
		content, err := os.ReadFile(cm.Path)
		if err == nil {
			existingContent = string(content)
			lines = strings.Split(existingContent, "\n")
		}
	}

	// If we have existing content, try to preserve structure
	if existingContent != "" {
		return cm.updateExistingCpanfile(lines, cpanfile)
	}

	// Create new cpanfile
	return cm.createNewCpanfile(cpanfile)
}

// updateExistingCpanfile updates an existing cpanfile while preserving formatting
func (cm *CpanfileManager) updateExistingCpanfile(lines []string, cpanfile *cpan.CPANFile) error {
	var output []string
	processed := make(map[string]bool)
	inDevelopBlock := false
	inTestBlock := false
	currentBlockIndent := ""
	newDepsInserted := false

	// Build a map of all modules that exist in the original file to avoid duplicating them
	modulesInFile := make(map[string]bool)
	requiresPattern := regexp.MustCompile(`requires\s+['"]([^'"]+)['"]`)
	for _, line := range lines {
		if matches := requiresPattern.FindStringSubmatch(line); matches != nil {
			modulesInFile[matches[1]] = true
		}
	}

	// Regular expressions for parsing (handle both single and double quotes)
	requiresRe := regexp.MustCompile(`^(\s*)requires\s+['"]([^'"]+)['"]`)
	developRe := regexp.MustCompile(`^(\s*)on\s+['"]develop['"]\s*=>\s*sub\s*\{`)
	testRe := regexp.MustCompile(`^(\s*)on\s+['"]test['"]\s*=>\s*sub\s*\{`)
	blockEndRe := regexp.MustCompile(`^(\s*)\}`)

	for _, line := range lines {
		trimmedLine := strings.TrimSpace(line)

		// Handle empty lines with consolidation, keep comments as-is
		if trimmedLine == "" {
			// This is a blank line - only add if the last line wasn't also blank
			if len(output) > 0 && strings.TrimSpace(output[len(output)-1]) != "" {
				output = append(output, "")
			}
			continue
		} else if strings.HasPrefix(trimmedLine, "#") {
			output = append(output, line)
			continue
		}

		// Check for develop block start
		if developRe.MatchString(line) {
			inDevelopBlock = true
			currentBlockIndent = developRe.FindStringSubmatch(line)[1]
			output = append(output, line)
			continue
		}

		// Check for test block start
		if testRe.MatchString(line) {
			inTestBlock = true
			currentBlockIndent = testRe.FindStringSubmatch(line)[1]
			output = append(output, line)
			continue
		}

		// Check for block end
		if blockEndRe.MatchString(line) && (inDevelopBlock || inTestBlock) {
			// Add any new dependencies before closing block
			for _, req := range cpanfile.Requirements {
				shouldAdd := false
				if inDevelopBlock && req.Phase == "develop" && !processed[req.Module] {
					shouldAdd = true
				} else if inTestBlock && req.Phase == "test" && !processed[req.Module] {
					shouldAdd = true
				}

				if shouldAdd {
					depLine := fmt.Sprintf("%s    requires '%s'", currentBlockIndent, req.Module)
					if req.Version != "" {
						depLine += fmt.Sprintf(", '%s'", req.Version)
					}
					depLine += ";"
					output = append(output, depLine)
					processed[req.Module] = true
				}
			}
			inDevelopBlock = false
			inTestBlock = false
			output = append(output, line)
			continue
		}

		// Check for requires statements
		if matches := requiresRe.FindStringSubmatch(line); matches != nil {
			indent := matches[1]
			moduleName := matches[2]

			// Find if this module exists in our new requirements
			var newReq *cpan.Requirement
			for _, req := range cpanfile.Requirements {
				if req.Module == moduleName {
					// Check if it should be in the correct block
					if inDevelopBlock && req.Phase != "develop" {
						// Skip this line, it shouldn't be in develop block
						continue
					}
					if inTestBlock && req.Phase != "test" {
						// Skip this line, it shouldn't be in test block
						continue
					}
					if !inDevelopBlock && !inTestBlock && (req.Phase == "develop" || req.Phase == "test") {
						// Skip this line, it should be in a specific phase block
						continue
					}
					newReq = &req
					break
				}
			}

			if newReq != nil {
				// Update the line with new version
				newLine := fmt.Sprintf("%srequires '%s'", indent, newReq.Module)
				if newReq.Version != "" {
					newLine += fmt.Sprintf(", '%s'", newReq.Version)
				}
				newLine += ";"
				output = append(output, newLine)
				processed[newReq.Module] = true
			}
			// If newReq is nil, the dependency was removed, so skip this line
			// (don't add it to output)

			// If this was a perl version requirement and we haven't inserted new deps yet,
			// insert any new runtime dependencies right after it
			if !inDevelopBlock && !inTestBlock && moduleName == "perl" && !newDepsInserted {
				// Only insert dependencies that don't appear in the original file
				for _, req := range cpanfile.Requirements {
					if req.Phase != "develop" && req.Phase != "test" && !processed[req.Module] && !modulesInFile[req.Module] {
						depLine := fmt.Sprintf("requires '%s'", req.Module)
						if req.Version != "" {
							depLine += fmt.Sprintf(", '%s'", req.Version)
						}
						depLine += ";"
						output = append(output, depLine)
						processed[req.Module] = true
					}
				}
				newDepsInserted = true
			}
			continue
		}

		// Keep other lines as-is
		output = append(output, line)
	}

	// Add any new runtime dependencies that weren't processed (only if they weren't inserted after perl version)
	if !newDepsInserted {
		for _, req := range cpanfile.Requirements {
			if req.Phase != "develop" && req.Phase != "test" && !processed[req.Module] {
				// Add a single blank line before new dependencies if there are existing lines
				if len(output) > 0 && strings.TrimSpace(output[len(output)-1]) != "" {
					output = append(output, "")
				}
				depLine := fmt.Sprintf("requires '%s'", req.Module)
				if req.Version != "" {
					depLine += fmt.Sprintf(", '%s'", req.Version)
				}
				depLine += ";"
				output = append(output, depLine)
				processed[req.Module] = true
			}
		}
	}

	// Add test block if needed and there are test dependencies
	hasTestDeps := false
	for _, req := range cpanfile.Requirements {
		if req.Phase == "test" && !processed[req.Module] {
			hasTestDeps = true
			break
		}
	}

	if hasTestDeps {
		output = append(output, "")
		output = append(output, "on 'test' => sub {")
		for _, req := range cpanfile.Requirements {
			if req.Phase == "test" && !processed[req.Module] {
				depLine := fmt.Sprintf("    requires '%s'", req.Module)
				if req.Version != "" {
					depLine += fmt.Sprintf(", '%s'", req.Version)
				}
				depLine += ";"
				output = append(output, depLine)
				processed[req.Module] = true
			}
		}
		output = append(output, "};")
	}

	// Add develop block if needed and there are develop dependencies
	hasDevDeps := false
	for _, req := range cpanfile.Requirements {
		if req.Phase == "develop" && !processed[req.Module] {
			hasDevDeps = true
			break
		}
	}

	if hasDevDeps {
		output = append(output, "")
		output = append(output, "on 'develop' => sub {")
		for _, req := range cpanfile.Requirements {
			if req.Phase == "develop" && !processed[req.Module] {
				depLine := fmt.Sprintf("    requires '%s'", req.Module)
				if req.Version != "" {
					depLine += fmt.Sprintf(", '%s'", req.Version)
				}
				depLine += ";"
				output = append(output, depLine)
				processed[req.Module] = true
			}
		}
		output = append(output, "};")
	}

	// Final cleanup: remove any trailing blank lines except one, then add single newline
	for len(output) > 0 && strings.TrimSpace(output[len(output)-1]) == "" {
		output = output[:len(output)-1]
	}

	// Write the file
	content := strings.Join(output, "\n") + "\n"
	return os.WriteFile(cm.Path, []byte(content), 0644)
}

// createNewCpanfile creates a new cpanfile from scratch
func (cm *CpanfileManager) createNewCpanfile(cpanfile *cpan.CPANFile) error {
	var lines []string

	// Add header comment
	lines = append(lines, "# cpanfile")
	lines = append(lines, "# Generated by PVM on "+time.Now().Format("2006-01-02 15:04:05"))
	lines = append(lines, "")

	// Add runtime requirements
	for _, req := range cpanfile.Requirements {
		if req.Phase != "develop" && req.Phase != "test" {
			line := fmt.Sprintf("requires '%s'", req.Module)
			if req.Version != "" {
				line += fmt.Sprintf(", '%s'", req.Version)
			}
			line += ";"
			lines = append(lines, line)
		}
	}

	// Add test requirements if any
	var testReqs []cpan.Requirement
	for _, req := range cpanfile.Requirements {
		if req.Phase == "test" {
			testReqs = append(testReqs, req)
		}
	}

	if len(testReqs) > 0 {
		lines = append(lines, "")
		lines = append(lines, "on 'test' => sub {")
		for _, req := range testReqs {
			line := fmt.Sprintf("    requires '%s'", req.Module)
			if req.Version != "" {
				line += fmt.Sprintf(", '%s'", req.Version)
			}
			line += ";"
			lines = append(lines, line)
		}
		lines = append(lines, "};")
	}

	// Add develop requirements if any
	var devReqs []cpan.Requirement
	for _, req := range cpanfile.Requirements {
		if req.Phase == "develop" {
			devReqs = append(devReqs, req)
		}
	}

	if len(devReqs) > 0 {
		lines = append(lines, "")
		lines = append(lines, "on 'develop' => sub {")
		for _, req := range devReqs {
			line := fmt.Sprintf("    requires '%s'", req.Module)
			if req.Version != "" {
				line += fmt.Sprintf(", '%s'", req.Version)
			}
			line += ";"
			lines = append(lines, line)
		}
		lines = append(lines, "};")
	}

	content := strings.Join(lines, "\n") + "\n"
	return os.WriteFile(cm.Path, []byte(content), 0644)
}

// fileExists checks if a file exists
func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
