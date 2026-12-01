package main

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestScaffold(t *testing.T) {
	root := t.TempDir()
	templateDir := filepath.Join(root, "src", "2024", "day00")
	if err := os.MkdirAll(templateDir, 0755); err != nil {
		t.Fatal(err)
	}
	template := []byte("package main\n")
	if err := os.WriteFile(filepath.Join(templateDir, "solution.go"), template, 0644); err != nil {
		t.Fatal(err)
	}
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		if r.URL.Path != "/2026/day/1" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		fmt.Fprint(w, `<pre><code>outside</code></pre><article class="day-desc"><pre><code>a &lt; <em>b</em>
</code></pre><pre><code>second
</code></pre></article>`)
	}))
	defer server.Close()

	var output bytes.Buffer
	if err := scaffold(root, server.URL, 2026, 1, 1, server.Client(), &output); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(root, "src", "2026", "day01")
	for name, want := range map[string]string{
		"solution.go": string(template),
		"input.txt":   "",
		"example.txt": "a < b\n",
	} {
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil || string(data) != want {
			t.Errorf("%s = %q, err = %v; want %q", name, data, err, want)
		}
	}
	inputPath := filepath.Join(dir, "input.txt")
	if err := os.WriteFile(inputPath, []byte("my input\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := scaffold(root, server.URL, 2026, 1, 2, server.Client(), &output); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(inputPath)
	if err != nil || string(data) != "my input\n" {
		t.Fatalf("existing input changed: %q, %v", data, err)
	}
	data, err = os.ReadFile(filepath.Join(dir, "example.txt"))
	if err != nil || string(data) != "a < b\n" || requests != 1 {
		t.Fatalf("existing example changed or refetched: %q, %v, requests=%d", data, err, requests)
	}
}

func TestFetchExample(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/missing":
			http.Error(w, "not unlocked", http.StatusNotFound)
		case "/empty":
			fmt.Fprint(w, `<article class="day-desc"><pre><code></code></pre></article>`)
		default:
			fmt.Fprint(w, `<article class="day-desc"><pre><code>first</code></pre><pre><code>second &amp; more</code></pre></article>`)
		}
	}))
	defer server.Close()
	data, err := fetchExample(server.Client(), server.URL, 2)
	if err != nil || string(data) != "second & more" {
		t.Fatalf("second example = %q, %v", data, err)
	}
	for _, tc := range []struct {
		path   string
		number int
		want   string
	}{
		{"/missing", 1, "404"},
		{"/", 3, "found 2"},
		{"/empty", 1, "empty"},
	} {
		_, err := fetchExample(server.Client(), server.URL+tc.path, tc.number)
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("fetch %s: got %v; want error containing %q", tc.path, err, tc.want)
		}
	}
}

func TestScaffoldRejectsInvalidArguments(t *testing.T) {
	for _, args := range [][3]int{{2014, 1, 1}, {2026, 0, 1}, {2026, 26, 1}, {2026, 1, 0}} {
		err := scaffold(t.TempDir(), "http://unused", args[0], args[1], args[2], http.DefaultClient, &bytes.Buffer{})
		if err == nil {
			t.Errorf("accepted invalid arguments: %v", args)
		}
	}
}
