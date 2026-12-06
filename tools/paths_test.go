package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCleanRel(t *testing.T) {
	for _, bad := range []string{"", "/", "..", "/capabilities", "research/../x", "a//b"} {
		if _, err := cleanRel(bad); err == nil {
			t.Fatalf("%q を通した", bad)
		}
	}
	got, err := cleanRel("research/2018/")
	if err != nil || got != "research/2018" {
		t.Fatalf("got %q err %v", got, err)
	}
}

func TestArticlesUnderBoundary(t *testing.T) {
	refs := []articleRef{
		{rel: "research/2018", file: "_index.md"},
		{rel: "research/2018/dora-report", file: "index.md"},
		{rel: "research/20180", file: "index.md"},
	}
	got := articlesUnder(refs, "research/2018")
	if len(got) != 2 || got[0].rel != "research/2018" || got[1].rel != "research/2018/dora-report" {
		t.Fatalf("got %#v", got)
	}
}

func TestListNestedArticles(t *testing.T) {
	root := t.TempDir()
	writeIndex := func(rel, name, doc string) {
		t.Helper()
		dir := filepath.Join(root, "original", filepath.FromSlash(rel))
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte(doc), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	doc := "---\ntitle: T\nheadline: H\nsummary: S\n---\n\nBody.\n"
	writeIndex("capabilities/version-control", "index.md", doc)
	writeIndex("research/2018", "_index.md", doc)
	writeIndex("research/2018/dora-report", "index.md", doc)
	writeIndex("research/20180", "index.md", doc)
	if err := os.MkdirAll(filepath.Join(root, "original", "research", "2018"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "original", "research", "2018", "questions.md"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	jaDir := filepath.Join(root, "ja", "capabilities", "version-control")
	if err := os.MkdirAll(jaDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(jaDir, "index.md"), []byte("ja"), 0o644); err != nil {
		t.Fatal(err)
	}

	var stdout strings.Builder
	if err := runList([]string{"-root", root}, &stdout, ioDiscard()); err != nil {
		t.Fatal(err)
	}
	if stdout.String() != "capabilities\nresearch\n" {
		t.Fatalf("top = %q", stdout.String())
	}
	stdout.Reset()
	if err := runList([]string{"-root", root, "-dir", "research/2018"}, &stdout, ioDiscard()); err != nil {
		t.Fatal(err)
	}
	if stdout.String() != "research/2018\nresearch/2018/dora-report\n" {
		t.Fatalf("nested = %q", stdout.String())
	}
	stdout.Reset()
	if err := runList([]string{"-root", root, "-dir", "capabilities"}, &stdout, ioDiscard()); err != nil {
		t.Fatal(err)
	}
	if stdout.String() != "capabilities/version-control\tja\n" {
		t.Fatalf("ja mark = %q", stdout.String())
	}
	if err := runList([]string{"-root", root, "-dir", "../capabilities"}, &stdout, ioDiscard()); err == nil {
		t.Fatal(".. を通した")
	}

	rels, err := expandPaths(root, []string{"research/2018"})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(rels, ",") != "research/2018,research/2018/dora-report" {
		t.Fatalf("expand = %v", rels)
	}
	if _, err := expandPaths(root, []string{"research/missing"}); err == nil {
		t.Fatal("無いパスを通した")
	}
}

func TestSubheadIsTranslatedWithoutSummary(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "original", "guides", "dora-metrics")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	doc := "---\ntitle: Metrics\nheadline: Measure delivery.\nsubhead: Five metrics.\n---\n\nSee [the check](/quickcheck/).\n"
	if err := os.WriteFile(filepath.Join(dir, "_index.md"), []byte(doc), 0o644); err != nil {
		t.Fatal(err)
	}
	art, err := loadArticle(root, "guides/dora-metrics")
	if err != nil {
		t.Fatal(err)
	}
	if art.file != "_index.md" || art.summary != "" || art.subhead != "Five metrics." {
		t.Fatalf("art = %#v", art)
	}
	out, err := renderArticle(art, "測る。", "", "5つの指標です。", "チェックを見ます。")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out, "summary:") {
		t.Fatalf("summary を作った:\n%s", out)
	}
	if !strings.Contains(out, "subhead: \"5つの指標です。\"") && !strings.Contains(out, "subhead: 5つの指標です。") {
		t.Fatalf("subhead がない:\n%s", out)
	}
	if !strings.Contains(out, "hugo/content/guides/dora-metrics/_index.md") {
		t.Fatalf("出典のファイル名が違う:\n%s", out)
	}
}

func ioDiscard() *strings.Builder { return &strings.Builder{} }
