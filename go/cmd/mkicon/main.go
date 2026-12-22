// Command mkicon 把任意 PNG/ICO 帧缩放成 MyGo 打包要求的 1024×1024 PNG。
//
// 用 x/image/draw 的 CatmullRom 重采样；仅为打包用途，不进运行时。
package main

import (
	"flag"
	"fmt"
	"image"
	"image/png"
	"os"

	"golang.org/x/image/draw"
)

func main() {
	in := flag.String("in", "", "输入 PNG 路径")
	out := flag.String("out", "", "输出 PNG 路径")
	size := flag.Int("size", 1024, "边长")
	flag.Parse()
	if *in == "" || *out == "" {
		fmt.Fprintln(os.Stderr, "用法: mkicon -in a.png -out resources/icon.png [-size 1024]")
		os.Exit(2)
	}
	f, err := os.Open(*in)
	if err != nil {
		fmt.Fprintln(os.Stderr, "打开失败:", err)
		os.Exit(1)
	}
	defer f.Close()
	src, err := png.Decode(f)
	if err != nil {
		fmt.Fprintln(os.Stderr, "解码失败:", err)
		os.Exit(1)
	}
	dst := image.NewRGBA(image.Rect(0, 0, *size, *size))
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, src.Bounds(), draw.Over, nil)
	o, err := os.Create(*out)
	if err != nil {
		fmt.Fprintln(os.Stderr, "创建失败:", err)
		os.Exit(1)
	}
	defer o.Close()
	if err := png.Encode(o, dst); err != nil {
		fmt.Fprintln(os.Stderr, "编码失败:", err)
		os.Exit(1)
	}
	fmt.Printf("已生成 %s（%dx%d）\n", *out, *size, *size)
}
