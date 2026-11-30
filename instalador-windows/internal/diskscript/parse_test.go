package diskscript

import (
	"encoding/binary"
	"testing"
	"unicode/utf16"

	"github.com/vinicon14/yami-site/instalador-windows/internal/diskfilter"
)

func TestParseArrayAndSingle(t *testing.T) {
	raw := []byte(`{"system":[0],"boot":0,"disks":[
	  {"Index":0,"Model":"NVMe","Size":512110190592,"InterfaceType":"SCSI","MediaType":"Fixed hard disk media","PNPDeviceID":"SCSI\\DISK&VEN_NVME"},
	  {"Index":2,"Model":"Cruzer","Size":16022241280,"InterfaceType":"USB","MediaType":"Removable Media","PNPDeviceID":"USB\\VID_0781"}
	]}`)
	list, err := Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	facts := Facts(list)
	if len(facts) != 2 {
		t.Fatal(len(facts))
	}
	if !facts[0].System || !facts[0].Boot || diskfilter.Visible(facts[0], true) {
		t.Fatalf("sistema = %+v", facts[0])
	}
	if diskfilter.Visible(facts[1], false) || !diskfilter.Visible(facts[1], true) || facts[1].Number != 2 {
		t.Fatalf("usb sem BusType do Get-PhysicalDisk = %+v", facts[1])
	}
	one := []byte(`{"system":1,"boot":null,"disks":{"Index":1,"Model":"Portable","Size":1000000000,"InterfaceType":"USB","MediaType":"External hard disk media","PNPDeviceID":"USB\\X"}}`)
	list, err = Parse(one)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || !list[0].System || list[0].Boot {
		t.Fatalf("%+v", list)
	}
}

func TestUTF16BOM(t *testing.T) {
	body := `{"system":[],"boot":[],"disks":{"Index":3,"Model":"SD","Size":8000000000,"InterfaceType":"SCSI","MediaType":"Removable Media","PNPDeviceID":"SD\\CARD"}}`
	u := utf16.Encode([]rune(body))
	buf := []byte{0xFF, 0xFE}
	for _, c := range u {
		buf = binary.LittleEndian.AppendUint16(buf, c)
	}
	list, err := Parse(buf)
	if err != nil {
		t.Fatal(err)
	}
	facts := Facts(list)
	if len(facts) != 1 || diskfilter.IsFlash(facts[0]) || facts[0].Bus != "sd" {
		t.Fatalf("%+v", facts)
	}
}

func TestParseVolumesAndWindowsDisk(t *testing.T) {
	raw := []byte(`{
	  "system":[],"boot":[],"windows":[4],
	  "disks":{"Index":4,"Model":"Elements","SerialNumber":"WD-1","Signature":"gpt:abc","Rotation":"HDD","PhysicalBus":"USB","Size":500000000000,"InterfaceType":"USB","MediaType":"External hard disk media","PNPDeviceID":"USB\\WD"},
	  "volumes":{"Disk":4,"Letter":"E:","Label":"Arquivos","FileSystem":"NTFS","Size":500000000000,"Free":100000000000},
	  "partitions":[{"Disk":4,"Index":0,"Type":"GPT","Size":500000000000,"Boot":false}]
	}`)
	list, err := Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	facts := Facts(list)
	if len(facts) != 1 || !facts[0].WindowsVolume || facts[0].Serial != "WD-1" || facts[0].Signature != "gpt:abc" || facts[0].Rotation != "hdd" {
		t.Fatalf("%+v", facts)
	}
	if diskfilter.Visible(facts[0], true) {
		t.Fatal("disco com volume do Windows não pode aparecer")
	}
	text := diskfilter.DescribeErase(facts[0])
	if !contains(text, "E:") || !contains(text, "Arquivos") {
		t.Fatal(text)
	}
}

func contains(s, part string) bool {
	return len(s) >= len(part) && (s == part || len(part) == 0 || indexOf(s, part) >= 0)
}

func indexOf(s, part string) int {
	for i := 0; i+len(part) <= len(s); i++ {
		if s[i:i+len(part)] == part {
			return i
		}
	}
	return -1
}

func TestRejectsGarbage(t *testing.T) {
	if _, err := Parse([]byte("não é json")); err == nil {
		t.Fatal("esperava erro")
	}
}
