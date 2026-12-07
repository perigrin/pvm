// ABOUTME: Integration tests for metrics collection with installation functions
// ABOUTME: Validates metrics are properly collected during binary installations

package perl

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"sync/atomic"
	"testing"
	"time"
)

// missingBinaryRepo serves 404 for every request, so an install against it fails without the network, and
// moves the XDG cache and data dirs to temp dirs so a cached 5.38.0 binary cannot satisfy the install instead.
// It fails the test at cleanup if the install never asked it for the binary.
func missingBinaryRepo(t *testing.T) string {
	t.Helper()
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	var hits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		http.NotFound(w, r)
	}))
	t.Cleanup(func() {
		server.Close()
		if hits.Load() == 0 {
			t.Error("install never requested the binary from the local repo; it went elsewhere")
		}
	})
	return server.URL
}

func TestInstallFromBinary_MetricsIntegration(t *testing.T) {
	repo := missingBinaryRepo(t)
	tempDir := t.TempDir()
	collector := NewMetricsCollector(tempDir, true)

	// Test metrics collection during installation (fails: the local repo has no binary)
	options := &BinaryInstallOptions{
		Version:          "5.38.0",
		Platform:         "linux-amd64",
		InstallDir:       t.TempDir(),
		Context:          context.Background(),
		RepoURL:          repo,
		MetricsCollector: collector,
	}

	// This will fail but should still record metrics
	_, err := InstallFromBinary(options)
	if err == nil {
		t.Error("Expected installation to fail without real binary")
	}

	// Check that metrics were recorded
	summary, err := collector.GetSummary()
	if err != nil {
		t.Fatalf("Failed to get metrics summary: %v", err)
	}

	if summary.TotalInstallations != 1 {
		t.Errorf("Expected 1 installation recorded, got %d", summary.TotalInstallations)
	}

	if summary.BinaryInstallations != 1 {
		t.Errorf("Expected 1 binary installation recorded, got %d", summary.BinaryInstallations)
	}

	if summary.BinarySuccessRate != 0.0 {
		t.Errorf("Expected 0%% success rate for failed installation, got %f", summary.BinarySuccessRate)
	}
}

func TestInstallFromBinary_MetricsDisabled(t *testing.T) {
	repo := missingBinaryRepo(t)
	tempDir := t.TempDir()
	collector := NewMetricsCollector(tempDir, false) // disabled

	options := &BinaryInstallOptions{
		Version:          "5.38.0",
		Platform:         "linux-amd64",
		InstallDir:       t.TempDir(),
		Context:          context.Background(),
		RepoURL:          repo,
		MetricsCollector: collector,
	}

	// This will fail but should not record metrics
	_, err := InstallFromBinary(options)
	if err == nil {
		t.Error("Expected installation to fail without real binary")
	}

	// Check that no metrics were recorded
	summary, err := collector.GetSummary()
	if err != nil {
		t.Fatalf("Failed to get metrics summary: %v", err)
	}

	if summary.TotalInstallations != 0 {
		t.Errorf("Expected 0 installations recorded when disabled, got %d", summary.TotalInstallations)
	}
}

func TestInstallFromBinary_NoMetricsCollector(t *testing.T) {
	repo := missingBinaryRepo(t)
	// Test that installation works without metrics collector
	options := &BinaryInstallOptions{
		Version:          "5.38.0",
		Platform:         "linux-amd64",
		InstallDir:       t.TempDir(),
		Context:          context.Background(),
		RepoURL:          repo,
		MetricsCollector: nil, // no collector
	}

	// This should not panic and should handle nil collector gracefully
	_, err := InstallFromBinary(options)
	if err == nil {
		t.Error("Expected installation to fail without real binary")
	}
	// The test is that it doesn't panic
}

func TestMetricsCollector_IntegrationWithRealFiles(t *testing.T) {
	// Create a temporary metrics directory
	tempDir := t.TempDir()
	collector := NewMetricsCollector(tempDir, true)

	// Manually create and record some test metrics
	metrics1 := NewInstallationMetrics()
	metrics1.Method = MethodBinary
	metrics1.Version = "5.38.0"
	metrics1.Platform = "linux-amd64"
	metrics1.StartDownloadPhase()
	time.Sleep(1 * time.Millisecond)                 // Simulate download time
	metrics1.RecordDownloadPhase(50*1024*1024, true) // 50MB download
	time.Sleep(1 * time.Millisecond)                 // Simulate total time
	metrics1.Complete(true, nil)
	// Override with test duration
	metrics1.TotalTime.Duration = 30 * time.Second

	metrics2 := NewInstallationMetrics()
	metrics2.Method = MethodSource
	metrics2.Version = "5.38.0"
	metrics2.Platform = "linux-amd64"
	time.Sleep(1 * time.Millisecond) // Simulate total time
	metrics2.Complete(true, nil)
	// Override with test duration
	metrics2.TotalTime.Duration = 10 * time.Minute // Slow source build

	// Record the metrics
	err := collector.RecordInstallation(metrics1)
	if err != nil {
		t.Fatalf("Failed to record binary metrics: %v", err)
	}

	err = collector.RecordInstallation(metrics2)
	if err != nil {
		t.Fatalf("Failed to record source metrics: %v", err)
	}

	// Test that metrics files were created
	files, err := os.ReadDir(tempDir)
	if err != nil {
		t.Fatalf("Failed to read metrics directory: %v", err)
	}

	if len(files) != 2 {
		t.Errorf("Expected 2 metrics files, got %d", len(files))
	}

	// Test summary generation
	summary, err := collector.GetSummary()
	if err != nil {
		t.Fatalf("Failed to get summary: %v", err)
	}

	if summary.TotalInstallations != 2 {
		t.Errorf("Expected 2 total installations, got %d", summary.TotalInstallations)
	}

	if summary.BinaryInstallations != 1 {
		t.Errorf("Expected 1 binary installation, got %d", summary.BinaryInstallations)
	}

	if summary.SourceInstallations != 1 {
		t.Errorf("Expected 1 source installation, got %d", summary.SourceInstallations)
	}

	// Test performance comparison
	comparison, err := collector.GetPerformanceComparison()
	if err != nil {
		t.Fatalf("Failed to get performance comparison: %v", err)
	}

	if comparison.BinarySpeedupFactor <= 1.0 {
		t.Errorf("Expected binary to be faster than source, got speedup factor: %f", comparison.BinarySpeedupFactor)
	}

	if comparison.AverageBinaryDownloadSize != 50*1024*1024 {
		t.Errorf("Expected 50MB average download size, got %d", comparison.AverageBinaryDownloadSize)
	}

	// Test cleanup
	err = collector.CleanupOldMetrics()
	if err != nil {
		t.Fatalf("Failed to cleanup metrics: %v", err)
	}
}
