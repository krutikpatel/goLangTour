package main

import "golang.org/x/tour/pic"

type Image struct{}

func main() {
	m := Image{}
	// TODO: implement image.Image on Image, then uncomment the next line.
	// pic.ShowImage(m)
	_ = m
	_ = pic.ShowImage
}
