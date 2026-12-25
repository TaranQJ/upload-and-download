package appicon

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"image"
	"sort"
	"strings"
	"unicode/utf16"
)

const (
	axmlTypeStringPool     = 0x0001
	axmlTypeXML            = 0x0003
	axmlTypeStartElement   = 0x0102
	arscTypeTable          = 0x0002
	arscTypePackage        = 0x0200
	arscTypeType           = 0x0201
	resValueTypeReference  = 0x01
	resValueTypeAttribute  = 0x02
	resValueTypeString     = 0x03
	resValueTypeDynamicRef = 0x07
	noEntry32              = 0xffffffff
	noEntry16              = 0xffff
	flagSparse             = 0x01
	flagOffset16           = 0x02
	entryFlagComplex       = 0x0001
)

type resStringPool struct {
	strings []string
	utf8    bool
}

func (sp *resStringPool) get(idx uint32) string {
	if sp == nil || int(idx) >= len(sp.strings) || int(idx) < 0 {
		return ""
	}
	return sp.strings[idx]
}

func le16(b []byte, off int) (uint16, bool) {
	if off < 0 || off+2 > len(b) {
		return 0, false
	}
	return binary.LittleEndian.Uint16(b[off:]), true
}

func le32(b []byte, off int) (uint32, bool) {
	if off < 0 || off+4 > len(b) {
		return 0, false
	}
	return binary.LittleEndian.Uint32(b[off:]), true
}

func parseStringPool(chunk []byte) (*resStringPool, error) {
	if len(chunk) < 28 {
		return nil, ErrNoIcon
	}
	typ, _ := le16(chunk, 0)
	if typ != axmlTypeStringPool {
		return nil, ErrNoIcon
	}
	hsz, _ := le16(chunk, 2)
	if hsz < 28 || int(hsz) > len(chunk) {
		return nil, ErrNoIcon
	}
	count, _ := le32(chunk, 8)
	if count > 200000 {
		return nil, ErrNoIcon
	}
	flags, _ := le32(chunk, 16)
	stringsStart, _ := le32(chunk, 20)
	sp := &resStringPool{utf8: flags&0x100 != 0, strings: make([]string, 0, count)}
	base := int(stringsStart)
	if base < 0 || base > len(chunk) {
		return nil, ErrNoIcon
	}
	for i := uint32(0); i < count; i++ {
		off, ok := le32(chunk, int(hsz)+int(i)*4)
		if !ok {
			break
		}
		pos := base + int(off)
		if pos < 0 || pos >= len(chunk) {
			sp.strings = append(sp.strings, "")
			continue
		}
		if sp.utf8 {
			// UTF-16 length (1 or 2 bytes) followed by UTF-8 byte length (1 or 2 bytes).
			_, pos, ok = readLenUTF8(chunk, pos)
			if !ok {
				sp.strings = append(sp.strings, "")
				continue
			}
			blen, npos, ok := readLenUTF8(chunk, pos)
			if !ok || npos+blen > len(chunk) {
				sp.strings = append(sp.strings, "")
				continue
			}
			sp.strings = append(sp.strings, string(chunk[npos:npos+blen]))
		} else {
			ulen, npos, ok := readLenUTF16(chunk, pos)
			if !ok || npos+ulen*2 > len(chunk) {
				sp.strings = append(sp.strings, "")
				continue
			}
			u16s := make([]uint16, ulen)
			for j := 0; j < ulen; j++ {
				u16s[j] = binary.LittleEndian.Uint16(chunk[npos+j*2:])
			}
			sp.strings = append(sp.strings, string(utf16.Decode(u16s)))
		}
	}
	return sp, nil
}

func readLenUTF8(b []byte, pos int) (int, int, bool) {
	if pos < 0 || pos >= len(b) {
		return 0, pos, false
	}
	v := int(b[pos])
	pos++
	if v&0x80 != 0 {
		if pos >= len(b) {
			return 0, pos, false
		}
		v = ((v & 0x7f) << 8) | int(b[pos])
		pos++
	}
	return v, pos, true
}

