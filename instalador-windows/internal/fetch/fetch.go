package fetch

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"

	"github.com/vinicon14/yami-site/instalador-windows/internal/manifest"
	"github.com/vinicon14/yami-site/instalador-windows/internal/verify"
)

type Progress func(done, total int64)

var confirmRE = regexp.MustCompile(`confirm=([0-9A-Za-z_\-]+)`)

func Download(ctx context.Context, plan manifest.Plan, dest string, progress Progress) error {
	f, err := os.Create(dest)
	if err != nil {
		return err
	}
	defer f.Close()
	final := sha256.New()
	var done int64
	client := &http.Client{}
	for i, part := range plan.Parts {
		partHash := sha256.New()
		n, err := downloadPart(ctx, client, part.URL, io.MultiWriter(f, final, partHash), part.Size, 0, func(n int64) {
			if progress != nil {
				progress(done+n, plan.Size)
			}
		})
		if err != nil {
			return fmt.Errorf("parte %d: %w", i+1, err)
		}
		if n != part.Size {
			return fmt.Errorf("parte %d veio com %d bytes, o manifesto diz %d", i+1, n, part.Size)
		}
		if hex.EncodeToString(partHash.Sum(nil)) != part.SHA256 {
			return fmt.Errorf("sha256 da parte %d não confere", i+1)
		}
		done += n
	}
	if err := f.Close(); err != nil {
		return err
	}
	if !verify.Equal(hex.EncodeToString(final.Sum(nil)), plan.SHA256) {
		return fmt.Errorf("sha256 da ISO não confere")
	}
	if done != plan.Size {
		return fmt.Errorf("ISO com %d bytes, o manifesto diz %d", done, plan.Size)
	}
	return nil
}

func downloadPart(ctx context.Context, client *http.Client, rawURL string, w io.Writer, expected int64, attempt int, progress func(int64)) (int64, error) {
	body, hdr, err := open(ctx, client, rawURL)
	if err != nil {
		return 0, err
	}
	defer body.Close()
	peek := make([]byte, 512)
	n, _ := io.ReadFull(body, peek)
	peek = peek[:n]
	if looksHTML(hdr, peek) && expected > 1<<20 && attempt < 2 {
		body.Close()
		next := confirmURL(rawURL, peek)
		if next == "" || next == rawURL {
			return 0, fmt.Errorf("o servidor devolveu uma página em vez do arquivo")
		}
		return downloadPart(ctx, client, next, w, expected, attempt+1, progress)
	}
	written := int64(0)
	if n > 0 {
		if _, err := w.Write(peek); err != nil {
			return 0, err
		}
		written += int64(n)
		if progress != nil {
			progress(written)
		}
	}
	buf := make([]byte, 1<<20)
	for {
		if err := ctx.Err(); err != nil {
			return written, err
		}
		nr, er := body.Read(buf)
		if nr > 0 {
			if _, err := w.Write(buf[:nr]); err != nil {
				return written, err
			}
			written += int64(nr)
			if progress != nil {
				progress(written)
			}
		}
		if er == io.EOF {
			return written, nil
		}
		if er != nil {
			return written, er
		}
	}
}

func open(ctx context.Context, client *http.Client, rawURL string) (io.ReadCloser, http.Header, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, nil, err
	}
	req.Header.Set("User-Agent", "YamiOS-Instalador/1.0")
	res, err := client.Do(req)
	if err != nil {
		return nil, nil, err
	}
	if res.StatusCode != http.StatusOK {
		res.Body.Close()
		return nil, nil, fmt.Errorf("HTTP %d", res.StatusCode)
	}
	return res.Body, res.Header, nil
}

func looksHTML(h http.Header, peek []byte) bool {
	ct := strings.ToLower(h.Get("Content-Type"))
	if strings.Contains(ct, "text/html") || strings.Contains(ct, "application/xhtml") {
		return true
	}
	trim := bytesTrimLeft(peek)
	return len(trim) > 0 && trim[0] == '<'
}

func confirmURL(raw string, html []byte) string {
	u, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	q := u.Query()
	if m := confirmRE.FindSubmatch(html); m != nil {
		q.Set("confirm", string(m[1]))
	} else if strings.Contains(u.Host, "drive.google.com") || strings.Contains(u.Host, "drive.usercontent.google.com") {
		if q.Get("confirm") == "" {
			q.Set("confirm", "t")
		}
	} else {
		return ""
	}
	if u.Host == "drive.google.com" {
		u.Host = "drive.usercontent.google.com"
		u.Path = "/download"
	}
	u.RawQuery = q.Encode()
	return u.String()
}

func bytesTrimLeft(b []byte) []byte {
	i := 0
	for i < len(b) && (b[i] == ' ' || b[i] == '\n' || b[i] == '\r' || b[i] == '\t') {
		i++
	}
	return b[i:]
}
