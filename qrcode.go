package fui

import (
	"github.com/egoist/mygo/ui"
)

// QRCodeProps change how a QR code looks. The zero value is a 200 DIP code
// in black on white, with a quiet zone of 4 modules.
type QRCodeProps struct {
	// Size is the width and height of the code in DIPs, 0 for 200.
	Size float32
	// Foreground is the color of the dark modules, black when left out.
	Foreground ui.Color
	// Background is the color of the light modules and of the quiet zone,
	// white when left out.
	Background ui.Color
	// Quiet is the width of the quiet zone around the modules, in modules,
	// 4 when zero.
	Quiet float32
}

// QRCode draws text as a QR code, in byte mode at error correction level M,
// in the smallest version from 1 to 10 that holds it, with mask 0.
//
// The default black on white is what scanners read best, rather than a
// theme color: a code in the dark theme's colors is often dark on light,
// which some scanners refuse. A text longer than 213 UTF-8 bytes, the most
// a version 10 code holds, draws an empty code.
func QRCode(c *Context, text string, p ...QRCodeProps) ui.Element {
	props := firstProp(p)
	size := props.Size
	if size <= 0 {
		size = 200
	}
	quiet := props.Quiet
	if quiet <= 0 {
		quiet = 4
	}
	foreground, background := props.Foreground, props.Background
	if foreground == (ui.Color{}) {
		foreground = ui.Hex("#000000")
	}
	if background == (ui.Color{}) {
		background = ui.Hex("#ffffff")
	}
	code := qrEncode(text)
	e := ui.Box(c.Context).Size(size, size).Role(ui.RoleImage).Label("QR code")
	e.Draw(func(p *ui.Painter, r ui.Rect) {
		p.Fill(r, background, 0)
		if code == nil {
			return
		}
		total := float32(code.size) + 2*quiet
		module := min(r.W, r.H) / total
		ox := r.X + (r.W-module*total)/2 + quiet*module
		oy := r.Y + (r.H-module*total)/2 + quiet*module
		// A row of the code draws as runs of dark modules, one fill each.
		for y := 0; y < code.size; y++ {
			run := -1
			for x := 0; x <= code.size; x++ {
				dark := x < code.size && code.dark[y*code.size+x]
				if dark && run < 0 {
					run = x
				}
				if !dark && run >= 0 {
					p.Fill(ui.Rect{
						X: ox + float32(run)*module,
						Y: oy + float32(y)*module,
						W: float32(x-run) * module,
						H: module,
					}, foreground, 0)
					run = -1
				}
			}
		}
	})
	return e
}

// qrCode is a QR code symbol as a grid of modules.
type qrCode struct {
	version int
	size    int
	// dark holds the modules row by row, true for a dark one.
	dark []bool
}

// qrBlocks is the error correction layout of a version at level M: its
// codewords per block, and the count and data codewords of each kind of
// block.
type qrBlocks struct {
	ecPerBlock int
	blocks     [][2]int
}

// qrVersionsM is the level M layout of versions 1 to 10.
var qrVersionsM = [10]qrBlocks{
	{10, [][2]int{{1, 16}}},
	{16, [][2]int{{1, 28}}},
	{26, [][2]int{{1, 44}}},
	{18, [][2]int{{2, 32}}},
	{24, [][2]int{{2, 43}}},
	{16, [][2]int{{4, 27}}},
	{18, [][2]int{{4, 31}}},
	{22, [][2]int{{2, 38}, {2, 39}}},
	{22, [][2]int{{3, 36}, {2, 37}}},
	{26, [][2]int{{4, 43}, {1, 44}}},
}

// qrAlignmentRows are the centers of the alignment patterns of versions 1
// to 10.
var qrAlignmentRows = [10][]int{
	nil,
	{6, 18},
	{6, 22},
	{6, 26},
	{6, 30},
	{6, 34},
	{6, 22, 38},
	{6, 24, 42},
	{6, 26, 46},
	{6, 28, 50},
}

// qrEncode encodes text as a QR code, or nil when it does not fit version
// 10 at level M.
func qrEncode(text string) *qrCode {
	data := []byte(text)
	version := qrChooseVersion(len(data))
	if version == 0 {
		return nil
	}
	return qrBuild(version, qrCodewords(data, version))
}

// qrDataCodewords returns how many data codewords version holds at level M.
func qrDataCodewords(version int) int {
	spec := qrVersionsM[version-1]
	n := 0
	for _, block := range spec.blocks {
		n += block[0] * block[1]
	}
	return n
}

// qrChooseVersion returns the smallest version that holds n bytes at error
// correction level M, or 0 when none of 1 to 10 does.
func qrChooseVersion(n int) int {
	for version := 1; version <= 10; version++ {
		countBits := 8
		if version >= 10 {
			countBits = 16
		}
		if 4+countBits+n*8 <= qrDataCodewords(version)*8 {
			return version
		}
	}
	return 0
}

// qrAppendBits appends the low n bits of value, most significant first.
func qrAppendBits(bits []bool, value, n int) []bool {
	for i := n - 1; i >= 0; i-- {
		bits = append(bits, (value>>uint(i))&1 != 0)
	}
	return bits
}