func readLenUTF16(b []byte, pos int) (int, int, bool) {
	v, ok := le16(b, pos)
	if !ok {
		return 0, pos, false
	}
	pos += 2
	if v&0x8000 != 0 {
		v2, ok := le16(b, pos)
		if !ok {
			return 0, pos, false
		}
		pos += 2
		return int(v&0x7fff)<<16 | int(v2), pos, true
	}
	return int(v), pos, true
}

type iconRef struct {
	isResource bool
	id         uint32
	path       string
}

// parseXMLRefs scans a binary Android XML document (AndroidManifest.xml or adaptive
// icon XML) and returns icon-related references. If onlyIconAttrs is true it filters
// to attributes named "icon" or "roundIcon" on the <application> element (falling back
// to any element if application attributes are absent).
func parseXMLRefs(data []byte, onlyIconAttrs bool) []iconRef {
	if len(data) < 8 {
		return nil
	}
	typ, _ := le16(data, 0)
	if typ != axmlTypeXML {
		return nil
	}
	hsz, _ := le16(data, 2)
	if hsz < 8 {
		hsz = 8
	}
	var sp *resStringPool
	// Find the string pool chunk first.
	for off := int(hsz); off+8 <= len(data); {
		ct, _ := le16(data, off)
		chsz, _ := le16(data, off+2)
		csz, _ := le32(data, off+4)
		if csz < 8 || off+int(csz) > len(data) || chsz < 8 || int(chsz) > int(csz) {
			break
		}
		if ct == axmlTypeStringPool {
			sp, _ = parseStringPool(data[off : off+int(csz)])
			break
		}
		off += int(csz)
	}
	if sp == nil {
		return nil
	}

	var appRefs, anyRefs []iconRef
	parseAttr := func(a []byte, out *[]iconRef) {
		if len(a) < 20 {
			return
		}
		rawVal := binary.LittleEndian.Uint32(a[8:])
		dataType := a[15]
		dataVal := binary.LittleEndian.Uint32(a[16:])
		var ref iconRef
		switch dataType {
		case resValueTypeReference, resValueTypeDynamicRef:
			if dataVal != 0 {
				ref = iconRef{isResource: true, id: dataVal}
			}
		case resValueTypeString:
			ref = iconRef{path: sp.get(dataVal)}
		case resValueTypeAttribute:
			// Attribute references are not direct drawables; try raw string below.
		}
		if !ref.isResource && ref.path == "" && rawVal != noEntry32 {
			if s := sp.get(rawVal); s != "" {
				ref = iconRef{path: s}
			}
		}
		if ref.isResource || ref.path != "" {
			*out = append(*out, ref)
		}
	}

	for off := int(hsz); off+8 <= len(data); {
		ct, _ := le16(data, off)
		chsz, _ := le16(data, off+2)
		csz, _ := le32(data, off+4)
		if csz < 8 || off+int(csz) > len(data) || chsz < 8 || int(chsz) > int(csz) {
			break
		}
		if ct == axmlTypeStartElement && int(csz) >= 36 {
			elemName := sp.get(binary.LittleEndian.Uint32(data[off+20:]))
			attrStart, _ := le16(data, off+24)
			attrSize, _ := le16(data, off+26)
			attrCount, _ := le16(data, off+28)
			if attrSize < 20 {
				attrSize = 20
			}
			attrsBase := off + 16 + int(attrStart)
			for i := 0; i < int(attrCount); i++ {
				aPos := attrsBase + i*int(attrSize)
				if aPos+20 > off+int(csz) || aPos+20 > len(data) {
					break
				}
				attr := data[aPos : aPos+20]
				name := sp.get(binary.LittleEndian.Uint32(attr[4:]))
				if onlyIconAttrs {
					if (name == "icon" || name == "roundIcon") && elemName == "application" {
						parseAttr(attr, &appRefs)
					} else if name == "icon" || name == "roundIcon" {
						parseAttr(attr, &anyRefs)
					}
				} else {
					parseAttr(attr, &anyRefs)
				}
			}
		}
		off += int(csz)
	}
	if onlyIconAttrs {
		if len(appRefs) > 0 {
			return appRefs
		}
		return anyRefs
	}
	return anyRefs
}

type arscPackage struct {
	id   uint32
	data []byte
}

type arscTable struct {
	global *resStringPool
	pkgs   []arscPackage
}

