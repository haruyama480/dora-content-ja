package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"gopkg.in/yaml.v3"
)

type capTitle struct {
	slug  string
	title string
}

type article struct {
	slug     string
	headline string
	summary  string
	body     string
	front    []byte
}

func loadCorpus(root string) (policy, glossary string, titles []capTitle, err error) {
	policyBytes, err := os.ReadFile(filepath.Join(root, "TRANSLATION_POLICY.md"))
	if err != nil {
		return "", "", nil, err
	}
	glossaryBytes, err := os.ReadFile(filepath.Join(root, "capabilities", "GLOSSARY.md"))
	if err != nil {
		return "", "", nil, err
	}
	original := filepath.Join(root, "capabilities", "original")
	entries, err := os.ReadDir(original)
	if err != nil {
		return "", "", nil, err
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		slug := entry.Name()
		art, err := loadArticle(original, slug)
		if err != nil {
			return "", "", nil, err
		}
		titles = append(titles, capTitle{slug: slug, title: artTitle(art.front)})
	}
	sort.Slice(titles, func(i, j int) bool { return titles[i].slug < titles[j].slug })
	return string(policyBytes), string(glossaryBytes), titles, nil
}

func artTitle(front []byte) string {
	var meta struct {
		Title string `yaml:"title"`
	}
	if err := yaml.Unmarshal(front, &meta); err != nil {
		return ""
	}
	return strings.TrimSpace(meta.Title)
}

func loadArticle(originalDir, slug string) (article, error) {
	path := filepath.Join(originalDir, slug, "index.md")
	raw, err := os.ReadFile(path)
	if err != nil {
		return article{}, err
	}
	front, body, err := splitDocument(string(raw))
	if err != nil {
		return article{}, fmt.Errorf("%s: %w", slug, err)
	}
	var meta struct {
		Headline string `yaml:"headline"`
		Summary  string `yaml:"summary"`
	}
	if err := yaml.Unmarshal(front, &meta); err != nil {
		return article{}, fmt.Errorf("%s: front matter: %w", slug, err)
	}
	if strings.TrimSpace(meta.Headline) == "" || strings.TrimSpace(meta.Summary) == "" {
		return article{}, fmt.Errorf("%s: headline または summary がない", slug)
	}
	return article{
		slug:     slug,
		headline: strings.TrimSpace(meta.Headline),
		summary:  strings.Trim(meta.Summary, "\n"),
		body:     body,
		front:    front,
	}, nil
}

func splitDocument(raw string) (front []byte, body string, err error) {
	raw = strings.TrimPrefix(raw, "\uFEFF")
	raw = strings.ReplaceAll(raw, "\r\n", "\n")
	lines := strings.Split(raw, "\n")
	if len(lines) == 0 || strings.TrimSpace(lines[0]) != "---" {
		return nil, "", fmt.Errorf("front matter がない")
	}
	closeAt := -1
	for i := 1; i < len(lines); i++ {
		if strings.TrimSpace(lines[i]) == "---" {
			closeAt = i
			break
		}
	}
	if closeAt < 0 {
		return nil, "", fmt.Errorf("front matter が閉じていない")
	}
	front = []byte(strings.Join(lines[1:closeAt], "\n"))
	body = strings.Trim(strings.Join(lines[closeAt+1:], "\n"), "\n")
	return front, body, nil
}

// sourceBlock is one translation request. sep is the blank lines that follow it.
type sourceBlock struct {
	text string
	sep  string
}

// splitSourceBlocks breaks a field on blank lines so a trailing line is not
// left off the end of one long generation. A heading stays with the next
// block. Fenced code and HTML blocks stay whole.
func splitSourceBlocks(s string) []sourceBlock {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	lines := strings.Split(s, "\n")
	var blocks []sourceBlock
	var cur []string
	blanks := 0
	inFence := false
	fence := ""
	htmlDepth := 0
	closeBlock := func() {
		if len(cur) == 0 {
			blanks = 0
			return
		}
		text := strings.Trim(strings.Join(cur, "\n"), "\n")
		cur = nil
		if strings.TrimSpace(text) == "" {
			blanks = 0
			return
		}
		sep := ""
		if blanks > 0 {
			sep = strings.Repeat("\n", blanks+1)
		}
		blocks = append(blocks, sourceBlock{text: text, sep: sep})
		blanks = 0
	}
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if inFence {
			cur = append(cur, line)
			if strings.HasPrefix(strings.TrimLeft(line, " \t"), fence) && strings.TrimSpace(strings.TrimPrefix(strings.TrimLeft(line, " \t"), fence)) == "" {
				inFence = false
				fence = ""
			}
			continue
		}
		if trimmed == "" && htmlDepth == 0 {
			if len(cur) > 0 {
				blanks++
			}
			continue
		}
		if blanks > 0 && len(cur) > 0 {
			closeBlock()
		}
		if marker, ok := openingFence(strings.TrimLeft(line, " \t")); ok {
			inFence = true
			fence = marker
		}
		htmlDepth += htmlBlockDelta(line)
		if htmlDepth < 0 {
			htmlDepth = 0
		}
		cur = append(cur, line)
	}
	blanks = 0
	closeBlock()
	return mergeHeadingBlocks(blocks)
}

