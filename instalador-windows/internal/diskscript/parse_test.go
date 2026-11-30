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
	if !facts[0].System || !facts[0].Boot || diskfilter.Listable(facts[0]) {
		t.Fatalf("sistema = %+v", facts[0])
	}
	if !diskfilter.Writable(facts[1]) || facts[1].Number != 2 {
		t.Fatalf("usb = %+v", facts[1])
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
	if len(facts) != 1 || !diskfilter.Listable(facts[0]) || facts[0].Bus != "sd" {
		t.Fatalf("%+v", facts)
	}
}

func TestRejectsGarbage(t *testing.T) {
	if _, err := Parse([]byte("não é json")); err == nil {
		t.Fatal("esperava erro")
	}
}
