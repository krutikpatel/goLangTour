# Exercise: Web Crawler

*Concurrency · lesson 9*

In this exercise you'll use Go's concurrency features to parallelize a web crawler.

Modify the `Crawl` function to fetch URLs in parallel without fetching the same URL twice.

*Hint*: you can keep a cache of the URLs that have been fetched on a map, but maps alone are not
safe for concurrent use!

## Run it

```sh
go run ./07-concurrency/09-exercise-web-crawler
```

Edit [`main.go`](main.go) and run it again. Original page: https://go.dev/tour/concurrency/10