func parseARSC(data []byte) *arscTable {
	if len(data) < 12 {
		return nil
	}
	typ, _ := le16(data, 0)
	if typ != arscTypeTable {
		return nil
	}
	hsz, _ := le16(data, 2)
	if hsz < 12 {
		hsz = 12
	}
	tbl := &arscTable{}
	for off := int(hsz); off+8 <= len(data); {
		ct, _ := le16(data, off)
		chsz, _ := le16(data, off+2)
		csz, _ := le32(data, off+4)
		if csz < 8 || off+int(csz) > len(data) || chsz < 8 || int(chsz) > int(csz) {
			break
		}
		chunk := data[off : off+int(csz)]
		switch ct {
		case axmlTypeStringPool:
			if tbl.global == nil {
				tbl.global, _ = parseStringPool(chunk)
			}
		case arscTypePackage:
			if len(chunk) >= 12 {
				id, _ := le32(chunk, 8)
				tbl.pkgs = append(tbl.pkgs, arscPackage{id: id, data: chunk})
			}
		}
		off += int(csz)
	}
	return tbl
}

// resolveResourceID resolves an ARSC resource ID into all configured file path strings
// (e.g. "res/mipmap-xxxhdpi-v4/ic_launcher.png"), including nested references.
func resolveResourceID(tbl *arscTable, id uint32) []string {
	if tbl == nil || id == 0 {
		return nil
	}
	seen := map[uint32]bool{}
	var out []string
	var resolve func(resID uint32, depth int)
	resolve = func(resID uint32, depth int) {
		if depth > 6 || resID == 0 || seen[resID] {
			return
		}
		seen[resID] = true
		pkgID := resID >> 24
		typeID := (resID >> 16) & 0xff
		entryIdx := resID & 0xffff
		for _, pkg := range tbl.pkgs {
			if pkg.id != pkgID {
				continue
			}
			pkgData := pkg.data
			if len(pkgData) < 8 {
				continue
			}
			phsz, _ := le16(pkgData, 2)
			if phsz < 8 {
				continue
			}
			for off := int(phsz); off+8 <= len(pkgData); {
				ct, _ := le16(pkgData, off)
				chsz, _ := le16(pkgData, off+2)
				csz, _ := le32(pkgData, off+4)
				if csz < 8 || off+int(csz) > len(pkgData) || chsz < 8 || int(chsz) > int(csz) {
					break
				}
				if ct == arscTypeType && int(chsz) < int(csz) {
					chunk := pkgData[off : off+int(csz)]
					if len(chunk) > 20 && chunk[8] == byte(typeID) {
						flags := chunk[9]
						entryCount, _ := le32(chunk, 12)
						entriesStart, _ := le32(chunk, 16)
						var entryOff uint32
						found := false
						if flags&flagSparse != 0 {
							for i := uint32(0); i < entryCount; i++ {
								p := int(chsz) + int(i)*4
								idx, ok1 := le16(chunk, p)
								val, ok2 := le16(chunk, p+2)
								if !ok1 || !ok2 {
									break
								}
								if uint32(idx) == entryIdx {
									entryOff = uint32(val) * 4
									found = true
									break
								}
							}
						} else if flags&flagOffset16 != 0 {
							if entryIdx < entryCount {
								v, ok := le16(chunk, int(chsz)+int(entryIdx)*2)
								if ok && v != noEntry16 {
									entryOff = uint32(v) * 4
									found = true
								}
							}
						} else {
							if entryIdx < entryCount {
								v, ok := le32(chunk, int(chsz)+int(entryIdx)*4)
								if ok && v != noEntry32 {
									entryOff = v
									found = true
								}
							}
						}
						if found {
							ent := int(entriesStart) + int(entryOff)
							if ent+8 <= len(chunk) {
								entSize, _ := le16(chunk, ent)
								entFlags, _ := le16(chunk, ent+2)
								if entFlags&entryFlagComplex == 0 && entSize >= 8 {
									valPos := ent + int(entSize)
									if valPos+8 <= len(chunk) {
										dataType := chunk[valPos+3]
										dataVal := binary.LittleEndian.Uint32(chunk[valPos+4:])
										switch dataType {
										case resValueTypeString:
											if tbl.global != nil {
												if s := tbl.global.get(dataVal); s != "" {
													out = append(out, strings.TrimPrefix(s, "/"))
												}
											}
										case resValueTypeReference, resValueTypeDynamicRef:
											resolve(dataVal, depth+1)
										}
									}
								}
							}
						}
					}
				}
				off += int(csz)
			}
		}
	}
	resolve(id, 0)
	return out
}

