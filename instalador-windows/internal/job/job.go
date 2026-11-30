package job

import (
	"encoding/json"
	"os"
	"path/filepath"
)

const (
	PhaseDownload       = "download"
	PhaseVerifyDownload = "verify-download"
	PhaseWrite          = "write"
	PhaseVerifyWrite    = "verify-write"
	PhasePartition      = "partition"
	PhaseDone           = "done"
	PhaseError          = "error"
)

type File struct {
	IsoPath        string `json:"isoPath"`
	SHA256         string `json:"sha256"`
	Size           int64  `json:"size"`
	DiskNumber     int    `json:"diskNumber"`
	Model          string `json:"model"`
	Serial         string `json:"serial"`
	DiskBytes      uint64 `json:"diskBytes"`
	ExtraConfirmed bool   `json:"extraConfirmed"`
	StatusPath     string `json:"statusPath"`
}

type Status struct {
	Phase   string `json:"phase"`
	Done    int64  `json:"done"`
	Total   int64  `json:"total"`
	Percent int    `json:"percent"`
	Message string `json:"message"`
}

func Write(path string, v any) error {
	body, err := json.Marshal(v)
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, body, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func ReadFile(path string, v any) error {
	body, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(body, v)
}

func ReadStatus(path string) (Status, error) {
	var st Status
	err := ReadFile(path, &st)
	return st, err
}

func Dir() string {
	return filepath.Join(os.TempDir(), "yami-os-instalador")
}
