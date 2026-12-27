// ABOUTME: Version resolution algorithm for Perl versions
// ABOUTME: Implements precedence-based resolution for determining which Perl version to use

package perl

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"tamarou.com/pvm/internal/config"
	"tamarou.com/pvm/internal/cpan"
	"tamarou.com/pvm/internal/errors"
	"tamarou.com/pvm/internal/xdg"
)

// Version resolution error codes
const (
	ErrResolutionFailed    = "301" // Failed to resolve Perl version
	ErrUnsatisfiedVersion  = "302" // No available version satisfies constraints
	ErrNoVersionsAvailable = "303" // No Perl versions available
)

// ResolutionSource represents the source of a resolved version
type ResolutionSource string

const (
	// Resolution sources in order of precedence (highest to lowest)
	ExplicitVersion     ResolutionSource = "explicit"       // Explicitly specified version
	ProjectVersionFile  ResolutionSource = "project_file"   // Project .perl-version file
	ProjectConfig       ResolutionSource = "project_config" // Project .pvm/pvm.toml
	EnvironmentVariable ResolutionSource = "env_var"        // Environment variable (PVM_PERL_VERSION, PLENV_VERSION, PERLBREW_PERL)
	UserConfig          ResolutionSource = "user_config"    // User configuration
	SystemPerlSource    ResolutionSource = "system_perl"    // System Perl installation
)

// ResolvedVersion represents a resolved Perl version with metadata
type ResolvedVersion struct {
	// The resolved version string
	Version string

	// The library environment name (if any)
	Library string

	// The source of the resolved version
	Source ResolutionSource

	// The path to the Perl binary executable
	Path string

	// The path to the configuration source (e.g., .perl-version file, pvm.toml)
	SourcePath string
}

// ResolutionOptions contains options for version resolution
type ResolutionOptions struct {
	// Explicit version to use (highest precedence)
	ExplicitVersion string

	// Script path to analyze for version requirements
	ScriptPath string

	// Project directory to check (defaults to current directory)
	ProjectDir string

	// Configuration to use (if nil, will be loaded)
	Config *config.Config

	// Available versions (if empty, will be detected)
	AvailableVersions []string

	// Skip specific resolution methods
	SkipLocal           bool // Skip project-local resolution
	SkipEnvVars         bool // Skip environment variables
	SkipUserConfig      bool // Skip user configuration
	SkipSystemPerl      bool // Skip system Perl detection
	SkipVersionResolved bool // Skip calling OnVersionResolved
	SkipScriptAnalysis  bool // Skip script version requirement analysis
	SkipNetworkFetch    bool // Skip fetching MetaCPAN downloadable versions list

	// Debug callback function called at each step of the resolution process
	DebugCallback func(step string, details interface{})
}

// OnVersionResolved is a callback that will be called when a version is resolved
// This can be used for logging or other purposes
var OnVersionResolved func(version *ResolvedVersion)

