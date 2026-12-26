// ABOUTME: Tests for incRoots, the @INC psc check and the LSP parse a file against.
// ABOUTME: Fixture projects name fixture installs through a fixture registry; no perl is run.

package psc

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"tamarou.com/pvm/internal/perltest"
	"tamarou.com/pvm/internal/platform"
)

// rootsInstall lays out a pvm-style install of perl 5.42.0 on x86_64-linux
// whose Config.pm names privlib as its one library directory, and returns
// its prefix. Its perl is
// bin/perl.exe on Windows, as pvm installs it there.
func rootsInstall(t *testing.T, privlib string) string {
	t.Helper()
	prefix := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(prefix, "bin"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(prefix, "bin", platform.ExecutableName("perl")), []byte("not a program\n"), 0o644))
	arch := filepath.Join(prefix, "lib", "perl5", "5.42.0", "x86_64-linux")
	require.NoError(t, os.MkdirAll(arch, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(arch, "Config.pm"),
		[]byte("package Config;\nour %Config = (\n    archname => 'x86_64-linux',\n    privlibexp => '"+privlib+"',\n    version => '5.42.0',\n);\n"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(arch, "Config_heavy.pl"), []byte("1;\n"), 0o644))
	return prefix
}

// rootsRegistry points pvm's registry at a fresh file listing versions,
// each installed at its prefix, and leaves no other perl to find.
func rootsRegistry(t *testing.T, versions map[string]string) {
	t.Helper()
	home := t.TempDir()
	for _, v := range []string{"HOME", "XDG_CONFIG_HOME", "XDG_DATA_HOME", "XDG_CACHE_HOME", "XDG_STATE_HOME"} {
		t.Setenv(v, home)
	}
	for _, v := range []string{"PERL5LIB", "PVM_PERL_VERSION", "PLENV_VERSION", "PERLBREW_PERL"} {
		t.Setenv(v, "")
	}
	entries := map[string]map[string]string{}
	for version, prefix := range versions {
		entries[version] = map[string]string{"version": version, "install_path": prefix, "source": "pvm"}
	}
	data, err := json.Marshal(map[string]any{"versions": entries})
	require.NoError(t, err)
	path := filepath.Join(home, "registry.json")
	require.NoError(t, os.WriteFile(path, data, 0o644))
	t.Setenv("PVM_PERL_REGISTRY", path)
}

// rootsProject is a fresh directory whose .pvm/pvm.toml names version,
// holding lib/a.pl, whose path it returns.
func rootsProject(t *testing.T, version string) string {
	t.Helper()
	dir := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(dir, ".pvm"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, ".pvm", "pvm.toml"),
		[]byte("[pvm]\ndefault_perl = \""+version+"\"\n"), 0o644))
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "lib"), 0o755))
	file := filepath.Join(dir, "lib", "a.pl")
	require.NoError(t, os.WriteFile(file, []byte("1;\n"), 0o644))
	return file
}

// TestIncRootsFromTargetProject checks that the perl incRoots resolves is
// the one the target's project names in its pvm.toml, not the one the
// process's working directory names, so psc check run from anywhere and
// the LSP started from anywhere parse a file alike.
func TestIncRootsFromTargetProject(t *testing.T) {
	rootsRegistry(t, map[string]string{
		"5.40.0": rootsInstall(t, "/cwd-perl/lib"),
		"5.42.0": rootsInstall(t, "/target-perl/lib"),
	})
	cwdProject := filepath.Dir(filepath.Dir(rootsProject(t, "5.40.0")))
	target := rootsProject(t, "5.42.0")
	t.Chdir(cwdProject)

	roots, why := incRoots(target, nil)
	assert.Equal(t, []string{"/target-perl/lib"}, roots)
	assert.Empty(t, why)
	roots, _ = incRoots(filepath.Dir(target), nil)
	assert.Equal(t, []string{"/target-perl/lib"}, roots, "a directory target resolves from itself")
}

