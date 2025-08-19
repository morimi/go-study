package main

import (
	"fmt"
	"image"
	"image/jpeg"
	"os"
	"path/filepath"

	"golang.org/x/image/draw"
)

// プログラムが実行されると最初に呼び出される関数
func main() {
	fileName := "./sample.jpg"

	// 拡張子を得る
	ext := filepath.Ext(fileName)

	f, err := os.Open(fileName)

	if err != nil {
		panic(err)
	}

	defer f.Close()

	i, _, err := image.Decode(f)

	if err != nil {
		panic(err)
	}

	// 幅と高さを取得
	iRect := i.Bounds()
	iw := float64(iRect.Dx())
	ih := float64(iRect.Dy())

	fmt.Println(iw)
	fmt.Println(ih)

	var width, height int

	if iw > ih {
		width = 300
		height = int(ih * (300 / iw))
	} else {
		width = int(iw * (300 / ih))
		height = 300
	}

	fmt.Println(width)
	fmt.Println(height)

	newImage := image.NewRGBA(image.Rect(0, 0, width, height))
	draw.CatmullRom.Scale(newImage, newImage.Bounds(), i, iRect, draw.Over, nil)

	newFile, err := os.Create("./output" + ext)

	if err != nil {
		panic(err)
	}

	defer newFile.Close()

	if err := jpeg.Encode(newFile, newImage, &jpeg.Options{Quality: 100}); err != nil {
		panic(err)
	}
}