// ResolveVersion determines which Perl version to use based on the resolution algorithm
// The precedence order (highest to lowest) is:
//  1. Explicitly specified version
//  2. Environment variables (PVM_PERL_VERSION, PLENV_VERSION, PERLBREW_PERL)
//     An explicit version or PVM_PERL_VERSION that cannot be resolved is an
//     error; every other step falls through to the next.
//  3. Project-local .perl-version file
//  4. Project-local .pvm/pvm.toml
//  5. Script version requirements (use v5.xx)
//  6. User-level configuration
//  7. System Perl
func ResolveVersion(options *ResolutionOptions) (*ResolvedVersion, error) {
	// Use default options if nil
	if options == nil {
		options = &ResolutionOptions{}
	}

	// Set current directory as project directory if not specified
	if options.ProjectDir == "" {
		dir, err := os.Getwd()
		if err == nil {
			options.ProjectDir = dir
		}
	}

	// Load configuration if not provided
	var cfg *config.Config
	var err error
	if options.Config == nil {
		cfg, err = config.LoadEffectiveConfig()
		if err != nil {
			return nil, errors.NewVersionError(
				ErrResolutionFailed,
				"Failed to load configuration",
				err)
		}
	} else {
		cfg = options.Config
	}

	// Get available versions if not provided
	var availableVersions []string
	if len(options.AvailableVersions) == 0 {
		// Get installed versions first
		installedVersions, err := GetInstalledVersions()
		if err == nil {
			for _, versionInfo := range installedVersions {
				availableVersions = append(availableVersions, versionInfo.Version)
			}
		}

		// Add downloadable versions from MetaCPAN (skip during tests).
		// PVM_SKIP_NETWORK_CALLS disables all network calls.
		// options.SkipNetworkFetch lets callers like `pvm current --bare`
		// avoid the 10s timeout when they only need installed versions.
		if os.Getenv("PVM_SKIP_NETWORK_CALLS") == "" && !options.SkipNetworkFetch {
			// Use a short timeout to avoid blocking version resolution
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()

			metaCPANVersions, err := getDownloadableVersions(ctx)
			if err == nil {
				// Add downloadable versions to the available versions list
				for _, version := range metaCPANVersions {
					// Check if version is already in the list (to avoid duplicates)
					found := false
					for _, existing := range availableVersions {
						if existing == version {
							found = true
							break
						}
					}
					if !found {
						availableVersions = append(availableVersions, version)
					}
				}
			}
		}

		// Add fallback common versions if MetaCPAN API fails
		if len(availableVersions) == 0 {
			availableVersions = append(availableVersions,
				"5.42.0", "5.40.2", "5.38.4", "5.36.3", "5.34.3", "5.32.1", "5.30.3")
		}
	} else {
		availableVersions = options.AvailableVersions
	}

	// Auto-import on first run if no versions are available
	if len(availableVersions) == 0 {
		// Always try auto-import of legacy versions (plenv/perlbrew) first
		// This ensures plenv/perlbrew versions are available even if system Perl exists
		results, err := AutoImportLegacyVersions()
		if err == nil && results.TotalImported > 0 {
			// Rebuild available versions list with imported versions
			for _, result := range results.PlenvImports {
				availableVersions = append(availableVersions, result.Version)
			}
			for _, result := range results.PerlbrewImports {
				availableVersions = append(availableVersions, result.Version)
			}
		}

		// If still no versions, try system Perl auto-import
		if len(availableVersions) == 0 {
			systemPerl, detectErr := DetectSystemPerl()
			if detectErr == nil && systemPerl != nil {
				err := AutoImportSystemPerl()
				if err == nil {
					availableVersions = append(availableVersions, systemPerl.Version)
				}
			}
		}
	}

	// Verify we have some available versions
	if len(availableVersions) == 0 {
		return nil, errors.NewVersionError(
			ErrNoVersionsAvailable,
			"No Perl versions available. Install with 'pvm install <version>' or check system Perl availability.",
			nil)
	}

	// 1. Check explicit version (highest precedence - CLI override)
	// When someone passes 'pvm current 5.38.0', that should take precedence over everything
	if options.DebugCallback != nil {
		if options.ExplicitVersion != "" {
			options.DebugCallback("Checking explicit version", options.ExplicitVersion)
		} else {
			options.DebugCallback("Checking explicit version", "none specified")
		}
	}
	if options.ExplicitVersion != "" {
		resolved, err := resolveExplicitVersion(options.ExplicitVersion, availableVersions, cfg)
		if err != nil && options.ExplicitVersion == "system" {
			resolved, err = resolveFromSystemPerl()
		}
		if err != nil {
			// Asked for by name: another version would hide the mistake.
			if options.DebugCallback != nil {
				options.DebugCallback("Explicit version failed", err.Error())
			}
			return nil, err
		}
		if options.DebugCallback != nil {
			options.DebugCallback("Explicit version resolved", fmt.Sprintf("%s (source: explicit)", resolved.Version))
		}
		notifyResolved(resolved, options)
		return resolved, nil
	}

	// 2. Check environment variables (SESSION level)
	// PVM_PERL_VERSION (set by pvm use) and PLENV_VERSION should override project settings
	if !options.SkipEnvVars {
		if options.DebugCallback != nil {
			envVars := map[string]string{
				"PVM_PERL_VERSION": os.Getenv("PVM_PERL_VERSION"),
				"PLENV_VERSION":    os.Getenv("PLENV_VERSION"),
				"PERLBREW_PERL":    os.Getenv("PERLBREW_PERL"),
			}
			options.DebugCallback("Checking environment variables", envVars)
		}
		resolved, err := resolveFromEnvironment(availableVersions, cfg)
		if pin := os.Getenv("PVM_PERL_VERSION"); err != nil && pin != "" {
			// PVM_PERL_VERSION is pvm's own pin, so it holds or fails. The other
			// variables belong to other managers and may be left over.
			if pin == "system" {
				resolved, err = resolveFromSystemPerl()
			}
			if err != nil {
				return nil, err
			}
		}
		if err == nil && resolved != nil {
			if options.DebugCallback != nil {
				options.DebugCallback("Environment variable resolved", fmt.Sprintf("%s (source: %s)", resolved.Version, resolved.SourcePath))
			}
			notifyResolved(resolved, options)
			return resolved, nil
		} else if options.DebugCallback != nil {
			options.DebugCallback("Environment variables failed", "no valid environment variables found")
		}
	} else if options.DebugCallback != nil {
		options.DebugCallback("Skipping environment variables", "disabled by options")
	}

	// 3. Check project-local .perl-version file (if not skipped)
	if !options.SkipLocal && options.ProjectDir != "" {
		if options.DebugCallback != nil {
			options.DebugCallback("Checking project .perl-version file", options.ProjectDir)
		}
		resolved, err := resolveFromPerlVersionFile(options.ProjectDir, availableVersions, cfg)
		if err == nil && resolved != nil {
			if options.DebugCallback != nil {
				options.DebugCallback("Project .perl-version resolved", fmt.Sprintf("%s (from %s)", resolved.Version, resolved.SourcePath))
			}
			notifyResolved(resolved, options)
			return resolved, nil
		} else if options.DebugCallback != nil {
			options.DebugCallback("Project .perl-version failed", "no valid .perl-version file found")
		}
	} else if options.DebugCallback != nil {
		if options.SkipLocal {
			options.DebugCallback("Skipping project .perl-version file", "disabled by options")
		} else {
			options.DebugCallback("Skipping project .perl-version file", "no project directory specified")
		}
	}

	// 4. Check project-local .pvm/pvm.toml (if not skipped)
	if !options.SkipLocal && options.ProjectDir != "" {
		if options.DebugCallback != nil {
			options.DebugCallback("Checking project configuration", fmt.Sprintf("%s/.pvm/pvm.toml", options.ProjectDir))
		}
		resolved, err := resolveFromProjectConfig(options.ProjectDir, availableVersions, cfg)
		if err == nil && resolved != nil {
			if options.DebugCallback != nil {
				options.DebugCallback("Project configuration resolved", fmt.Sprintf("%s (from %s)", resolved.Version, resolved.SourcePath))
			}
			notifyResolved(resolved, options)
			return resolved, nil
		} else if options.DebugCallback != nil {
			options.DebugCallback("Project configuration failed", "no valid project configuration found")
		}
	} else if options.DebugCallback != nil {
		if options.SkipLocal {
			options.DebugCallback("Skipping project configuration", "disabled by options")
		} else {
			options.DebugCallback("Skipping project configuration", "no project directory specified")
		}
	}

	// 5. Script version requirements are now handled in PVX package
	// This avoids import cycles and provides better integration with auto-install functionality

	// 6. Check user-level configuration (if not skipped)
	if !options.SkipUserConfig && cfg != nil && cfg.PVM != nil {
		if options.DebugCallback != nil {
			defaultPerl := "not set"
			if cfg.PVM.DefaultPerl != "" {
				defaultPerl = cfg.PVM.DefaultPerl
			}
			options.DebugCallback("Checking user configuration", defaultPerl)
		}
		resolved, err := resolveFromUserConfig(cfg, availableVersions)
		if err == nil && resolved != nil {
			if options.DebugCallback != nil {
				options.DebugCallback("User configuration resolved", fmt.Sprintf("%s (from %s)", resolved.Version, resolved.SourcePath))
			}
			notifyResolved(resolved, options)
			return resolved, nil
		} else if options.DebugCallback != nil {
			options.DebugCallback("User configuration failed", "no valid user configuration found")
		}
	} else if options.DebugCallback != nil {
		if options.SkipUserConfig {
			options.DebugCallback("Skipping user configuration", "disabled by options")
		} else {
			options.DebugCallback("Skipping user configuration", "no configuration available")
		}
	}

	// 7. Fallback to system Perl (if not skipped)
	if !options.SkipSystemPerl {
		if options.DebugCallback != nil {
			options.DebugCallback("Checking system Perl", "fallback option")
		}
		resolved, err := resolveFromSystemPerl()
		if err == nil && resolved != nil {
			if options.DebugCallback != nil {
				options.DebugCallback("System Perl resolved", fmt.Sprintf("%s (from system)", resolved.Version))
			}
			notifyResolved(resolved, options)
			return resolved, nil
		} else if options.DebugCallback != nil {
			options.DebugCallback("System Perl failed", "no system Perl found")
		}
	} else if options.DebugCallback != nil {
		options.DebugCallback("Skipping system Perl", "disabled by options")
	}

	// No version could be resolved
	return nil, errors.NewVersionError(
		ErrResolutionFailed,
		"Failed to resolve Perl version using any method",
		nil)
}