func mergeHeadingBlocks(blocks []sourceBlock) []sourceBlock {
	if len(blocks) == 0 {
		return nil
	}
	out := make([]sourceBlock, 0, len(blocks))
	for i := 0; i < len(blocks); i++ {
		if isHeadingOnly(blocks[i].text) && i+1 < len(blocks) {
			sep := blocks[i].sep
			if sep == "" {
				sep = "\n\n"
			}
			next := blocks[i+1]
			next.text = blocks[i].text + sep + next.text
			blocks[i+1] = next
			continue
		}
		out = append(out, blocks[i])
	}
	return out
}

func isHeadingOnly(text string) bool {
	saw := false
	for _, line := range strings.Split(text, "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		if headingRE.FindStringSubmatch(line) == nil {
			return false
		}
		saw = true
	}
	return saw
}

var htmlBlockTags = map[string]bool{
	"table": true, "figure": true, "div": true, "pre": true,
	"details": true, "blockquote": true, "ul": true, "ol": true,
	"dl": true, "section": true, "article": true, "aside": true,
}

func htmlBlockDelta(line string) int {
	delta := 0
	for _, m := range tagRE.FindAllStringSubmatch(line, -1) {
		if !htmlBlockTags[strings.ToLower(m[2])] {
			continue
		}
		if m[1] == "/" {
			delta--
		} else {
			delta++
		}
	}
	return delta
}

// packSourceBlocks keeps each chapter together, then combines consecutive
// chapters while the joined source stays within limit runes. A chapter over
// the limit is packed by paragraph instead. limit <= 0 leaves the blocks as
// split, one paragraph per request.
func packSourceBlocks(blocks []sourceBlock, limit int) []sourceBlock {
	if limit <= 0 || len(blocks) < 2 {
		return blocks
	}
	var packed []sourceBlock
	var cur []sourceBlock
	flush := func() {
		if len(cur) == 0 {
			return
		}
		packed = append(packed, joinPacked(cur))
		cur = nil
	}
	for _, chapter := range groupChapters(blocks) {
		if sourceRunes(chapter) > limit {
			flush()
			packed = append(packed, packWithin(chapter, limit)...)
			continue
		}
		if len(cur) > 0 && sourceRunes(append(append([]sourceBlock{}, cur...), chapter...)) > limit {
			flush()
		}
		cur = append(cur, chapter...)
	}
	flush()
	return packed
}

func packWithin(blocks []sourceBlock, limit int) []sourceBlock {
	var packed []sourceBlock
	var cur []sourceBlock
	flush := func() {
		if len(cur) == 0 {
			return
		}
		packed = append(packed, joinPacked(cur))
		cur = nil
	}
	for _, block := range blocks {
		if len(cur) > 0 && sourceRunes(append(append([]sourceBlock{}, cur...), block)) > limit {
			flush()
		}
		cur = append(cur, block)
	}
	flush()
	return packed
}

func groupChapters(blocks []sourceBlock) [][]sourceBlock {
	var chapters [][]sourceBlock
	var cur []sourceBlock
	for _, block := range blocks {
		if len(cur) > 0 && blockStartsChapter(block) {
			chapters = append(chapters, cur)
			cur = nil
		}
		cur = append(cur, block)
	}
	if len(cur) > 0 {
		chapters = append(chapters, cur)
	}
	return chapters
}

func blockStartsChapter(block sourceBlock) bool {
	for _, line := range strings.Split(block.text, "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		return headingRE.FindStringSubmatch(line) != nil
	}
	return false
}

