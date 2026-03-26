package storage

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// ExtractArchive unpacks zip, tar, or tar.gz to destDir (creates destDir).
func ExtractArchive(srcPath, destDir string) error {
	if err := os.MkdirAll(destDir, 0755); err != nil {
		return err
	}
	lower := strings.ToLower(srcPath)
	switch {
	case strings.HasSuffix(lower, ".zip"):
		return unzip(srcPath, destDir)
	case strings.HasSuffix(lower, ".tar"):
		return untar(srcPath, destDir)
	case strings.HasSuffix(lower, ".tar.gz") || strings.HasSuffix(lower, ".tgz"):
		// Many browsers/tools save plain .tar with a .tar.gz name (no gzip layer).
		return untarOrTargz(srcPath, destDir)
	default:
		return fmt.Errorf("unsupported archive: %s", srcPath)
	}
}

func unzip(src, dest string) error {
	r, err := zip.OpenReader(src)
	if err != nil {
		return err
	}
	defer r.Close()
	for _, f := range r.File {
		path := filepath.Join(dest, f.Name)
		if f.FileInfo().IsDir() {
			os.MkdirAll(path, f.Mode())
			continue
		}
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			return err
		}
		rc, err := f.Open()
		if err != nil {
			return err
		}
		out, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, f.Mode())
		if err != nil {
			rc.Close()
			return err
		}
		_, err = io.Copy(out, rc)
		out.Close()
		rc.Close()
		if err != nil {
			return err
		}
	}
	return nil
}

func untarOrTargz(src, dest string) error {
	f, err := os.Open(src)
	if err != nil {
		return err
	}
	var head [2]byte
	if _, err := io.ReadFull(f, head[:]); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	if head[0] == 0x1f && head[1] == 0x8b {
		return untargz(src, dest)
	}
	return untar(src, dest)
}

func untar(src, dest string) error {
	f, err := os.Open(src)
	if err != nil {
		return err
	}
	defer f.Close()
	tr := tar.NewReader(f)
	return extractTar(tr, dest)
}

func untargz(src, dest string) error {
	f, err := os.Open(src)
	if err != nil {
		return err
	}
	defer f.Close()
	gz, err := gzip.NewReader(f)
	if err != nil {
		return err
	}
	defer gz.Close()
	tr := tar.NewReader(gz)
	return extractTar(tr, dest)
}

func extractTar(tr *tar.Reader, dest string) error {
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		path := filepath.Join(dest, hdr.Name)
		switch hdr.Typeflag {
		case tar.TypeDir:
			os.MkdirAll(path, os.FileMode(hdr.Mode))
		case tar.TypeReg:
			if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
				return err
			}
			out, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, os.FileMode(hdr.Mode))
			if err != nil {
				return err
			}
			if _, err := io.Copy(out, tr); err != nil {
				out.Close()
				return err
			}
			out.Close()
		}
	}
	return nil
}

// RemoveAll removes a directory tree.
func RemoveAll(path string) error {
	return os.RemoveAll(path)
}

// NormalizeArchivePath renames path to include .zip / .tar.gz when the browser omits an extension.
func NormalizeArchivePath(path string) (string, error) {
	lower := strings.ToLower(path)
	if strings.HasSuffix(lower, ".zip") || strings.HasSuffix(lower, ".tar") ||
		strings.HasSuffix(lower, ".tar.gz") || strings.HasSuffix(lower, ".tgz") {
		return path, nil
	}
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	buf := make([]byte, 4)
	n, _ := f.Read(buf)
	if n >= 2 && buf[0] == 0x1f && buf[1] == 0x8b {
		newPath := path + ".tar.gz"
		return newPath, os.Rename(path, newPath)
	}
	if n >= 4 && buf[0] == 0x50 && buf[1] == 0x4b {
		newPath := path + ".zip"
		return newPath, os.Rename(path, newPath)
	}
	// Plain POSIX tar (ustar magic at offset 257 in first 512-byte block)
	if n >= 512 && string(buf[257:263]) == "ustar\x00" {
		newPath := path + ".tar"
		return newPath, os.Rename(path, newPath)
	}
	return "", fmt.Errorf("not a zip, tar, or tar.gz (expected PK.., gzip, or ustar tar)")
}
