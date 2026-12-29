// ABOUTME: Reads and writes cpanfile.snapshot, and cpanfile.snapshot.sha256 beside it
// ABOUTME: The formats are Carton's and Caravan's, so a project can use pvm and them in turn

package pm

import (
	"context"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"

	"tamarou.com/pvm/internal/cpan"
	pviModules "tamarou.com/pvm/internal/pm/modules"
)

const snapshotHeader = "# carton snapshot format: version "

// SnapshotEntry represents a single entry in the cpanfile.snapshot
type SnapshotEntry struct {
	Distribution string            // name and version, such as Try-Tiny-0.32
	Pathname     string            // below authors/id/ on CPAN
	Provides     map[string]string // "undef" for a package with no version
	Requirements map[string]string
	Checksum     string // SHA-256 of the archive, or empty where it is not known
}

// Snapshot represents the complete cpanfile.snapshot structure
type Snapshot struct {
	Distributions map[string]SnapshotEntry
}

func (cm *CpanfileManager) snapshotPath() string { return cm.Path + ".snapshot" }
func (cm *CpanfileManager) checksumPath() string { return cm.snapshotPath() + ".sha256" }

// GenerateSnapshot describes the releases pvm installed in installDir that meet
// the cpanfile, with everything they need. It fails when any is missing.
func (cm *CpanfileManager) GenerateSnapshot(ctx context.Context, perlPath, installDir string) (*Snapshot, error) {
	installed, err := pviModules.LockedDistributions(ctx, perlPath, cm.Path, installDir)
	if err != nil {
		return nil, err
	}
	snapshot := &Snapshot{Distributions: map[string]SnapshotEntry{}}
	for _, dist := range installed {
		provides := map[string]string{}
		for name, version := range dist.Provides {
			provides[name] = "undef"
			if version != nil {
				provides[name] = *version
			}
		}
		snapshot.Distributions[dist.Name] = SnapshotEntry{
			Distribution: dist.Name, Pathname: dist.Pathname, Provides: provides, Requirements: dist.Requirements, Checksum: dist.SHA256,
		}
	}
	return snapshot, nil
}

// WriteSnapshot writes cpanfile.snapshot and the checksums of its archives.
func (cm *CpanfileManager) WriteSnapshot(snapshot *Snapshot) error {
	var body strings.Builder
	var checksums []string
	body.WriteString(snapshotHeader + "1.0\nDISTRIBUTIONS\n")
	for _, name := range slices.Sorted(maps.Keys(snapshot.Distributions)) {
		entry := snapshot.Distributions[name]
		fmt.Fprintf(&body, "  %s\n    pathname: %s\n", name, entry.Pathname)
		for _, section := range []struct {
			name    string
			modules map[string]string
		}{{"provides", entry.Provides}, {"requirements", entry.Requirements}} {
			fmt.Fprintf(&body, "    %s:\n", section.name)
			for _, module := range slices.Sorted(maps.Keys(section.modules)) {
				fmt.Fprintf(&body, "      %s %s\n", module, section.modules[module])
			}
		}
		if entry.Checksum != "" {
			checksums = append(checksums, entry.Checksum+"  "+entry.Pathname+"\n")
		}
	}
	slices.SortFunc(checksums, func(a, b string) int { return strings.Compare(a[64:], b[64:]) })
	if err := replaceFile(cm.checksumPath(), strings.Join(checksums, "")); err != nil {
		return err
	}
	return replaceFile(cm.snapshotPath(), body.String())
}

// replaceFile writes a file whole, so that nothing reads half of it.
func replaceFile(path, body string) error {
	if err := os.WriteFile(path+".tmp", []byte(body), 0o644); err != nil {
		return err
	}
	return os.Rename(path+".tmp", path)
}

// ReadSnapshot reads cpanfile.snapshot and the checksums, if there are any.
func (cm *CpanfileManager) ReadSnapshot() (*Snapshot, error) {
	body, err := os.ReadFile(cm.snapshotPath())
	if err != nil {
		return nil, err
	}
	snapshot, err := parseSnapshot(string(body))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", cm.snapshotPath(), err)
	}
	checksums, err := os.ReadFile(cm.checksumPath())
	if os.IsNotExist(err) {
		return snapshot, nil
	}
	if err != nil {
		return nil, err
	}
	byPathname := map[string]string{}
	for i, line := range strings.Split(string(checksums), "\n") {
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		if len(fields) != 2 || len(fields[0]) != 64 {
			return nil, fmt.Errorf("%s: line %d is not a checksum and a path", cm.checksumPath(), i+1)
		}
		byPathname[fields[1]] = strings.ToLower(fields[0])
	}
	for name, entry := range snapshot.Distributions {
		entry.Checksum = byPathname[entry.Pathname]
		snapshot.Distributions[name] = entry
	}
	return snapshot, nil
}