// TestIncRootsReportsUnresolvedPerl checks that a perl the project names
// but psc cannot find statically is reported, once per psc check run,
// and @INC falls back to PERL5LIB; a project naming no perl falls back
// the same way and reports nothing.
func TestIncRootsReportsUnresolvedPerl(t *testing.T) {
	rootsRegistry(t, map[string]string{})
	lib := t.TempDir()
	t.Setenv("PERL5LIB", lib)

	named := filepath.Dir(rootsProject(t, "dev"))
	require.NoError(t, os.WriteFile(filepath.Join(named, "b.pl"), []byte("1;\n"), 0o644))
	roots, why := incRoots(named, nil)
	assert.Equal(t, []string{lib}, roots)
	assert.Contains(t, why, `"dev"`)

	out := runCheck(t, named)
	assert.Equal(t, 1, strings.Count(out, "psc: note: "), "reported once per run: %s", out)
	assert.Contains(t, out, `names "dev", which only MetaCPAN can resolve; @INC is PERL5LIB alone`)

	// The control: a project that names no perl.
	plain := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(plain, "a.pl"), []byte("1;\n"), 0o644))
	roots, why = incRoots(plain, nil)
	assert.Equal(t, []string{lib}, roots)
	assert.Empty(t, why)
	assert.Empty(t, runCheck(t, plain))
}

// TestCheckUseIfPerlVersion checks that psc check decides `use if` on $]
// by the version in the resolved perl's Config.pm: the module is loaded,
// here to be found missing, where the condition holds, and left alone
// where it does not. With no version there, a note says psc cannot tell.
func TestCheckUseIfPerlVersion(t *testing.T) {
	const cannotTell = "which is loaded only on a condition psc cannot work out"
	for _, c := range []struct{ name, version, cond, want string }{
		{"the perl's own version", "5.42.0", ">= 5.042", "Can't locate Missing.pm"},
		{"a later version", "5.42.0", ">= 5.043", ""},
		{"an earlier version", "5.42.0", "< 5.042", ""},
		{"no version", "", ">= 5.042", cannotTell},
	} {
		lib := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(lib, "if.pm"), []byte("package if;\n1;\n"), 0o644))
		prefix := rootsInstall(t, filepath.ToSlash(lib))
		if c.version == "" {
			config := filepath.Join(prefix, "lib", "perl5", "5.42.0", "x86_64-linux", "Config.pm")
			require.NoError(t, os.WriteFile(config, []byte("package Config;\nour %Config = (\n    privlibexp => '"+filepath.ToSlash(lib)+"',\n);\n"), 0o644))
		}
		rootsRegistry(t, map[string]string{"5.42.0": prefix})
		file := rootsProject(t, "5.42.0")
		require.NoError(t, os.WriteFile(file, []byte("use if $] "+c.cond+", Missing => 'foo';\nfoo(1);\n"), 0o644))
		out, err := runCheckErr(t, file)
		assert.Equal(t, strings.HasPrefix(c.want, "Can't"), err != nil, "%s: %s", c.name, out)
		if c.want == "" {
			assert.Empty(t, out, c.name)
		} else {
			assert.Contains(t, out, c.want, c.name)
		}
	}
}

// TestCheckMissingModuleChecksTheRest checks that with a perl resolved, so
// that @INC is known in full, a module not found is perl's own error, which
// fails the check, and the rest of the file is still checked.
func TestCheckMissingModuleChecksTheRest(t *testing.T) {
	rootsRegistry(t, map[string]string{"5.42.0": rootsInstall(t, "/target-perl/lib")})
	file := rootsProject(t, "5.42.0")
	require.NoError(t, os.WriteFile(file, []byte("use Not::Installed;\nmy $u = undef;\nmy $x = $u + 1;\n"), 0o644))
	out, err := runCheckErr(t, file)
	require.Error(t, err)
	assert.Contains(t, out, "a.pl:1:19: error: Can't locate Not/Installed.pm in @INC")
	assert.Contains(t, out, "a.pl:3:9: error: left operand of \"+\"")

	require.NoError(t, os.WriteFile(file, []byte("use Not::Installed;\n"), 0o644))
	_, err = runCheckErr(t, file)
	require.Error(t, err, "the missing module alone fails the check")
}

