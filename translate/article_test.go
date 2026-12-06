package main

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"unicode/utf8"

	"gopkg.in/yaml.v3"
)

func repoRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("caller")
	}
	return filepath.Dir(filepath.Dir(file))
}

func TestLoadAllOriginals(t *testing.T) {
	root := repoRoot(t)
	slugs, err := listSlugs(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(slugs) != 34 {
		t.Fatalf("slugs = %d, want 34", len(slugs))
	}
	for _, slug := range slugs {
		art, err := loadArticle(filepath.Join(root, "capabilities", "original"), slug)
		if err != nil {
			t.Errorf("%s: %v", slug, err)
			continue
		}
		if artTitle(art.front) == "" {
			t.Errorf("%s: title がない", slug)
		}
		if strings.Contains(art.body, "\n---\n") {
			continue
		}
	}
}

func TestFrontMatterKeepsUntouchedFields(t *testing.T) {
	root := repoRoot(t)
	slugs, err := listSlugs(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, slug := range slugs {
		art, err := loadArticle(filepath.Join(root, "capabilities", "original"), slug)
		if err != nil {
			t.Fatal(err)
		}
		headline := "訳した見出し: そのまま残すフィールドを壊さない"
		summary := "訳した概要です。\n\n- 一つ目\n- 二つ目"
		out, err := replaceTranslated(art.front, headline, summary)
		if err != nil {
			t.Errorf("%s: %v", slug, err)
			continue
		}
		if err := sameExceptTranslation(art.front, out); err != nil {
			t.Errorf("%s: %v\n%s", slug, err, out)
		}
		var meta struct {
			Headline string `yaml:"headline"`
			Summary  string `yaml:"summary"`
		}
		if err := yaml.Unmarshal(out, &meta); err != nil {
			t.Errorf("%s: %v", slug, err)
			continue
		}
		if meta.Headline != headline || meta.Summary != summary {
			t.Errorf("%s: headline/summary が書き戻っていない\nheadline=%q\nsummary=%q", slug, meta.Headline, meta.Summary)
		}
	}
}

func sameExceptTranslation(before, after []byte) error {
	var left, right map[string]any
	if err := yaml.Unmarshal(before, &left); err != nil {
		return err
	}
	if err := yaml.Unmarshal(after, &right); err != nil {
		return err
	}
	if len(left) != len(right) {
		return fmt.Errorf("keys が変わった: %v -> %v", mapKeys(left), mapKeys(right))
	}
	for key, value := range left {
		if key == "headline" || key == "summary" {
			continue
		}
		if !reflect.DeepEqual(value, right[key]) {
			return fmt.Errorf("%s が変わった: %#v -> %#v", key, value, right[key])
		}
	}
	return nil
}

func mapKeys(m map[string]any) []string {
	keys := make([]string, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}
	return keys
}

func TestParseTranslation(t *testing.T) {
	raw := "```markdown\n説明は捨てる\n<<<HEADLINE>>>\nバージョン管理は\n再現性を保証する\n<<<SUMMARY>>>\n|\n概要です。\n\n- 項目\n<<<BODY>>>\n---\ntitle: \"残してはいけない\"\n---\n> **出典**: 捨てる。\n> 原文は捨てる。\n\n本文です。\n```"
	headline, summary, body, err := parseTranslation(raw)
	if err != nil {
		t.Fatal(err)
	}
	if headline != "バージョン管理は 再現性を保証する" {
		t.Fatalf("headline = %q", headline)
	}
	if summary != "概要です。\n\n- 項目" {
		t.Fatalf("summary = %q", summary)
	}
	if body != "本文です。" {
		t.Fatalf("body = %q", body)
	}
}

func TestCheckTranslation(t *testing.T) {
	src := article{
		slug:     "version-control",
		headline: "Version control ensures reproducibility.",
		summary:  "Use [Git](https://git-scm.com) for `main`.",
		body: strings.Join([]string{
			"See [continuous integration](/capabilities/continuous-integration) and the [delivery process](/capabilities/deployment-automation).",
			"",
			"## How to implement",
			"",
			"- Keep the history",
			"",
			"![Diagram of the J curve of typical transformations, from the",
			"2018 State of DevOps Report.](./continuous-delivery-2.png)",
			"",
			"<table><tr><td>One</td></tr></table>",
		}, "\n"),
	}
	goodBody := strings.Join([]string{
		"[Continuous integration](/capabilities/continuous-integration) と [デリバリープロセス](/capabilities/deployment-automation) を見ます。",
		"",
		"## 導入する方法",
		"",
		"- 履歴を残します",
		"",
		"![Jカーブの図](./continuous-delivery-2.png)",
		"",
		"<table><tr><td>一つ</td></tr></table>",
	}, "\n")
	problems := checkTranslation(src, "バージョン管理は再現性を保証します", "[Git](https://git-scm.com) を `main` に使います。", goodBody)
	if len(problems) > 0 {
		t.Fatalf("正しい訳が落ちた: %s", strings.Join(problems, "; "))
	}

	translatedTitle := strings.Replace(goodBody, "[Continuous integration](/capabilities/continuous-integration)", "[継続的インテグレーション](/capabilities/continuous-integration)", 1)
	problems = checkTranslation(src, "バージョン管理は再現性を保証します", "[Git](https://git-scm.com) を `main` に使います。", translatedTitle)
	if len(problems) > 0 {
		t.Fatalf("リンク表示の翻訳を落とした: %s", strings.Join(problems, "; "))
	}

	badLink := strings.Replace(goodBody, "./continuous-delivery-2.png", "./missing.png", 1)
	problems = checkTranslation(src, "バージョン管理は再現性を保証します", "[Git](https://git-scm.com) を `main` に使います。", badLink)
	if !hasProblem(problems, "画像パス") {
		t.Fatalf("画像パスの改変を見落とした: %v", problems)
	}

	reordered := strings.Join([]string{
		"[デリバリープロセス](/capabilities/deployment-automation) と [Continuous integration](/capabilities/continuous-integration) を見ます。",
		"",
		"## 導入する方法",
		"",
		"- 履歴を残します",
		"",
		"![Jカーブの図](./continuous-delivery-2.png)",
		"",
		"<table><tr><td>一つ</td></tr></table>",
	}, "\n")
	problems = checkTranslation(src, "バージョン管理は再現性を保証します", "[Git](https://git-scm.com) を `main` に使います。", reordered)
	if len(problems) > 0 {
		t.Fatalf("リンクの並べ替えを落とした: %s", strings.Join(problems, "; "))
	}

	changed := strings.Replace(goodBody, "/capabilities/deployment-automation", "/capabilities/continuous-delivery", 1)
	problems = checkTranslation(src, "バージョン管理は再現性を保証します", "[Git](https://git-scm.com) を `main` に使います。", changed)
	if !hasProblem(problems, "リンク先") {
		t.Fatalf("リンク先の改変を見落とした: %v", problems)
	}
}

func TestBareListMarkerStillCounts(t *testing.T) {
	src := article{
		slug:     "job-satisfaction",
		headline: "Know why the work matters.",
		summary:  "People do their best work.",
		body: strings.Join([]string{
			"## What's next",
			"",
			"-   Take the",
			"    [DORA quick check](/quickcheck/)",
			"    to compare.",
		}, "\n"),
	}
	body := trimLineSpaces(strings.Join([]string{
		"## 次のステップ",
		"",
		"-",
		"    [DORAクイックチェック](/quickcheck/)",
		"    を受けて比べます。",
	}, "\n"))
	if !strings.Contains(body, "- \n") {
		t.Fatalf("marker lost its space: %q", body)
	}
	spaced := trimLineSpaces("-   \n    [DORAクイックチェック](/quickcheck/)")
	if !strings.HasPrefix(spaced, "- ") {
		t.Fatalf("spaced marker collapsed: %q", spaced)
	}
	if trimLineSpaces("- 項目   ") != "- 項目" {
		t.Fatal("本文の行末空白が残った")
	}
	if len(listMarkers("---\n***\n")) != 0 {
		t.Fatal("水平線をリスト記号にした")
	}
	problems := checkTranslation(src, "仕事の意味を知る。", "力を発揮します。", body)
	if len(problems) > 0 {
		t.Fatalf("記号だけの箇条書きを落とした: %s", strings.Join(problems, "; "))
	}
}

func TestSwappedLinkTextIsAllowed(t *testing.T) {
	src := article{
		slug:     "version-control",
		headline: "Version control ensures reproducibility.",
		summary:  "See [Continuous integration](/capabilities/continuous-integration) and [Deployment automation](/capabilities/deployment-automation).",
		body:     "Keep the history.",
	}
	swapped := "[Deployment automation](/capabilities/continuous-integration) と [Continuous integration](/capabilities/deployment-automation) を見ます。"
	problems := checkTranslation(src, "見出しです", swapped, "履歴を残します。")
	if len(problems) > 0 {
		t.Fatalf("表示を入れ替えた訳を落とした: %v", problems)
	}
}

func TestEnglishWarning(t *testing.T) {
	left := englishLeftovers("_Excerpted from [2022 State of DevOps Report](https://example.com) by [Michelle Irvine](/a) and [Derek DeBellis](/b)_.")
	if len(left) == 0 {
		t.Fatal("残った英文を見落とした")
	}
	kept := englishLeftovers("DORAの報告書 [Documentation is like sunshine](https://example.com) からの抜粋です。")
	if len(kept) != 0 {
		t.Fatalf("題名を残した文を落とした: %v", kept)
	}
}

func TestUnescapeModelNewlines(t *testing.T) {
	raw := "<<<HEADLINE>>>\n見出しです\n<<<SUMMARY>>>\n一行です。\\n\\n- 項目です  \n<<<BODY>>>\n本文です。\n"
	_, summary, _, err := parseTranslation(raw)
	if err != nil {
		t.Fatal(err)
	}
	if summary != "一行です。\n\n- 項目です" {
		t.Fatalf("summary = %q", summary)
	}
	front, err := replaceTranslated([]byte("title: T\nheadline: old\nsummary: old\n"), "見出しです", summary)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(front), "summary: |") {
		t.Fatalf("summary がリテラルブロックになっていない:\n%s", front)
	}
}

func hasProblem(problems []string, part string) bool {
	for _, problem := range problems {
		if strings.Contains(problem, part) {
			return true
		}
	}
	return false
}

func TestAssembleAttribution(t *testing.T) {
	front := []byte("title: \"Version control\"\nslug: version-control\nheadline: \"old\"\nsummary: \"old\"\n")
	out, err := replaceTranslated(front, "バージョン管理です", "概要です。")
	if err != nil {
		t.Fatal(err)
	}
	doc := assemble(out, "version-control", "本文です。")
	want := attribution("version-control")
	if !strings.Contains(doc, want) {
		t.Fatalf("出典がない:\n%s", doc)
	}
	if strings.Count(doc, "\n---\n") != 1 {
		t.Fatalf("front matter の区切りが崩れた:\n%s", doc)
	}
	if _, err := os.Stat(filepath.Join(repoRoot(t), "TRANSLATION_POLICY.md")); err != nil {
		t.Fatal(err)
	}
}

func TestSplitSourceBlocks(t *testing.T) {
	root := repoRoot(t)
	slugs, err := listSlugs(root)
	if err != nil {
		t.Fatal(err)
	}
	original := filepath.Join(root, "capabilities", "original")
	for _, slug := range slugs {
		art, err := loadArticle(original, slug)
		if err != nil {
			t.Fatal(err)
		}
		for _, field := range []string{art.summary, art.body} {
			blocks := splitSourceBlocks(field)
			if got := joinSourceBlocks(blocks, blockTexts(blocks)); got != field {
				t.Fatalf("%s: blocks do not rebuild the source", slug)
			}
		}
	}

	art, err := loadArticle(original, "documentation-quality")
	if err != nil {
		t.Fatal(err)
	}
	blocks := splitSourceBlocks(art.body)
	last := blocks[len(blocks)-1].text
	if !strings.HasPrefix(last, "_Excerpted from [") {
		t.Fatalf("last block = %q", last)
	}
	if strings.Contains(last, "\n") {
		t.Fatalf("excerpt was not its own request: %q", last)
	}

	fenced := "前\n\n```\ncode\n\nstill code\n```\n\n後"
	parts := splitSourceBlocks(fenced)
	if len(parts) != 3 || !strings.Contains(parts[1].text, "still code") {
		t.Fatalf("fence blocks = %#v", parts)
	}
	if got := joinSourceBlocks(parts, blockTexts(parts)); got != fenced {
		t.Fatalf("fence roundtrip = %q", got)
	}

	table := "前文\n\n<table>\n<tr>\n<td>a</td>\n</tr>\n\n<tr>\n<td>b</td>\n</tr>\n</table>\n\n後文"
	parts = splitSourceBlocks(table)
	if len(parts) != 3 || !strings.Contains(parts[1].text, "<td>b</td>") {
		t.Fatalf("table blocks = %#v", parts)
	}

	headed := "## Title\n\nParagraph.\n\n## Next\n\n## Nested\n\nMore."
	parts = splitSourceBlocks(headed)
	if len(parts) != 2 {
		t.Fatalf("headed len = %d %#v", len(parts), parts)
	}
	if !strings.HasPrefix(parts[0].text, "## Title\n\nParagraph.") {
		t.Fatalf("first = %q", parts[0].text)
	}
	if !strings.Contains(parts[1].text, "## Next") || !strings.Contains(parts[1].text, "More.") {
		t.Fatalf("second = %q", parts[1].text)
	}
}

func TestPackChaptersRespectsLimit(t *testing.T) {
	src := "Intro paragraph.\n\n## First\n\nAlpha line.\n\n## Second\n\nBeta line."
	blocks := splitSourceBlocks(src)
	if len(blocks) != 3 {
		t.Fatalf("blocks = %d %#v", len(blocks), blocks)
	}
	all := packSourceBlocks(blocks, 100000)
	if len(all) != 1 || joinSourceBlocks(all, blockTexts(all)) != src {
		t.Fatalf("packed all = %#v", all)
	}
	separate := packSourceBlocks(blocks, sourceRunes(blocks[1:2]))
	if len(separate) != 3 {
		t.Fatalf("separate = %d %#v", len(separate), separate)
	}
	introAndFirst := sourceRunes(blocks[:2])
	paired := packSourceBlocks(blocks, introAndFirst)
	if len(paired) != 2 {
		t.Fatalf("paired = %d %#v", len(paired), paired)
	}
	if !strings.HasPrefix(paired[0].text, "Intro paragraph.") || !strings.Contains(paired[0].text, "## First") {
		t.Fatalf("first batch = %q", paired[0].text)
	}
	if !strings.HasPrefix(paired[1].text, "## Second") {
		t.Fatalf("second batch = %q", paired[1].text)
	}

	long := "Intro.\n\n## Big\n\n" + strings.Repeat("A", 80) + "\n\n" + strings.Repeat("B", 80) + "\n\n_Excerpted from [t](https://example.com)_."
	longBlocks := splitSourceBlocks(long)
	packed := packSourceBlocks(longBlocks, 40)
	if joinSourceBlocks(packed, blockTexts(packed)) != long {
		t.Fatal("long roundtrip")
	}
	last := packed[len(packed)-1].text
	if !strings.HasPrefix(last, "_Excerpted from") {
		t.Fatalf("excerpt packed into %q", last)
	}
	for _, part := range packed[:len(packed)-1] {
		if strings.Contains(part.text, "_Excerpted from") {
			t.Fatalf("excerpt merged early: %q", part.text)
		}
	}

	root := repoRoot(t)
	slugs, err := listSlugs(root)
	if err != nil {
		t.Fatal(err)
	}
	original := filepath.Join(root, "capabilities", "original")
	for _, limit := range []int{0, 500, 2000, 10000} {
		for _, slug := range slugs {
			art, err := loadArticle(original, slug)
			if err != nil {
				t.Fatal(err)
			}
			for _, field := range []string{art.summary, art.body} {
				split := splitSourceBlocks(field)
				packed := packSourceBlocks(split, limit)
				if got := joinSourceBlocks(packed, blockTexts(packed)); got != field {
					t.Fatalf("%s limit %d: roundtrip failed", slug, limit)
				}
				if limit <= 0 {
					continue
				}
				single := map[string]bool{}
				for _, block := range split {
					single[block.text] = true
				}
				for _, part := range packed {
					if utf8.RuneCountInString(part.text) > limit && !single[part.text] {
						t.Fatalf("%s limit %d: packed %d runes", slug, limit, utf8.RuneCountInString(part.text))
					}
				}
			}
		}
	}
}

func TestSystemPromptIncludesPolicy(t *testing.T) {
	root := repoRoot(t)
	policy, glossary, err := loadCorpus(root)
	if err != nil {
		t.Fatal(err)
	}
	system := systemPrompt(policy, glossary)
	for _, needle := range []string{"してください", "継続的デリバリー", "What's next", "<<<BODY>>>"} {
		if !strings.Contains(system, needle) {
			t.Errorf("system prompt に %q がない", needle)
		}
	}
	if !strings.Contains(userPrompt(article{slug: "well-being", headline: "H", summary: "S", body: "B"}, []string{"リンク先が欠けている"}), "リンク先が欠けている") {
		t.Fatal("やり直し理由がプロンプトに入っていない")
	}
}
