// Sistema de arquivos ext4 mínimo, sem journal, gerado em Go.
//
// O Windows não tem mkfs.ext4. Em vez de embutir um binário do e2fsprogs ou uma
// imagem pronta de tamanho fixo, o instalador monta o superbloco, os grupos, os
// bitmaps e os inodes. O rótulo é "persistence" e o arquivo /persistence.conf
// contém a linha "/ union", que é o que o live-boot do YAMI OS procura.
//
// O sistema de arquivos ocupa a partição inteira, arredondada para baixo em
// blocos de 4 KiB. Se o último grupo não couber a própria tabela, ele fica de
// fora (resto menor que um grupo, na prática algumas dezenas de KiB). Não há
// journal nem metadata_csum: um desligamento no meio de uma escrita na
// persistência pode pedir fsck; a ISO em si não depende disso.
package ext4

import (
	"crypto/rand"
	"encoding/binary"
	"fmt"
	"io"
	"time"
)

const (
	BlockSize        = 4096
	blocksPerGroup   = 32768
	inodesPerGroup   = 128
	inodeSize        = 256
	inodeTableBlocks = inodesPerGroup * inodeSize / BlockSize
	MinBytes         = 8 << 20
	Label            = "persistence"
	Conf             = "/ union\n"
)

type FS struct {
	blocks   int64
	groups   int
	unixTime uint32
	uuid     [16]byte
	hashSeed [16]byte
}

func New(sizeBytes int64) (*FS, error) {
	blocks, err := fitBlocks(sizeBytes)
	if err != nil {
		return nil, err
	}
	fs := &FS{blocks: blocks, unixTime: uint32(time.Now().Unix())}
	fs.groups = int((blocks + blocksPerGroup - 1) / blocksPerGroup)
	if _, err := rand.Read(fs.uuid[:]); err != nil {
		return nil, err
	}
	if _, err := rand.Read(fs.hashSeed[:]); err != nil {
		return nil, err
	}
	if !layoutOK(blocks) {
		return nil, fmt.Errorf("layout ext4 inconsistente")
	}
	return fs, nil
}

func (fs *FS) SizeBytes() int64 { return fs.blocks * BlockSize }
func (fs *FS) Blocks() int64    { return fs.blocks }

type sectionWriter interface {
	WriteAt(p []byte, off int64) (int, error)
}

// WriteAt grava só os blocos de metadados e os três blocos de dados
// (raiz, lost+found e persistence.conf). O restante pode ficar como está:
// os bitmaps marcam esses blocos como livres.
func (fs *FS) WriteAt(w sectionWriter) error {
	return fs.write(w, nil)
}

func (fs *FS) WriteAtProgress(w sectionWriter, progress func(done, total int)) error {
	return fs.write(w, progress)
}

func (fs *FS) write(w sectionWriter, progress func(done, total int)) error {
	indexes := fs.blockIndexes()
	for n, idx := range indexes {
		blk := fs.block(idx)
		if _, err := w.WriteAt(blk, idx*BlockSize); err != nil {
			return err
		}
		if progress != nil {
			progress(n+1, len(indexes))
		}
	}
	return nil
}

func (fs *FS) blockIndexes() []int64 {
	var indexes []int64
	for g := 0; g < fs.groups; g++ {
		m := fs.meta(g)
		if m.super >= 0 {
			indexes = append(indexes, m.super)
			for i := int64(0); i < int64(fs.gdtBlocks()); i++ {
				indexes = append(indexes, m.gdt+i)
			}
		}
		indexes = append(indexes, m.blockBitmap, m.inodeBitmap)
		for i := int64(0); i < inodeTableBlocks; i++ {
			indexes = append(indexes, m.inodeTable+i)
		}
		if g == 0 {
			indexes = append(indexes, m.data, m.data+1, m.data+2)
		}
	}
	return indexes
}

