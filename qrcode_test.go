package fui

import (
	"image"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

// qrCapacities are the most bytes each version of a QR code holds in byte
// mode at error correction level M, for versions 1 to 10.
var qrCapacities = []int{14, 26, 42, 62, 84, 106, 122, 152, 180, 213}

// qrFinderAt reports whether the 7 by 7 finder pattern of code sits with
// its top left corner at (ox, oy), with the white separator around it.
func qrFinderAt(code *qrCode, ox, oy int) bool {
	for dy := -1; dy <= 7; dy++ {
		for dx := -1; dx <= 7; dx++ {
			x, y := ox+dx, oy+dy
			if x < 0 || y < 0 || x >= code.size || y >= code.size {
				continue
			}
			want := false
			if dx >= 0 && dx <= 6 && dy >= 0 && dy <= 6 {
				edge := dx == 0 || dx == 6 || dy == 0 || dy == 6
				center := dx >= 2 && dx <= 4 && dy >= 2 && dy <= 4
				want = edge || center
			}
			if code.dark[y*code.size+x] != want {
				return false
			}
		}
	}
	return true
}

// countDark counts the dark pixels of img, as a QR code's modules are.
func countDark(img *image.RGBA) int {
	if img == nil {
		return 0
	}
	n := 0
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			c := img.RGBAAt(x, y)
			if int(c.R)+int(c.G)+int(c.B) < 300 {
				n++
			}
		}
	}
	return n
}

func TestQRVersionAndSize(t *testing.T) {
	for i, capacity := range qrCapacities {
		version := i + 1
		code := qrEncode(strings.Repeat("a", capacity))
		if code == nil {
			t.Fatalf("version %d did not take its capacity of %d bytes", version, capacity)
		}
		if code.version != version {
			t.Fatalf("%d bytes took version %d, want %d", capacity, code.version, version)
		}
		if want := 21 + 4*(version-1); code.size != want {
			t.Fatalf("version %d is %d modules across, want %d", version, code.size, want)
		}
		if len(code.dark) != code.size*code.size {
			t.Fatalf("version %d has %d modules, want %d", version, len(code.dark), code.size*code.size)
		}
		if version < len(qrCapacities) {
			if got := qrEncode(strings.Repeat("a", capacity+1)); got == nil || got.version <= version {
				t.Fatalf("%d bytes took version %v, want more than %d", capacity+1, got, version)
			}
		}
	}
	if code := qrEncode(strings.Repeat("a", 214)); code != nil {
		t.Fatalf("214 bytes took version %d, want none", code.version)
	}
}

func TestQRFinderPatterns(t *testing.T) {
	code := qrEncode("hello world")
	if code == nil {
		t.Fatal("no code")
	}
	corners := [][2]int{{0, 0}, {code.size - 7, 0}, {0, code.size - 7}}
	for _, at := range corners {
		if !qrFinderAt(code, at[0], at[1]) {
			t.Fatalf("no finder pattern at %d,%d", at[0], at[1])
		}
	}
	if qrFinderAt(code, 7, 7) {
		t.Fatal("a finder pattern sits in the middle of the symbol")
	}
}

func TestQRTimingPatterns(t *testing.T) {
	code := qrEncode("timing")
	for i := 8; i < code.size-8; i++ {
		if want := i%2 == 0; code.dark[6*code.size+i] != want || code.dark[i*code.size+6] != want {
			t.Fatalf("timing module %d is wrong", i)
		}
	}
}

func TestQRDeterministic(t *testing.T) {
	a, b := qrEncode("fluent"), qrEncode("fluent")
	if a == nil || b == nil {
		t.Fatal("no code")
	}
	for i := range a.dark {
		if a.dark[i] != b.dark[i] {
			t.Fatalf("the same text drew two different codes at module %d", i)
		}
	}
	c := qrEncode("fluent!")
	if c == nil {
		t.Fatal("no code")
	}
	same := a.size == c.size
	if same {
		for i := range a.dark {
			if a.dark[i] != c.dark[i] {
				same = false
				break
			}
		}
	}
	if same {
		t.Fatal("two different texts drew the same code")
	}
}

func TestQRLongerTextTakesALargerVersion(t *testing.T) {
	short := qrEncode(strings.Repeat("x", 10))
	long := qrEncode(strings.Repeat("x", 100))
	if short == nil || long == nil {
		t.Fatal("no code")
	}
	if long.version <= short.version {
		t.Fatalf("100 bytes took version %d, 10 bytes version %d", long.version, short.version)
	}
}

// qrReadFormat reads the format codeword back from the first copy of the
// symbol, as a scanner reads it.
func qrReadFormat(code *qrCode) int {
	bits := 0
	set := func(i int, dark bool) {
		if dark {
			bits |= 1 << uint(i)
		}
	}
	for i := 0; i <= 5; i++ {
		set(i, code.dark[i*code.size+8])
	}
	set(6, code.dark[7*code.size+8])
	set(7, code.dark[8*code.size+8])
	set(8, code.dark[8*code.size+7])
	for i := 9; i < 15; i++ {
		set(i, code.dark[8*code.size+14-i])
	}
	return bits
}

func TestQRFormatCode(t *testing.T) {
	code := qrEncode("format")
	if got, want := qrReadFormat(code), qrFormatCode(0); got != want {
		t.Fatalf("format bits %#x, want %#x", got, want)
	}
	// The known format of error correction level M with mask 0.
	if qrFormatCode(0) != 0x5412 {
		t.Fatalf("format code of level M, mask 0 is %#x, want 0x5412", qrFormatCode(0))
	}
}

func TestQRReedSolomon(t *testing.T) {
	words := qrDataWords([]byte("hello"), 1)
	generator := qrField.divisor(10)
	ec := qrField.remainder(words, generator)
	if len(ec) != 10 {
		t.Fatalf("got %d error correction codewords, want 10", len(ec))
	}
	codeword := append(append([]byte(nil), words...), ec...)
	for i, b := range qrField.remainder(codeword, generator) {
		if b != 0 {
			t.Fatalf("codeword byte %d leaves a syndrome of %d", i, b)
		}
	}
}

func TestQRCodeRenders(t *testing.T) {
	renderPNG(t, func(c *ui.Context) {
		fc := New(c, Light())
		col := ui.Column(fc.Context).Padding(20).Gap(12)
		col.Children(func() {
			ui.Row(fc.Context).Gap(12).Children(func() {
				QRCode(fc, "hello", QRCodeProps{Size: 120})
				QRCode(fc, strings.Repeat("QR ", 40), QRCodeProps{Size: 120})
			})
		})
	}, 340, 180, "/tmp/fui-qrcode-test.png")

	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		QRCode(fc, "hello", QRCodeProps{Size: 120})
	}, 160, 160)
	if tt.Image() == nil {
		t.Fatal("no frame")
	}
	if countDark(tt.Image()) < 100 {
		t.Fatalf("the code drew %d dark pixels", countDark(tt.Image()))
	}
	if !tt.HasText("QR code") {
		t.Fatalf("the code is not named, texts %v", tt.Texts())
	}
}
