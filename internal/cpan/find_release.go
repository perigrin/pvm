// ABOUTME: Finds the CPAN release of a module that meets a version constraint
// ABOUTME: The latest release is what GetModuleInfo gives; this one also finds older releases

package cpan

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"strings"
	"time"
)

// ReleaseFinder is a Provider that can look past the latest release.
type ReleaseFinder interface {
	// FindRelease gives a release of a module that meets versionConstraint,
	// written as in a cpanfile, with its dependencies: the newest still on
	// CPAN, or else the newest on BackPAN.
	FindRelease(ctx context.Context, moduleName, versionConstraint string) (*ModuleInfo, error)
}

var bareVersion = regexp.MustCompile(`^v?[0-9]`)

// FindRelease implements ReleaseFinder with MetaCPAN's download_url endpoint.
func (p *MetaCPANProvider) FindRelease(ctx context.Context, moduleName, versionConstraint string) (*ModuleInfo, error) {
	var ranges []string
	for _, part := range strings.Split(versionConstraint, ",") {
		part = strings.ReplaceAll(part, " ", "")
		if bareVersion.MatchString(part) {
			part = ">=" + part
		}
		ranges = append(ranges, part)
	}
	var found struct {
		SHA256       string `json:"checksum_sha256"`
		Date         string `json:"date"`
		Distribution string `json:"distribution"`
		DownloadURL  string `json:"download_url"`
		Release      string `json:"release"`
		Version      string `json:"version"`
	}
	what := moduleName + " " + versionConstraint
	query := url.Values{"version": {strings.Join(ranges, ",")}}
	if err := p.getJSON(ctx, "/download_url/"+url.PathEscape(moduleName)+"?"+query.Encode(), what, &found); err != nil {
		return nil, err
	}
	author := path.Base(path.Dir(found.DownloadURL))

	var answer struct {
		Release struct {
			Dependency []MetaCPANDependency `json:"dependency"`
		} `json:"release"`
	}
	if err := p.getJSON(ctx, "/release/"+url.PathEscape(author)+"/"+url.PathEscape(found.Release), what, &answer); err != nil {
		return nil, err
	}
	info := &ModuleInfo{
		Name:                moduleName,
		Version:             found.Version,
		Author:              author,
		Distribution:        found.Distribution,
		DistributionVersion: found.Version,
		DistributionFile:    found.DownloadURL,
		SHA256:              found.SHA256,
		Dependencies:        convertDependencies(answer.Release.Dependency),
	}
	if date, err := time.Parse("2006-01-02T15:04:05", found.Date); err == nil {
		info.ReleaseDate = date
	}
	return info, nil
}

// getJSON reads one MetaCPAN answer into result. what names the thing looked
// for, for the error when there is none.
func (p *MetaCPANProvider) getJSON(ctx context.Context, endpoint, what string, result any) error {
	requestURL := p.baseURL + endpoint
	fail := func(code, message string, statusCode int, err error) error {
		return &ProviderError{Source: p.Name(), Code: code, Message: message, URL: requestURL, StatusCode: statusCode, Err: err}
	}
	if p.disableNetwork {
		return fail("network_disabled", "Network access is disabled", 0, nil)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, requestURL, nil)
	if err != nil {
		return fail("request_creation_failed", "Failed to create request", 0, err)
	}
	req.Header.Set("User-Agent", p.userAgent)
	req.Header.Set("Accept", "application/json")
	resp, err := p.client.Do(req)
	if err != nil {
		return fail("request_failed", "Failed to execute request", 0, err)
	}
	defer func() { _ = resp.Body.Close() }()
	switch resp.StatusCode {
	case http.StatusOK:
	case http.StatusNotFound:
		return fail("not_found", "CPAN has no release for "+what, resp.StatusCode, nil)
	default:
		return fail("http_error", fmt.Sprintf("HTTP error: %d", resp.StatusCode), resp.StatusCode, nil)
	}
	if err := json.NewDecoder(resp.Body).Decode(result); err != nil {
		return fail("parse_failed", "Failed to parse JSON response", 0, err)
	}
	return nil
}

func convertDependencies(from []MetaCPANDependency) []*Dependency {
	dependencies := make([]*Dependency, 0, len(from))
	for _, dep := range from {
		dependencies = append(dependencies, &Dependency{
			Name: dep.Module, Version: dep.Version, Phase: dep.Phase, Type: dep.Relationship,
		})
	}
	return dependencies
}