// resolveForkVersion resolves a fork identifier (a version string containing "/")
// by looking it up in the registry via FindByDisplayName.
// Returns nil, nil when versionStr does not contain "/" so callers can fall through
// to stock resolution logic unchanged.
// Returns nil, err when "/" is present but no matching registry entry is found.
func resolveForkVersion(versionStr string, source ResolutionSource, sourcePath string) (*ResolvedVersion, error) {
	if !strings.Contains(versionStr, "/") {
		return nil, nil
	}

	// Look up the fork in the registry by its display name.
	// Display names use the form "<remote>/<forkname>-<version>" or "<remote>/<version>".
	info := FindByDisplayName(versionStr)
	if info == nil {
		return nil, errors.NewVersionError(
			ErrUnsatisfiedVersion,
			"Fork not installed: "+versionStr,
			nil)
	}

	// Construct the path to the perl binary within the fork's install directory
	perlPath := filepath.Join(info.InstallPath, "bin", "perl")
	if runtime.GOOS == "windows" {
		perlPath = filepath.Join(info.InstallPath, "bin", "perl.exe")
	}

	return &ResolvedVersion{
		Version:    versionStr,
		Library:    "",
		Source:     source,
		Path:       perlPath,
		SourcePath: sourcePath,
	}, nil
}