// qrDataWords returns the data codewords of data in version: the byte mode
// indicator, the length, the bytes, the terminator and the padding.
func qrDataWords(data []byte, version int) []byte {
	total := qrDataCodewords(version)
	countBits := 8
	if version >= 10 {
		countBits = 16
	}
	bits := make([]bool, 0, total*8)
	bits = qrAppendBits(bits, 0b0100, 4)
	bits = qrAppendBits(bits, len(data), countBits)
	for _, b := range data {
		bits = qrAppendBits(bits, int(b), 8)
	}
	for i := 0; i < 4 && len(bits) < total*8; i++ {
		bits = append(bits, false)
	}
	for len(bits)%8 != 0 {
		bits = append(bits, false)
	}
	words := make([]byte, 0, total)
	for i := 0; i < len(bits); i += 8 {
		var word byte
		for j := 0; j < 8; j++ {
			word <<= 1
			if bits[i+j] {
				word |= 1
			}
		}
		words = append(words, word)
	}
	for i := 0; len(words) < total; i++ {
		if i%2 == 0 {
			words = append(words, 0xEC)
		} else {
			words = append(words, 0x11)
		}
	}
	return words
}

// qrCodewords returns the interleaved data and error correction codewords
// of data in version.
func qrCodewords(data []byte, version int) []byte {
	words := qrDataWords(data, version)
	spec := qrVersionsM[version-1]
	type block struct{ data, ec []byte }
	var blocks []block
	at := 0
	for _, kind := range spec.blocks {
		for range kind[0] {
			d := words[at : at+kind[1]]
			at += kind[1]
			blocks = append(blocks, block{data: d, ec: qrField.remainder(d, qrField.divisor(spec.ecPerBlock))})
		}
	}
	out := make([]byte, 0, len(words)+spec.ecPerBlock*len(blocks))
	longest := 0
	for _, b := range blocks {
		longest = max(longest, len(b.data))
	}
	for i := 0; i < longest; i++ {
		for _, b := range blocks {
			if i < len(b.data) {
				out = append(out, b.data[i])
			}
		}
	}
	for i := 0; i < spec.ecPerBlock; i++ {
		for _, b := range blocks {
			out = append(out, b.ec[i])
		}
	}
	return out
}

// qrGF is the field of 256 elements the codewords are computed in, with
// its exp and log tables for multiplication.
type qrGF struct {
	exp [512]byte
	log [256]int
}

// qrField is the field of the QR code's Reed-Solomon codes, from the
// primitive polynomial x^8 + x^4 + x^3 + x^2 + 1.
var qrField = func() *qrGF {
	g := &qrGF{}
	x := 1
	for i := 0; i < 255; i++ {
		g.exp[i] = byte(x)
		g.log[x] = i
		x <<= 1
		if x&0x100 != 0 {
			x ^= 0x11D
		}
	}
	for i := 255; i < 512; i++ {
		g.exp[i] = g.exp[i-255]
	}
	return g
}()

// mul returns a times b in the field.
func (g *qrGF) mul(a, b byte) byte {
	if a == 0 || b == 0 {
		return 0
	}
	return g.exp[g.log[a]+g.log[b]]
}

// divisor returns the generator polynomial of a code with degree error
// correction codewords, without its leading one.
func (g *qrGF) divisor(degree int) []byte {
	result := make([]byte, degree)
	result[degree-1] = 1
	root := byte(1)
	for range degree {
		for j := range result {
			result[j] = g.mul(result[j], root)
			if j+1 < len(result) {
				result[j] ^= result[j+1]
			}
		}
		root = g.mul(root, 2)
	}
	return result
}

// remainder returns the error correction codewords of data with the
// generator polynomial divisor.
func (g *qrGF) remainder(data, divisor []byte) []byte {
	result := make([]byte, len(divisor))
	for _, b := range data {
		factor := b ^ result[0]
		copy(result, result[1:])
		result[len(result)-1] = 0
		for i, d := range divisor {
			result[i] ^= g.mul(d, factor)
		}
	}
	return result
}

// qrBuilder draws a QR code symbol module by module.
type qrBuilder struct {
	version int
	size    int
	dark    []bool
	// fn marks the modules of a function pattern, which the data skips
	// and the mask leaves alone.
	fn []bool
}

// qrBuild draws the symbol of version with the codewords.
func qrBuild(version int, codewords []byte) *qrCode {
	q := &qrBuilder{
		version: version,
		size:    17 + 4*version,
		dark:    make([]bool, (17+4*version)*(17+4*version)),
		fn:      make([]bool, (17+4*version)*(17+4*version)),
	}
	q.finder(0, 0)
	q.finder(q.size-7, 0)
	q.finder(0, q.size-7)
	for i := 8; i < q.size-8; i++ {
		q.setFunc(i, 6, i%2 == 0)
		q.setFunc(6, i, i%2 == 0)
	}
	centers := qrAlignmentRows[version-1]
	for i, row := range centers {
		for j, col := range centers {
			last := len(centers) - 1
			if (i == 0 && j == 0) || (i == 0 && j == last) || (i == last && j == 0) {
				continue
			}
			q.alignment(row, col)
		}
	}
	q.drawFormat(0)
	q.drawVersion()
	q.drawCodewords(codewords)
	q.mask(0)
	return &qrCode{version: version, size: q.size, dark: q.dark}
}

