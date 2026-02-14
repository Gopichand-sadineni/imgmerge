package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
	"imgmerge/core"
)

func main() {

	var (
		mergeType      = flag.String("t", "vertical", "Indicates the direction to merge the images [horizontal | vertical]")
		bgColor        = flag.Uint("bg", 0xffffff, "To set background color of extra space after merge\nUse HEX values like 0xffffff (white),0x000000 (black)")
		outputFileName = flag.String("n", "", "To set the output file name , donot use extension just specifyName (default \"UNIX TIME STAMP\")")
		outputFileType = flag.String("ot", "jpg", "To set the output  file type [jpg/jpeg | png | pdf]")
	)
	setUsage()
	
	imgs, flagArgs := parseImages()
	flag.CommandLine.Parse(flagArgs)
	
	if len(imgs) == 0{
		fmt.Println("Error: atleast one Image should be provided")
		flag.Usage()
		os.Exit(2)
	}
	validateMergeType(*mergeType)
	validateOutputFileType(*outputFileType)
	
	config := core.MergeConfig{}
	config.Images = imgs
	config.MergeType = *mergeType
	config.BgColor = *bgColor
	config.OutputFileName = *outputFileName
	config.OutputImageType = *outputFileType
	
	err := core.Merge(config)
	if err != nil{
		fmt.Fprintln(os.Stderr,err)
		os.Exit(1)
	}
	fmt.Println("Done 👍")
	fmt.Println("Share your FeedBack or make a PR😊")
}

// return images and other flag args
func parseImages() ([]string, []string) {
	var imgs []string
	var args = os.Args[1:]
	for idx, arg := range args {
		if strings.HasPrefix(arg, "-") {
			return imgs, args[idx:]
		}
		imgs = append(imgs, arg)
	}
	return imgs, nil
}


func validateMergeType(mergeType string){
	if mergeType != "horizontal" && mergeType != "vertical" {
		fmt.Println("Error : merge type should be horizontal or vertical, passed",mergeType)
		os.Exit(2)
	}
}

func validateOutputFileType(outputFileType string){
	switch outputFileType {
		case "jpg","jpeg","png","pdf":return
		default:
			fmt.Println("ERROR: Not supported output file type",outputFileType)
			os.Exit(2)
	}
}

func setUsage() {
	flag.Usage = func() {
		w := os.Stderr
		fmt.Fprintln(w, "imgmerge – merge images into one")
		fmt.Fprintln(w)
		fmt.Fprintln(w, "Usage:")
		fmt.Fprintln(w, "  imgmerge <image...> [flags]")
		fmt.Fprintln(w)
		fmt.Fprintln(w, "Examples:")
		fmt.Fprintln(w, "  imgmerge img1.jpg img2.png -t horizontal")
		fmt.Fprintln(w, "  imgmerge img1.jpg img2.jpg -n result -ot pdf")
		fmt.Fprintln(w)
		fmt.Fprintln(w, "Flags:")
		flag.PrintDefaults()
	}
}