// resolveExplicitVersion resolves an explicitly specified version
func resolveExplicitVersion(version string, availableVersions []string, cfg *config.Config) (*ResolvedVersion, error) {
	// Handle special "system" identifier
	if version == "system" {
		// Find the system Perl version that was imported
		installedVersions, err := GetInstalledVersions()
		if err != nil {
			return nil, err
		}

		for _, versionInfo := range installedVersions {
			if versionInfo.Source == "system" {
				// For system perl, use the InstallPath directly if it points to perl executable
				var perlExe string
				if filepath.Base(versionInfo.InstallPath) == "perl" || filepath.Base(versionInfo.InstallPath) == "perl.exe" {
					perlExe = versionInfo.InstallPath
				} else {
					// For system perl imported into PVM, check bin/perl first, then fall back to perl
					binPerlPath := filepath.Join(versionInfo.InstallPath, "bin", "perl")
					if runtime.GOOS == "windows" {
						binPerlPath = filepath.Join(versionInfo.InstallPath, "bin", "perl.exe")
					}

					// Check if bin/perl exists (typical for imported system perl)
					if _, statErr := os.Stat(binPerlPath); statErr == nil {
						perlExe = binPerlPath
					} else {
						// Fallback to direct perl path (for backward compatibility)
						perlExe = filepath.Join(versionInfo.InstallPath, "perl")
						if runtime.GOOS == "windows" {
							perlExe = filepath.Join(versionInfo.InstallPath, "perl.exe")
						}
					}
				}

				return &ResolvedVersion{
					Version:    versionInfo.Version,
					Library:    "", // System Perl has no library environment
					Source:     SystemPerlSource,
					Path:       perlExe,
					SourcePath: "", // System Perl has no config file
				}, nil
			}
		}

		// If no system Perl is imported, return an error
		return nil, errors.NewVersionError(
			ErrUnsatisfiedVersion,
			"System Perl not found. Use 'pvm import-system' to import it first.",
			nil)
	}

	// Check if it's an alias and resolve if needed
	var aliases map[string]string
	if cfg != nil && cfg.PVM != nil {
		aliases = cfg.PVM.VersionAliases
	}

	resolvedVersion, err := ResolveVersionAlias(version, aliases)
	if err != nil {
		return nil, err
	}

	// Fork identifiers (containing "/") are resolved via registry lookup
	if forkResolved, forkErr := resolveForkVersion(resolvedVersion, ExplicitVersion, ""); forkResolved != nil || forkErr != nil {
		return forkResolved, forkErr
	}

	// Check if the version is available
	available := false
	for _, v := range availableVersions {
		if v == resolvedVersion {
			available = true
			break
		}
	}

	if !available {
		return nil, errors.NewVersionError(
			ErrUnsatisfiedVersion,
			"Specified version is not available: "+resolvedVersion,
			nil)
	}

	// Get the install path for this version
	perlPath, err := getPathForVersion(resolvedVersion)
	if err != nil {
		return nil, err
	}

	return &ResolvedVersion{
		Version:    resolvedVersion,
		Library:    "", // Explicit version has no library environment
		Source:     ExplicitVersion,
		Path:       perlPath,
		SourcePath: "", // Explicit version has no config file
	}, nil
}

