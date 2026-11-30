package fetch

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/vinicon14/yami-site/instalador-windows/internal/manifest"
)

func TestDownloadPartsAndSingle(t *testing.T) {
	a := []byte("parte-aaa")
	b := []byte("parte-bbb-bbb")
	mux := http.NewServeMux()
	mux.HandleFunc("/a", func(w http.ResponseWriter, r *http.Request) { w.Write(a) })
	mux.HandleFunc("/b", func(w http.ResponseWriter, r *http.Request) { w.Write(b) })
	mux.HandleFunc("/iso", func(w http.ResponseWriter, r *http.Request) { w.Write(append(append([]byte{}, a...), b...)) })
	srv := httptest.NewServer(mux)
	defer srv.Close()

	joined := append(append([]byte{}, a...), b...)
	plan := manifest.Plan{
		SHA256: sha(joined),
		Size:   int64(len(joined)),
		Parts: []manifest.Part{
			{URL: srv.URL + "/a", SHA256: sha(a), Size: int64(len(a))},
			{URL: srv.URL + "/b", SHA256: sha(b), Size: int64(len(b))},
		},
	}
	dest := filepath.Join(t.TempDir(), "iso")
	var last int64
	if err := Download(context.Background(), plan, dest, func(done, total int64) {
		last = done
		if total != plan.Size {
			t.Fatalf("total %d", total)
		}
	}); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(dest)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(joined) || last != plan.Size {
		t.Fatalf("arquivo %q last %d", got, last)
	}

	plan.Single = true
	plan.Parts = []manifest.Part{{URL: srv.URL + "/iso", SHA256: plan.SHA256, Size: plan.Size}}
	dest = filepath.Join(t.TempDir(), "one")
	if err := Download(context.Background(), plan, dest, nil); err != nil {
		t.Fatal(err)
	}
}

func TestDownloadRejectsBadHashAndHTML(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("confirm") == "tok" {
			w.Write([]byte("ISO-OK"))
			return
		}
		w.Header().Set("Content-Type", "text/html")
		w.Write([]byte("<html>confirm=tok&export=download</html>"))
	}))
	defer srv.Close()
	body := []byte("ISO-OK")
	plan := manifest.Plan{
		SHA256: sha(body),
		Size:   int64(len(body)),
		Parts:  []manifest.Part{{URL: srv.URL + "/file", SHA256: sha(body), Size: int64(len(body))}},
	}
	// expected size is small, so HTML is not treated as a Drive warning.
	if err := Download(context.Background(), plan, filepath.Join(t.TempDir(), "x"), nil); err == nil {
		t.Fatal("HTML curto deveria falhar o sha")
	}

	big := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("confirm") == "tok" {
			w.Write([]byte("ISO-OK"))
			return
		}
		w.Header().Set("Content-Type", "text/html")
		w.Write([]byte("<html>confirm=tok</html>"))
	}))
	defer big.Close()
	// O desvio de página só entra para arquivo grande. Aqui o corpo real é
	// curto; o teste cobre o cálculo da URL de confirmação.
	next := confirmURL(big.URL+"/d?id=1", []byte("<a href='?confirm=tok'>"))
	if next == "" || !contains(next, "confirm=tok") {
		t.Fatalf("confirm URL %s", next)
	}
}

func sha(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub || len(sub) == 0 || (func() bool { return stringIndex(s, sub) >= 0 })())
}

func stringIndex(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
