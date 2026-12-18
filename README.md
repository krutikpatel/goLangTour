# A Tour of Go, runnable locally

Every page of [A Tour of Go](https://go.dev/tour) as its own small program. Each lesson folder has the lesson text in `README.md` and the code in `main.go`, so you can read, edit and run it on your own machine instead of in the browser.

## Getting started

1. [Install Go](https://go.dev/doc/install) (1.22 or newer).
2. Clone this repo and run any lesson from the repo root:

```sh
git clone https://github.com/krutikpatel/goLangTour.git
cd goLangTour
go run ./01-welcome/01-hello
```

3. Open the lesson's `README.md`, edit its `main.go`, and run it again.

A few notes on running locally:

- **Exercises are starter code only.** There are no solutions in this repo. Each exercise has a `// TODO` where your code goes, and some lines are commented out until your code exists. This keeps `go build ./...` passing.
- Two lessons (`02-basics/03-exported-names` and `05-methods/09-interfaces`) show a compile error on the website. Here the line that causes the error is commented out; uncomment it to see the error.
- The image exercises print `IMAGE:...` data, which the website turns into a picture. Locally you see the raw text.
- The tour's helper packages (`golang.org/x/tour/pic`, `wc`, `reader`, `tree`) are pulled in through `go.mod` automatically.

## Contents

### [Welcome!](01-welcome/)

Learn how to use this tour: including how to navigate the different lessons and how to run code.

1. [Hello, 世界](01-welcome/01-hello/) · `go run ./01-welcome/01-hello`

### [Packages, variables, and functions.](02-basics/)

Learn the basic components of any Go program.

1. [Packages](02-basics/01-packages/) · `go run ./02-basics/01-packages`
2. [Imports](02-basics/02-imports/) · `go run ./02-basics/02-imports`
3. [Exported names](02-basics/03-exported-names/) · `go run ./02-basics/03-exported-names`
4. [Functions](02-basics/04-functions/) · `go run ./02-basics/04-functions`
5. [Functions continued](02-basics/05-functions-continued/) · `go run ./02-basics/05-functions-continued`
6. [Multiple results](02-basics/06-multiple-results/) · `go run ./02-basics/06-multiple-results`
7. [Named return values](02-basics/07-named-results/) · `go run ./02-basics/07-named-results`
8. [Variables](02-basics/08-variables/) · `go run ./02-basics/08-variables`
9. [Variables with initializers](02-basics/09-variables-with-initializers/) · `go run ./02-basics/09-variables-with-initializers`
10. [Short variable declarations](02-basics/10-short-variable-declarations/) · `go run ./02-basics/10-short-variable-declarations`
11. [Basic types](02-basics/11-basic-types/) · `go run ./02-basics/11-basic-types`
12. [Zero values](02-basics/12-zero/) · `go run ./02-basics/12-zero`
13. [Type conversions](02-basics/13-type-conversions/) · `go run ./02-basics/13-type-conversions`
14. [Type inference](02-basics/14-type-inference/) · `go run ./02-basics/14-type-inference`
15. [Constants](02-basics/15-constants/) · `go run ./02-basics/15-constants`
16. [Numeric Constants](02-basics/16-numeric-constants/) · `go run ./02-basics/16-numeric-constants`

### [Flow control statements: for, if, else, switch and defer](03-flowcontrol/)

Learn how to control the flow of your code with conditionals, loops, switches and defers.

1. [For](03-flowcontrol/01-for/) · `go run ./03-flowcontrol/01-for`
2. [For continued](03-flowcontrol/02-for-continued/) · `go run ./03-flowcontrol/02-for-continued`
3. [For is Go's "while"](03-flowcontrol/03-for-is-gos-while/) · `go run ./03-flowcontrol/03-for-is-gos-while`
4. [Forever](03-flowcontrol/04-forever/) · `go run ./03-flowcontrol/04-forever`
5. [If](03-flowcontrol/05-if/) · `go run ./03-flowcontrol/05-if`
6. [If with a short statement](03-flowcontrol/06-if-with-a-short-statement/) · `go run ./03-flowcontrol/06-if-with-a-short-statement`
7. [If and else](03-flowcontrol/07-if-and-else/) · `go run ./03-flowcontrol/07-if-and-else`
8. [Exercise: Loops and Functions](03-flowcontrol/08-exercise-loops-and-functions/) · `go run ./03-flowcontrol/08-exercise-loops-and-functions`
9. [Switch](03-flowcontrol/09-switch/) · `go run ./03-flowcontrol/09-switch`
10. [Switch evaluation order](03-flowcontrol/10-switch-evaluation-order/) · `go run ./03-flowcontrol/10-switch-evaluation-order`
11. [Switch with no condition](03-flowcontrol/11-switch-with-no-condition/) · `go run ./03-flowcontrol/11-switch-with-no-condition`
12. [Defer](03-flowcontrol/12-defer/) · `go run ./03-flowcontrol/12-defer`
13. [Stacking defers](03-flowcontrol/13-defer-multi/) · `go run ./03-flowcontrol/13-defer-multi`

### [More types: structs, slices, and maps.](04-moretypes/)

Learn how to define types based on existing ones: this lesson covers structs, arrays, slices, and maps.

1. [Pointers](04-moretypes/01-pointers/) · `go run ./04-moretypes/01-pointers`
2. [Structs](04-moretypes/02-structs/) · `go run ./04-moretypes/02-structs`
3. [Struct Fields](04-moretypes/03-struct-fields/) · `go run ./04-moretypes/03-struct-fields`
4. [Pointers to structs](04-moretypes/04-struct-pointers/) · `go run ./04-moretypes/04-struct-pointers`
5. [Struct Literals](04-moretypes/05-struct-literals/) · `go run ./04-moretypes/05-struct-literals`
6. [Arrays](04-moretypes/06-array/) · `go run ./04-moretypes/06-array`
7. [Slices](04-moretypes/07-slices/) · `go run ./04-moretypes/07-slices`
8. [Slices are like references to arrays](04-moretypes/08-slices-pointers/) · `go run ./04-moretypes/08-slices-pointers`
9. [Slice literals](04-moretypes/09-slice-literals/) · `go run ./04-moretypes/09-slice-literals`
10. [Slice defaults](04-moretypes/10-slice-bounds/) · `go run ./04-moretypes/10-slice-bounds`
11. [Slice length and capacity](04-moretypes/11-slice-len-cap/) · `go run ./04-moretypes/11-slice-len-cap`
12. [Nil slices](04-moretypes/12-nil-slices/) · `go run ./04-moretypes/12-nil-slices`
13. [Creating a slice with make](04-moretypes/13-making-slices/) · `go run ./04-moretypes/13-making-slices`
14. [Slices of slices](04-moretypes/14-slices-of-slice/) · `go run ./04-moretypes/14-slices-of-slice`
15. [Appending to a slice](04-moretypes/15-append/) · `go run ./04-moretypes/15-append`
16. [Range](04-moretypes/16-range/) · `go run ./04-moretypes/16-range`
17. [Range continued](04-moretypes/17-range-continued/) · `go run ./04-moretypes/17-range-continued`
18. [Exercise: Slices](04-moretypes/18-exercise-slices/) · `go run ./04-moretypes/18-exercise-slices`
19. [Maps](04-moretypes/19-maps/) · `go run ./04-moretypes/19-maps`
20. [Map literals](04-moretypes/20-map-literals/) · `go run ./04-moretypes/20-map-literals`
21. [Map literals continued](04-moretypes/21-map-literals-continued/) · `go run ./04-moretypes/21-map-literals-continued`
22. [Mutating Maps](04-moretypes/22-mutating-maps/) · `go run ./04-moretypes/22-mutating-maps`
23. [Exercise: Maps](04-moretypes/23-exercise-maps/) · `go run ./04-moretypes/23-exercise-maps`
24. [Function values](04-moretypes/24-function-values/) · `go run ./04-moretypes/24-function-values`
25. [Function closures](04-moretypes/25-function-closures/) · `go run ./04-moretypes/25-function-closures`
26. [Exercise: Fibonacci closure](04-moretypes/26-exercise-fibonacci-closure/) · `go run ./04-moretypes/26-exercise-fibonacci-closure`

### [Methods and interfaces](05-methods/)

This lesson covers methods and interfaces, the constructs that define objects and their behavior.

1. [Methods](05-methods/01-methods/) · `go run ./05-methods/01-methods`
2. [Methods are functions](05-methods/02-methods-funcs/) · `go run ./05-methods/02-methods-funcs`
3. [Methods continued](05-methods/03-methods-continued/) · `go run ./05-methods/03-methods-continued`
4. [Pointer receivers](05-methods/04-methods-pointers/) · `go run ./05-methods/04-methods-pointers`
5. [Pointers and functions](05-methods/05-methods-pointers-explained/) · `go run ./05-methods/05-methods-pointers-explained`
6. [Methods and pointer indirection](05-methods/06-indirection/) · `go run ./05-methods/06-indirection`
7. [Methods and pointer indirection (2)](05-methods/07-indirection-values/) · `go run ./05-methods/07-indirection-values`
8. [Choosing a value or pointer receiver](05-methods/08-methods-with-pointer-receivers/) · `go run ./05-methods/08-methods-with-pointer-receivers`
9. [Interfaces](05-methods/09-interfaces/) · `go run ./05-methods/09-interfaces`
10. [Interfaces are implemented implicitly](05-methods/10-interfaces-are-satisfied-implicitly/) · `go run ./05-methods/10-interfaces-are-satisfied-implicitly`
11. [Interface values](05-methods/11-interface-values/) · `go run ./05-methods/11-interface-values`
12. [Interface values with nil underlying values](05-methods/12-interface-values-with-nil/) · `go run ./05-methods/12-interface-values-with-nil`
13. [Nil interface values](05-methods/13-nil-interface-values/) · `go run ./05-methods/13-nil-interface-values`
14. [The empty interface](05-methods/14-empty-interface/) · `go run ./05-methods/14-empty-interface`
15. [Type assertions](05-methods/15-type-assertions/) · `go run ./05-methods/15-type-assertions`
16. [Type switches](05-methods/16-type-switches/) · `go run ./05-methods/16-type-switches`
17. [Stringers](05-methods/17-stringer/) · `go run ./05-methods/17-stringer`
18. [Exercise: Stringers](05-methods/18-exercise-stringer/) · `go run ./05-methods/18-exercise-stringer`
19. [Errors](05-methods/19-errors/) · `go run ./05-methods/19-errors`
20. [Exercise: Errors](05-methods/20-exercise-errors/) · `go run ./05-methods/20-exercise-errors`
21. [Readers](05-methods/21-reader/) · `go run ./05-methods/21-reader`
22. [Exercise: Readers](05-methods/22-exercise-reader/) · `go run ./05-methods/22-exercise-reader`
23. [Exercise: rot13Reader](05-methods/23-exercise-rot-reader/) · `go run ./05-methods/23-exercise-rot-reader`
24. [Images](05-methods/24-images/) · `go run ./05-methods/24-images`
25. [Exercise: Images](05-methods/25-exercise-images/) · `go run ./05-methods/25-exercise-images`

### [Generics](06-generics/)

Go supports generic programming using type parameters. This lesson shows some examples for employing generics in your code.

1. [Type parameters](06-generics/01-index/) · `go run ./06-generics/01-index`
2. [Generic types](06-generics/02-list/) · `go run ./06-generics/02-list`

### [Concurrency](07-concurrency/)

Go provides concurrency constructions as part of the core language. This lesson presents them and gives some examples on how they can be used.

1. [Goroutines](07-concurrency/01-goroutines/) · `go run ./07-concurrency/01-goroutines`
2. [Channels](07-concurrency/02-channels/) · `go run ./07-concurrency/02-channels`
3. [Buffered Channels](07-concurrency/03-buffered-channels/) · `go run ./07-concurrency/03-buffered-channels`
4. [Range and Close](07-concurrency/04-range-and-close/) · `go run ./07-concurrency/04-range-and-close`
5. [Select](07-concurrency/05-select/) · `go run ./07-concurrency/05-select`
6. [Default Selection](07-concurrency/06-default-selection/) · `go run ./07-concurrency/06-default-selection`
7. [Exercise: Equivalent Binary Trees](07-concurrency/07-exercise-equivalent-binary-trees/) · `go run ./07-concurrency/07-exercise-equivalent-binary-trees`
8. [sync.Mutex](07-concurrency/08-mutex-counter/) · `go run ./07-concurrency/08-mutex-counter`
9. [Exercise: Web Crawler](07-concurrency/09-exercise-web-crawler/) · `go run ./07-concurrency/09-exercise-web-crawler`

## Practice

Bigger exercises that combine several tour topics, each spread over a few files with tests to check your work.

1. [Library inventory](practice/01-library/) (arrays, slices, structs, functions) · `go test ./practice/01-library`
2. [Payment processor](practice/02-payments/) (methods, interfaces, errors, maps) · `go test ./practice/02-payments`
3. [Shapes, write it yourself](practice/03-shapes/) (structs, methods, interfaces; empty files, about 45 min) · `go test ./practice/03-shapes`

## Credits and license

The lesson text and code come from A Tour of Go, part of [golang/website](https://github.com/golang/website/tree/master/_content/tour), copyright 2009 The Go Authors, used under the BSD 3-clause license in [LICENSE](LICENSE). This repo reorganizes it into one folder per lesson; the only code changes are removed build tags and the small stubs described above so that everything compiles. This repo is not affiliated with or endorsed by the Go project.