func joinPacked(blocks []sourceBlock) sourceBlock {
	if len(blocks) == 1 {
		return blocks[0]
	}
	texts := make([]string, len(blocks))
	for i, block := range blocks {
		texts[i] = block.text
	}
	return sourceBlock{
		text: joinSourceBlocks(blocks, texts),
		sep:  blocks[len(blocks)-1].sep,
	}
}

func sourceRunes(blocks []sourceBlock) int {
	texts := make([]string, len(blocks))
	for i, block := range blocks {
		texts[i] = block.text
	}
	return utf8.RuneCountInString(joinSourceBlocks(blocks, texts))
}

func joinSourceBlocks(blocks []sourceBlock, parts []string) string {
	var b strings.Builder
	for i, part := range parts {
		if i > 0 {
			sep := "\n\n"
			if blocks[i-1].sep != "" {
				sep = blocks[i-1].sep
			}
			b.WriteString(sep)
		}
		b.WriteString(part)
	}
	return b.String()
}

func listSlugs(root string) ([]string, error) {
	entries, err := os.ReadDir(filepath.Join(root, "capabilities", "original"))
	if err != nil {
		return nil, err
	}
	var slugs []string
	for _, entry := range entries {
		if entry.IsDir() {
			slugs = append(slugs, entry.Name())
		}
	}
	sort.Strings(slugs)
	return slugs, nil
}

func findRoot(start string) (string, error) {
	dir, err := filepath.Abs(start)
	if err != nil {
		return "", err
	}
	for {
		policy := filepath.Join(dir, "TRANSLATION_POLICY.md")
		original := filepath.Join(dir, "capabilities", "original")
		if exists(policy) && exists(original) {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("%s からリポジトリのルートが見つからない", start)
		}
		dir = parent
	}
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func replaceTranslated(front []byte, headline, summary string) ([]byte, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal(front, &doc); err != nil {
		return nil, err
	}
	if doc.Kind != yaml.DocumentNode || len(doc.Content) != 1 || doc.Content[0].Kind != yaml.MappingNode {
		return nil, fmt.Errorf("front matter がマッピングではない")
	}
	mapping := doc.Content[0]
	if err := setMapString(mapping, "headline", headline); err != nil {
		return nil, err
	}
	if err := setMapString(mapping, "summary", summary); err != nil {
		return nil, err
	}
	out, err := yaml.Marshal(&doc)
	if err != nil {
		return nil, err
	}
	out = bytes.TrimSpace(out)
	if bytes.HasPrefix(out, []byte("---\n")) {
		out = bytes.TrimSpace(out[4:])
	}
	return out, nil
}

func setMapString(mapping *yaml.Node, key, value string) error {
	for i := 0; i+1 < len(mapping.Content); i += 2 {
		if mapping.Content[i].Value != key {
			continue
		}
		node := mapping.Content[i+1]
		node.Kind = yaml.ScalarNode
		node.Tag = "!!str"
		node.Value = value
		if strings.Contains(value, "\n") {
			node.Style = yaml.LiteralStyle
		} else {
			node.Style = yaml.DoubleQuotedStyle
		}
		return nil
	}
	return fmt.Errorf("front matter に %s がない", key)
}

func attribution(slug string) string {
	return "> **出典**: この記事は [DORA](https://dora.dev/capabilities/" + slug + "/) のコンテンツを基にしています。\n" +
		"> 原文は [dora-team/dora.dev](https://github.com/dora-team/dora.dev) の `hugo/content/capabilities/" + slug + "/index.md` です（CC-BY-4.0）。"
}

func assemble(front []byte, slug, body string) string {
	body = strings.TrimSpace(body)
	var b strings.Builder
	b.WriteString("---\n")
	b.Write(bytes.TrimSpace(front))
	b.WriteString("\n---\n\n")
	b.WriteString(attribution(slug))
	b.WriteString("\n\n")
	b.WriteString(body)
	b.WriteByte('\n')
	return b.String()
}

var markerRE = regexp.MustCompile(`(?i)<<<(HEADLINE|SUMMARY|BODY)>>>`)

func parseTranslation(raw string) (headline, summary, body string, err error) {
	text := stripFence(strings.ReplaceAll(raw, "\r\n", "\n"))
	matches := markerRE.FindAllStringSubmatchIndex(text, -1)
	if len(matches) < 3 {
		return "", "", "", fmt.Errorf("印 <<<HEADLINE>>> <<<SUMMARY>>> <<<BODY>>> が揃っていない")
	}
	order := []string{"HEADLINE", "SUMMARY", "BODY"}
	parts := map[string]string{}
	for i, match := range matches {
		name := strings.ToUpper(text[match[2]:match[3]])
		if i >= len(order) || name != order[i] {
			return "", "", "", fmt.Errorf("印の順序が HEADLINE, SUMMARY, BODY ではない")
		}
		end := len(text)
		if i+1 < len(matches) {
			end = matches[i+1][0]
		}
		parts[name] = strings.TrimSpace(text[match[1]:end])
	}
	headline = strings.Join(strings.Fields(unescapeBreaks(parts["HEADLINE"])), " ")
	summary = trimLineSpaces(stripYAMLScalar(unescapeBreaks(parts["SUMMARY"])))
	body = trimLineSpaces(stripLeadingFront(unescapeBreaks(parts["BODY"])))
	if headline == "" || strings.TrimSpace(summary) == "" || strings.TrimSpace(body) == "" {
		return "", "", "", fmt.Errorf("headline、summary、本文のいずれかが空")
	}
	return headline, summary, body, nil
}

func stripFence(s string) string {
	t := strings.TrimSpace(s)
	if !strings.HasPrefix(t, "```") {
		return t
	}
	rest := t[3:]
	if i := strings.IndexByte(rest, '\n'); i >= 0 {
		rest = rest[i+1:]
	}
	rest = strings.TrimSpace(rest)
	rest = strings.TrimSuffix(rest, "```")
	return strings.TrimSpace(rest)
}

func stripYAMLScalar(s string) string {
	lines := strings.Split(s, "\n")
	if len(lines) > 0 {
		switch strings.TrimSpace(lines[0]) {
		case "|", "|-", "|+", ">", ">-", ">+":
			lines = lines[1:]
		}
	}
	return strings.Trim(strings.Join(lines, "\n"), "\n")
}

func stripLeadingFront(s string) string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	if len(lines) > 0 && strings.TrimSpace(lines[0]) == "---" {
		for i := 1; i < len(lines); i++ {
			if strings.TrimSpace(lines[i]) == "---" {
				lines = lines[i+1:]
				break
			}
		}
	}
	s = strings.TrimSpace(strings.Join(lines, "\n"))
	if strings.HasPrefix(strings.TrimSpace(s), "> **出典**") {
		lines = strings.Split(s, "\n")
		i := 0
		for i < len(lines) && strings.HasPrefix(strings.TrimSpace(lines[i]), ">") {
			i++
		}
		s = strings.TrimSpace(strings.Join(lines[i:], "\n"))
	}
	return s
}