// TestCheckOneRefusedOtherAnalysed checks that a file perl refuses hides
// nothing of the next one, and that the check fails.
func TestCheckOneRefusedOtherAnalysed(t *testing.T) {
	rootsRegistry(t, map[string]string{})
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "a.pl"), []byte("my $x = ;\n"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "b.pl"), []byte("my $u = undef;\nmy $x = $u + 1;\nmy $y = $u + 2;\n"), 0o644))
	out, err := runCheckErr(t, dir)
	require.Error(t, err)
	for _, want := range []string{"a.pl:1:9: error: syntax error", "b.pl:2:9: error: left operand", "b.pl:3:9: error: left operand"} {
		assert.Contains(t, out, want)
	}

	require.NoError(t, os.WriteFile(filepath.Join(dir, "b.pl"), []byte("1;\n"), 0o644))
	_, err = runCheckErr(t, dir)
	require.Error(t, err, "the refused file alone fails the check")
}

// TestLoaderGapSeverity checks that an import psc could not read is a note
// and does not fail the check. Measured on 2026-12-26 on 300 files of perl
// 5.42.0's lib, which perl compiles: 87 such notes in 56 of them. As errors
// or warnings they would fail code that has nothing wrong.
func TestLoaderGapSeverity(t *testing.T) {
	rootsRegistry(t, map[string]string{})
	file := filepath.Join(t.TempDir(), "a.pl")
	require.NoError(t, os.WriteFile(file, []byte("use Not::Installed;\nfoo(1);\n"), 0o644))
	out, err := runCheckErr(t, file)
	require.NoError(t, err)
	assert.Contains(t, out, "a.pl:2:1: info: psc cannot tell what `foo` is; it may come from Not::Installed")
	assert.Contains(t, out, "["+CodeUnreadImport+"]")
}

// noted runs psc check over src in a project whose perl's library is privlib and holds mods, and gives its notes in full.
func noted(t *testing.T, privlib, src string, mods map[string]string) string {
	t.Helper()
	rootsRegistry(t, map[string]string{"5.42.0": rootsInstall(t, privlib)})
	file := rootsProject(t, "5.42.0")
	for name, text := range mods {
		require.NoError(t, os.WriteFile(filepath.Join(filepath.Dir(file), name), []byte(text), 0o644))
	}
	require.NoError(t, os.WriteFile(file, []byte(src), 0o644))
	out, err := runCheckErr(t, file, "--verbose", "-I", filepath.Dir(file))
	require.NoError(t, err, "a note does not fail the check: %s", out)
	return out
}

