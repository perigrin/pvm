// ABOUTME: Tests the record each install leaves, which cpanfile.snapshot is made from
// ABOUTME: The place and the names are Carton's and Caravan's, so each can read the others'

package modules

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"tamarou.com/pvm/internal/cpan"
)

func TestInstallModuleRecordsTheRelease(t *testing.T) {
	perlPath := buildEnvironment(t)
	mock := testCPAN(t, map[string][]*cpan.Dependency{"PvmT::App": nil})
	provider := &releaseCPAN{ProviderMock: mock, older: map[string]*cpan.ModuleInfo{"PvmT::App == 0.5": older(t, mock, "PvmT::App", "0.5")}}
	dir := t.TempDir()
	records := func() []string {
		found, err := filepath.Glob(filepath.Join(dir, "lib", "perl5", "*", ".meta", "*", "install.json"))
		require.NoError(t, err)
		return found
	}
	install := func(constraint string) {
		t.Helper()
		_, err := InstallModule(&ModuleInstallOptions{
			ModuleName: "PvmT::App", VersionConstraint: constraint, PerlPath: perlPath, InstallDir: dir, Provider: provider, NoTest: true, Cleanup: true,
		})
		require.NoError(t, err)
	}

	install("== 0.5")
	require.Len(t, records(), 1)
	assert.Equal(t, "PvmT-App-0.5", filepath.Base(filepath.Dir(records()[0])))
	assert.FileExists(t, filepath.Join(filepath.Dir(records()[0]), "MYMETA.json"))
	body, err := os.ReadFile(records()[0])
	require.NoError(t, err)
	var record struct {
		Dist, Name, Pathname, SHA256, Version string
		Provides                              map[string]struct{ File, Version string }
	}
	require.NoError(t, json.Unmarshal(body, &record))
	assert.Equal(t, "PvmT-App-0.5", record.Dist)
	assert.Equal(t, "PvmT::App", record.Name)
	assert.Equal(t, "T/TE/TESTER/PvmT-App-0.5.tar.gz", record.Pathname)
	assert.Equal(t, "0.5", record.Version)
	assert.Len(t, record.SHA256, 64)
	require.Len(t, record.Provides, 1)
	assert.Equal(t, "0.5", record.Provides["PvmT::App"].Version)
	assert.Equal(t, "lib/PvmT/App.pm", record.Provides["PvmT::App"].File)

	// From the cache this time, and the checksum is still known.
	install("== 0.5")
	again, err := os.ReadFile(records()[0])
	require.NoError(t, err)
	assert.JSONEq(t, string(body), string(again))

	install("")
	require.Len(t, records(), 1, "the record of the release it replaced goes")
	assert.Equal(t, "PvmT-App-1.0", filepath.Base(filepath.Dir(records()[0])))
}

func TestReadCpanfile(t *testing.T) {
	perlPath := testPerlPath(t)
	read := func(body string, all bool) (map[string]string, error) {
		path := filepath.Join(t.TempDir(), "cpanfile")
		require.NoError(t, os.WriteFile(path, []byte(body), 0o644))
		return ReadCpanfile(context.Background(), perlPath, path, all, false)
	}
	body := `
requires 'Single::Quote', '0.30';
requires "Double::Quote", ">= 1, < 2";
requires q(Any::Quote);
requires 'perl', '5.008';
requires 'strict';                    # with perl
requires 'Twice', '1.0'; requires 'Twice', '1.5';
recommends 'Not::Needed';
if ($] > 5) { requires
	'Two::Lines' => '3'; }
print "a cpanfile may print\n";
on test => sub { requires 'For::Test' };
on 'develop' => sub { requires 'For::Develop', '== 4'; suggests 'Not::Either' };
feature 'extra', 'More of it' => sub { requires 'For::Feature' };
`
	runtime := map[string]string{"Single::Quote": "0.30", "Double::Quote": ">= 1, < 2", "Any::Quote": "0", "Twice": "1.5", "Two::Lines": "3"}
	got, err := read(body, false)
	require.NoError(t, err)
	assert.Equal(t, runtime, got)

	got, err = read(body, true)
	require.NoError(t, err)
	runtime["For::Test"], runtime["For::Develop"], runtime["For::Feature"] = "0", "== 4", "0"
	assert.Equal(t, runtime, got)

	for body, want := range map[string]string{
		"requires 'Unclosed;\n":                              "Can't find string terminator",
		"requires 'perl', '5.998';\n":                        "5.998",
		"requires 'Clash', '== 1'; requires 'Clash', '== 2'": "Clash",
		"requires 'From::Git', git => 'https://x.invalid/x'": "From::Git",
	} {
		_, err := read(body, false)
		require.Error(t, err, body)
		assert.Contains(t, err.Error(), want)
	}
}
