package appicon

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"io"
	"os"
)

const (
	peResourceIcon      = 3
	peResourceGroupIcon = 14
)

type peSection struct {
	virtualSize uint32
	virtualAddr uint32
	rawSize     uint32
	rawPointer  uint32
}

type peReader struct {
	f        *os.File
	size     int64
	sections []peSection
	resBase  int64
}

func le16s(b []byte, off int) uint16 { return binary.LittleEndian.Uint16(b[off:]) }
func le32s(b []byte, off int) uint32 { return binary.LittleEndian.Uint32(b[off:]) }

func readFileAt(f *os.File, off int64, n int) ([]byte, error) {
	if off < 0 || n <= 0 {
		return nil, errors.New("invalid read")
	}
	buf := make([]byte, n)
	_, err := f.ReadAt(buf, off)
	if err != nil && !errors.Is(err, io.EOF) {
		return nil, err
	}
	if err != nil && len(buf) == 0 {
		return nil, err
	}
	return buf, nil
}

func extractPE(realPath string) ([]byte, error) {
	f, err := os.Open(realPath)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return nil, err
	}
	pr := &peReader{f: f, size: st.Size()}
	if err := pr.parseHeaders(); err != nil {
		return nil, err
	}
	iconData, err := pr.extractBestIcon()
	if err != nil {
		return nil, err
	}
	if bytes.HasPrefix(iconData, []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}) {
		return normalizeIcon(iconData)
	}
	img, err := decodeICODIB(iconData)
	if err != nil {
		return nil, err
	}
	return encodeIconImage(img)
}

func (p *peReader) parseHeaders() error {
	if p.size < 64 {
		return errors.New("file too small for PE")
	}
	dos, err := readFileAt(p.f, 0, 64)
	if err != nil {
		return err
	}
	if dos[0] != 'M' || dos[1] != 'Z' {
		return errors.New("not a PE file")
	}
	peOff := int64(le32s(dos, 0x3c))
	if peOff <= 0 || peOff+24 > p.size {
		return errors.New("invalid PE offset")
	}
	nt, err := readFileAt(p.f, peOff, 24)
	if err != nil {
		return err
	}
	if !bytes.Equal(nt[:4], []byte{'P', 'E', 0, 0}) {
		return errors.New("invalid PE signature")
	}
	numSections := int(le16s(nt, 6))
	sizeOpt := int(le16s(nt, 20))
	if numSections <= 0 || numSections > 96 || sizeOpt < 96 || sizeOpt > 4096 {
		return errors.New("invalid PE header")
	}
	opt, err := readFileAt(p.f, peOff+24, sizeOpt)
	if err != nil {
		return err
	}
	magic := le16s(opt, 0)
	var dataDirOff int
	switch magic {
	case 0x10b:
		dataDirOff = 96
	case 0x20b:
		dataDirOff = 112
	default:
		return errors.New("unknown PE optional header magic")
	}
	if sizeOpt < dataDirOff+24 {
		return errors.New("PE optional header too small")
	}
	resRVA := le32s(opt, dataDirOff+2*8)
	if resRVA == 0 {
		return ErrNoIcon
	}
	secTableOff := peOff + 24 + int64(sizeOpt)
	secData, err := readFileAt(p.f, secTableOff, numSections*40)
	if err != nil {
		return err
	}
	for i := 0; i < numSections; i++ {
		o := i * 40
		if o+40 > len(secData) {
			break
		}
		sec := peSection{
			virtualSize: le32s(secData, o+8),
			virtualAddr: le32s(secData, o+12),
			rawSize:     le32s(secData, o+16),
			rawPointer:  le32s(secData, o+20),
		}
		p.sections = append(p.sections, sec)
	}
	resOff, ok := p.rvaToOffset(resRVA)
	if !ok {
		return errors.New("resource section not found")
	}
	p.resBase = resOff
	return nil
}

func (p *peReader) rvaToOffset(rva uint32) (int64, bool) {
	for _, s := range p.sections {
		span := s.virtualSize
		if s.rawSize > span {
			span = s.rawSize
		}
		if rva >= s.virtualAddr && rva < s.virtualAddr+span {
			off := int64(s.rawPointer) + int64(rva-s.virtualAddr)
			if off < 0 || off >= p.size {
				return 0, false
			}
			return off, true
		}
	}
	return 0, false
}

type peResDirEntry struct {
	id     uint32
	subdir bool
	rel    uint32
}

