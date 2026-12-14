package main

import (
	"io"
	"os"
	"strings"
)

type rot13Reader struct {
	r io.Reader
}

func main() {
	s := strings.NewReader("Lbh penpxrq gur pbqr!")
	r := rot13Reader{s}
	// TODO: once rot13Reader has a Read method, uncomment the next line.
	// io.Copy(os.Stdout, &r)
	_, _, _ = r, io.Copy, os.Stdout
}