func fitBlocks(sizeBytes int64) (int64, error) {
	if sizeBytes < MinBytes {
		return 0, fmt.Errorf("espaço livre menor que %d MiB", MinBytes>>20)
	}
	blocks := sizeBytes / BlockSize
	if blocks > 0xFFFFFFFF {
		blocks = 0xFFFFFFFF
	}
	for blocks*BlockSize >= MinBytes {
		if layoutOK(blocks) {
			return blocks, nil
		}
		groups := int((blocks + blocksPerGroup - 1) / blocksPerGroup)
		if groups <= 1 {
			break
		}
		blocks = int64(groups-1) * blocksPerGroup
	}
	return 0, fmt.Errorf("espaço insuficiente para o ext4 de persistência")
}

func layoutOK(blocks int64) bool {
	if blocks < 1 {
		return false
	}
	groups := int((blocks + blocksPerGroup - 1) / blocksPerGroup)
	gdt := int64(gdtBlockCount(groups))
	for g := 0; g < groups; g++ {
		count := blocksIn(blocks, g)
		off := int64(0)
		if sparseSuper(g) {
			off = 1 + gdt
		}
		need := off + 2 + inodeTableBlocks
		if g == 0 {
			need += 3
		}
		if count < need {
			return false
		}
	}
	return true
}

func blocksIn(total int64, group int) int64 {
	start := int64(group) * blocksPerGroup
	remain := total - start
	if remain > blocksPerGroup {
		return blocksPerGroup
	}
	return remain
}

func gdtBlockCount(groups int) int {
	n := groups * 32
	b := n / BlockSize
	if n%BlockSize != 0 {
		b++
	}
	if b < 1 {
		b = 1
	}
	return b
}

func sparseSuper(group int) bool {
	if group <= 1 {
		return true
	}
	for _, base := range []int{3, 5, 7} {
		n := base
		for n < group {
			n *= base
		}
		if n == group {
			return true
		}
	}
	return false
}

type groupMeta struct {
	super       int64
	gdt         int64
	blockBitmap int64
	inodeBitmap int64
	inodeTable  int64
	data        int64
}

func (fs *FS) gdtBlocks() int { return gdtBlockCount(fs.groups) }

func (fs *FS) meta(g int) groupMeta {
	base := int64(g) * blocksPerGroup
	off := int64(0)
	super := int64(-1)
	gdt := int64(-1)
	if sparseSuper(g) {
		super = base
		gdt = base + 1
		off = 1 + int64(fs.gdtBlocks())
	}
	bb := base + off
	ib := bb + 1
	it := ib + 1
	return groupMeta{super: super, gdt: gdt, blockBitmap: bb, inodeBitmap: ib, inodeTable: it, data: it + inodeTableBlocks}
}

func (fs *FS) block(index int64) []byte {
	g := int(index / blocksPerGroup)
	m := fs.meta(g)
	switch {
	case m.super >= 0 && index == m.super:
		return fs.superBlock(g)
	case m.gdt >= 0 && index >= m.gdt && index < m.gdt+int64(fs.gdtBlocks()):
		return fs.gdtBlock(int(index - m.gdt))
	case index == m.blockBitmap:
		return fs.blockBitmap(g)
	case index == m.inodeBitmap:
		return fs.inodeBitmap(g)
	case index >= m.inodeTable && index < m.inodeTable+inodeTableBlocks:
		return fs.inodeTableBlock(g, int(index-m.inodeTable))
	case g == 0 && index == m.data:
		return rootDir()
	case g == 0 && index == m.data+1:
		return lostFoundDir()
	case g == 0 && index == m.data+2:
		blk := make([]byte, BlockSize)
		copy(blk, Conf)
		return blk
	default:
		return make([]byte, BlockSize)
	}
}

func (fs *FS) superBlock(group int) []byte {
	blk := make([]byte, BlockSize)
	sb := fs.superBytes(group)
	if group == 0 {
		copy(blk[1024:], sb)
	} else {
		copy(blk, sb)
	}
	return blk
}