type apkIconCandidate struct {
	path  string
	bonus int
}

func extractAPK(realPath string) ([]byte, error) {
	zr, err := zip.OpenReader(realPath)
	if err != nil {
		return nil, err
	}
	defer zr.Close()

	entries := make(map[string]*zip.File, len(zr.File))
	for _, f := range zr.File {
		entries[f.Name] = f
	}
	findEntry := func(name string) *zip.File {
		name = strings.TrimPrefix(name, "/")
		if f, ok := entries[name]; ok {
			return f
		}
		// Some resource tables percent-encode or use backslashes; try normalized lookup.
		alt := strings.ReplaceAll(name, "\\", "/")
		if f, ok := entries[alt]; ok {
			return f
		}
		return nil
	}

	var arsc *arscTable
	var arscOnce bool
	getARSC := func() *arscTable {
		if arscOnce {
			return arsc
		}
		arscOnce = true
		if af, ok := entries["resources.arsc"]; ok {
			if data, rerr := readZipLimited(af, 64<<20); rerr == nil {
				arsc = parseARSC(data)
			}
		}
		return arsc
	}

	var candidates []apkIconCandidate
	seenPaths := map[string]bool{}
	addCandidate := func(p string, bonus int) {
		p = strings.TrimPrefix(strings.TrimSpace(p), "/")
		if p == "" || seenPaths[p] {
			return
		}
		seenPaths[p] = true
		candidates = append(candidates, apkIconCandidate{path: p, bonus: bonus})
	}

	var addResolvedRefs func(refs []iconRef, bonus int, allowXML bool)
	addResolvedRefs = func(refs []iconRef, bonus int, allowXML bool) {
		for _, ref := range refs {
			if ref.isResource {
				for _, p := range resolveResourceID(getARSC(), ref.id) {
					if strings.HasSuffix(strings.ToLower(p), ".xml") {
						if allowXML {
							if xf := findEntry(p); xf != nil {
								if xd, e := readZipLimited(xf, 2<<20); e == nil {
									// Adaptive icon XML references (foreground/background layers) are
									// lower priority than direct manifest/ARSC raster icons (legacy launcher PNGs).
									xmlBonus := bonus / 5
									if xmlBonus < 1 {
										xmlBonus = 1
									}
									addResolvedRefs(parseXMLRefs(xd, false), xmlBonus, false)
								}
							}
						}
						continue
					}
					addCandidate(p, bonus)
				}
			} else if ref.path != "" {
				p := ref.path
				lower := strings.ToLower(p)
				if strings.HasPrefix(lower, "@") || strings.HasPrefix(lower, "?") {
					continue
				}
				if strings.HasSuffix(lower, ".xml") {
					if allowXML {
						if xf := findEntry(p); xf != nil {
							if xd, e := readZipLimited(xf, 2<<20); e == nil {
								xmlBonus := bonus / 5
								if xmlBonus < 1 {
									xmlBonus = 1
								}
								addResolvedRefs(parseXMLRefs(xd, false), xmlBonus, false)
							}
						}
					}
					continue
				}
				if isImagePath(lower) {
					addCandidate(p, bonus)
				}
			}
		}
	}

	// 1) Resolve android:icon / android:roundIcon from AndroidManifest.xml.
	if mf, ok := entries["AndroidManifest.xml"]; ok {
		if data, rerr := readZipLimited(mf, 8<<20); rerr == nil {
			addResolvedRefs(parseXMLRefs(data, true), 100, true)
		}
	}

	// 2) Fallback: scan image resources in the ZIP and score by dimensions/name hints.
	const maxScan = 800
	scanned := 0
	for _, f := range zr.File {
		if scanned >= maxScan {
			break
		}
		lower := strings.ToLower(f.Name)
		if !strings.HasPrefix(lower, "res/") && !strings.HasPrefix(lower, "assets/") {
			continue
		}
		if !isImagePath(lower) || strings.HasSuffix(lower, ".9.png") {
			continue
		}
		if f.UncompressedSize64 < 300 || f.UncompressedSize64 > maxIconInputBytes {
			continue
		}
		scanned++
		addCandidate(f.Name, 1)
	}

	type scored struct {
		path  string
		score int64
	}
	var list []scored
	for _, c := range candidates {
		f := findEntry(c.path)
		if f == nil {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			continue
		}
		cfg, _, derr := image.DecodeConfig(rc)
		_ = rc.Close()
		if derr != nil || cfg.Width < 16 || cfg.Height < 16 {
			continue
		}
		if cfg.Width > maxIconDimension || cfg.Height > maxIconDimension {
			continue
		}
		area := int64(cfg.Width) * int64(cfg.Height)
		score := area * int64(c.bonus)
		if cfg.Width == cfg.Height {
			score += score / 2
		}
		lname := strings.ToLower(c.path)
		mult := int64(1)
		switch {
		case strings.Contains(lname, "ic_launcher"), strings.Contains(lname, "launcher"), strings.Contains(lname, "app_icon"), strings.Contains(lname, "appicon"):
			mult = 3
		case strings.Contains(lname, "icon"):
			mult = 2
		case strings.Contains(lname, "mipmap"):
			mult = 2
		}
		if strings.Contains(lname, "foreground") || strings.Contains(lname, "background") || strings.Contains(lname, "monochrome") {
			mult = 1
			score /= 20
		} else if strings.Contains(lname, "splash") || strings.Contains(lname, "banner") || strings.Contains(lname, "screenshot") || strings.Contains(lname, "shadow") {
			mult = 1
			score /= 10
		}
		score *= mult
		list = append(list, scored{path: c.path, score: score})
	}
	if len(list) == 0 {
		return nil, ErrNoIcon
	}
	sort.SliceStable(list, func(i, j int) bool { return list[i].score > list[j].score })
	// Prefer an icon with meaningful opaque coverage. Adaptive-icon foreground layers are
	// often mostly transparent; keep them only as a last resort.
	var transparentFallback []byte
	checked := 0
	for i := 0; i < len(list) && checked < 20; i++ {
		f := findEntry(list[i].path)
		if f == nil {
			continue
		}
		data, rerr := readZipLimited(f, maxIconInputBytes)
		if rerr != nil {
			continue
		}
		checked++
		pngBytes, nerr := normalizeIcon(data)
		if nerr != nil {
			continue
		}
		if iconVisibleRatio(data) >= 0.08 {
			return pngBytes, nil
		}
		if transparentFallback == nil {
			transparentFallback = pngBytes
		}
	}
	if transparentFallback != nil {
		return transparentFallback, nil
	}
	return nil, ErrNoIcon
}

