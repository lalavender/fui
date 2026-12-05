package fui

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestNewCaptchaCode(t *testing.T) {
	for _, n := range []int{0, 1, 4, 8} {
		code := NewCaptchaCode(n)
		if len(code) != n {
			t.Fatalf("code of %d is %q, %d characters", n, code, len(code))
		}
		for _, r := range code {
			if !strings.ContainsRune(captchaAlphabet, r) {
				t.Fatalf("code %q holds %q, which is not a letter or digit of %q", code, r, captchaAlphabet)
			}
		}
	}
	for _, lookalike := range []string{"I", "O", "B", "S", "Z", "1", "0", "5", "8", "2"} {
		if strings.Contains(captchaAlphabet, lookalike) {
			t.Fatalf("the alphabet holds the lookalike %q", lookalike)
		}
	}
	seen := map[string]bool{}
	for range 20 {
		seen[NewCaptchaCode(6)] = true
	}
	if len(seen) < 19 {
		t.Fatalf("20 codes took %d different values", len(seen))
	}
}

func TestCaptchaRendersTheCode(t *testing.T) {
	draw := func(code string) *ui.Tester {
		return ui.NewTester(func(c *ui.Context) {
			fc := New(c, Light())
			Captcha(fc, code, CaptchaProps{Width: 180, Height: 80})
		}, 220, 120)
	}
	first := draw("AB34")
	if first.Image() == nil {
		t.Fatal("no frame")
	}
	if !first.HasText("Captcha") {
		t.Fatalf("the captcha is not named, texts %v", first.Texts())
	}
	if ink := frameInk(first.Image()); ink < 500 {
		t.Fatalf("the captcha drew %d pixels", ink)
	}
	second := draw("WXYZ")
	if string(first.Image().Pix) == string(second.Image().Pix) {
		t.Fatal("two different codes drew the same challenge")
	}
	if !first.HasText("Captcha") || strings.Contains(strings.Join(first.Texts(), " "), "AB34") {
		t.Fatalf("the code leaks into the accessible texts %v", first.Texts())
	}
}

func TestCaptchaSize(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		Captcha(fc, NewCaptchaCode(4), CaptchaProps{Width: 240, Height: 96})
	}, 300, 160)
	r, ok := tt.Find("Captcha")
	if !ok {
		t.Fatalf("no captcha, texts %v", tt.Texts())
	}
	if r.W != 240 || r.H != 96 {
		t.Fatalf("captcha is %v by %v, want 240 by 96", r.W, r.H)
	}
}