// resolveFromPerlVersionFile checks for a .perl-version file in the project directory
// and its parent directories
func resolveFromPerlVersionFile(projectDir string, availableVersions []string, cfg *config.Config) (*ResolvedVersion, error) {
	// Find all .perl-version files in the project and its parent directories
	versionFiles, err := FindDotPerlVersionFiles(projectDir)
	if err != nil || len(versionFiles) == 0 {
		return nil, errors.NewVersionError(
			ErrResolutionFailed,
			"No .perl-version file found",
			err)
	}

	// Use the closest .perl-version file (first in the list)
	versionFile := versionFiles[0]
	versionStr, err := ReadPerlVersionFile(filepath.Dir(versionFile))
	if err != nil {
		return nil, err
	}

	// Check if it's an alias and resolve if needed
	var aliases map[string]string
	if cfg != nil && cfg.PVM != nil {
		aliases = cfg.PVM.VersionAliases
	}

	resolvedVersion, err := ResolveVersionAlias(versionStr, aliases)
	if err != nil {
		return nil, err
	}

	// Fork identifiers (containing "/") are resolved via registry lookup
	if forkResolved, forkErr := resolveForkVersion(resolvedVersion, ProjectVersionFile, versionFile); forkResolved != nil || forkErr != nil {
		return forkResolved, forkErr
	}

	// Check if the version is available
	if !IsVersionAvailable(resolvedVersion, availableVersions) {
		return nil, errors.NewVersionError(
			ErrUnsatisfiedVersion,
			"Version in .perl-version file is not available: "+resolvedVersion,
			nil)
	}

	// Get the install path for this version
	perlPath, err := getPathForVersion(resolvedVersion)
	if err != nil {
		return nil, err
	}

	return &ResolvedVersion{
		Version:    resolvedVersion,
		Library:    "", // Project version file has no library environment
		Source:     ProjectVersionFile,
		Path:       perlPath,
		SourcePath: versionFile,
	}, nil
}

// resolveFromProjectConfig checks for a .pvm/pvm.toml file in the project directory
func resolveFromProjectConfig(projectDir string, availableVersions []string, cfg *config.Config) (*ResolvedVersion, error) {
	// Find project root directory with .pvm directory
	projectRoot := config.GetProjectRoot()
	if projectRoot == "" {
		return nil, errors.NewVersionError(
			ErrResolutionFailed,
			"No project configuration found",
			nil)
	}

	// Get project configuration path
	projectConfigPath := filepath.Join(projectRoot, ".pvm", "pvm.toml")
	if _, err := os.Stat(projectConfigPath); os.IsNotExist(err) {
		return nil, errors.NewVersionError(
			ErrResolutionFailed,
			"No project configuration file found",
			nil)
	}

	// Parse project configuration file
	projectConfig, err := config.ParseFile(projectConfigPath)
	if err != nil {
		return nil, errors.NewVersionError(
			ErrResolutionFailed,
			"Failed to parse project configuration",
			err)
	}

	// Check if project configuration has default_perl
	if projectConfig.PVM == nil || projectConfig.PVM.DefaultPerl == "" {
		return nil, errors.NewVersionError(
			ErrResolutionFailed,
			"No default_perl specified in project configuration",
			nil)
	}

	// Check if it's an alias and resolve if needed
	var aliases map[string]string
	if projectConfig.PVM.VersionAliases != nil {
		// Use project aliases first
		aliases = projectConfig.PVM.VersionAliases
	} else if cfg != nil && cfg.PVM != nil {
		// Fall back to global aliases
		aliases = cfg.PVM.VersionAliases
	}

	resolvedVersion, err := ResolveVersionAlias(projectConfig.PVM.DefaultPerl, aliases)
	if err != nil {
		return nil, err
	}

	// Check if the version is available
	if !IsVersionAvailable(resolvedVersion, availableVersions) {
		return nil, errors.NewVersionError(
			ErrUnsatisfiedVersion,
			"Version in project configuration is not available: "+resolvedVersion,
			nil)
	}

	// Get the install path for this version
	perlPath, err := getPathForVersion(resolvedVersion)
	if err != nil {
		return nil, err
	}

	return &ResolvedVersion{
		Version:    resolvedVersion,
		Library:    "", // Project config has no library environment
		Source:     ProjectConfig,
		Path:       perlPath,
		SourcePath: projectConfigPath,
	}, nil
}

