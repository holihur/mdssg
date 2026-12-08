package pdf

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"sort"
	"strings"
	"unicode/utf16"
)

// Font is a parsed TrueType (or TTC face) font. Only the tables needed for
// text metrics, cmap lookups and PDF embedding are kept.
type Font struct {
	tables map[string][]byte

	unitsPerEm       int
	numGlyphs        int
	numHMetrics      int
	indexToLocFormat int
	loca             []uint32
	glyf             []byte
	advances         []uint16

	cmap map[rune]uint16

	ascent      int
	descent     int
	lineGap     int
	capHeight   int
	bbox        [4]int
	italicAngle float64
	name        string
}

// LoadFont parses a TTF file or the first face of a TTC collection.
func LoadFont(path string) (*Font, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	faceOffset := 0
	if len(data) >= 12 && string(data[:4]) == "ttcf" {
		num := int(u32(data, 8))
		if num < 1 || len(data) < 12+4 {
			return nil, fmt.Errorf("invalid TTC header")
		}
		faceOffset = int(u32(data, 12))
	}
	if faceOffset+12 > len(data) {
		return nil, fmt.Errorf("truncated font")
	}
	if u32(data, faceOffset) == 0x4F54544F { // 'OTTO'
		return nil, fmt.Errorf("CFF/OTF fonts are not supported; use a TrueType (.ttf/.ttc) font")
	}
	numTables := int(u16(data, faceOffset+4))
	if numTables <= 0 || faceOffset+12+16*numTables > len(data) {
		return nil, fmt.Errorf("invalid font table directory")
	}

	tables := make(map[string][]byte, numTables)
	for i := 0; i < numTables; i++ {
		rec := faceOffset + 12 + 16*i
		tag := string(data[rec : rec+4])
		off := int(u32(data, rec+8))
		length := int(u32(data, rec+12))
		if off < 0 || length < 0 || off+length > len(data) {
			return nil, fmt.Errorf("invalid font table %q", tag)
		}
		tables[tag] = data[off : off+length]
	}

	for _, tag := range []string{"head", "hhea", "maxp", "hmtx", "loca", "glyf", "cmap"} {
		if _, ok := tables[tag]; !ok {
			return nil, fmt.Errorf("font is missing %s table", tag)
		}
	}

	f := &Font{tables: tables}
	head := tables["head"]
	if len(head) < 54 {
		return nil, fmt.Errorf("invalid head table")
	}
	f.unitsPerEm = int(u16(head, 18))
	if f.unitsPerEm == 0 {
		f.unitsPerEm = 1000
	}
	f.indexToLocFormat = int(s16(head, 50))
	f.bbox = [4]int{int(s16(head, 36)), int(s16(head, 38)), int(s16(head, 40)), int(s16(head, 42))}

	hhea := tables["hhea"]
	if len(hhea) < 36 {
		return nil, fmt.Errorf("invalid hhea table")
	}
	f.ascent = int(s16(hhea, 4))
	f.descent = int(s16(hhea, 6))
	f.lineGap = int(s16(hhea, 8))
	f.numHMetrics = int(u16(hhea, 34))

	maxp := tables["maxp"]
	if len(maxp) < 6 {
		return nil, fmt.Errorf("invalid maxp table")
	}
	f.numGlyphs = int(u16(maxp, 4))
	if f.numGlyphs == 0 {
		return nil, fmt.Errorf("font contains no glyphs")
	}
	if f.numHMetrics > f.numGlyphs || f.numHMetrics <= 0 {
		f.numHMetrics = f.numGlyphs
	}

	if err := f.parseLoca(); err != nil {
		return nil, err
	}
	if err := f.parseAdvances(); err != nil {
		return nil, err
	}
	f.cmap, _ = parseCmap(tables["cmap"])

	if os2, ok := tables["OS/2"]; ok && len(os2) >= 90 && u16(os2, 0) >= 2 {
		f.capHeight = int(s16(os2, 88))
	}
	if f.capHeight <= 0 {
		f.capHeight = int(float64(f.ascent) * 0.7)
	}
	if post, ok := tables["post"]; ok && len(post) >= 8 {
		f.italicAngle = float64(int32(u32(post, 4))) / 65536
	}
	f.name = parsePostScriptName(tables["name"])
	return f, nil
}

