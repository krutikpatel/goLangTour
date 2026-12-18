package main

// TASK 6: put it all together in main.
//
// Write func main() that does these steps, in order:
//
// 1. Call NewRect(0, 5). It fails: print the error with
//        fmt.Println("error:", err)
//
// 2. Make c := Circle{Radius: 1}, call c.Scale(2), then print it with
//        fmt.Println("scaled:", c)
//    Thanks to String() this prints "scaled: circle(r=2.0)".
//
// 3. Build a []Shape holding, in this order:
//        a Rect from NewRect(4, 2)
//        Circle{Radius: 1.5}
//        a Square from NewSquare(3)
//        c (the scaled circle from step 2)
//    These calls cannot fail, so you may ignore their errors with _.
//
// 4. Loop over the slice and print one line per shape with exactly
//        fmt.Printf("%-8s %-10s area %6.2f   perimeter %6.2f\n",
//            s.Name(), Dimensions(s), s.Area(), s.Perimeter())
//
// 5. Find the biggest shape with Largest, and print its name and size:
//        fmt.Println("largest:", big.Name(), Dimensions(big))
//
// 6. Print the total area with 2 decimal places:
//        fmt.Printf("total area: %.2f\n", TotalArea(shapes))
//
// The full expected output is at the bottom of README.md. Check it with
// (from the repo root):
//
//	go run ./practice/03-shapes
//	go test ./practice/03-shapes      // runs every task's test
