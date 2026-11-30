package manifest

import "testing"

func TestSingleFileWins(t *testing.T) {
	raw := []byte(`{
	  "versao": "2.0.1",
	  "iso": {
	    "urlUnica": "https://drive.google.com/uc?id=abc",
	    "arquivoUnico": "yami-os-2.0.0.iso",
	    "sha256": "A61FD940D9A2B5944AFEDC9E72717221CA1A129D3BD3AB14F920FDE51CAD6913",
	    "tamanho": 100,
	    "partes": [
	      {"url": "https://github.com/vinicon14/yamios-releases/releases/download/v2.0.1/a", "sha256": "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb", "tamanho": 40}
	    ]
	  }
	}`)
	plan, err := Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	if !plan.Single || len(plan.Parts) != 1 {
		t.Fatalf("plano = %+v", plan)
	}
	if plan.Parts[0].URL != "https://drive.google.com/uc?id=abc" {
		t.Fatal(plan.Parts[0].URL)
	}
	if plan.SHA256 != "a61fd940d9a2b5944afedc9e72717221ca1a129d3bd3ab14f920fde51cad6913" {
		t.Fatal(plan.SHA256)
	}
	if plan.FileName != "yami-os-2.0.0.iso" || plan.Version != "2.0.1" || plan.Size != 100 {
		t.Fatalf("plano = %+v", plan)
	}
}

func TestPartsWhenSingleMissing(t *testing.T) {
	raw := []byte(`{
	  "iso": {
	    "urlUnica": null,
	    "sha256": "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
	    "tamanho": 30,
	    "partes": [
	      {"url": "https://github.com/vinicon14/yamios-releases/releases/download/v2.0.1/p1", "sha256": "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb", "tamanho": 10},
	      {"url": "https://github.com/vinicon14/yamios-releases/releases/download/v2.0.1/p2", "sha256": "cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc", "tamanho": 20}
	    ]
	  }
	}`)
	plan, err := Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	if plan.Single || len(plan.Parts) != 2 || plan.Size != 30 {
		t.Fatalf("plano = %+v", plan)
	}
	if plan.FileName != "yami-os-amd64.iso" {
		t.Fatal(plan.FileName)
	}
}

func TestRejectsBadManifest(t *testing.T) {
	cases := []string{
		`{`,
		`{"iso": {"sha256": "aa", "urlUnica": "https://example.com/a", "tamanho": 1}}`,
		`{"iso": {"sha256": "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", "urlUnica": "http://example.com/a", "tamanho": 1}}`,
		`{"iso": {"sha256": "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", "urlUnica": "", "tamanho": 30, "partes": [
		  {"url": "https://example.com/a", "sha256": "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb", "tamanho": 10}
		]}}`,
		`{"iso": {"sha256": "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"}}`,
		`{"iso": {"sha256": "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", "urlUnica": "https://user:pw@example.com/a", "tamanho": 1}}`,
	}
	for _, raw := range cases {
		if _, err := Parse([]byte(raw)); err == nil {
			t.Fatalf("deveria falhar: %s", raw)
		}
	}
}
