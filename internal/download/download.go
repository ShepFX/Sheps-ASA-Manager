// Package download fetches and unpacks archives.
package download

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

type counter struct {
	r           io.Reader
	done, total int64
	last        int
	fn          func(percent int)
}

func (c *counter) Read(p []byte) (int, error) {
	n, err := c.r.Read(p)
	c.done += int64(n)
	if c.total > 0 && c.fn != nil {
		if pc := int(c.done * 100 / c.total); pc != c.last {
			c.last = pc
			c.fn(pc)
		}
	}
	return n, err
}

// File downloads url to dest. progress may be nil.
func File(ctx context.Context, url, dest string, progress func(int)) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("download %s: %s", url, res.Status)
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	tmp := dest + ".part"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	_, err = io.Copy(f, &counter{r: res.Body, total: res.ContentLength, fn: progress})
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, dest)
}

// Join resolves an archive member inside dir and refuses paths that escape it.
func Join(dir, name string) (string, error) {
	name = filepath.FromSlash(strings.ReplaceAll(name, `\`, "/"))
	if !filepath.IsLocal(name) {
		return "", fmt.Errorf("archive contains an unsafe path: %s", name)
	}
	return filepath.Join(dir, name), nil
}

func write(path string, mode os.FileMode, r io.Reader) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, mode.Perm()|0o600)
	if err != nil {
		return err
	}
	_, err = io.Copy(f, r)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	return err
}

func Untar(archive, dir string) error {
	f, err := os.Open(archive)
	if err != nil {
		return err
	}
	defer f.Close()
	gz, err := gzip.NewReader(f)
	if err != nil {
		return err
	}
	// Links go last, so no file is ever written through one.
	type link struct {
		from, to string
		hard     bool
	}
	var links []link
	tr := tar.NewReader(gz)
	for {
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		path, err := Join(dir, strings.TrimSuffix(h.Name, "/"))
		if err != nil {
			return err
		}
		switch h.Typeflag {
		case tar.TypeDir:
			err = os.MkdirAll(path, 0o755)
		case tar.TypeReg:
			err = write(path, os.FileMode(h.Mode), tr)
		case tar.TypeSymlink:
			links = append(links, link{path, h.Linkname, false})
		case tar.TypeLink:
			target, jerr := Join(dir, h.Linkname)
			if jerr != nil {
				return jerr
			}
			links = append(links, link{path, target, true})
		}
		if err != nil {
			return err
		}
	}
	for _, l := range links {
		if err := os.MkdirAll(filepath.Dir(l.from), 0o755); err != nil {
			return err
		}
		os.Remove(l.from)
		var err error
		if l.hard {
			err = os.Link(l.to, l.from)
		} else {
			err = os.Symlink(l.to, l.from)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func Unzip(archive, dir string) error {
	z, err := zip.OpenReader(archive)
	if err != nil {
		return err
	}
	defer z.Close()
	for _, e := range z.File {
		path, err := Join(dir, strings.TrimSuffix(e.Name, "/"))
		if err != nil {
			return err
		}
		if e.FileInfo().IsDir() {
			if err := os.MkdirAll(path, 0o755); err != nil {
				return err
			}
			continue
		}
		r, err := e.Open()
		if err != nil {
			return err
		}
		err = write(path, 0o644, r)
		r.Close()
		if err != nil {
			return err
		}
	}
	return nil
}
