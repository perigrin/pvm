// ABOUTME: Tests that MetaCPAN is asked for the release that meets a version, not only the latest
// ABOUTME: The answers are shaped like fastapi.metacpan.org's, from a local server

package cpan

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func releaseServer(t *testing.T, asked *string) *MetaCPANProvider {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/download_url/Try::Tiny":
			*asked = r.URL.Query().Get("version")
			if *asked == "==99" {
				http.Error(w, `{"code":404,"message":"Not found"}`, http.StatusNotFound)
				return
			}
			_, _ = w.Write([]byte(`{"checksum_sha256":"da5bd0","date":"2017-12-21T07:24:39","distribution":"Try-Tiny",
				"download_url":"https://cpan.metacpan.org/authors/id/E/ET/ETHER/Try-Tiny-0.30.tar.gz",
				"release":"Try-Tiny-0.30","status":"backpan","version":"0.30"}`))
		case "/release/ETHER/Try-Tiny-0.30":
			_, _ = w.Write([]byte(`{"release":{"distribution":"Try-Tiny","dependency":[
				{"phase":"runtime","module":"Carp","relationship":"requires","version":"0"}]}}`))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)
	provider, err := NewMetaCPANProvider()
	require.NoError(t, err)
	provider.baseURL = server.URL
	return provider
}

func TestFindReleaseGivesTheReleaseThatMeetsAVersion(t *testing.T) {
	var asked string
	provider := releaseServer(t, &asked)

	info, err := provider.FindRelease(context.Background(), "Try::Tiny", "== 0.30")
	require.NoError(t, err)
	assert.Equal(t, "==0.30", asked)
	assert.Equal(t, "Try::Tiny", info.Name)
	assert.Equal(t, "0.30", info.Version)
	assert.Equal(t, "ETHER", info.Author)
	assert.Equal(t, "Try-Tiny", info.Distribution)
	assert.Equal(t, "https://cpan.metacpan.org/authors/id/E/ET/ETHER/Try-Tiny-0.30.tar.gz", info.DistributionFile)
	assert.Equal(t, "da5bd0", info.SHA256)
	assert.Equal(t, []*Dependency{{Name: "Carp", Version: "0", Phase: "runtime", Type: "requires"}}, info.Dependencies)

	// A bare version is a minimum in a cpanfile, and MetaCPAN wants that said.
	_, err = provider.FindRelease(context.Background(), "Try::Tiny", "0.20, != 0.22")
	require.NoError(t, err)
	assert.Equal(t, ">=0.20,!=0.22", asked)
}

func TestFindReleaseSaysWhenThereIsNone(t *testing.T) {
	var asked string
	_, err := releaseServer(t, &asked).FindRelease(context.Background(), "Try::Tiny", "== 99")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "Try::Tiny == 99")
}
