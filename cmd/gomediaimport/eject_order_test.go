package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// chmodForTest changes path's mode and restores 0755 at cleanup so t.TempDir can be removed.
func chmodForTest(t *testing.T, path string, mode os.FileMode) {
	t.Helper()
	if err := os.Chmod(path, mode); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(path, 0755) })
}

func autoEjectConfig(sourceDir, destDir string) config {
	return config{
		SourceDir:       sourceDir,
		DestDir:         destDir,
		DeleteOriginals: true,
		AutoEject:       true,
		Quiet:           true,
		SidecarDefault:  SidecarDelete,
		Workers:         1,
	}
}

// Validates: GMI-055
func TestAutoEjectRunsAfterEveryPhaseSucceeded(t *testing.T) {
	sourceDir := t.TempDir()
	destDir := t.TempDir()
	livePath := writeTestArtifact(t, sourceDir, "live.jpg")
	trashPath := writeTestArtifact(t, sourceDir, ".Trashes/501/old.jpg")

	var ejected []string
	eject := func(dir string) error {
		ejected = append(ejected, dir)
		if _, err := os.Stat(filepath.Join(destDir, "live.jpg")); err != nil {
			t.Errorf("eject ran before the copy finished: %v", err)
		}
		if _, err := os.Stat(livePath); !os.IsNotExist(err) {
			t.Errorf("eject ran before the original was deleted (stat error %v)", err)
		}
		if _, err := os.Stat(trashPath); !os.IsNotExist(err) {
			t.Errorf("eject ran before the artifacts were cleaned (stat error %v)", err)
		}
		return nil
	}

	if err := importMediaEjecting(autoEjectConfig(sourceDir, destDir), eject); err != nil {
		t.Fatalf("import failed: %v", err)
	}
	if len(ejected) != 1 || ejected[0] != sourceDir {
		t.Fatalf("eject calls = %q, want exactly [%q]", ejected, sourceDir)
	}
}

// Validates: GMI-055
func TestAutoEjectSkippedAfterAnyPhaseFails(t *testing.T) {
	tests := []struct {
		name    string
		wantErr string
		setup   func(t *testing.T) config
	}{
		{
			name:    "enumeration",
			wantErr: "failed to enumerate files",
			setup: func(t *testing.T) config {
				return autoEjectConfig(filepath.Join(t.TempDir(), "missing"), t.TempDir())
			},
		},
		{
			name:    "planning",
			wantErr: "failed to plan destinations",
			setup: func(t *testing.T) config {
				sourceDir, destDir := t.TempDir(), t.TempDir()
				writeTestArtifact(t, sourceDir, "live.jpg")
				chmodForTest(t, destDir, 0000)
				return autoEjectConfig(sourceDir, destDir)
			},
		},
		{
			name:    "disk space",
			wantErr: "insufficient disk space",
			setup: func(t *testing.T) config {
				sourceDir := t.TempDir()
				path := writeTestArtifact(t, sourceDir, "huge.jpg")
				// A sparse file larger than any test machine's free space; nothing reads it whole.
				if err := os.Truncate(path, 15<<40); err != nil {
					t.Fatal(err)
				}
				cfg := autoEjectConfig(sourceDir, t.TempDir())
				cfg.CheckDiskSpace = true
				return cfg
			},
		},
		{
			name:    "copy",
			wantErr: "failed to copy files",
			setup: func(t *testing.T) config {
				sourceDir, destDir := t.TempDir(), t.TempDir()
				writeTestArtifact(t, sourceDir, "live.jpg")
				chmodForTest(t, destDir, 0555)
				return autoEjectConfig(sourceDir, destDir)
			},
		},
		{
			name:    "original deletion",
			wantErr: "failed to delete original files",
			setup: func(t *testing.T) config {
				sourceDir := t.TempDir()
				readOnlyDir := filepath.Join(sourceDir, "readonly")
				writeTestArtifact(t, readOnlyDir, "live.jpg")
				chmodForTest(t, readOnlyDir, 0555)
				return autoEjectConfig(sourceDir, t.TempDir())
			},
		},
		{
			name:    "artifact cleanup",
			wantErr: "failed to clean source artifacts",
			setup: func(t *testing.T) config {
				sourceDir := t.TempDir()
				writeTestArtifact(t, sourceDir, "live.jpg")
				writeTestArtifact(t, sourceDir, ".Trashes/501/old.jpg")
				chmodForTest(t, filepath.Join(sourceDir, ".Trashes", "501"), 0555)
				return autoEjectConfig(sourceDir, t.TempDir())
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := tt.setup(t)
			ejectCalls := 0
			err := importMediaEjecting(cfg, func(string) error {
				ejectCalls++
				return nil
			})
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("error = %v, want one containing %q", err, tt.wantErr)
			}
			if ejectCalls != 0 {
				t.Fatalf("eject was called %d times after the %s phase failed", ejectCalls, tt.name)
			}
		})
	}
}

// Validates: GMI-056
func TestAutoEjectFailureIsAnError(t *testing.T) {
	sourceDir := t.TempDir()
	destDir := t.TempDir()
	writeTestArtifact(t, sourceDir, "live.jpg")
	cfg := autoEjectConfig(sourceDir, destDir) // Quiet: the error must still come back to be printed

	err := importMediaEjecting(cfg, func(string) error { return errors.New("resource busy") })
	if err == nil {
		t.Fatal("import with a failed eject returned nil, want an error (exit code 1)")
	}
	for _, want := range []string{"failed to eject " + sourceDir, "resource busy", "files were imported"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not contain %q", err, want)
		}
	}
	if _, statErr := os.Stat(filepath.Join(destDir, "live.jpg")); statErr != nil {
		t.Errorf("the import itself should have completed: %v", statErr)
	}
}