func renderArticle(a article, headline, summary, body string) (string, error) {
	front, err := replaceTranslated(a.front, headline, summary)
	if err != nil {
		return "", err
	}
	return assemble(front, a.slug, body), nil
}

func writeAtomic(path, content string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".index.md.*.tmp")
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer os.Remove(name)
	if _, err := tmp.WriteString(content); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(name, path)
}

type mdLink struct {
	text string
	dest string
}

func translatable(summary, body string) string {
	return strings.Trim(summary, "\n") + "\n\n" + strings.Trim(body, "\n")
}

func checkTranslation(src article, headline, summary, body string, titles map[string]string) []string {
	var problems []string
	if !hasKana(headline) {
		problems = append(problems, "headline にひらがなまたはカタカナがない")
	}
	if !hasKana(summary) || !hasKana(body) {
		problems = append(problems, "summary または本文にひらがなまたはカタカナがない")
	}
	if heads := headingMarks(summary); len(heads) > 0 {
		problems = append(problems, "summary に見出しがある")
	}
	srcText := stripFences(translatable(src.summary, src.body))
	dstText := stripFences(translatable(summary, body))
	srcLinks, srcImages, srcCodes := scanMarkdown(srcText)
	dstLinks, dstImages, dstCodes := scanMarkdown(dstText)
	// 文の順が変わるとリンクの並びも変わる。宛先の多重集合が同じならよい。
	problems = append(problems, diffBag("リンク先", linkDests(srcLinks), linkDests(dstLinks))...)
	problems = append(problems, diffSeq("画像パス", srcImages, dstImages)...)
	problems = append(problems, diffSeq("インラインコード", srcCodes, dstCodes)...)
	problems = append(problems, diffSeq("見出し", headingMarks(src.body), headingMarks(body))...)
	problems = append(problems, diffSeq("リスト記号", listMarkers(srcText), listMarkers(dstText))...)
	if rows, got := tableRows(srcText), tableRows(dstText); rows != got {
		problems = append(problems, fmt.Sprintf("表の行が一致しない（原文 %d、訳 %d）", rows, got))
	}
	problems = append(problems, diffSeq("HTML の href", htmlAttrs(srcText, "href"), htmlAttrs(dstText, "href"))...)
	problems = append(problems, diffSeq("HTML の src", htmlAttrs(srcText, "src"), htmlAttrs(dstText, "src"))...)
	problems = append(problems, diffSeq("HTML タグ", htmlTagNames(srcText), htmlTagNames(dstText))...)
	problems = append(problems, titleLinkProblems(srcLinks, dstLinks, titles)...)
	return compact(problems)
}

