package logging

import (
	"bytes"
	"compress/gzip"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// Both raw and gzip archives are recognized when configuration changes.
// A gzip published just before a crash can coexist with its raw source.
// Resolve that state only after verifying the complete archive contents.
func (r *rotator) existingArchive(i int) (string, error) {
	var found string
	for _, p := range []string{r.archive(i), r.archive(i) + ".gz"} {
		if err := privateFile(p); err != nil {
			return "", err
		}
		if _, err := os.Lstat(p); errors.Is(err, os.ErrNotExist) {
			continue
		} else if err != nil {
			return "", err
		}
		if found != "" {
			if err := reconcileArchive(found, p); err != nil {
				return "", err
			}
		}
		found = p
	}
	return found, nil
}

func reconcileArchive(rawPath, compressedPath string) error {
	ambiguous := errors.New("ambiguous log archive slot")
	raw, err := os.Open(rawPath)
	if err != nil {
		return err
	}
	defer raw.Close()
	info, err := raw.Stat()
	if err != nil || info.Size() > maxStreamBytes {
		return ambiguous
	}
	compressed, err := os.Open(compressedPath)
	if err != nil {
		return err
	}
	defer compressed.Close()
	infoCompressed, err := compressed.Stat()
	// The extra space covers gzip container and deflate overhead.
	if err != nil || infoCompressed.Size() > maxStreamBytes+(1<<20) {
		return ambiguous
	}
	reader, err := gzip.NewReader(compressed)
	if err != nil {
		return ambiguous
	}
	defer reader.Close()
	var a, b [4096]byte
	left := info.Size()
	for left > 0 {
		n := min(left, int64(len(a)))
		if _, err := io.ReadFull(raw, a[:n]); err != nil {
			return ambiguous
		}
		if _, err := io.ReadFull(reader, b[:n]); err != nil || !bytes.Equal(a[:n], b[:n]) {
			return ambiguous
		}
		left -= n
	}
	// The final read also checks the gzip trailer and any concatenated members.
	if _, err := io.ReadFull(reader, b[:1]); err != io.EOF {
		return ambiguous
	}
	if err := raw.Close(); err != nil {
		return err
	}
	return os.Remove(rawPath)
}

func (r *rotator) shift() error {
	// Inspect all retained slots before mutation.
	slots := make([]string, 11)
	for i := 1; i <= 10; i++ {
		p, err := r.existingArchive(i)
		if err != nil {
			return err
		}
		slots[i] = p
	}
	// Explicitly configured retention also prunes historical higher slots on
	// rotation. Only registered stream archive names are touched.
	for i := r.backups; i <= 10; i++ {
		if p := slots[i]; p != "" {
			if err := os.Remove(p); err != nil {
				return err
			}
		}
	}
	for i := r.backups - 1; i >= 1; i-- {
		p := slots[i]
		if p == "" {
			continue
		}
		dest := r.archive(i + 1)
		if strings.HasSuffix(p, ".gz") {
			dest += ".gz"
		}
		if err := os.Rename(p, dest); err != nil {
			return err
		}
	}
	return os.Rename(r.path, r.archive(1))
}

// Write a temporary gzip file and publish only after successful close/sync.
// Keep the original archive on error; never compress an arbitrary path.
func compressArchive(path string) error {
	if err := privateFile(path); err != nil {
		return err
	}
	if _, err := os.Lstat(path + ".gz"); !errors.Is(err, os.ErrNotExist) {
		return errors.New("compressed archive destination occupied")
	}
	in, err := os.Open(path)
	if err != nil {
		return err
	}
	out, err := os.CreateTemp(filepath.Dir(path), ".netrix-gzip-")
	if err != nil {
		_ = in.Close()
		return err
	}
	defer os.Remove(out.Name())
	gz := gzip.NewWriter(out)
	_, copyErr := io.Copy(gz, in)
	gzErr := gz.Close()
	inErr := in.Close()
	syncErr := out.Sync()
	closeErr := out.Close()
	if err := errors.Join(copyErr, gzErr, inErr, syncErr, closeErr); err != nil {
		return err
	}
	if err := os.Rename(out.Name(), path+".gz"); err != nil {
		return err
	}
	return os.Remove(path)
}
