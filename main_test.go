package main

import "testing"

func TestHexToRGB(t *testing.T) {
	r, g, b, err := hexToRGB("#1a2b3c")
	if err != nil {
		t.Fatal(err)
	}
	if r != 26 || g != 43 || b != 60 {
		t.Errorf("期望 26 43 60, 得到 %d %d %d", r, g, b)
	}
}

func TestRGBToHex(t *testing.T) {
	h, err := rgbToHex(26, 43, 60)
	if err != nil {
		t.Fatal(err)
	}
	if h != "#1a2b3c" {
		t.Errorf("期望 #1a2b3c, 得到 %q", h)
	}
}

func TestRGBToHexRange(t *testing.T) {
	if _, err := rgbToHex(300, 0, 0); err == nil {
		t.Error("超出 255 应报错")
	}
}

func TestHexToRGBBad(t *testing.T) {
	if _, _, _, err := hexToRGB("#123"); err == nil {
		t.Error("长度不对应报错")
	}
}
