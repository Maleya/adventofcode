package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/net/html"
)

func main() {
	year := flag.Int("year", time.Now().Year(), "Advent of Code year")
	day := flag.Int("day", 0, "puzzle day")
	example := flag.Int("example", 1, "example code block number, starting at 1")
	flag.Parse()
	if flag.NArg() != 0 {
		fmt.Fprintln(os.Stderr, "unexpected positional arguments")
		os.Exit(1)
	}

	client := &http.Client{Timeout: 15 * time.Second}
	if err := scaffold(".", "https://adventofcode.com", *year, *day, *example, client, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "aoc-fetch:", err)
		os.Exit(1)
	}
}

func scaffold(root, baseURL string, year, day, example int, client *http.Client, out io.Writer) error {
	if year < 2015 || day < 1 || day > 25 || example < 1 {
		return errors.New("year must be at least 2015, day must be 1-25, and example must be at least 1")
	}

	dir := filepath.Join(root, "src", fmt.Sprint(year), fmt.Sprintf("day%02d", day))
	template, err := os.ReadFile(filepath.Join(root, "src", "2024", "day00", "solution.go"))
	if err != nil {
		return fmt.Errorf("read solution template (run from repository root): %w", err)
	}

	examplePath := filepath.Join(dir, "example.txt")
	_, err = os.Stat(examplePath)
	var exampleData []byte
	switch {
	case errors.Is(err, os.ErrNotExist):
		exampleData, err = fetchExample(client, fmt.Sprintf("%s/%d/day/%d", baseURL, year, day), example)
		if err != nil {
			return err
		}
	case err != nil:
		return fmt.Errorf("check example file: %w", err)
	}

	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("create day folder: %w", err)
	}
	files := []struct {
		name string
		data []byte
	}{
		{"solution.go", template},
		{"input.txt", nil},
		{"example.txt", exampleData},
	}
	for _, file := range files {
		path := filepath.Join(dir, file.name)
		created, err := createFile(path, file.data)
		if err != nil {
			return err
		}
		if created {
			fmt.Fprintln(out, "Created", path)
		} else {
			fmt.Fprintln(out, "Kept existing", path)
		}
	}
	if exampleData != nil {
		fmt.Fprintf(out, "Selected example code block %d; check that it is the intended input.\n", example)
	}
	fmt.Fprintln(out, "Add your personal puzzle input to input.txt.")
	return nil
}

func createFile(path string, data []byte) (bool, error) {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if errors.Is(err, os.ErrExist) {
		info, statErr := os.Stat(path)
		if statErr != nil {
			return false, fmt.Errorf("check existing %s: %w", path, statErr)
		}
		if !info.Mode().IsRegular() {
			return false, fmt.Errorf("%s exists but is not a regular file", path)
		}
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("create %s: %w", path, err)
	}
	_, writeErr := file.Write(data)
	closeErr := file.Close()
	if err := errors.Join(writeErr, closeErr); err != nil {
		removeErr := os.Remove(path)
		return false, fmt.Errorf("write %s: %w", path, errors.Join(err, removeErr))
	}
	return true, nil
}

func fetchExample(client *http.Client, url string, number int) ([]byte, error) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("create puzzle request: %w", err)
	}
	req.Header.Set("User-Agent", "github.com/Maleya/adventofcode (example input scaffolder)")
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch puzzle page: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fetch puzzle page: %s", resp.Status)
	}
	doc, err := html.Parse(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("parse puzzle page: %w", err)
	}
	var blocks []*html.Node
	var visit func(*html.Node, bool)
	visit = func(node *html.Node, inArticle bool) {
		if node.Type == html.ElementNode && node.Data == "article" {
			for _, attr := range node.Attr {
				if attr.Key == "class" {
					for _, class := range strings.Fields(attr.Val) {
						if class == "day-desc" {
							inArticle = true
						}
					}
				}
			}
		}
		if inArticle && node.Type == html.ElementNode && node.Data == "code" &&
			node.Parent != nil && node.Parent.Type == html.ElementNode && node.Parent.Data == "pre" {
			blocks = append(blocks, node)
		}
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			visit(child, inArticle)
		}
	}
	visit(doc, false)
	if number > len(blocks) {
		return nil, fmt.Errorf("example code block %d not found (found %d); add the example manually", number, len(blocks))
	}
	var text strings.Builder
	var appendText func(*html.Node)
	appendText = func(node *html.Node) {
		if node.Type == html.TextNode {
			text.WriteString(node.Data)
		}
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			appendText(child)
		}
	}
	appendText(blocks[number-1])
	if text.Len() == 0 {
		return nil, fmt.Errorf("example code block %d is empty; add the example manually", number)
	}
	return []byte(text.String()), nil
}
