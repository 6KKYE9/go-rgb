package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// 把 #rrggbb 解析成三个 0-255 分量。
func hexToRGB(h string) (r, g, b int, err error) {
	h = strings.TrimPrefix(h, "#")
	if len(h) != 6 {
		return 0, 0, 0, fmt.Errorf("需要 6 位十六进制，像 #1a2b3c")
	}
	rv, err := strconv.ParseInt(h[0:2], 16, 0)
	if err != nil {
		return 0, 0, 0, err
	}
	gv, err := strconv.ParseInt(h[2:4], 16, 0)
	if err != nil {
		return 0, 0, 0, err
	}
	bv, err := strconv.ParseInt(h[4:6], 16, 0)
	if err != nil {
		return 0, 0, 0, err
	}
	return int(rv), int(gv), int(bv), nil
}

// 反过来把 rgb 三分量拼成 #rrggbb。
func rgbToHex(r, g, b int) (string, error) {
	for _, v := range []int{r, g, b} {
		if v < 0 || v > 255 {
			return "", fmt.Errorf("每个分量要在 0-255 之间")
		}
	}
	return fmt.Sprintf("#%02x%02x%02x", r, g, b), nil
}

// 粗略的相对亮度，用来决定配黑字还是白字。
func luminance(r, g, b int) float64 {
	return 0.299*float64(r) + 0.587*float64(g) + 0.114*float64(b)
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		fmt.Println("用法: go-rgb #1a2b3c   或   go-rgb 26 43 60")
		return
	}
	if strings.HasPrefix(args[0], "#") || (len(args[0]) == 6 && isHex(args[0])) {
		r, g, b, err := hexToRGB(args[0])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Printf("R:%d G:%d B:%d\n", r, g, b)
		if luminance(r, g, b) > 150 {
			fmt.Println("建议文字色: 黑 (#000000)")
		} else {
			fmt.Println("建议文字色: 白 (#ffffff)")
		}
		return
	}
	if len(args) >= 3 {
		r, _ := strconv.Atoi(args[0])
		g, _ := strconv.Atoi(args[1])
		b, _ := strconv.Atoi(args[2])
		h, err := rgbToHex(r, g, b)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println(h)
		return
	}
	fmt.Println("参数看不懂，给 #rrggbb 或 三个 0-255 数字")
}

func isHex(s string) bool {
	for _, c := range s {
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
			return false
		}
	}
	return true
}
