package core

import (
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"os"
	"strings"
	"time"
	"github.com/signintech/gopdf"
)

type MergeConfig struct {
	Images          []string
	MergeType       string
	BgColor         uint
	OutputFileName  string
	OutputImageType string
}

func Merge(config MergeConfig) error {

	var (
		img    image.Image
		images []image.Image
		file   *os.File
		err    error
	)

	//measurement variables
	var (
		finalImgRectangle   image.Rectangle
		maxVerticalLength   int
		maxHorizontalLength int
		verticalLength      int
		horizontalLength    int
		imgMaxBounds        image.Point // no imgMinBounds because it is (0,0) for a new file
	)

	images = make([]image.Image, len(config.Images))

	//Decode all the Images
	for idx, imagePath := range config.Images {
		file, err = os.Open(imagePath)
		if err != nil {
			return err
		}

		img, _, err = image.Decode(file)
		file.Close()

		if err != nil {
			return err
		}
		images[idx] = img
		imgMaxBounds = img.Bounds().Max
		maxVerticalLength = max(maxVerticalLength, imgMaxBounds.Y)
		maxHorizontalLength = max(maxHorizontalLength, imgMaxBounds.X)
		verticalLength += imgMaxBounds.Y
		horizontalLength += imgMaxBounds.X
	}

	// mergeType should be either horizontal or vertical
	if config.MergeType == "horizontal" {
		finalImgRectangle.Max.X = horizontalLength
		finalImgRectangle.Max.Y = maxVerticalLength
	} else {
		finalImgRectangle.Max.X = maxHorizontalLength
		finalImgRectangle.Max.Y = verticalLength
	}

	finalImg := image.NewRGBA(finalImgRectangle)
	
	setBgColor(finalImg, config.BgColor)
	copyImages(finalImg, images, config.MergeType)

	if config.OutputFileName != "" {
		var outputFile string = strings.Join([]string{config.OutputFileName, config.OutputImageType}, ".")
		file, err = os.Create(outputFile)
	} else {
		var unixTimeSeconds string = fmt.Sprintf("%d", time.Now().Unix())
		var outputFile string = strings.Join([]string{unixTimeSeconds, config.OutputImageType}, ".")
		file, err = os.Create(outputFile)
		defer file.Close()
	}

	if err != nil {
		return err
	}

	if config.OutputImageType == "png" {
		err = png.Encode(file, finalImg)
	}

	if config.OutputImageType == "jpg" || config.OutputImageType == "jpeg" {
		err = jpeg.Encode(file, finalImg, nil) // nil to set default quality : 80
	}
	
	if config.OutputImageType == "pdf" {
		pdf := gopdf.GoPdf{}
		pdf.Start(gopdf.Config{PageSize:*gopdf.PageSizeA4})
		pdf.AddPage()
		pdfWidth,pdfHeight := gopdf.PageSizeA4.W , gopdf.PageSizeA4.H
		imgWidth,imgHeight := float64(finalImgRectangle.Dx()) , float64(finalImgRectangle.Dy())

		// scale down the image when it does not fit in pdf page
		var scale float64 = 1.0
		if imgWidth > pdfWidth || imgHeight > pdfHeight {
			scale = min(pdfWidth/imgWidth , pdfHeight/imgHeight)
		}
		finalImgWidth , finalImgHeight := imgWidth*scale,imgHeight*scale
		
		// position of image in PDF adjust to middle
		imgStartX , imgStartY := (pdfWidth - finalImgWidth)/2,(pdfHeight - finalImgHeight)/2
		err = pdf.ImageFrom(finalImg,imgStartX,imgStartY,&gopdf.Rect{W:finalImgWidth, H:finalImgHeight})
		if err != nil {
			return err
		}
		_,err = pdf.WriteTo(file)
	}
	
	if err != nil {
		return err
	}

	return nil

}

func setBgColor(img *image.RGBA, hexvalue uint) {
	//extract RGB
	var blue uint8 = uint8(hexvalue & 0xFF)
	var green uint8 = uint8((hexvalue >> 8) & 0xFF)
	var red uint8 = uint8((hexvalue >> 8) & 0xFF)
	var alpha uint8 = 255 //currently it support opqaue
	var imgLength = len(img.Pix)
	for idx := 0; idx < imgLength; idx += 4 {
		img.Pix[idx] = red
		img.Pix[idx+1] = green
		img.Pix[idx+2] = blue
		img.Pix[idx+3] = alpha
	}

}

func copyImages(finalImg *image.RGBA, images []image.Image, mergeType string) {
	var hoffset = 0
	var voffset = 0
	for _, img := range images {
		imgBounds := img.Bounds()
		for i := imgBounds.Min.X; i < imgBounds.Max.X; i++ {
			for j := imgBounds.Min.Y; j < imgBounds.Max.Y; j++ {
				finalImg.Set(hoffset+i, voffset+j, img.At(i, j))
			}
		}
		if mergeType == "horizontal" {
			hoffset += (imgBounds.Max.X + 1)
		} else {
			voffset += (imgBounds.Max.Y + 1)
		}
	}
}
