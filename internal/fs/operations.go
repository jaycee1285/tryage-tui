package fs

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"syscall"
)

// Copy copies a file or directory to the destination
func Copy(src, dst string) error {
	info, err := os.Stat(src)
	if err != nil {
		return err
	}

	if info.IsDir() {
		return copyDir(src, dst)
	}
	return copyFile(src, dst)
}

// CopyOverwrite copies with overwrite, removing destination first if it exists
func CopyOverwrite(src, dst string) error {
	if Exists(dst) {
		if err := os.RemoveAll(dst); err != nil {
			return err
		}
	}
	return Copy(src, dst)
}

// Move moves a file or directory to the destination
func Move(src, dst string) error {
	// Try rename first (fast path for same filesystem)
	err := os.Rename(src, dst)
	if err == nil {
		return nil
	}

	// Check if it's a cross-device error
	linkErr, ok := err.(*os.LinkError)
	if !ok {
		return err
	}

	errno, ok := linkErr.Err.(syscall.Errno)
	if !ok || errno != syscall.EXDEV {
		return err
	}

	// Cross-device: copy then delete
	if err := Copy(src, dst); err != nil {
		return err
	}

	return os.RemoveAll(src)
}

// MoveOverwrite moves with overwrite, removing destination first if it exists
func MoveOverwrite(src, dst string) error {
	if Exists(dst) {
		if err := os.RemoveAll(dst); err != nil {
			return err
		}
	}
	return Move(src, dst)
}

func copyFile(src, dst string) error {
	srcFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer srcFile.Close()

	srcInfo, err := srcFile.Stat()
	if err != nil {
		return err
	}

	// Ensure parent directory exists
	if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
		return err
	}

	dstFile, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_EXCL, srcInfo.Mode())
	if err != nil {
		return err
	}
	defer dstFile.Close()

	_, err = io.Copy(dstFile, srcFile)
	return err
}

func copyDir(src, dst string) error {
	srcInfo, err := os.Stat(src)
	if err != nil {
		return err
	}

	if err := os.MkdirAll(dst, srcInfo.Mode()); err != nil {
		return err
	}

	entries, err := os.ReadDir(src)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		srcPath := filepath.Join(src, entry.Name())
		dstPath := filepath.Join(dst, entry.Name())

		if entry.IsDir() {
			if err := copyDir(srcPath, dstPath); err != nil {
				return err
			}
		} else {
			if err := copyFile(srcPath, dstPath); err != nil {
				return err
			}
		}
	}

	return nil
}

// GenerateUniqueName generates a unique filename by adding a suffix
func GenerateUniqueName(path string) string {
	if !Exists(path) {
		return path
	}

	dir := filepath.Dir(path)
	base := filepath.Base(path)
	ext := filepath.Ext(base)
	name := base[:len(base)-len(ext)]

	for i := 1; i < 1000; i++ {
		newName := fmt.Sprintf("%s_%d%s", name, i, ext)
		newPath := filepath.Join(dir, newName)
		if !Exists(newPath) {
			return newPath
		}
	}

	// Fallback
	return path + "_copy"
}
