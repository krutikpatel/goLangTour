package main

import (
	"io"
	"os"
	"strings"
	"testing"
)

// Task 6 test, and the final check: from the repo root run
//
//	go test ./practice/03-shapes

const wantOutput = `error: invalid rect size 0 x 5
scaled: circle(r=2.0)
rect     4.0 x 2.0  area   8.00   perimeter  12.00
circle   r=1.5      area   7.07   perimeter   9.42
square   side=3.0   area   9.00   perimeter  12.00
circle   r=2.0      area  12.57   perimeter  12.57
largest: circle r=2.0
total area: 36.63
`

func TestTask6Main(t *testing.T) {
	// Send os.Stdout into a pipe while main runs, then read what it printed.
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	stdout := os.Stdout
	os.Stdout = w
	main()
	os.Stdout = stdout
	w.Close()
	out, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}

	got := string(out)
	if got == wantOutput {
		return
	}
	gotLines := strings.Split(got, "\n")
	wantLines := strings.Split(wantOutput, "\n")
	for i := 0; i < len(gotLines) || i < len(wantLines); i++ {
		var g, w string
		if i < len(gotLines) {
			g = gotLines[i]
		}
		if i < len(wantLines) {
			w = wantLines[i]
		}
		if g != w {
			t.Errorf("line %d:\n got: %q\nwant: %q", i+1, g, w)
		}
	}
}