func (fs *FS) superBytes(group int) []byte {
	sb := make([]byte, 1024)
	put32(sb, 0x00, uint32(inodesPerGroup*fs.groups))
	put32(sb, 0x04, uint32(fs.blocks))
	put32(sb, 0x0C, uint32(fs.freeBlocks()))
	put32(sb, 0x10, uint32(fs.freeInodes()))
	put32(sb, 0x18, 2)
	put32(sb, 0x1C, 2)
	put32(sb, 0x20, blocksPerGroup)
	put32(sb, 0x24, blocksPerGroup)
	put32(sb, 0x28, inodesPerGroup)
	put32(sb, 0x2C, fs.unixTime)
	put32(sb, 0x30, fs.unixTime)
	put16(sb, 0x36, 0xFFFF)
	put16(sb, 0x38, 0xEF53)
	put16(sb, 0x3A, 1)
	put16(sb, 0x3C, 1)
	put32(sb, 0x40, fs.unixTime)
	put32(sb, 0x4C, 1)
	put32(sb, 0x54, 11)
	put16(sb, 0x58, inodeSize)
	put16(sb, 0x5A, uint16(group))
	put32(sb, 0x5C, 0x8)
	put32(sb, 0x60, 0x42)
	put32(sb, 0x64, 0x63)
	copy(sb[0x68:0x78], fs.uuid[:])
	copy(sb[0x78:0x88], Label)
	copy(sb[0xEC:0xFC], fs.hashSeed[:])
	sb[0xFC] = 1
	put32(sb, 0x100, 0xC)
	put32(sb, 0x108, fs.unixTime)
	put16(sb, 0x15C, 32)
	put16(sb, 0x15E, 32)
	put32(sb, 0x160, 1)
	put32(sb, 0x248, uint32(fs.overhead()))
	return sb
}

func (fs *FS) gdtBlock(page int) []byte {
	blk := make([]byte, BlockSize)
	per := BlockSize / 32
	for i := 0; i < per; i++ {
		g := page*per + i
		if g >= fs.groups {
			break
		}
		fs.putDescriptor(blk[i*32:(i+1)*32], g)
	}
	return blk
}

func (fs *FS) putDescriptor(dst []byte, g int) {
	m := fs.meta(g)
	put32(dst, 0, uint32(m.blockBitmap))
	put32(dst, 4, uint32(m.inodeBitmap))
	put32(dst, 8, uint32(m.inodeTable))
	put16(dst, 12, uint16(fs.freeBlocksIn(g)))
	put16(dst, 14, uint16(fs.freeInodesIn(g)))
	if g == 0 {
		put16(dst, 16, 2)
	}
	put16(dst, 18, 4)
}

func (fs *FS) blockBitmap(g int) []byte {
	bm := make([]byte, BlockSize)
	inGroup := int(blocksIn(fs.blocks, g))
	m := fs.meta(g)
	base := int64(g) * blocksPerGroup
	for i := 0; i < blocksPerGroup; i++ {
		abs := base + int64(i)
		used := i >= inGroup
		if !used && m.super >= 0 && abs == m.super {
			used = true
		}
		if !used && m.gdt >= 0 && abs >= m.gdt && abs < m.gdt+int64(fs.gdtBlocks()) {
			used = true
		}
		if !used && (abs == m.blockBitmap || abs == m.inodeBitmap || (abs >= m.inodeTable && abs < m.inodeTable+inodeTableBlocks)) {
			used = true
		}
		if !used && g == 0 && abs >= m.data && abs <= m.data+2 {
			used = true
		}
		if used {
			setBit(bm, i)
		}
	}
	return bm
}

func (fs *FS) inodeBitmap(g int) []byte {
	bm := make([]byte, BlockSize)
	for i := inodesPerGroup; i < BlockSize*8; i++ {
		setBit(bm, i)
	}
	if g == 0 {
		for i := 0; i < 12; i++ {
			setBit(bm, i)
		}
	}
	return bm
}