// Name returns a sans-serif PostScript name suitable for a PDF BaseFont entry.
func (f *Font) Name() string {
	name := f.name
	if name == "" {
		name = "MdssgSans"
	}
	var b strings.Builder
	for _, r := range name {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			b.WriteRune(r)
		}
	}
	if b.Len() == 0 {
		return "MdssgSans"
	}
	return b.String()
}

// HasRune reports whether the font has a glyph for r.
func (f *Font) HasRune(r rune) bool {
	_, ok := f.cmap[r]
	return ok
}

// Glyph returns the glyph id for r, falling back to '?' and then .notdef.
func (f *Font) Glyph(r rune) uint16 {
	if g, ok := f.cmap[r]; ok {
		return g
	}
	if g, ok := f.cmap['?']; ok {
		return g
	}
	return 0
}

// Advance returns the horizontal advance of gid in font units.
func (f *Font) Advance(gid uint16) int {
	if int(gid) < len(f.advances) {
		return int(f.advances[gid])
	}
	if len(f.advances) > 0 {
		return int(f.advances[len(f.advances)-1])
	}
	return 0
}

func (f *Font) RuneWidth(r rune, size float64) float64 {
	return float64(f.Advance(f.Glyph(r))) * size / float64(f.unitsPerEm)
}

func (f *Font) TextWidth(s string, size float64) float64 {
	w := 0.0
	for _, r := range s {
		w += f.RuneWidth(r, size)
	}
	return w
}

func (f *Font) parseLoca() error {
	loca := f.tables["loca"]
	n := f.numGlyphs + 1
	f.loca = make([]uint32, n)
	if f.indexToLocFormat == 0 {
		if len(loca) < 2*n {
			return fmt.Errorf("invalid short loca table")
		}
		for i := 0; i < n; i++ {
			f.loca[i] = uint32(u16(loca, 2*i)) * 2
		}
	} else {
		if len(loca) < 4*n {
			return fmt.Errorf("invalid long loca table")
		}
		for i := 0; i < n; i++ {
			f.loca[i] = u32(loca, 4*i)
		}
	}
	f.glyf = f.tables["glyf"]
	return nil
}

func (f *Font) parseAdvances() error {
	hmtx := f.tables["hmtx"]
	if len(hmtx) < 4*f.numHMetrics {
		return fmt.Errorf("invalid hmtx table")
	}
	f.advances = make([]uint16, f.numGlyphs)
	for i := 0; i < f.numHMetrics; i++ {
		f.advances[i] = u16(hmtx, 4*i)
	}
	last := f.advances[f.numHMetrics-1]
	for i := f.numHMetrics; i < f.numGlyphs; i++ {
		f.advances[i] = last
	}
	return nil
}

func (f *Font) glyphRange(gid uint16) (uint32, uint32) {
	if int(gid)+1 >= len(f.loca) {
		return 0, 0
	}
	start, end := f.loca[gid], f.loca[gid+1]
	if start > end || end > uint32(len(f.glyf)) {
		return 0, 0
	}
	return start, end
}

// Subset builds a TrueType font containing only used glyphs. Original glyph
// ids are preserved, so the PDF can use CID = GID with /CIDToGIDMap /Identity.
// Unused glyph outlines are replaced by empty entries; cmap, hmtx and the
// other metric tables stay unchanged.
func (f *Font) Subset(used map[uint16]rune) ([]byte, error) {
	keep := make(map[uint16]bool)
	var add func(uint16)
	add = func(gid uint16) {
		if int(gid) >= f.numGlyphs || keep[gid] {
			return
		}
		keep[gid] = true
		f.addComponents(gid, add)
	}
	add(0)
	for gid := range used {
		add(gid)
	}
	glyf := make([]byte, 0, 64*len(keep))
	loca := make([]byte, 4*(f.numGlyphs+1))
	binary.BigEndian.PutUint32(loca[0:], 0)
	for gid := 0; gid < f.numGlyphs; gid++ {
		if keep[uint16(gid)] {
			start, end := f.glyphRange(uint16(gid))
			if end > start {
				glyf = append(glyf, f.glyf[start:end]...)
				for len(glyf)%4 != 0 {
					glyf = append(glyf, 0)
				}
			}
		}
		binary.BigEndian.PutUint32(loca[4*(gid+1):], uint32(len(glyf)))
	}

	head := append([]byte(nil), f.tables["head"]...)
	binary.BigEndian.PutUint32(head[8:], 0)
	binary.BigEndian.PutUint16(head[50:], 1) // long loca

	out := make(map[string][]byte)
	out["head"] = head
	out["hhea"] = f.tables["hhea"]
	out["maxp"] = f.tables["maxp"]
	out["hmtx"] = f.tables["hmtx"]
	out["cmap"] = f.tables["cmap"]
	out["glyf"] = glyf
	out["loca"] = loca
	for _, tag := range []string{"name", "OS/2", "cvt ", "fpgm", "prep", "gasp"} {
		if t, ok := f.tables[tag]; ok {
			out[tag] = t
		}
	}
	return buildSFNT(out)
}