// TestNoteOnWithheldMissingModule: a module not found after an import that may have changed where perl looks is a note
// at its use, naming that import, once per module. perl 5.42.0 says Can't locate Really/Gone.pm for each source with
// a note, and compiles the others.
func TestNoteOnWithheldMissingModule(t *testing.T) {
	t.Run("after its error", func(t *testing.T) {
		rootsRegistry(t, map[string]string{"5.42.0": rootsInstall(t, t.TempDir())})
		file := rootsProject(t, "5.42.0")
		require.NoError(t, os.WriteFile(filepath.Join(filepath.Dir(file), "Moves.pm"), []byte("package Moves;\nsub import { unshift @INC, compute() }\nsub compute { () }\n1;\n"), 0o644))
		require.NoError(t, os.WriteFile(file, []byte("use Really::Gone;\nuse Moves;\nuse Really::Gone;\n"), 0o644))
		out, err := runCheckErr(t, file, "-I", filepath.Dir(file))
		require.Error(t, err)
		assert.Contains(t, out, "a.pl:1:17: error: Can't locate Really/Gone.pm")
		assert.Equal(t, 1, strings.Count(out, "a.pl:"), "the error says it: %s", out)
	})
	t.Run("JSON::PP", func(t *testing.T) {
		p := perltest.Perl542(t)
		assert.Contains(t, noted(t, p.Privlib, "use JSON::PP; use Really::Gone;\n", nil), "a.pl:1:31: info: Really::Gone is not found, but perl may look elsewhere: ")
		assert.Contains(t, noted(t, p.Privlib, "use FindBin;\nuse lib \"$FindBin::Bin/lib\";\nuse Really::Gone;\n", nil),
			"a.pl:3:17: info: Really::Gone is not found, but perl may look elsewhere: the file's use lib (not found, but perl may look elsewhere: the file's use lib: an entry is computed)")
	})
	mods := map[string]string{
		"Moves.pm":  "package Moves;\nsub import { unshift @INC, compute() }\nsub compute { () }\n1;\n",
		"Begins.pm": "package Begins;\nBEGIN { eval compute() }\n1;\n",
		"lib.pm":    "package lib;\nsub import {}\n1;\n",
		"Edits.pm":  "package Edits;\nBEGIN { unshift @INC, compute() }\n1;\n",
	}
	for _, c := range []struct{ src, at, why string }{
		{"use Moves;\nuse Really::Gone;\n1;\n", "2:17", "Moves's import may change @INC"},
		{"use Moves;\nuse Really::Gone;\nuse Really::Gone;\nfoo(1);\n", "2:17", "Moves's import may change @INC"},
		{"use Moves;\nBEGIN { require Really::Gone }\n1;\n", "2:30", "Moves's import may change @INC"},
		{"use Begins;\nuse Really::Gone;\n", "2:17", "the BEGIN block at line 2 of Begins writes what the loader does not read"},
		{"use Edits;\nuse Really::Gone;\n", "2:17", "line 2 of Edits: "},
		// the file's own edit is what a reader can settle, whatever came before it
		{"use Moves;\nuse lib \"$Moves::d/hid\"; use Really::Gone;\n", "2:42", "the file's use lib: an entry is computed"},
		{"use lib $ENV{X};\nuse Moves;\nuse Really::Gone;\n", "3:17", "the file's use lib: an entry is computed"},
		{"use Moves;\nuse Begins;\nuse Really::Gone;\n", "3:17", "the BEGIN block at line 2 of Begins writes"}, // the last
		{"use Moves;\nBEGIN { unshift @INC, $Moves::d }\nuse Really::Gone;\n", "3:17", "line 2: an @INC edit: an entry is computed"},
		{"use Moves;\nBEGIN { eval { require Really::Gone } }\n1;\n", "", ""},
		{"use Moves;\nuse strict;\n1;\n", "", ""},
		{"use Moves;\n1;\n", "", ""},
	} {
		out := noted(t, t.TempDir(), c.src, mods)
		if c.at == "" {
			assert.NotContains(t, out, "a.pl:", c.src)
			continue
		}
		assert.Contains(t, out, "a.pl:"+c.at+": info: Really::Gone is not found, but perl may look elsewhere: ", c.src)
		assert.Contains(t, out, " (not found, but perl may look elsewhere: "+c.why, c.src)
		assert.Contains(t, out, "hint: install Really::Gone, or name its directory with -I", c.src)
		assert.Equal(t, 1, strings.Count(out, "a.pl:"), "%s: %s", c.src, out)
	}
}

// TestHintForFileNotFoundByPath: a file required by ./ or ../ and not found is a note at the require, whose hint is to
// run psc where perl runs, since perl looks from its working directory and nowhere on @INC.
func TestHintForFileNotFoundByPath(t *testing.T) {
	out := noted(t, t.TempDir(), "BEGIN { require '../../t/test.pl' }\nis(1, 1);\n", nil)
	assert.Contains(t, out, "a.pl:1:35: info: ../../t/test.pl is not found from ")
	assert.Contains(t, out, "hint: run psc from the directory perl runs in")
	assert.Equal(t, 1, strings.Count(out, "a.pl:"), out)
}

// TestMissingModuleWithoutConfig: where the project's perl is found but its Config.pm is not, perl may have a missing
// module in a library directory psc does not know, so the module is a note even where the file uses nothing of it.
func TestMissingModuleWithoutConfig(t *testing.T) {
	prefix := rootsInstall(t, "/nowhere/lib")
	require.NoError(t, os.RemoveAll(filepath.Join(prefix, "lib")))
	rootsRegistry(t, map[string]string{"5.42.0": prefix})
	file := rootsProject(t, "5.42.0")
	require.NoError(t, os.WriteFile(file, []byte("use Not::Installed;\nuse Nor::This;\nuse Not::Installed;\n1;\n"), 0o644))
	out, err := runCheckErr(t, file)
	require.NoError(t, err)
	assert.Contains(t, out, "a.pl:1:19: info: Not::Installed (or 1 more after it) is not found, and no Config.pm says which library directories ")
	assert.Contains(t, out, "hint: install Not::Installed, or name its directory with -I")
	assert.Equal(t, 1, strings.Count(out, "a.pl:"), out)
}