// iconVisibleRatio returns the fraction of pixels with meaningful alpha coverage.
// It returns 1 for opaque images and 0 when decoding fails.
func iconVisibleRatio(data []byte) float64 {
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return 0
	}
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= 0 || h <= 0 {
		return 0
	}
	if o, ok := img.(interface{ Opaque() bool }); ok && o.Opaque() {
		return 1
	}
	visible := 0
	total := w * h
	step := 1
	if total > 16384 {
		step = total/16384 + 1
	}
	sampled := 0
	for y := b.Min.Y; y < b.Max.Y; y += step {
		for x := b.Min.X; x < b.Max.X; x += step {
			_, _, _, a := img.At(x, y).RGBA()
			sampled++
			if a>>8 > 16 {
				visible++
			}
		}
	}
	if sampled == 0 {
		return 0
	}
	return float64(visible) / float64(sampled)
}

func isImagePath(lower string) bool {
	return strings.HasSuffix(lower, ".png") || strings.HasSuffix(lower, ".webp") || strings.HasSuffix(lower, ".jpg") || strings.HasSuffix(lower, ".jpeg")
}

func readZipLimited(f *zip.File, max int64) ([]byte, error) {
	if f.UncompressedSize64 > uint64(max) {
		return nil, ErrNoIcon
	}
	rc, err := f.Open()
	if err != nil {
		return nil, err
	}
	defer rc.Close()
	return readLimited(rc, max)
}
