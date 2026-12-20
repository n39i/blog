// Command strip-html-extension rewrites internal .html URLs in Hugo output.
//
// Hugo's uglyURLs mode publishes posts as /slug.html. GitHub Pages also
// serves that file at /slug, so rewriting internal links, canonical URLs,
// the sitemap, RSS, and the search index gives extensionless URLs without
// a trailing slash. External .html links are left untouched.
package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var (
	// Absolute URLs on the production domain or the temporary project URL.
	absolute = regexp.MustCompile(`(https://(?:l4t3x\.site|n39i\.github\.io/blog)(?:/[^"'\s<>]*?))\.html((?:[?#][^"'\s<>]*)?["'\s<>])`)
	// Root-relative URLs in attributes, meta refresh, JSON, etc.
	relative = regexp.MustCompile(`(["'=(\s]/[^"'\s<>]*?)\.html((?:[?#][^"'\s<>]*)?["'\s<>])`)
	index    = regexp.MustCompile(`(["'=(\s])/index\.html(["'\s<>?#])`)
)

func rewrite(text string) string {
	text = strings.ReplaceAll(text, "https://l4t3x.site/index.html", "https://l4t3x.site/")
	text = strings.ReplaceAll(text, "https://n39i.github.io/blog/index.html", "https://n39i.github.io/blog/")
	text = index.ReplaceAllString(text, "$1/$2")
	text = absolute.ReplaceAllString(text, "$1$2")
	text = relative.ReplaceAllString(text, "$1$2")
	return text
}

func main() {
	root := "public"
	if len(os.Args) > 1 {
		root = os.Args[1]
	}
	changed := 0
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		switch strings.ToLower(filepath.Ext(path)) {
		case ".html", ".xml", ".json", ".txt":
		default:
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		updated := rewrite(string(data))
		if updated == string(data) {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		if err := os.WriteFile(path, []byte(updated), info.Mode().Perm()); err != nil {
			return err
		}
		changed++
		return nil
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("rewrote internal .html URLs in %d files under %s\n", changed, root)
}
