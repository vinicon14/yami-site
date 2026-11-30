//go:build windows

package windisk

import (
	"errors"
	"fmt"
	"os/exec"

	"github.com/vinicon14/yami-site/instalador-windows/internal/diskfilter"
	"github.com/vinicon14/yami-site/instalador-windows/internal/diskscript"
)

// script lista discos e marca o disco do Windows sem pedir administrador.
// A interface WMI/CIM abre para o usuário normal; a gravação em \\.\PhysicalDriveN não.
const script = `
$ErrorActionPreference = 'Stop'
[Console]::OutputEncoding = [System.Text.Encoding]::UTF8
$system = New-Object System.Collections.Generic.List[int]
$boot = New-Object System.Collections.Generic.List[int]
Get-CimInstance Win32_DiskPartition | ForEach-Object {
  if ($_.BootPartition) { [void]$boot.Add([int]$_.DiskIndex) }
}
$drive = $env:SystemDrive
if ($drive) {
  $ld = Get-CimInstance Win32_LogicalDisk -Filter ("DeviceID='" + $drive + "'")
  if ($ld) {
    foreach ($p in @(Get-CimAssociatedInstance -InputObject $ld -Association Win32_LogicalDiskToPartition)) {
      foreach ($d in @(Get-CimAssociatedInstance -InputObject $p -ResultClassName Win32_DiskDrive)) {
        [void]$system.Add([int]$d.Index)
      }
    }
  }
}
$disks = @(Get-CimInstance Win32_DiskDrive | Select-Object Index, Model, Size, InterfaceType, MediaType, PNPDeviceID)
@{ system = @($system | Select-Object -Unique); boot = @($boot | Select-Object -Unique); disks = $disks } | ConvertTo-Json -Compress -Depth 4
`

func List() ([]diskfilter.Facts, error) {
	cmd := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-Command", script)
	out, err := cmd.Output()
	if err != nil {
		detail := err.Error()
		var exit *exec.ExitError
		if errors.As(err, &exit) && len(exit.Stderr) > 0 {
			detail = string(exit.Stderr)
		}
		return nil, fmt.Errorf("não consegui listar os discos: %s", detail)
	}
	raw, err := diskscript.Parse(out)
	if err != nil {
		return nil, fmt.Errorf("não consegui ler a lista de discos: %w", err)
	}
	return diskscript.Facts(raw), nil
}

func FindWritable(number int, model string) (diskfilter.Facts, error) {
	list, err := List()
	if err != nil {
		return diskfilter.Facts{}, err
	}
	for _, f := range list {
		if f.Number != number {
			continue
		}
		if model != "" && !sameModel(f.Model, model) {
			return diskfilter.Facts{}, fmt.Errorf("o disco %d mudou de modelo (%s). Atualize a lista e escolha de novo", number, f.Model)
		}
		if !diskfilter.Writable(f) {
			return diskfilter.Facts{}, fmt.Errorf("o disco %d é o disco do Windows ou não é um pendrive. Nada foi gravado", number)
		}
		return f, nil
	}
	return diskfilter.Facts{}, fmt.Errorf("o disco %d não está mais conectado", number)
}

func sameModel(a, b string) bool {
	return trim(a) == trim(b)
}

func trim(s string) string {
	out := make([]byte, 0, len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == ' ' || c == '\t' {
			continue
		}
		if c >= 'A' && c <= 'Z' {
			c += 'a' - 'A'
		}
		out = append(out, c)
	}
	return string(out)
}
