// Manifesto público de https://yami-site-pi.vercel.app/api/yamios/latest.
package manifest

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strings"

	"github.com/vinicon14/yami-site/instalador-windows/internal/verify"
)

type Part struct {
	URL    string
	SHA256 string
	Size   int64
}

type Plan struct {
	Version  string
	FileName string
	SHA256   string
	Size     int64
	Parts    []Part
	Single   bool
}

type rawPart struct {
	URL    string `json:"url"`
	SHA256 string `json:"sha256"`
	Size   int64  `json:"tamanho"`
}

type rawManifest struct {
	Version string `json:"versao"`
	ISO     struct {
		URLUnica *string   `json:"urlUnica"`
		FileName string    `json:"arquivoUnico"`
		SHA256   string    `json:"sha256"`
		Size     int64     `json:"tamanho"`
		Parts    []rawPart `json:"partes"`
	} `json:"iso"`
}

func Parse(data []byte) (Plan, error) {
	var raw rawManifest
	if err := json.Unmarshal(data, &raw); err != nil {
		return Plan{}, fmt.Errorf("manifesto inválido: %w", err)
	}
	plan := Plan{
		Version:  strings.TrimSpace(raw.Version),
		FileName: strings.TrimSpace(raw.ISO.FileName),
		Size:     raw.ISO.Size,
	}
	if plan.FileName == "" {
		plan.FileName = "yami-os-amd64.iso"
	}
	if raw.ISO.SHA256 != "" {
		sum, err := verify.Normalize(raw.ISO.SHA256)
		if err != nil {
			return Plan{}, fmt.Errorf("sha256 da ISO: %w", err)
		}
		plan.SHA256 = sum
	}
	if plan.SHA256 == "" {
		return Plan{}, fmt.Errorf("o manifesto não traz o sha256 da ISO")
	}
	if single := strings.TrimSpace(ptr(raw.ISO.URLUnica)); single != "" {
		if err := requireHTTPS(single); err != nil {
			return Plan{}, fmt.Errorf("urlUnica: %w", err)
		}
		if plan.Size <= 0 {
			return Plan{}, fmt.Errorf("tamanho da ISO ausente")
		}
		plan.Single = true
		plan.Parts = []Part{{URL: single, SHA256: plan.SHA256, Size: plan.Size}}
		return plan, nil
	}
	if len(raw.ISO.Parts) == 0 {
		return Plan{}, fmt.Errorf("o manifesto não traz urlUnica nem partes")
	}
	var sum int64
	for i, part := range raw.ISO.Parts {
		if err := requireHTTPS(part.URL); err != nil {
			return Plan{}, fmt.Errorf("parte %d: %w", i+1, err)
		}
		sha, err := verify.Normalize(part.SHA256)
		if err != nil {
			return Plan{}, fmt.Errorf("parte %d: %w", i+1, err)
		}
		if part.Size <= 0 {
			return Plan{}, fmt.Errorf("parte %d sem tamanho", i+1)
		}
		plan.Parts = append(plan.Parts, Part{URL: part.URL, SHA256: sha, Size: part.Size})
		sum += part.Size
	}
	if plan.Size > 0 && sum != plan.Size {
		return Plan{}, fmt.Errorf("soma das partes (%d) diferente do tamanho da ISO (%d)", sum, plan.Size)
	}
	if plan.Size == 0 {
		plan.Size = sum
	}
	return plan, nil
}

func ptr(v *string) string {
	if v == nil {
		return ""
	}
	return *v
}

func requireHTTPS(raw string) error {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Host == "" || u.Scheme != "https" || u.User != nil {
		return fmt.Errorf("URL https obrigatória")
	}
	return nil
}
