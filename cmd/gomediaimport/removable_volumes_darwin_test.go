//go:build darwin

package main

import (
	"os/exec"
	"path/filepath"
	"testing"

	"golang.org/x/sys/unix"
)

// Validates: GMI-064
func TestDarwinIsRemovableVolumeCandidate(t *testing.T) {
	tests := []struct {
		name        string
		mountPath   string
		mountedFrom string
		flags       uint32
		want        bool
	}{
		{
			name:        "explicit removable flag",
			mountPath:   "/Volumes/CAM",
			mountedFrom: "/dev/disk6s1",
			flags:       uint32(unix.MNT_REMOVABLE),
			want:        true,
		},
		{
			name:        "local disk under volumes without removable flag",
			mountPath:   "/Volumes/1234567890",
			mountedFrom: "/dev/disk6s1",
			flags:       uint32(unix.MNT_LOCAL),
			want:        true,
		},
		{
			name:        "network share under volumes",
			mountPath:   "/Volumes/share",
			mountedFrom: "//user@nas.example/share",
			flags:       0,
			want:        false,
		},
		{
			name:        "system data volume",
			mountPath:   "/System/Volumes/Data",
			mountedFrom: "/dev/disk3s1",
			flags:       uint32(unix.MNT_LOCAL),
			want:        false,
		},
		{
			name:        "nested volumes path",
			mountPath:   "/Volumes/CAM/NESTED",
			mountedFrom: "/dev/disk6s1",
			flags:       uint32(unix.MNT_LOCAL),
			want:        false,
		},
		{
			name:        "non-device local mount under volumes",
			mountPath:   "/Volumes/CAM",
			mountedFrom: "map auto_home",
			flags:       uint32(unix.MNT_LOCAL),
			want:        false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := darwinIsRemovableVolumeCandidate(tt.mountPath, tt.mountedFrom, tt.flags)
			if got != tt.want {
				t.Fatalf("got %v, want %v", got, tt.want)
			}
		})
	}
}

// Validates: GMI-066
func TestDarwinVolumeLabelReadsVolumeName(t *testing.T) {
	dir := t.TempDir()
	image := filepath.Join(dir, "volume.dmg")
	mountPath := filepath.Join(dir, "mnt")
	const label = "GMITESTVOL"

	runHdiutil(t, "create", "-size", "2m", "-fs", "HFS+", "-volname", label, image)
	runHdiutil(t, "attach", "-nobrowse", "-noverify", "-mountpoint", mountPath, image)
	t.Cleanup(func() {
		out, err := exec.Command("hdiutil", "detach", "-force", mountPath).CombinedOutput()
		if err != nil {
			t.Errorf("hdiutil detach %s: %v\n%s", mountPath, err, out)
		}
	})

	got, err := darwinVolumeLabel(mountPath)
	if err != nil {
		t.Fatalf("darwinVolumeLabel(%q): %v", mountPath, err)
	}
	if got != label {
		t.Fatalf("darwinVolumeLabel(%q) = %q, want %q (the volume name, not the mount directory)", mountPath, got, label)
	}
}

func TestDarwinVolumeLabelMissingPath(t *testing.T) {
	if _, err := darwinVolumeLabel(filepath.Join(t.TempDir(), "missing")); err == nil {
		t.Fatal("darwinVolumeLabel of a missing path succeeded, want an error")
	}
}

func runHdiutil(t *testing.T, args ...string) {
	t.Helper()
	out, err := exec.Command("hdiutil", args...).CombinedOutput()
	if err != nil {
		t.Fatalf("hdiutil %v: %v\n%s", args, err, out)
	}
}