// resolveFromEnvironment checks environment variables for version specifications
func resolveFromEnvironment(availableVersions []string, cfg *config.Config) (*ResolvedVersion, error) {
	// Check for PVM_PERL_VERSION environment variable (highest precedence)
	// This is set by the shell integration `pvm use` command
	if versionStr := os.Getenv("PVM_PERL_VERSION"); versionStr != "" {
		// Check if it's an alias and resolve if needed
		var aliases map[string]string
		if cfg != nil && cfg.PVM != nil {
			aliases = cfg.PVM.VersionAliases
		}

		resolvedVersion, err := ResolveVersionAlias(versionStr, aliases)
		if err != nil {
			return nil, err
		}

		// Fork identifiers (containing "/") are resolved via registry lookup
		if forkResolved, forkErr := resolveForkVersion(resolvedVersion, EnvironmentVariable, "PVM_PERL_VERSION"); forkResolved != nil || forkErr != nil {
			if forkResolved != nil {
				forkResolved.Library = os.Getenv("PVM_PERL_LIBRARY")
			}
			return forkResolved, forkErr
		}

		// Check if the version is available
		if !IsVersionAvailable(resolvedVersion, availableVersions) {
			return nil, errors.NewVersionError(
				ErrUnsatisfiedVersion,
				"Version in PVM_PERL_VERSION is not available: "+resolvedVersion,
				nil)
		}

		// Get the install path for this version
		perlPath, err := getPathForVersion(resolvedVersion)
		if err != nil {
			return nil, err
		}

		// Check for library environment
		library := os.Getenv("PVM_PERL_LIBRARY")

		return &ResolvedVersion{
			Version:    resolvedVersion,
			Library:    library,
			Source:     EnvironmentVariable,
			Path:       perlPath,
			SourcePath: "PVM_PERL_VERSION", // Store the specific environment variable name
		}, nil
	}

	// Check for PLENV_VERSION environment variable (lower precedence)
	if versionStr := os.Getenv("PLENV_VERSION"); versionStr != "" {
		// Check if it's an alias and resolve if needed
		var aliases map[string]string
		if cfg != nil && cfg.PVM != nil {
			aliases = cfg.PVM.VersionAliases
		}

		resolvedVersion, err := ResolveVersionAlias(versionStr, aliases)
		if err != nil {
			return nil, err
		}

		// Check if the version is available
		if !IsVersionAvailable(resolvedVersion, availableVersions) {
			return nil, errors.NewVersionError(
				ErrUnsatisfiedVersion,
				"Version in PLENV_VERSION is not available: "+resolvedVersion,
				nil)
		}

		// Get the install path for this version
		perlPath, err := getPathForVersion(resolvedVersion)
		if err != nil {
			return nil, err
		}

		return &ResolvedVersion{
			Version:    resolvedVersion,
			Library:    "", // Legacy environment variables have no library environment
			Source:     EnvironmentVariable,
			Path:       perlPath,
			SourcePath: "PLENV_VERSION", // Store the specific environment variable name
		}, nil
	}

	// Check for PERLBREW_PERL environment variable (lower precedence)
	if versionStr := os.Getenv("PERLBREW_PERL"); versionStr != "" {
		// Perlbrew uses a "perl-5.xx.x" format, so strip "perl-" prefix if present
		if len(versionStr) > 5 && versionStr[:5] == "perl-" {
			versionStr = versionStr[5:]
		}

		// Check if it's an alias and resolve if needed
		var aliases map[string]string
		if cfg != nil && cfg.PVM != nil {
			aliases = cfg.PVM.VersionAliases
		}

		resolvedVersion, err := ResolveVersionAlias(versionStr, aliases)
		if err != nil {
			return nil, err
		}

		// Check if the version is available
		if !IsVersionAvailable(resolvedVersion, availableVersions) {
			return nil, errors.NewVersionError(
				ErrUnsatisfiedVersion,
				"Version in PERLBREW_PERL is not available: "+resolvedVersion,
				nil)
		}

		// Get the install path for this version
		perlPath, err := getPathForVersion(resolvedVersion)
		if err != nil {
			return nil, err
		}

		return &ResolvedVersion{
			Version:    resolvedVersion,
			Library:    "", // Legacy environment variables have no library environment
			Source:     EnvironmentVariable,
			Path:       perlPath,
			SourcePath: "PERLBREW_PERL", // Store the specific environment variable name
		}, nil
	}

	return nil, errors.NewVersionError(
		ErrResolutionFailed,
		"No version found in environment variables",
		nil)
}

