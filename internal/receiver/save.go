package receiver

import (
	"archive/tar"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// extract writes the files and folders of a tar stream under dir. It
// takes only plain files and folders whose names stay inside dir: links,
// devices, absolute names and ".." are refused, and it writes through an
// os.Root of dir, so nothing lands outside it.
func extract(r io.Reader, dir string) error {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer root.Close()
	tr := tar.NewReader(r)
	for {
		h, err := tr.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		name, ok := localName(h.Name)
		if !ok {
			return fmt.Errorf("receiver: refused name %q", h.Name)
		}
		switch h.Typeflag {
		case tar.TypeDir:
			if err := root.MkdirAll(name, 0o755); err != nil {
				return err
			}
		case tar.TypeReg:
			if d := filepath.Dir(name); d != "." {
				if err := root.MkdirAll(d, 0o755); err != nil {
					return err
				}
			}
			// Only the owner's bits of its mode carry over, and they can
			// always read and write it.
			perm := os.FileMode(h.Mode)&0o755 | 0o600
			f, err := root.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, perm)
			if err != nil {
				return err
			}
			_, err = io.Copy(f, tr)
			if cerr := f.Close(); err == nil {
				err = cerr
			}
			if err != nil {
				return err
			}
		default:
			// Links and special files are not sent.
			return fmt.Errorf("receiver: refused %q: not a file or folder", h.Name)
		}
	}
}

// localName is a tar name as a path inside the folder, if it is one.
func localName(name string) (string, bool) {
	if name == "" || strings.ContainsRune(name, 0) || strings.HasPrefix(name, "/") {
		return "", false
	}
	clean := path.Clean(name)
	local := filepath.FromSlash(clean)
	if clean == "." || !filepath.IsLocal(local) {
		return "", false
	}
	return local, true
}

// receiveInto extracts a tar stream into dest, where its files and
// folders appear whole once all of it has come: until then they are in a
// hidden folder in dest, which a failed transfer leaves nothing of. A
// name dest has already gets " (2)" and on. It returns the paths saved.
func receiveInto(r io.Reader, dest string) ([]string, error) {
	if err := os.MkdirAll(dest, 0o755); err != nil {
		return nil, err
	}
	tmp, err := os.MkdirTemp(dest, ".voiddrop-partial-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmp)
	if err := extract(r, tmp); err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(tmp)
	if err != nil {
		return nil, err
	}
	if len(entries) == 0 {
		return nil, errors.New("receiver: nothing was sent")
	}
	var saved []string
	for _, e := range entries {
		to, err := moveFree(filepath.Join(tmp, e.Name()), dest, e.Name())
		if err != nil {
			return saved, err
		}
		saved = append(saved, to)
	}
	return saved, nil
}

// moveFree moves from into dir under name, or the first of "name (2)",
// "name (3)"… that dir doesn't have. It never replaces anything.
func moveFree(from, dir, name string) (string, error) {
	ext := filepath.Ext(name)
	if info, err := os.Lstat(from); err == nil && info.IsDir() {
		ext = ""
	}
	base := strings.TrimSuffix(name, ext)
	for i := 1; i < 10000; i++ {
		n := name
		if i > 1 {
			n = fmt.Sprintf("%s (%d)%s", base, i, ext)
		}
		to := filepath.Join(dir, n)
		// A hard link claims the name only if it is free; a folder can't
		// be linked, so it is checked, then renamed.
		if info, err := os.Lstat(from); err == nil && !info.IsDir() {
			if err := os.Link(from, to); err == nil {
				return to, os.Remove(from)
			} else if errors.Is(err, os.ErrExist) {
				continue
			}
		}
		if _, err := os.Lstat(to); err == nil {
			continue
		} else if !errors.Is(err, os.ErrNotExist) {
			return "", err
		}
		if err := os.Rename(from, to); err != nil {
			return "", err
		}
		return to, nil
	}
	return "", fmt.Errorf("receiver: no free name for %q in %s", name, dir)
}

// saveBytes saves data as a file named name in dest, under a free name.
func saveBytes(data []byte, dest, name string) (string, error) {
	if err := os.MkdirAll(dest, 0o755); err != nil {
		return "", err
	}
	tmp, err := os.CreateTemp(dest, ".voiddrop-partial-")
	if err != nil {
		return "", err
	}
	defer os.Remove(tmp.Name())
	tmp.Chmod(0o644)
	_, err = tmp.Write(data)
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return "", err
	}
	return moveFree(tmp.Name(), dest, name)
}