func parseSnapshot(body string) (*Snapshot, error) {
	lines := strings.Split(strings.ReplaceAll(strings.TrimRight(body, "\r\n"), "\r\n", "\n"), "\n")
	version, known := strings.CutPrefix(lines[0], snapshotHeader)
	switch {
	case body == "":
		return nil, fmt.Errorf("the file is empty")
	case lines[0] == "# carton snapshot format v1.0":
		return nil, fmt.Errorf("an older pvm wrote this file, and its versions are made up. Delete it and run: pvm module sync")
	case !known:
		return nil, fmt.Errorf("line 1 is not the header of a snapshot: %s", lines[0])
	case !strings.HasPrefix(version, "1.0"):
		return nil, fmt.Errorf("the format is version %s, and pvm reads 1.0", version)
	}
	snapshot := &Snapshot{Distributions: map[string]SnapshotEntry{}}
	var entry SnapshotEntry
	var section map[string]string
	for i, line := range lines[1:] {
		text := strings.TrimLeft(line, " ")
		name, value, _ := strings.Cut(text, " ")
		switch indent := len(line) - len(text); {
		case indent == 0 && line == "DISTRIBUTIONS":
		case indent == 2 && text != "" && value == "":
			entry = SnapshotEntry{Distribution: name, Provides: map[string]string{}, Requirements: map[string]string{}}
			snapshot.Distributions[name], section = entry, nil
		case indent == 4 && name == "pathname:" && entry.Distribution != "":
			entry.Pathname = value
			snapshot.Distributions[entry.Distribution] = entry
		case indent == 4 && text == "provides:" && entry.Distribution != "":
			section = entry.Provides
		case indent == 4 && text == "requirements:" && entry.Distribution != "":
			section = entry.Requirements
		case indent == 6 && value != "" && section != nil:
			section[name] = value
		default:
			return nil, fmt.Errorf("line %d is not part of a snapshot: %s", i+2, line)
		}
	}
	for name, entry := range snapshot.Distributions {
		if entry.Pathname == "" || strings.HasPrefix(entry.Pathname, "git+") {
			return nil, fmt.Errorf("%s does not come from CPAN, and pvm cannot install it", name)
		}
	}
	return snapshot, nil
}

// installLocked installs the releases of a snapshot from a CPAN mirror, each
// after what it needs, and calls done for each. It stops at the first that
// fails. A release already in installDir is left alone. Tests are not run: a
// snapshot does not name what only they need.
func installLocked(ctx context.Context, snapshot *Snapshot, perlPath, installDir, mirror string, done func(name string)) error {
	have, err := pviModules.RecordedReleases(ctx, perlPath, installDir)
	if err != nil {
		return err
	}
	names := slices.Sorted(maps.Keys(snapshot.Distributions))
	provider := map[string]string{}
	for _, name := range names {
		for module := range snapshot.Distributions[name].Provides {
			provider[module] = name
		}
	}
	visited := map[string]bool{}
	var install func(name string) error
	install = func(name string) error {
		if visited[name] {
			return nil
		}
		visited[name] = true
		entry := snapshot.Distributions[name]
		for _, module := range slices.Sorted(maps.Keys(entry.Requirements)) {
			if needed, ok := provider[module]; ok {
				if err := install(needed); err != nil {
					return err
				}
			}
		}
		if have[name] == entry.Pathname {
			return nil
		}
		// The module a distribution is named for, or else any it provides.
		dist, version, _ := cutLast(name, "-")
		module := strings.ReplaceAll(dist, "-", "::")
		if _, ok := entry.Provides[module]; !ok && len(entry.Provides) > 0 {
			module = slices.Min(slices.Collect(maps.Keys(entry.Provides)))
		}
		_, err := pviModules.InstallModule(&pviModules.ModuleInstallOptions{
			ModuleName: module, PerlPath: perlPath, InstallDir: installDir, NoTest: true, SkipDependencies: true, Cleanup: true, Context: ctx,
			Release: &cpan.ModuleInfo{
				Name: module, Version: version, Distribution: dist, DistributionVersion: version, SHA256: entry.Checksum,
				DistributionFile: strings.TrimSuffix(mirror, "/") + "/authors/id/" + entry.Pathname,
			},
		})
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		done(name)
		return nil
	}
	for _, name := range names {
		if err := install(name); err != nil {
			return err
		}
	}
	return nil
}

func cutLast(s, sep string) (before, after string, found bool) {
	if i := strings.LastIndex(s, sep); i >= 0 {
		return s[:i], s[i+len(sep):], true
	}
	return s, "", false
}