// resolveFromUserConfig checks user-level configuration for default Perl version
func resolveFromUserConfig(cfg *config.Config, availableVersions []string) (*ResolvedVersion, error) {
	// Check if configuration has default_perl
	if cfg.PVM == nil || cfg.PVM.DefaultPerl == "" {
		return nil, errors.NewVersionError(
			ErrResolutionFailed,
			"No default_perl specified in user configuration",
			nil)
	}

	// Always verify that a user config file actually exists
	// Don't use hardcoded defaults as "user configuration"
	userConfigExists := false

	// Try XDG config path first
	if dirs, err := xdg.GetDirs(); err == nil {
		userConfigPath := dirs.GetConfigFilePath()
		if _, err := os.Stat(userConfigPath); err == nil {
			userConfigExists = true
		}
	}

	// Fallback: Try standard config paths if XDG fails or file not found
	if !userConfigExists {
		homeDir, err := os.UserHomeDir()
		if err == nil {
			standardPaths := []string{
				filepath.Join(homeDir, ".config", "pvm", "pvm.toml"),
				filepath.Join(homeDir, ".pvm", "pvm.toml"),
			}
			for _, path := range standardPaths {
				if _, err := os.Stat(path); err == nil {
					userConfigExists = true
					break
				}
			}
		}
	}

	if !userConfigExists {
		return nil, errors.NewVersionError(
			ErrResolutionFailed,
			"No user configuration file found",
			nil)
	}

	// Check if it's an alias and resolve if needed
	resolvedVersion, err := ResolveVersionAlias(cfg.PVM.DefaultPerl, cfg.PVM.VersionAliases)
	if err != nil {
		return nil, err
	}

	// Check if the version is available
	if !IsVersionAvailable(resolvedVersion, availableVersions) {
		return nil, errors.NewVersionError(
			ErrUnsatisfiedVersion,
			"Version in user configuration is not available: "+resolvedVersion,
			nil)
	}

	// Get the install path for this version
	perlPath, err := getPathForVersion(resolvedVersion)
	if err != nil {
		return nil, err
	}

	// Get user config file path
	dirs, err := xdg.GetDirs()
	var userConfigPath string
	if err == nil {
		userConfigPath = dirs.GetConfigFilePath()
	}

	return &ResolvedVersion{
		Version:    resolvedVersion,
		Library:    "", // User config has no library environment
		Source:     UserConfig,
		Path:       perlPath,
		SourcePath: userConfigPath,
	}, nil
}

// resolveFromSystemPerl falls back to using the system Perl installation.
// Prefers an explicit registry entry (Source=="system") so that
// `pvm import-system` results stay authoritative, but falls back to runtime
// PATH detection so users who never imported still get a working resolution
// after `pvm use system`.
func resolveFromSystemPerl() (*ResolvedVersion, error) {
	// Prefer the registry entry when present.
	installedVersions, err := GetInstalledVersions()
	if err != nil {
		return nil, err
	}

	for _, versionInfo := range installedVersions {
		if versionInfo.Source == "system" {
			// For system perl, InstallPath might be either the prefix directory (e.g., /usr) or the bin directory (e.g., /usr/bin)
			var perlPath string
			if filepath.Base(versionInfo.InstallPath) == "bin" {
				// InstallPath is already the bin directory
				perlPath = filepath.Join(versionInfo.InstallPath, "perl")
				if runtime.GOOS == "windows" {
					perlPath = filepath.Join(versionInfo.InstallPath, "perl.exe")
				}
			} else {
				// InstallPath is the prefix directory, so perl is in InstallPath/bin/perl
				perlPath = filepath.Join(versionInfo.InstallPath, "bin", "perl")
				if runtime.GOOS == "windows" {
					perlPath = filepath.Join(versionInfo.InstallPath, "bin", "perl.exe")
				}
			}
			return &ResolvedVersion{
				Version:    versionInfo.Version, // Actual version like "5.34.1"
				Library:    "",                  // System Perl has no library environment
				Source:     SystemPerlSource,
				Path:       perlPath,
				SourcePath: "", // System Perl has no config file
			}, nil
		}
	}

	// No registry entry. Detect on PATH. This is the path users hit when
	// they run `pvm use system` without ever having run `pvm import-system`.
	// Without this fallback, `pvm current` after `pvm use system` errors
	// out with "Failed to resolve Perl version using any method" even
	// though /usr/bin/perl is right there.
	systemPerl, detectErr := DetectSystemPerl()
	if detectErr == nil && systemPerl != nil {
		return &ResolvedVersion{
			Version:    systemPerl.Version,
			Library:    "",
			Source:     SystemPerlSource,
			Path:       systemPerl.Path,
			SourcePath: "",
		}, nil
	}

	return nil, errors.NewVersionError(
		ErrResolutionFailed,
		"System Perl not found. No registry entry (run 'pvm import-system') and none detectable on PATH.",
		nil)
}

