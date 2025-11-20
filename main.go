package main

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/nfnt/resize"
)

// 检查是否是 PNG 文件
func isPngFile(filename string) bool {
	ext := strings.ToLower(filepath.Ext(filename))
	return ext == ".png"
}

// 加载图片
func loadImage(path string) (image.Image, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	img, err := png.Decode(file)
	if err != nil {
		return nil, err
	}
	return img, nil
}

// 保存 PNG 图片
func saveImage(img image.Image, path string) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()
	return png.Encode(file, img)
}

// 根据目标尺寸等比例缩放源图
func scaleToFit(src image.Image, targetW, targetH int) image.Image {
	srcBounds := src.Bounds()
	srcW := srcBounds.Dx()
	srcH := srcBounds.Dy()

	// 计算等比例缩放后的尺寸
	scaleW := float64(targetW)
	scaleH := float64(targetH)
	ratioW := scaleW / float64(srcW)
	ratioH := scaleH / float64(srcH)
	scale := ratioW
	if ratioH < ratioW {
		scale = ratioH
	}

	newW := uint(float64(srcW) * scale)
	newH := uint(float64(srcH) * scale)

	return resize.Resize(newW, newH, src, resize.Lanczos3)
}

// 把缩放后的图片居中绘制到透明背景
func centerImageOnCanvas(img image.Image, targetW, targetH int) *image.RGBA {
	canvas := image.NewRGBA(image.Rect(0, 0, targetW, targetH))

	// 创建透明背景
	draw.Draw(canvas, canvas.Bounds(), &image.Uniform{color.RGBA{0, 0, 0, 0}}, image.Point{}, draw.Src)

	// 计算居中坐标
	imgBounds := img.Bounds()
	x := (targetW - imgBounds.Dx()) / 2
	y := (targetH - imgBounds.Dy()) / 2

	// 绘制
	draw.Draw(canvas, imgBounds.Add(image.Point{X: x, Y: y}), img, image.Point{}, draw.Over)
	return canvas
}

func Handler(srcDir string, outDir string, source string) {
	// 创建输出目录
	if err := os.MkdirAll(outDir, os.ModePerm); err != nil {
		log.Fatalf("创建输出目录失败: %v", err)
	}

	// 加载源图片
	srcImg, err := loadImage(source)
	if err != nil {
		log.Fatalf("加载源图片失败: %v", err)
	}

	// 遍历 PNG 文件
	err = filepath.Walk(srcDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// 跳过目录
		if info.IsDir() {
			return nil
		}

		// 只处理 PNG
		if !isPngFile(info.Name()) {
			return nil
		}

		// 获取当前参考图片的尺寸
		refImg, err := loadImage(path)
		if err != nil {
			log.Printf("读取图片失败: %s, 错误: %v", path, err)
			return nil
		}
		bounds := refImg.Bounds()
		targetW := bounds.Dx()
		targetH := bounds.Dy()

		// 按目标尺寸等比例缩放源图
		scaled := scaleToFit(srcImg, targetW, targetH)

		// 居中到透明背景
		finalImg := centerImageOnCanvas(scaled, targetW, targetH)

		// 输出路径
		outPath := filepath.Join(outDir, info.Name())

		// 保存
		if err := saveImage(finalImg, outPath); err != nil {
			log.Printf("保存图片失败: %s, 错误: %v", outPath, err)
		} else {
			fmt.Printf("生成图片: %s (%dx%d)\n", outPath, targetW, targetH)
		}
		return nil
	})

	if err != nil {
		log.Fatalf("遍历目录失败: %v", err)
	}

	fmt.Println("所有图片处理完成 ✅")
}

func main() {
	// 依照这个目录修改大小
	srcDir := "D:/Develop/GitPack/build/windows/x64/runner/Release/Images1"
	// 输出在这个目录下
	outDir := "D:/Develop/GitPack/build/windows/x64/runner/Release/Images"
	// 源图片位置
	sourceImagePath := "D:/Develop/GitPack/assets/icon.png"

	Handler(srcDir, outDir, sourceImagePath)
}
