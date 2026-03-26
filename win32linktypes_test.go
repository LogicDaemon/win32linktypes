//go:build windows
// +build windows

package win32linktypes

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func runCmd(t *testing.T, args ...string) {
	cmd := exec.Command("cmd", append([]string{"/c"}, args...)...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("failed to run %v: %v\nOutput: %s", args, err, string(out))
	}
}

func TestGetType(t *testing.T) {
	tmpDir := t.TempDir()

	targetFile := filepath.Join(tmpDir, "target.txt")
	err := os.WriteFile(targetFile, []byte("test"), 0644)
	if err != nil {
		t.Fatalf("failed to create target file: %v", err)
	}

	targetDir := filepath.Join(tmpDir, "target_dir")
	err = os.Mkdir(targetDir, 0755)
	if err != nil {
		t.Fatalf("failed to create target dir: %v", err)
	}

	fileSymlink := filepath.Join(tmpDir, "file_symlink")
	dirSymlink := filepath.Join(tmpDir, "directory_symlink")
	junction := filepath.Join(tmpDir, "junction")
	hardlink := filepath.Join(tmpDir, "hardlink")

	// Create symlinks and junctions using MKLINK
	runCmd(t, "MKLINK", fileSymlink, targetFile)
	defer runCmd(t, "DEL", fileSymlink)

	runCmd(t, "MKLINK", "/D", dirSymlink, targetDir)
	defer runCmd(t, "RMDIR", dirSymlink)

	runCmd(t, "MKLINK", "/J", junction, targetDir)
	defer runCmd(t, "RMDIR", junction)

	runCmd(t, "MKLINK", "/H", hardlink, targetFile)
	defer runCmd(t, "DEL", hardlink)

	tests := []struct {
		name     string
		path     string
		expected Type
	}{
		{"FileSymlink", fileSymlink, TypeFileSymlink},
		{"DirectorySymlink", dirSymlink, TypeDirectorySymlink},
		{"Junction", junction, TypeJunction},
		{"NormalFile", targetFile, TypeNormal},
		{"NormalDirectory", targetDir, TypeNormal},
		{"HardlinkIsNormal", hardlink, TypeNormal}, // Hardlinks are not reparse points
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := GetType(tt.path)
			if err != nil {
				t.Fatalf("GetType(%s) error = %v", tt.path, err)
			}
			if got != tt.expected {
				t.Errorf("GetType(%s) = %v, want %v", tt.path, got, tt.expected)
			}
		})
	}
}
