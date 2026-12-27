package perl

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestInstallBaseOptionsReachMakeMaker(t *testing.T) {
	perlPath, err := exec.LookPath("perl")
	if err != nil {
		t.Skip("no perl on PATH")
	}
	for _, base := range []string{"/plain/dir", "/with space/it's", `C:\Users\run\Temp\x`} {
		mmOpt, _ := InstallBaseOptions(base)
		cmd := exec.Command(perlPath, "-MExtUtils::MakeMaker", "-e",
			`my $mm = WriteMakefile(NAME => "X", VERSION => 1); print "<$mm->{INSTALL_BASE}>"`)
		cmd.Dir = t.TempDir()
		cmd.Env = append(os.Environ(), "PERL_MM_OPT="+mmOpt)
		out, err := cmd.CombinedOutput()
		require.NoError(t, err, "%s", out)
		assert.Contains(t, filepath.ToSlash(string(out)), "<"+filepath.ToSlash(base)+">", strings.TrimSpace(mmOpt))
	}
}