// set sets a module, and whether it belongs to a function pattern.
func (q *qrBuilder) set(x, y int, dark, function bool) {
	if x < 0 || y < 0 || x >= q.size || y >= q.size {
		return
	}
	q.dark[y*q.size+x] = dark
	if function {
		q.fn[y*q.size+x] = true
	}
}

// setFunc sets a module of a function pattern.
func (q *qrBuilder) setFunc(x, y int, dark bool) { q.set(x, y, dark, true) }

// finder draws a 7 by 7 finder pattern and its separator, with its top
// left corner at (ox, oy).
func (q *qrBuilder) finder(ox, oy int) {
	for dy := -1; dy <= 7; dy++ {
		for dx := -1; dx <= 7; dx++ {
			dark := false
			if dx >= 0 && dx <= 6 && dy >= 0 && dy <= 6 {
				edge := dx == 0 || dx == 6 || dy == 0 || dy == 6
				center := dx >= 2 && dx <= 4 && dy >= 2 && dy <= 4
				dark = edge || center
			}
			q.setFunc(ox+dx, oy+dy, dark)
		}
	}
}

// alignment draws a 5 by 5 alignment pattern centered on (cx, cy).
func (q *qrBuilder) alignment(cx, cy int) {
	for dy := -2; dy <= 2; dy++ {
		for dx := -2; dx <= 2; dx++ {
			q.setFunc(cx+dx, cy+dy, max(absInt(dx), absInt(dy)) != 1)
		}
	}
}

// drawFormat draws the format codeword of mask, both copies, with the dark
// module.
func (q *qrBuilder) drawFormat(mask int) {
	bits := qrFormatCode(mask)
	bit := func(i int) bool { return (bits>>uint(i))&1 != 0 }
	for i := 0; i <= 5; i++ {
		q.setFunc(8, i, bit(i))
	}
	q.setFunc(8, 7, bit(6))
	q.setFunc(8, 8, bit(7))
	q.setFunc(7, 8, bit(8))
	for i := 9; i < 15; i++ {
		q.setFunc(14-i, 8, bit(i))
	}
	for i := 0; i < 8; i++ {
		q.setFunc(q.size-1-i, 8, bit(i))
	}
	for i := 8; i < 15; i++ {
		q.setFunc(8, q.size-15+i, bit(i))
	}
	q.setFunc(8, q.size-8, true)
}

// qrFormatCode returns the 15 bit format codeword of mask at error
// correction level M.
func qrFormatCode(mask int) int {
	const levelM = 0
	data := levelM<<3 | mask&0b111
	rem := data
	for range 10 {
		rem = (rem << 1) ^ (rem >> 9 * 0x537)
	}
	return (data<<10 | rem&0x3FF) ^ 0x5412
}

// drawVersion draws the version codeword of versions 7 and up.
func (q *qrBuilder) drawVersion() {
	if q.version < 7 {
		return
	}
	rem := q.version
	for range 12 {
		rem = (rem << 1) ^ (rem >> 11 * 0x1F25)
	}
	bits := q.version<<12 | rem
	for i := 0; i < 18; i++ {
		dark := (bits>>uint(i))&1 != 0
		a := q.size - 11 + i%3
		b := i / 3
		q.setFunc(a, b, dark)
		q.setFunc(b, a, dark)
	}
}

// drawCodewords places the bits of the codewords in the symbol, in the two
// module wide columns from the bottom right, up and down in turn, skipping
// the function patterns.
func (q *qrBuilder) drawCodewords(codewords []byte) {
	bit := 0
	for right := q.size - 1; right >= 1; right -= 2 {
		if right == 6 {
			right = 5
		}
		for vert := 0; vert < q.size; vert++ {
			for j := 0; j < 2; j++ {
				x := right - j
				upward := (right+1)&2 == 0
				y := vert
				if upward {
					y = q.size - 1 - vert
				}
				if q.fn[y*q.size+x] {
					continue
				}
				dark := false
				if bit < len(codewords)*8 {
					dark = (codewords[bit>>3]>>uint(7-bit&7))&1 != 0
				}
				q.dark[y*q.size+x] = dark
				bit++
			}
		}
	}
}

// mask applies mask 0, the checkerboard, to the modules of the data.
func (q *qrBuilder) mask(mask int) {
	for y := 0; y < q.size; y++ {
		for x := 0; x < q.size; x++ {
			if q.fn[y*q.size+x] {
				continue
			}
			var invert bool
			switch mask {
			case 0:
				invert = (x+y)%2 == 0
			}
			if invert {
				q.dark[y*q.size+x] = !q.dark[y*q.size+x]
			}
		}
	}
}

// absInt returns the absolute value of v.
func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