// runCheck runs psc check on target and returns what it prints.
func runCheck(t *testing.T, target string) string {
	t.Helper()
	out, _ := runCheckErr(t, target)
	return out
}

// runCheckErr is runCheck that also returns the error psc check ended with.
func runCheckErr(t *testing.T, args ...string) (string, error) {
	t.Helper()
	cmd := NewCommand()
	cmd.PersistentFlags().BoolP("verbose", "v", false, "") // cli's root command has it
	cmd.SetArgs(append([]string{"check"}, args...))
	var out strings.Builder
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	err := cmd.Execute()
	return out.String(), err
}

// TestLSPLogsUnresolvedPerl checks that the LSP reports a perl the
// project names but psc cannot resolve as psc check does, as a note, sent
// as a window/logMessage once per directory rather than as a diagnostic:
// a diagnostic would put it in every file and differ between machines
// that do and do not have that perl. A project naming no perl, the
// control, logs nothing.
func TestLSPLogsUnresolvedPerl(t *testing.T) {
	rootsRegistry(t, map[string]string{})
	h, out := newTestHandler(t)
	h.initialized = true

	// logs opens path and returns the messages of the logMessages the open
	// sent; its diagnostics are published, and none of them is the note.
	logs := func(path string) []string {
		t.Helper()
		uri := FileURI(path)
		params, err := json.Marshal(lspDidOpenParams{TextDocument: lspTextDocumentItem{URI: uri, LanguageID: "perl", Version: 1, Text: "1;\n"}})
		require.NoError(t, err)
		require.NoError(t, h.handle(&jsonRPCMessage{JSONRPC: "2.0", Method: "textDocument/didOpen", Params: params}))
		settle(h, uri)
		var logged []string
		published := false
		// One transport reads them all: it buffers ahead of the message it
		// returns.
		tr := newTransport(out, io.Discard)
		for {
			msg, err := tr.readMessage()
			if err != nil {
				break
			}
			switch msg.Method {
			case "window/logMessage":
				var p lspLogMessageParams
				require.NoError(t, json.Unmarshal(msg.Params, &p))
				logged = append(logged, p.Message)
			case "textDocument/publishDiagnostics":
				published = true
				assert.NotContains(t, string(msg.Params), "psc: note", "the note is not a diagnostic")
			}
		}
		assert.True(t, published, "%s: diagnostics are published", path)
		return logged
	}

	dev := filepath.Dir(rootsProject(t, "dev"))
	first := logs(filepath.Join(dev, "a.pl"))
	if assert.Len(t, first, 1, "the first open in a directory logs the note") {
		assert.Contains(t, first[0], `psc: note: `)
		assert.Contains(t, first[0], `names "dev", which only MetaCPAN can resolve; @INC is PERL5LIB alone`)
	}
	assert.Empty(t, logs(filepath.Join(dev, "b.pl")), "a second file in the directory logs nothing")
	assert.Empty(t, logs(filepath.Join(dev, "a.pl")), "a reopen logs nothing")
	assert.Len(t, logs(filepath.Join(filepath.Dir(rootsProject(t, "dev")), "a.pl")), 1, "another directory logs its own note")

	plain := t.TempDir()
	assert.Empty(t, logs(filepath.Join(plain, "a.pl")), "control: a project naming no perl logs nothing")
}