// unescapeBreaks turns a model that wrote the two characters \ and n into real line breaks.
func trimLineSpaces(s string) string {
	lines := strings.Split(s, "\n")
	for i, line := range lines {
		lines[i] = strings.TrimRight(line, " \t")
	}
	return strings.Trim(strings.Join(lines, "\n"), "\n")
}

func unescapeBreaks(s string) string {
	escaped := strings.Count(s, `\n`)
	if escaped == 0 || strings.Count(s, "\n") > escaped {
		return s
	}
	s = strings.ReplaceAll(s, `\r\n`, "\n")
	return strings.ReplaceAll(s, `\n`, "\n")
}

func englishLeftovers(s string) []string {
	masked := maskLinksAndCode(s)
	var problems []string
	for _, line := range strings.Split(masked, "\n") {
		if hasKana(line) || !englishRun(line) {
			continue
		}
		problems = append(problems, "英語の文が残っている: "+shorten(line))
		if len(problems) == 3 {
			break
		}
	}
	return problems
}

func englishRun(line string) bool {
	words := strings.Fields(line)
	asciiWords := 0
	stops := 0
	for _, word := range words {
		token := strings.Trim(word, ".,;:!?_\"'*()[]")
		if token == "" || !isASCIIWord(token) {
			continue
		}
		asciiWords++
		switch strings.ToLower(token) {
		case "the", "and", "from", "with", "for", "that", "this", "by", "of", "to", "in", "is", "are", "you", "your", "our", "can", "be", "a", "an":
			stops++
		}
	}
	return asciiWords >= 4 && stops >= 2
}

func isASCIIWord(s string) bool {
	for _, r := range s {
		if r > unicode.MaxASCII || !unicode.IsLetter(r) {
			return false
		}
	}
	return true
}

func maskLinksAndCode(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); {
		if s[i] == '`' {
			j := strings.IndexByte(s[i+1:], '`')
			nl := strings.IndexByte(s[i+1:], '\n')
			if j >= 0 && (nl < 0 || j < nl) {
				b.WriteString("名")
				i = i + 1 + j + 1
				continue
			}
		}
		if s[i] == '!' && i+1 < len(s) && s[i+1] == '[' {
			if _, _, next, ok := parseMDDest(s, i+1); ok {
				b.WriteString("名")
				i = next
				continue
			}
		}
		if s[i] == '[' {
			if _, _, next, ok := parseMDDest(s, i); ok {
				b.WriteString("名")
				i = next
				continue
			}
		}
		b.WriteByte(s[i])
		i++
	}
	return b.String()
}

func compact(in []string) []string {
	var out []string
	for _, item := range in {
		if item != "" {
			out = append(out, item)
		}
	}
	return out
}

func hasKana(s string) bool {
	for _, r := range s {
		if unicode.In(r, unicode.Hiragana, unicode.Katakana) {
			return true
		}
	}
	return false
}

func diffBag(name string, want, got []string) []string {
	if bagEqual(want, got) {
		return nil
	}
	missing := bagSubtract(want, got)
	extra := bagSubtract(got, want)
	sort.Strings(missing)
	sort.Strings(extra)
	msg := fmt.Sprintf("%s が一致しない（原文 %d、訳 %d）", name, len(want), len(got))
	if len(missing) > 0 {
		msg += "。訳にない " + quoteList(missing)
	}
	if len(extra) > 0 {
		msg += "。原文にない " + quoteList(extra)
	}
	return []string{msg}
}

