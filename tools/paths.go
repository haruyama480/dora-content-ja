package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// cleanRel is a slash-separated path under original/ or ja/.
// It rejects empty paths, absolute paths, and "." or "..".
func cleanRel(p string) (string, error) {
	p = strings.TrimSpace(p)
	p = strings.ReplaceAll(p, "\\", "/")
	p = strings.TrimRight(p, "/")
	if p == "" {
		return "", fmt.Errorf("パスが空")
	}
	if strings.HasPrefix(p, "/") || filepath.IsAbs(p) {
		return "", fmt.Errorf("%s は絶対パス", p)
	}
	var parts []string
	for _, part := range strings.Split(p, "/") {
		if part == "" || part == "." || part == ".." {
			return "", fmt.Errorf("%s は不正なパス", p)
		}
		parts = append(parts, part)
	}
	return strings.Join(parts, "/"), nil
}

func articleFile(dir string) (string, bool) {
	for _, name := range []string{"index.md", "_index.md"} {
		info, err := os.Stat(filepath.Join(dir, name))
		if err == nil && !info.IsDir() {
			return name, true
		}
	}
	return "", false
}

type articleRef struct {
	rel  string
	file string
}

func walkArticles(root string) ([]articleRef, error) {
	original := filepath.Join(root, "original")
	var refs []articleRef
	err := filepath.WalkDir(original, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			return nil
		}
		file, ok := articleFile(path)
		if !ok {
			return nil
		}
		rel, err := filepath.Rel(original, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if rel == "." {
			return nil
		}
		refs = append(refs, articleRef{rel: rel, file: file})
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Slice(refs, func(i, j int) bool { return refs[i].rel < refs[j].rel })
	return refs, nil
}

func articlesUnder(refs []articleRef, prefix string) []articleRef {
	var out []articleRef
	for _, ref := range refs {
		if ref.rel == prefix || strings.HasPrefix(ref.rel, prefix+"/") {
			out = append(out, ref)
		}
	}
	return out
}

func topDirs(root string) ([]string, error) {
	entries, err := os.ReadDir(filepath.Join(root, "original"))
	if err != nil {
		return nil, err
	}
	var names []string
	for _, entry := range entries {
		if entry.IsDir() {
			names = append(names, entry.Name())
		}
	}
	sort.Strings(names)
	return names, nil
}

func jaHas(root string, ref articleRef) bool {
	path := filepath.Join(root, "ja", filepath.FromSlash(ref.rel), ref.file)
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}
