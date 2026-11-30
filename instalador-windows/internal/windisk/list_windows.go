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
$ErrorActionPreference = 'Continue'
[Console]::OutputEncoding = [System.Text.Encoding]::UTF8
$system = New-Object System.Collections.Generic.List[int]
$boot = New-Object System.Collections.Generic.List[int]
$windows = New-Object System.Collections.Generic.List[int]
function Add-Disk([System.Collections.Generic.List[int]]$list, $n) {
  if ($null -ne $n) { [void]$list.Add([int]$n) }
}
function Disk-OfLetter($letter) {
  $idx = @()
  if (-not $letter) { return $idx }
  $ld = Get-CimInstance Win32_LogicalDisk -Filter ("DeviceID='" + $letter + "'") -ErrorAction SilentlyContinue
  if (-not $ld) { return $idx }
  foreach ($p in @(Get-CimAssociatedInstance -InputObject $ld -Association Win32_LogicalDiskToPartition -ErrorAction SilentlyContinue)) {
    foreach ($d in @(Get-CimAssociatedInstance -InputObject $p -ResultClassName Win32_DiskDrive -ErrorAction SilentlyContinue)) {
      $idx += [int]$d.Index
    }
  }
  return $idx
}
Get-CimInstance Win32_DiskPartition -ErrorAction SilentlyContinue | ForEach-Object {
  if ($_.BootPartition) { Add-Disk $boot $_.DiskIndex }
}
if ($env:SystemDrive) {
  foreach ($n in @(Disk-OfLetter $env:SystemDrive)) { Add-Disk $system $n; Add-Disk $windows $n }
}
Get-CimInstance Win32_LogicalDisk -ErrorAction SilentlyContinue | ForEach-Object {
  $letter = $_.DeviceID
  $hit = $false
  try {
    if ($letter -and ((Test-Path ($letter + '\Windows\System32')) -or (Test-Path ($letter + '\pagefile.sys')))) { $hit = $true }
  } catch {}
  if ($hit) { foreach ($n in @(Disk-OfLetter $letter)) { Add-Disk $windows $n } }
}
Get-CimInstance Win32_PageFileUsage -ErrorAction SilentlyContinue | ForEach-Object {
  if ($_.Name -and $_.Name.Length -ge 2) {
    foreach ($n in @(Disk-OfLetter $_.Name.Substring(0, 2))) { Add-Disk $windows $n }
  }
}
$volumes = @()
Get-CimInstance Win32_LogicalDisk -ErrorAction SilentlyContinue | ForEach-Object {
  $ld = $_
  foreach ($p in @(Get-CimAssociatedInstance -InputObject $ld -Association Win32_LogicalDiskToPartition -ErrorAction SilentlyContinue)) {
    foreach ($d in @(Get-CimAssociatedInstance -InputObject $p -ResultClassName Win32_DiskDrive -ErrorAction SilentlyContinue)) {
      $volumes += [pscustomobject]@{ Disk = [int]$d.Index; Letter = $ld.DeviceID; Label = $ld.VolumeName; FileSystem = $ld.FileSystem; Size = $ld.Size; Free = $ld.FreeSpace }
    }
  }
}
$partitions = @()
Get-CimInstance Win32_DiskPartition -ErrorAction SilentlyContinue | ForEach-Object {
  $partitions += [pscustomobject]@{ Disk = [int]$_.DiskIndex; Index = [int]$_.Index; Type = $_.Type; Size = $_.Size; Boot = [bool]$_.BootPartition }
}
$sigOf = @{}
Get-Disk -ErrorAction SilentlyContinue | ForEach-Object {
  $sig = ''
  try {
    if ([string]$_.PartitionStyle -eq 'GPT' -and $_.Guid) { $sig = 'gpt:' + $_.Guid.ToString().ToLower() }
    elseif ([string]$_.PartitionStyle -eq 'MBR') { $sig = 'mbr:' + ('{0:x8}' -f [uint32]$_.Signature) }
  } catch {}
  $sigOf[[int]$_.Number] = $sig
}
$kindBySerial = @{}
$kindBySize = @{}
Get-PhysicalDisk -ErrorAction SilentlyContinue | ForEach-Object {
  $mt = [string]$_.MediaType
  if ($mt -ne 'HDD' -and $mt -ne 'SSD') { return }
  $sn = ([string]$_.SerialNumber).Trim().ToUpper()
  if ($sn) { $kindBySerial[$sn] = $mt.ToLower() }
  if ($_.Size) { $kindBySize[[string]([uint64]$_.Size)] = $mt.ToLower() }
}
$disks = @()
Get-CimInstance Win32_DiskDrive -ErrorAction SilentlyContinue | ForEach-Object {
  $sn = ([string]$_.SerialNumber).Trim().ToUpper()
  $rot = ''
  if ($sn -and $kindBySerial.ContainsKey($sn)) { $rot = $kindBySerial[$sn] }
  elseif ($_.Size -and $kindBySize.ContainsKey([string]([uint64]$_.Size))) { $rot = $kindBySize[[string]([uint64]$_.Size)] }
  $sig = ''
  if ($sigOf.ContainsKey([int]$_.Index)) { $sig = [string]$sigOf[[int]$_.Index] }
  $disks += [pscustomobject]@{ Index = $_.Index; Model = $_.Model; SerialNumber = $_.SerialNumber; Size = $_.Size; InterfaceType = $_.InterfaceType; MediaType = $_.MediaType; PNPDeviceID = $_.PNPDeviceID; Rotation = $rot; Signature = $sig }
}
@{ system = @($system | Select-Object -Unique); boot = @($boot | Select-Object -Unique); windows = @($windows | Select-Object -Unique); disks = $disks; volumes = @($volumes); partitions = @($partitions) } | ConvertTo-Json -Compress -Depth 5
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

// Recheck confere de novo o disco escolhido antes de qualquer gravação.
func Recheck(sel diskfilter.Selection) (diskfilter.Facts, error) {
	list, err := List()
	if err != nil {
		return diskfilter.Facts{}, err
	}
	for _, f := range list {
		if f.Number != sel.Number {
			continue
		}
		if err := diskfilter.AllowWrite(f, sel, 0); err != nil {
			return diskfilter.Facts{}, err
		}
		return f, nil
	}
	return diskfilter.Facts{}, fmt.Errorf("o disco %d não está mais conectado. Nada foi apagado", sel.Number)
}