func (f *Font) addComponents(gid uint16, add func(uint16)) {
	start, end := f.glyphRange(gid)
	if end <= start || end-start < 10 {
		return
	}
	data := f.glyf[start:end]
	contours := int16(binary.BigEndian.Uint16(data))
	if contours >= 0 {
		return
	}
	p := 10
	for p+4 <= len(data) {
		flags := u16(data, p)
		comp := u16(data, p+2)
		p += 4
		if flags&0x0001 != 0 {
			p += 4
		} else {
			p += 2
		}
		switch {
		case flags&0x0008 != 0:
			p += 2
		case flags&0x0040 != 0:
			p += 4
		case flags&0x0080 != 0:
			p += 8
		}
		if p > len(data) {
			return
		}
		add(comp)
		if flags&0x0020 == 0 {
			return
		}
	}
}

func buildSFNT(tables map[string][]byte) ([]byte, error) {
	if _, ok := tables["head"]; !ok {
		return nil, fmt.Errorf("subset font is missing head table")
	}
	tags := make([]string, 0, len(tables))
	for tag := range tables {
		if len(tag) != 4 {
			continue
		}
		tags = append(tags, tag)
	}
	sort.Strings(tags)
	numTables := len(tags)
	if numTables == 0 {
		return nil, fmt.Errorf("empty font")
	}

	searchRange := 1
	entrySelector := 0
	for searchRange*2 <= numTables {
		searchRange *= 2
		entrySelector++
	}
	searchRange *= 16
	rangeShift := numTables*16 - searchRange

	dir := make([]byte, 12+16*numTables)
	binary.BigEndian.PutUint32(dir[0:], 0x00010000)
	binary.BigEndian.PutUint16(dir[4:], uint16(numTables))
	binary.BigEndian.PutUint16(dir[6:], uint16(searchRange))
	binary.BigEndian.PutUint16(dir[8:], uint16(entrySelector))
	binary.BigEndian.PutUint16(dir[10:], uint16(rangeShift))

	offset := len(dir)
	var body bytes.Buffer
	headOffset := 0
	for i, tag := range tags {
		data := tables[tag]
		rec := 12 + 16*i
		copy(dir[rec:rec+4], tag)
		binary.BigEndian.PutUint32(dir[rec+4:], tableChecksum(data))
		binary.BigEndian.PutUint32(dir[rec+8:], uint32(offset))
		binary.BigEndian.PutUint32(dir[rec+12:], uint32(len(data)))
		if tag == "head" {
			headOffset = offset
		}
		body.Write(data)
		for body.Len()%4 != 0 {
			body.WriteByte(0)
		}
		offset = len(dir) + body.Len()
	}

	font := make([]byte, 0, len(dir)+body.Len())
	font = append(font, dir...)
	font = append(font, body.Bytes()...)
	if headOffset == 0 {
		return nil, fmt.Errorf("subset font is missing head table")
	}
	adjustment := uint32(0xB1B0AFBA) - tableChecksum(font)
	binary.BigEndian.PutUint32(font[headOffset+8:], adjustment)
	return font, nil
}

func tableChecksum(data []byte) uint32 {
	var sum uint32
	for i := 0; i < len(data); i += 4 {
		var v uint32
		for j := 0; j < 4; j++ {
			v <<= 8
			if i+j < len(data) {
				v |= uint32(data[i+j])
			}
		}
		sum += v
	}
	return sum
}