func (p *peReader) readResDir(rel uint32) ([]peResDirEntry, error) {
	hdr, err := readFileAt(p.f, p.resBase+int64(rel), 16)
	if err != nil {
		return nil, err
	}
	numNamed := int(le16s(hdr, 12))
	numID := int(le16s(hdr, 14))
	total := numNamed + numID
	if total <= 0 || total > 4096 {
		return nil, nil
	}
	raw, err := readFileAt(p.f, p.resBase+int64(rel)+16, total*8)
	if err != nil {
		return nil, err
	}
	entries := make([]peResDirEntry, 0, total)
	for i := 0; i < total; i++ {
		o := i * 8
		if o+8 > len(raw) {
			break
		}
		id := le32s(raw, o)
		val := le32s(raw, o+4)
		e := peResDirEntry{id: id}
		if val&0x80000000 != 0 {
			e.subdir = true
			e.rel = val & 0x7fffffff
		} else {
			e.rel = val
		}
		entries = append(entries, e)
	}
	return entries, nil
}

func (p *peReader) readDataEntry(rel uint32, maxBytes int64) ([]byte, error) {
	de, err := readFileAt(p.f, p.resBase+int64(rel), 16)
	if err != nil {
		return nil, err
	}
	rva := le32s(de, 0)
	size := int64(le32s(de, 4))
	if size <= 0 || size > maxBytes {
		return nil, errors.New("invalid resource size")
	}
	off, ok := p.rvaToOffset(rva)
	if !ok {
		return nil, errors.New("resource data outside file")
	}
	return readFileAt(p.f, off, int(size))
}

// listTypeResources returns all leaf data entries for a top-level resource type.
// IDs are only meaningful when the type directory has one level below it; languages are flattened.
func (p *peReader) listTypeResources(typeID uint32) (map[uint32][][]byte, error) {
	root, err := p.readResDir(0)
	if err != nil {
		return nil, err
	}
	var typeEntry *peResDirEntry
	for i := range root {
		if root[i].id == typeID && root[i].subdir {
			typeEntry = &root[i]
			break
		}
	}
	if typeEntry == nil {
		return nil, ErrNoIcon
	}
	nameEntries, err := p.readResDir(typeEntry.rel)
	if err != nil {
		return nil, err
	}
	out := make(map[uint32][][]byte)
	for _, ne := range nameEntries {
		langs := []peResDirEntry{ne}
		if ne.subdir {
			langs, err = p.readResDir(ne.rel)
			if err != nil {
				continue
			}
		}
		for _, le := range langs {
			if le.subdir {
				continue
			}
			data, derr := p.readDataEntry(le.rel, 8<<20)
			if derr == nil {
				out[ne.id] = append(out[ne.id], data)
			}
		}
	}
	if len(out) == 0 {
		return nil, ErrNoIcon
	}
	return out, nil
}

type groupIconEntry struct {
	width  int
	height int
	bits   int
	id     uint32
}

func parseGroupIcon(data []byte) []groupIconEntry {
	if len(data) < 6 || le16s(data, 0) != 0 || le16s(data, 2) != 1 {
		return nil
	}
	count := int(le16s(data, 4))
	var out []groupIconEntry
	for i := 0; i < count; i++ {
		o := 6 + i*14
		if o+14 > len(data) {
			break
		}
		w := int(data[o])
		h := int(data[o+1])
		if w == 0 {
			w = 256
		}
		if h == 0 {
			h = 256
		}
		out = append(out, groupIconEntry{
			width:  w,
			height: h,
			bits:   int(le16s(data, o+6)),
			id:     uint32(le16s(data, o+12)),
		})
	}
	return out
}

func (p *peReader) extractBestIcon() ([]byte, error) {
	groups, _ := p.listTypeResources(peResourceGroupIcon)
	icons, _ := p.listTypeResources(peResourceIcon)
	if len(icons) == 0 {
		return nil, ErrNoIcon
	}
	type candidate struct {
		width, height int
		bits          int
		id            uint32
	}
	var best *candidate
	for id, datas := range groups {
		_ = id
		for _, d := range datas {
			for _, ge := range parseGroupIcon(d) {
				if _, exists := icons[ge.id]; !exists {
					continue
				}
				c := &candidate{width: ge.width, height: ge.height, bits: ge.bits, id: ge.id}
				if best == nil || c.width*c.height > best.width*best.height ||
					(c.width*c.height == best.width*best.height && c.bits > best.bits) {
					best = c
				}
			}
		}
	}
	if best != nil {
		if datas := icons[best.id]; len(datas) > 0 {
			return datas[0], nil
		}
	}
	// Fallback: use the largest available RT_ICON resource by raw size.
	var fallback []byte
	for _, datas := range icons {
		for _, d := range datas {
			if len(d) > len(fallback) {
				fallback = d
			}
		}
	}
	if len(fallback) == 0 {
		return nil, ErrNoIcon
	}
	return fallback, nil
}