// TestIncRootsPerlOrder checks that incRoots is @INC as perl 5.42.0 builds
// it: the invocation's -I in the order given, then PERL5LIB, then the
// resolved perl's default; and neither the file's directory nor the
// project's lib, which perl searches only when a -I names it. Each -I, as
// each PERL5LIB entry, comes after its version/arch, version and arch
// subdirectories that exist: perl -Ifoo puts foo/5.42.0/<arch>,
// foo/5.42.0 and foo/<arch> ahead of foo.
func TestIncRootsPerlOrder(t *testing.T) {
	rootsRegistry(t, map[string]string{"5.42.0": rootsInstall(t, "/target-perl/lib")})
	target := rootsProject(t, "5.42.0")
	p5 := t.TempDir()
	t.Setenv("PERL5LIB", p5)
	b := t.TempDir()
	for _, sub := range []string{"5.42.0/x86_64-linux", "x86_64-linux"} {
		require.NoError(t, os.MkdirAll(filepath.Join(b, sub), 0o755))
	}

	roots, why := incRoots(target, []string{b, "a"})
	assert.Equal(t, []string{b + "/5.42.0/x86_64-linux", b + "/5.42.0", b + "/x86_64-linux", b, "a", p5, "/target-perl/lib"}, roots)
	assert.Empty(t, why)
	assert.NotContains(t, roots, filepath.Dir(target), "the file's directory, here also the project's lib")
	assert.NotContains(t, roots, filepath.Join(filepath.Dir(filepath.Dir(target)), "lib"), "the project's lib")
}

// TestIncRootsNoPerlNoFileDirectory checks that with no perl resolved the
// roots are -I then PERL5LIB alone, still without the file's directory or
// the project's lib.
func TestIncRootsNoPerlNoFileDirectory(t *testing.T) {
	rootsRegistry(t, map[string]string{})
	target := rootsProject(t, "dev")
	p5 := t.TempDir()
	t.Setenv("PERL5LIB", p5)

	roots, why := incRoots(target, []string{"b", "a"})
	assert.Equal(t, []string{"b", "a", p5}, roots)
	assert.Contains(t, why, `"dev"`, "the named perl is not resolved")
	assert.NotContains(t, roots, filepath.Dir(target))
}

// TestLSPNoIncludeConfiguredAddsNoRoots checks that an LSP with no include
// configured parses a file against no -I: the roots it passes to the
// parser hold neither the workspace root nor the file's directory. What
// the parser itself searches is not this test's subject.
func TestLSPNoIncludeConfiguredAddsNoRoots(t *testing.T) {
	rootsRegistry(t, map[string]string{})
	workspace := t.TempDir()
	path := filepath.Join(workspace, "sub", "a.pl")
	h, _ := newTestHandler(t)
	params, err := json.Marshal(lspInitializeParams{RootURI: FileURI(workspace)})
	require.NoError(t, err)
	id := json.RawMessage(`1`)
	require.NoError(t, h.handle(&jsonRPCMessage{JSONRPC: "2.0", ID: &id, Method: "initialize", Params: params}))

	roots, _ := incRoots(path, h.server.Include)
	assert.Empty(t, roots, "no -I, no PERL5LIB and no perl: no roots")

	// The control: a configured include is passed, and only it.
	h.server.Include = []string{"inc"}
	roots, _ = incRoots(path, h.server.Include)
	assert.Equal(t, []string{"inc"}, roots)
}

// TestShebangIncludeExpands checks that a #! line's -I is expanded as the
// command line's is: perl 5.42.0, given `#!/usr/bin/perl -Ia -Ib`, puts
// b/5.42.0/<arch>, b/5.42.0, b/<arch> and b, then a's, ahead of @INC.
// With no perl, the version and arch are unknown and each stands alone.
func TestShebangIncludeExpands(t *testing.T) {
	perlPath := filepath.Join(rootsInstall(t, "/target-perl/lib"), "bin", platform.ExecutableName("perl"))
	a, b := t.TempDir(), t.TempDir()
	for _, sub := range []string{"5.42.0/x86_64-linux", "5.42.0", "x86_64-linux"} {
		require.NoError(t, os.MkdirAll(filepath.Join(b, sub), 0o755))
	}
	require.NoError(t, os.MkdirAll(filepath.Join(a, "x86_64-linux"), 0o755))
	src := []byte("#!/usr/bin/perl -I" + a + " -I" + b + "\n1;\n")

	assert.Equal(t, []string{b + "/5.42.0/x86_64-linux", b + "/5.42.0", b + "/x86_64-linux", b, a + "/x86_64-linux", a, "c"},
		withShebang(src, perlPath, []string{"c"}))
	assert.Equal(t, []string{b, a, "c"}, withShebang(src, "", []string{"c"}), "no perl: no subdirectories")
	assert.Equal(t, []string{"c"}, withShebang([]byte("#!/usr/bin/perl -w\n"), perlPath, []string{"c"}), "no #! -I")
}