func bagEqual(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	count := make(map[string]int, len(a))
	for _, s := range a {
		count[s]++
	}
	for _, s := range b {
		if count[s] == 0 {
			return false
		}
		count[s]--
	}
	return true
}

func bagSubtract(a, b []string) []string {
	count := make(map[string]int, len(b))
	for _, s := range b {
		count[s]++
	}
	var out []string
	for _, s := range a {
		if count[s] > 0 {
			count[s]--
			continue
		}
		out = append(out, s)
	}
	return out
}

func quoteList(items []string) string {
	limit := len(items)
	if limit > 3 {
		limit = 3
	}
	parts := make([]string, limit)
	for i := 0; i < limit; i++ {
		parts[i] = fmt.Sprintf("%q", shorten(items[i]))
	}
	s := strings.Join(parts, "、")
	if len(items) > limit {
		s += fmt.Sprintf(" ほか %d", len(items)-limit)
	}
	return s
}

func diffSeq(name string, want, got []string) []string {
	if len(want) == 0 && len(got) == 0 {
		return nil
	}
	same := len(want) == len(got)
	if same {
		for i := range want {
			if want[i] != got[i] {
				same = false
				break
			}
		}
	}
	if same {
		return nil
	}
	limit := len(want)
	if len(got) < limit {
		limit = len(got)
	}
	index := limit
	for i := 0; i < limit; i++ {
		if want[i] != got[i] {
			index = i
			break
		}
	}
	wantShow, gotShow := "", ""
	if index < len(want) {
		wantShow = want[index]
	}
	if index < len(got) {
		gotShow = got[index]
	}
	return []string{fmt.Sprintf("%s が一致しない（原文 %d、訳 %d）。位置 %d の原文 %q、訳 %q", name, len(want), len(got), index, shorten(wantShow), shorten(gotShow))}
}

func shorten(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if len(s) > 80 {
		return s[:80] + "…"
	}
	return s
}

var (
	headingRE = regexp.MustCompile(`(?m)^(#{1,6})[ \t]+\S`)
	listRE    = regexp.MustCompile(`(?m)^[ \t]*([-*+]|[0-9]+\.)[ \t]+`)
	tableRE   = regexp.MustCompile(`(?m)^[ \t]*\|`)
	hrefRE    = regexp.MustCompile(`(?i)(?:^|[\s<])href\s*=\s*["']([^"']+)["']`)
	srcAttrRE = regexp.MustCompile(`(?i)(?:^|[\s<])src\s*=\s*["']([^"']+)["']`)
	tagRE     = regexp.MustCompile(`(?i)<(/?)([a-zA-Z][a-zA-Z0-9]*)\b`)
)

func stripFences(s string) string {
	lines := strings.Split(s, "\n")
	var b strings.Builder
	fence := ""
	for _, line := range lines {
		trimmed := strings.TrimLeft(line, " \t")
		if fence == "" {
			if marker, ok := openingFence(trimmed); ok {
				fence = marker
				b.WriteByte('\n')
				continue
			}
			b.WriteString(line)
			b.WriteByte('\n')
			continue
		}
		if strings.HasPrefix(trimmed, fence) && strings.TrimSpace(strings.TrimPrefix(trimmed, fence)) == "" {
			fence = ""
		}
		b.WriteByte('\n')
	}
	return b.String()
}

func openingFence(trimmed string) (string, bool) {
	marker := ""
	switch {
	case strings.HasPrefix(trimmed, "```"):
		marker = "```"
	case strings.HasPrefix(trimmed, "~~~"):
		marker = "~~~"
	default:
		return "", false
	}
	rest := trimmed[len(marker):]
	if rest == "" {
		return marker, true
	}
	r := []rune(rest)[0]
	if r == ' ' || r == '\t' || unicode.IsLetter(r) || unicode.IsDigit(r) {
		return marker, true
	}
	return "", false
}

func headingMarks(s string) []string {
	var marks []string
	for _, line := range strings.Split(stripFences(s), "\n") {
		if m := headingRE.FindStringSubmatch(line); m != nil {
			marks = append(marks, m[1])
		}
	}
	return marks
}

func listMarkers(s string) []string {
	var marks []string
	for _, m := range listRE.FindAllStringSubmatch(stripFences(s), -1) {
		marks = append(marks, m[1])
	}
	return marks
}