func decodeICODIB(data []byte) (image.Image, error) {
	if len(data) < 40 {
		return nil, errors.New("DIB too small")
	}
	hdrSize := int(le32s(data, 0))
	if hdrSize < 40 {
		hdrSize = 40
	}
	if hdrSize > len(data) {
		return nil, errors.New("invalid DIB header")
	}
	width := int(int32(le32s(data, 4)))
	height2 := int(int32(le32s(data, 8)))
	topDown := false
	if height2 < 0 {
		topDown = true
		height2 = -height2
	}
	height := height2 / 2
	if width <= 0 || height <= 0 || width > 1024 || height > 1024 {
		return nil, errors.New("invalid DIB dimensions")
	}
	bitCount := int(le16s(data, 14))
	compression := le32s(data, 16)
	if compression != 0 && !(compression == 3 && bitCount == 32) {
		return nil, fmt.Errorf("unsupported DIB compression %d", compression)
	}
	if bitCount != 1 && bitCount != 4 && bitCount != 8 && bitCount != 24 && bitCount != 32 {
		return nil, fmt.Errorf("unsupported DIB bit depth %d", bitCount)
	}
	colorsUsed := int(le32s(data, 32))
	if colorsUsed == 0 && bitCount <= 8 {
		colorsUsed = 1 << bitCount
	}
	if colorsUsed > 256 {
		colorsUsed = 256
	}
	// BITMAPV4/V5 headers may append 4 masks between header and palette.
	paletteOff := hdrSize
	if compression == 3 && bitCount == 32 && hdrSize >= 52 {
		paletteOff = hdrSize
	}
	paletteBytes := colorsUsed * 4
	pixelOff := paletteOff + paletteBytes
	if pixelOff < 0 || pixelOff > len(data) {
		return nil, errors.New("invalid DIB palette")
	}
	stride := ((width*bitCount + 31) / 32) * 4
	need := pixelOff + stride*height
	if need > len(data) {
		return nil, errors.New("DIB pixel data truncated")
	}
	andStride := ((width + 31) / 32) * 4
	andOff := pixelOff + stride*height

	img := image.NewRGBA(image.Rect(0, 0, width, height))
	allZeroAlpha := bitCount == 32
	for y := 0; y < height; y++ {
		srcRow := y
		if !topDown {
			srcRow = height - 1 - y
		}
		row := data[pixelOff+srcRow*stride : pixelOff+srcRow*stride+stride]
		var andRow []byte
		if bitCount != 32 && andOff+andStride*height <= len(data) {
			andSrc := y
			if !topDown {
				andSrc = height - 1 - y
			}
			andRow = data[andOff+andSrc*andStride : andOff+andSrc*andStride+andStride]
		}
		for x := 0; x < width; x++ {
			var r, g, b, a uint8
			switch bitCount {
			case 32:
				b = row[x*4]
				g = row[x*4+1]
				r = row[x*4+2]
				a = row[x*4+3]
				if a != 0 {
					allZeroAlpha = false
				}
			case 24:
				b = row[x*3]
				g = row[x*3+1]
				r = row[x*3+2]
				a = 255
			case 8, 4, 1:
				var idx int
				switch bitCount {
				case 8:
					idx = int(row[x])
				case 4:
					idx = int(row[x/2])
					if x%2 == 0 {
						idx >>= 4
					}
					idx &= 0x0f
				case 1:
					idx = int((row[x/8] >> (7 - uint(x%8))) & 1)
				}
				po := paletteOff + idx*4
				if po+4 <= len(data) {
					b, g, r = data[po], data[po+1], data[po+2]
					a = 255
				} else {
					a = 255
				}
			}
			if andRow != nil {
				if andRow[x/8]&(1<<(7-uint(x%8))) != 0 {
					a = 0
				}
			}
			if bitCount == 32 && a == 0 && allZeroAlpha {
				a = 255
			}
			if bitCount == 32 && allZeroAlpha {
				// defer fixing alpha below after scanning all rows; handled post-pass
			}
			o := y*img.Stride + x*4
			img.Pix[o] = r
			img.Pix[o+1] = g
			img.Pix[o+2] = b
			img.Pix[o+3] = a
		}
	}
	if bitCount == 32 && allZeroAlpha {
		for i := 3; i < len(img.Pix); i += 4 {
			img.Pix[i] = 255
		}
	}
	return img, nil
}