// getPerlExecutablePath returns the path to the perl executable for a given version
func getPerlExecutablePath(version string) (string, error) {
	// Get version info from registry
	versionInfo, err := GetVersionInfo(version)
	if err != nil {
		return "", err
	}

	if versionInfo == nil {
		return "", errors.NewVersionError(
			ErrResolutionFailed,
			"Version info not found for version: "+version,
			nil)
	}

	var perlExe string
	if versionInfo.Source == "system" {
		// For system perl, InstallPath might be the bin directory or the install root
		// Check if InstallPath already points to the perl executable
		if filepath.Base(versionInfo.InstallPath) == "perl" || filepath.Base(versionInfo.InstallPath) == "perl.exe" {
			perlExe = versionInfo.InstallPath
		} else {
			// For system perl imported into PVM, check bin/perl first, then fall back to perl
			binPerlPath := filepath.Join(versionInfo.InstallPath, "bin", "perl")
			if runtime.GOOS == "windows" {
				binPerlPath = filepath.Join(versionInfo.InstallPath, "bin", "perl.exe")
			}

			// Check if bin/perl exists (typical for imported system perl)
			if _, statErr := os.Stat(binPerlPath); statErr == nil {
				perlExe = binPerlPath
			} else {
				// Fallback to direct perl path (for backward compatibility)
				perlExe = filepath.Join(versionInfo.InstallPath, "perl")
				if runtime.GOOS == "windows" {
					perlExe = filepath.Join(versionInfo.InstallPath, "perl.exe")
				}
			}
		}
	} else {
		// For PVM-installed versions, InstallPath is the installation root
		perlExe = filepath.Join(versionInfo.InstallPath, "bin", "perl")
		if runtime.GOOS == "windows" {
			perlExe = filepath.Join(versionInfo.InstallPath, "bin", "perl.exe")
		}
	}

	// Verify the executable exists
	if _, err := os.Stat(perlExe); os.IsNotExist(err) {
		return "", errors.NewVersionError(
			ErrResolutionFailed,
			"Perl executable not found at: "+perlExe,
			err)
	}

	return perlExe, nil
}

// notifyResolved calls the OnVersionResolved callback if set
func notifyResolved(version *ResolvedVersion, options *ResolutionOptions) {
	if !options.SkipVersionResolved && OnVersionResolved != nil {
		OnVersionResolved(version)
	}
}

// getDownloadableVersions fetches the list of downloadable Perl versions from MetaCPAN
func getDownloadableVersions(ctx context.Context) ([]string, error) {
	// Get XDG directories for cache
	dirs, err := xdg.GetDirs()
	if err != nil {
		return nil, err
	}

	// Create a MetaCPAN provider with a 72-hour cache to avoid repeated API calls
	provider, err := cpan.NewMetaCPANProvider(
		cpan.WithTimeout(10),              // 10 seconds timeout
		cpan.WithCache(dirs.CacheDir, 72), // 72 hours cache
	)
	if err != nil {
		return nil, err
	}

	// Get both stable and development versions (includes all installable versions)
	versions, err := provider.GetPerlCoreVersionsWithDev(ctx, true)
	if err != nil {
		return nil, err
	}

	return versions, nil
}

// getPathForVersion returns the path to the perl binary for a given version
func getPathForVersion(version string) (string, error) {
	// Get version info from registry
	versionInfo, err := GetVersionInfo(version)
	if err != nil {
		// In test mode (PVM_SKIP_NETWORK_CALLS set), handle special cases
		if os.Getenv("PVM_SKIP_NETWORK_CALLS") != "" {
			// For "system" version, try to detect actual system Perl even in test mode
			// This allows integration tests to use real system Perl
			if version == "system" {
				systemPerl, detectErr := DetectSystemPerl()
				if detectErr == nil && systemPerl != nil {
					return systemPerl.Path, nil
				}
			}

			// For other versions, return mock path to allow tests with mock available versions
			mockPath := filepath.Join("/mock", "pvm", version, "bin", "perl")
			if runtime.GOOS == "windows" {
				mockPath = filepath.Join("/mock", "pvm", version, "bin", "perl.exe")
			}
			return mockPath, nil
		}
		return "", err
	}

	// For system perl, the InstallPath might be the directory containing perl or perl itself
	if versionInfo.Source == "system" {
		if filepath.Base(versionInfo.InstallPath) == "perl" || filepath.Base(versionInfo.InstallPath) == "perl.exe" {
			return versionInfo.InstallPath, nil
		} else {
			// InstallPath is the install root (AutoImportSystemPerl) or the bin
			// directory (ImportSystemPerl): check bin/perl first, then perl
			perlName := "perl"
			if runtime.GOOS == "windows" {
				perlName = "perl.exe"
			}
			binPerlPath := filepath.Join(versionInfo.InstallPath, "bin", perlName)
			if _, statErr := os.Stat(binPerlPath); statErr == nil {
				return binPerlPath, nil
			}
			return filepath.Join(versionInfo.InstallPath, perlName), nil
		}
	}

	// For non-system perl, construct the path to bin/perl
	perlPath := filepath.Join(versionInfo.InstallPath, "bin", "perl")
	if runtime.GOOS == "windows" {
		perlPath = filepath.Join(versionInfo.InstallPath, "bin", "perl.exe")
	}

	// Verify the perl binary exists (skip in test mode)
	if os.Getenv("PVM_SKIP_NETWORK_CALLS") == "" {
		if _, err := os.Stat(perlPath); err != nil {
			return "", errors.NewVersionError(
				ErrResolutionFailed,
				fmt.Sprintf("Perl binary not found at %s for version %s", perlPath, version),
				err)
		}
	}

	return perlPath, nil
}
