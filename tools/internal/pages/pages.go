// Package pages finds the site's hand-written pages, for the tools that hold them to what they
// describe.
package pages

import (
	"io/fs"
	"os"
	"path/filepath"
)

// Hand calls fn with every hand-written page under docs: the reference is refgen's own.
func Hand(docs string, fn func(path string, raw []byte) error) error {
	return filepath.WalkDir(docs, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && d.Name() == "reference" {
			return fs.SkipDir
		}
		if d.IsDir() || !page(path) {
			return nil
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return fn(path, raw)
	})
}

// page says whether a file is one of the site's pages: Markdown, or MDX for the pages that use
// a component.
func page(path string) bool {
	ext := filepath.Ext(path)
	return ext == ".md" || ext == ".mdx"
}
