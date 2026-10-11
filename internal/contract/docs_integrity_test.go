package contract

import (
	"os"
	"path/filepath"
	"testing"
)

// TestDocs_IntegrityGuards ensures no documentation file is accidentally truncated to 0 or 1 byte.
// This test acts as a fail-safe gate in 'go test ./...' to prevent silent doc truncation.
func TestDocs_IntegrityGuards(t *testing.T) {
	requiredDocs := []string{
		"architecture.md",
		"implementation_plan.md",
		"output_contract.md",
		"tsetmc_tools.md",
		"codal_tools.md",
		"technical_analysis.md",
		"data_quality.md",
		"data_sources.md",
		"research.md",
		"lmstudio_setup.md",
		"desktop_app.md",
	}

	docsDir := filepath.Join("..", "..", "docs")
	info, err := os.Stat(docsDir)
	if err != nil || !info.IsDir() {
		t.Fatalf("docs directory not found at path %s: %v", docsDir, err)
	}

	for _, docName := range requiredDocs {
		path := filepath.Join(docsDir, docName)
		stat, err := os.Stat(path)
		if err != nil {
			t.Errorf("Critical doc missing: %s (%v)", docName, err)
			continue
		}
		if stat.Size() < 200 {
			t.Errorf("Critical doc %s is truncated or suspiciously small (size: %d bytes, minimum: 200 bytes)", docName, stat.Size())
		}
	}
}
