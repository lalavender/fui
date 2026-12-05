package fui

import (
	"bytes"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestWatermarkRepeatsTextOverTheBody(t *testing.T) {
	body := func(c *ui.Context) {
		fc := New(c, Light())
		ui.Column(fc.Context).Padding(20).Children(func() {
			Subtitle2(fc, "Quarterly report")
		})
	}
	watermarked := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		Watermark(fc, func() {
			ui.Column(fc.Context).Padding(20).Children(func() {
				Subtitle2(fc, "Quarterly report")
			})
		}, WatermarkProps{Text: "CONFIDENTIAL"})
	}, 360, 240)
	plain := ui.NewTester(body, 360, 240)
	if !watermarked.HasText("Quarterly report") {
		t.Fatalf("the body does not show, texts %v", watermarked.Texts())
	}
	img, bare := watermarked.Image(), plain.Image()
	if img == nil || bare == nil {
		t.Fatal("no frame")
	}
	if bytes.Equal(img.Pix, bare.Pix) {
		t.Fatal("the watermark drew nothing over the body")
	}
}

func TestWatermarkTakesNoPointer(t *testing.T) {
	clicked := false
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		Watermark(fc, func() {
			Button(fc, "Sign", ButtonProps{OnClick: func() { clicked = true }})
		}, WatermarkProps{Text: "DRAFT"})
	}, 320, 160)
	if err := tt.Click("Sign"); err != nil {
		t.Fatalf("the watermark took the click: %v", err)
	}
	if !clicked {
		t.Fatal("the click did not reach the button")
	}
}

func TestWatermarkWithoutTextDrawsTheBodyAlone(t *testing.T) {
	body := func(c *ui.Context) {
		fc := New(c, Light())
		Subtitle2(fc, "Quarterly report")
	}
	empty := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		Watermark(fc, func() { Subtitle2(fc, "Quarterly report") })
	}, 360, 240)
	plain := ui.NewTester(body, 360, 240)
	if !bytes.Equal(empty.Image().Pix, plain.Image().Pix) {
		t.Fatal("a watermark without text drew something")
	}
}
