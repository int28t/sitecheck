package main

import (
	"bufio"
	"fmt"
	"net/http"
	"os"
	"time"
)

func checkURL(url string) (time.Duration, error) {
	start := time.Now()
	resp, err := http.Get(url)
	t := time.Since(start)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	fmt.Fprint(os.Stdout, url, "\t", resp.StatusCode, "\t", t.Milliseconds(), "мс", "\n")
	return t, nil
}

func run() int {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "sitecheck: expected one file argument")
		return 2
	}

	path := os.Args[1]

	file, err := os.Open(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, "sitecheck:", err)
		return 1
	}
	defer file.Close()

	links := make([]string, 0)
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		links = append(links, scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		fmt.Fprintln(os.Stderr, "sitecheck:", err)
		return 1
	}

	if len(links) == 0 {
		fmt.Fprintln(os.Stderr, "sitecheck: URL list is empty")
		return 1
	}

	responded := 0
	var totalTime time.Duration

	for _, url := range links {
		elapsed, err := checkURL(url)
		if err != nil {
			fmt.Fprintln(os.Stderr, "sitecheck:", err)
			continue
		}
		totalTime += elapsed
		responded++
	}

	fmt.Fprintln(os.Stdout, "Проверено:", len(links))
	fmt.Fprintln(os.Stdout, "Ответили: ", responded)
	fmt.Fprint(os.Stdout, "Среднее время ответа: ")

	if responded > 0 {
		average := totalTime / time.Duration(responded)
		fmt.Fprint(os.Stdout, average.Milliseconds(), "мс", "\n")
	} else {
		fmt.Fprint(os.Stdout, "-\n")
	}

	return 0
}

func main() {
	os.Exit(run())
}