func (fs *FS) inodeTableBlock(g, local int) []byte {
	blk := make([]byte, BlockSize)
	if g != 0 {
		return blk
	}
	m := fs.meta(0)
	first := local*16 + 1
	for n := first; n < first+16 && n <= inodesPerGroup; n++ {
		dst := blk[(n-first)*inodeSize : (n-first+1)*inodeSize]
		switch n {
		case 2:
			writeInode(dst, 0x4000|0755, 3, BlockSize, m.data, 1, fs.unixTime)
		case 11:
			writeInode(dst, 0x4000|0700, 2, BlockSize, m.data+1, 1, fs.unixTime)
		case 12:
			writeInode(dst, 0x8000|0644, 1, uint32(len(Conf)), m.data+2, 1, fs.unixTime)
		}
	}
	return blk
}

func writeInode(dst []byte, mode uint16, links uint16, size uint32, start int64, blocks uint16, unixTime uint32) {
	put16(dst, 0, mode)
	put32(dst, 4, size)
	put32(dst, 8, unixTime)
	put32(dst, 12, unixTime)
	put32(dst, 16, unixTime)
	put16(dst, 0x1A, links)
	put32(dst, 0x1C, uint32(blocks)*8)
	put32(dst, 0x20, 0x80000)
	writeExtent(dst[0x28:], blocks, uint32(start))
	put16(dst, 0x80, 32)
	put32(dst, 0x90, unixTime)
}

func writeExtent(dst []byte, length uint16, start uint32) {
	binary.LittleEndian.PutUint16(dst[0:], 0xF30A)
	binary.LittleEndian.PutUint16(dst[2:], 1)
	binary.LittleEndian.PutUint16(dst[4:], 4)
	binary.LittleEndian.PutUint32(dst[12:], 0)
	binary.LittleEndian.PutUint16(dst[16:], length)
	binary.LittleEndian.PutUint32(dst[20:], start)
}

func rootDir() []byte {
	b := make([]byte, BlockSize)
	putDir(b, 0, 2, ".", 2, 12)
	putDir(b, 12, 2, "..", 2, 12)
	putDir(b, 24, 11, "lost+found", 2, 20)
	putDir(b, 44, 12, "persistence.conf", 1, uint16(BlockSize-44))
	return b
}

func lostFoundDir() []byte {
	b := make([]byte, BlockSize)
	putDir(b, 0, 11, ".", 2, 12)
	putDir(b, 12, 2, "..", 2, uint16(BlockSize-12))
	return b
}

func putDir(dst []byte, off int, inode uint32, name string, fileType byte, rec uint16) {
	put32(dst, off, inode)
	put16(dst, off+4, rec)
	dst[off+6] = byte(len(name))
	dst[off+7] = fileType
	copy(dst[off+8:], name)
}

func (fs *FS) freeBlocksIn(g int) int64 {
	m := fs.meta(g)
	base := int64(g) * blocksPerGroup
	used := m.data - base
	if g == 0 {
		used += 3
	}
	return blocksIn(fs.blocks, g) - used
}

func (fs *FS) freeInodesIn(g int) int64 {
	if g == 0 {
		return inodesPerGroup - 12
	}
	return inodesPerGroup
}

func (fs *FS) freeBlocks() int64 {
	var n int64
	for g := 0; g < fs.groups; g++ {
		n += fs.freeBlocksIn(g)
	}
	return n
}

func (fs *FS) freeInodes() int64 {
	var n int64
	for g := 0; g < fs.groups; g++ {
		n += fs.freeInodesIn(g)
	}
	return n
}

func (fs *FS) overhead() int64 {
	var n int64
	for g := 0; g < fs.groups; g++ {
		m := fs.meta(g)
		n += m.data - int64(g)*blocksPerGroup
	}
	return n
}

func setBit(b []byte, i int) { b[i/8] |= 1 << (uint(i) % 8) }

func put32(b []byte, off int, v uint32) { binary.LittleEndian.PutUint32(b[off:], v) }
func put16(b []byte, off int, v uint16) { binary.LittleEndian.PutUint16(b[off:], v) }

// Materialize cria um arquivo esparso do tamanho do sistema e grava os metadados.
func (fs *FS) Materialize(w interface {
	io.WriterAt
	Truncate(int64) error
}) error {
	if err := w.Truncate(fs.SizeBytes()); err != nil {
		return err
	}
	return fs.WriteAt(w)
}