func tableRows(s string) int {
	return len(tableRE.FindAllString(stripFences(s), -1))
}

func htmlAttrs(s, attr string) []string {
	re := hrefRE
	if attr == "src" {
		re = srcAttrRE
	}
	var vals []string
	for _, m := range re.FindAllStringSubmatch(stripFences(s), -1) {
		vals = append(vals, m[1])
	}
	return vals
}

func htmlTagNames(s string) []string {
	var names []string
	for _, m := range tagRE.FindAllStringSubmatch(stripFences(s), -1) {
		names = append(names, m[1]+strings.ToLower(m[2]))
	}
	return names
}

func linkDests(links []mdLink) []string {
	dests := make([]string, len(links))
	for i, link := range links {
		dests[i] = link.dest
	}
	return dests
}

func scanMarkdown(s string) (links []mdLink, images []string, codes []string) {
	s = stripFences(s)
	for i := 0; i < len(s); {
		if s[i] == '`' {
			j := strings.IndexByte(s[i+1:], '`')
			nl := strings.IndexByte(s[i+1:], '\n')
			if j >= 0 && (nl < 0 || j < nl) {
				codes = append(codes, s[i+1:i+1+j])
				i = i + 1 + j + 1
				continue
			}
		}
		if s[i] == '!' && i+1 < len(s) && s[i+1] == '[' {
			if _, dest, next, ok := parseMDDest(s, i+1); ok {
				images = append(images, dest)
				i = next
				continue
			}
		}
		if s[i] == '[' {
			if text, dest, next, ok := parseMDDest(s, i); ok {
				links = append(links, mdLink{text: text, dest: dest})
				i = next
				continue
			}
		}
		i++
	}
	return links, images, codes
}

func parseMDDest(s string, bracket int) (text, dest string, next int, ok bool) {
	rel := strings.Index(s[bracket:], "](")
	if rel < 0 {
		return "", "", 0, false
	}
	text = s[bracket+1 : bracket+rel]
	rest := bracket + rel + 2
	end := strings.IndexByte(s[rest:], ')')
	if end < 0 {
		return "", "", 0, false
	}
	dest = strings.TrimSpace(s[rest : rest+end])
	if sp := strings.IndexAny(dest, " \t\n"); sp >= 0 {
		dest = strings.TrimSpace(dest[:sp])
	}
	return text, dest, rest + end + 1, true
}

func titleLinkProblems(src, dst []mdLink, titles map[string]string) []string {
	type needed struct {
		dest  string
		title string
		count int
	}
	var needs []needed
	index := map[string]int{}
	for _, link := range src {
		title, ok := capabilityTitle(link, titles)
		if !ok || !strings.EqualFold(normSpace(link.text), normSpace(title)) {
			continue
		}
		if i, ok := index[link.dest]; ok {
			needs[i].count++
			continue
		}
		index[link.dest] = len(needs)
		needs = append(needs, needed{dest: link.dest, title: title, count: 1})
	}
	have := map[string]int{}
	for _, link := range dst {
		title, ok := capabilityTitle(link, titles)
		if !ok || normSpace(link.text) != normSpace(title) {
			continue
		}
		have[link.dest]++
	}
	var problems []string
	for _, n := range needs {
		if have[n.dest] < n.count {
			problems = append(problems, fmt.Sprintf("リンク表示を title のままにする: [%s](%s)", n.title, n.dest))
		}
	}
	return problems
}

func capabilityTitle(link mdLink, titles map[string]string) (string, bool) {
	slug, ok := capabilitySlug(link.dest)
	if !ok {
		return "", false
	}
	title, ok := titles[slug]
	return title, ok
}

func capabilitySlug(dest string) (string, bool) {
	d := strings.TrimSpace(dest)
	if i := strings.IndexAny(d, "?#"); i >= 0 {
		d = d[:i]
	}
	d = strings.TrimSuffix(d, "/")
	const prefix = "/capabilities/"
	if !strings.HasPrefix(d, prefix) {
		return "", false
	}
	slug := strings.TrimPrefix(d, prefix)
	if slug == "" || strings.Contains(slug, "/") {
		return "", false
	}
	return slug, true
}

func normSpace(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

func titleMap(titles []capTitle) map[string]string {
	m := make(map[string]string, len(titles))
	for _, t := range titles {
		m[t.slug] = t.title
	}
	return m
}
