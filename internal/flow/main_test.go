// ABOUTME: Runs each perl that PVM_FLOW_PERL names before any test, and says its version: with a path at which there is
// ABOUTME: none, the tests that ask perl would find nothing wrong.

package flow

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestMain(m *testing.M) {
	for _, perl := range strings.Fields(strings.ReplaceAll(os.Getenv("PVM_FLOW_PERL"), ":", " ")) {
		version, err := exec.Command(perl, "-e", `printf "perl %vd", $^V`).Output()
		if err != nil {
			fmt.Printf("PVM_FLOW_PERL: %s does not run: %v\n", perl, err)
			os.Exit(1)
		}
		fmt.Printf("%s: %s\n", perl, version)
	}
	os.Exit(m.Run())
}
