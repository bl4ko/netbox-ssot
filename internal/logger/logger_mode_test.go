package logger

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNewCreatesLogFileWithRestrictedPermissions(t *testing.T) {
	logPath := filepath.Join(t.TempDir(), "ssot.log")
	if _, err := New(logPath, INFO); err != nil {
		t.Fatalf("logger.New failed: %v", err)
	}
	info, err := os.Stat(logPath)
	if err != nil {
		t.Fatalf("stat log file: %v", err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Fatalf("expected log file mode 0600, got %o", perm)
	}
}