func parseCmap(cmap []byte) (map[rune]uint16, error) {
	if len(cmap) < 4 {
		return nil, fmt.Errorf("invalid cmap")
	}
	n := int(u16(cmap, 2))
	var f4, f12 []byte
	for i := 0; i < n; i++ {
		rec := 4 + 8*i
		if rec+8 > len(cmap) {
			break
		}
		off := int(u32(cmap, rec+4))
		if off+2 > len(cmap) {
			continue
		}
		switch u16(cmap, off) {
		case 4:
			if f4 == nil {
				f4 = cmap[off:]
			}
		case 12:
			if f12 == nil {
				f12 = cmap[off:]
			}
		}
	}
	if f12 != nil {
		if m := parseCmap12(f12); len(m) > 0 {
			return m, nil
		}
	}
	if f4 != nil {
		return parseCmap4(f4), nil
	}
	return nil, fmt.Errorf("no supported cmap subtable")
}

func parseCmap4(t []byte) map[rune]uint16 {
	m := make(map[rune]uint16)
	if len(t) < 16 {
		return m
	}
	segCount := int(u16(t, 6)) / 2
	if segCount <= 0 || 16+8*segCount > len(t) {
		return m
	}
	endBase := 14
	startBase := 16 + 2*segCount
	deltaBase := 16 + 4*segCount
	rangeBase := 16 + 6*segCount

	for i := 0; i < segCount; i++ {
		start := int(u16(t, startBase+2*i))
		end := int(u16(t, endBase+2*i))
		delta := int16(u16(t, deltaBase+2*i))
		rangeOff := int(u16(t, rangeBase+2*i))
		if start > end {
			continue
		}
		for c := start; c <= end; c++ {
			if c == 0xFFFF {
				continue
			}
			var gid uint16
			if rangeOff == 0 {
				gid = uint16(int(c) + int(delta))
			} else {
				pos := rangeBase + 2*i + rangeOff + 2*(c-start)
				if pos+2 > len(t) {
					continue
				}
				gid = u16(t, pos)
				if gid != 0 {
					gid = uint16(int(gid) + int(delta))
				}
			}
			if gid != 0 {
				m[rune(c)] = gid
			}
		}
	}
	return m
}

func parseCmap12(t []byte) map[rune]uint16 {
	m := make(map[rune]uint16)
	if len(t) < 16 {
		return m
	}
	nGroups := int(u32(t, 12))
	if nGroups < 0 || 16+12*nGroups > len(t) {
		return m
	}
	for i := 0; i < nGroups; i++ {
		rec := 16 + 12*i
		start := rune(u32(t, rec))
		end := rune(u32(t, rec+4))
		gid := uint16(u32(t, rec+8))
		if start > end || end-start > 200000 {
			continue
		}
		for r := start; r <= end; r++ {
			m[r] = gid + uint16(r-start)
		}
	}
	return m
}

func parsePostScriptName(name []byte) string {
	if len(name) < 6 {
		return ""
	}
	count := int(u16(name, 2))
	stringOffset := int(u16(name, 4))
	for i := 0; i < count; i++ {
		rec := 6 + 12*i
		if rec+12 > len(name) {
			break
		}
		platform := u16(name, rec)
		nameID := u16(name, rec+6)
		length := int(u16(name, rec+8))
		off := int(u16(name, rec+10))
		if nameID != 6 {
			continue
		}
		start := stringOffset + off
		if start < 0 || start+length > len(name) {
			continue
		}
		raw := name[start : start+length]
		if platform == 3 || platform == 0 {
			if length%2 != 0 {
				continue
			}
			u := make([]uint16, length/2)
			for j := range u {
				u[j] = u16(raw, 2*j)
			}
			return string(utf16.Decode(u))
		}
		if platform == 1 {
			return string(raw)
		}
	}
	return ""
}

func u16(b []byte, off int) uint16 { return binary.BigEndian.Uint16(b[off:]) }
func u32(b []byte, off int) uint32 { return binary.BigEndian.Uint32(b[off:]) }
func s16(b []byte, off int) int16  { return int16(binary.BigEndian.Uint16(b[off:])) }
