package main

import (
	"fmt"
	"strings"
)

// plamoSystem is the system message for plamo-3-translate. The model translates
// the user message and does not follow instructions. No newline follows "---".
const plamoSystem = "[plamo-translate]\ntarget_lang=ja\nform=plain\n---"

// plamoStop cuts the tags the model emits after a translation.
var plamoStop = []string{"<|plamo:tag|>", "<|plamo:bos|>"}

const plamoPing = "The quick brown fox jumps over the lazy dog."

const outputContract = `あなたは DORA の capabilities を日本語に訳す。訳文以外は出力しない。

翻訳方針と用語集が規則である。方針の「訳し方」と「訳例」に従う。用語集の日本語を使い、記事ごとに別の訳語を作らない。

出力は次の3つの印だけにする。印はそれぞれ行頭に置く。コードフェンス、前置き、解説、出典の引用、フロントマターは付けない。改行は \n という2文字にせず、実際の改行で書く。

英文の文は残さない。英語のままにするのは、方針にある語、人名、製品名、リンクの title、書籍・コース・記事の題名だけである。Excerpted from のような地の文は訳す。technical capability は「技術的な能力」、technical practice は「技術的プラクティス」と訳し分ける。our research や our findings は「DORAの研究」「DORAの調査結果」と書く。

<<<HEADLINE>>>
headline の日本語。1行。YAML の引用符は付けない。
<<<SUMMARY>>>
summary の日本語。Markdown を書いてよい。YAML の | や引用符は付けない。
<<<BODY>>>
本文の日本語。

構造は原文から変えない。
- 見出しの個数と # の段数を揃える。見出しを足さない。削らない。
- リスト記号（- * + と番号）の種類、個数、並びを揃える。
- Markdown のリンク先と画像パス、HTML の href と src、タグの名前と順、表の行、バッククォート内、HTML の実体参照を変えない。
- リンク先が /capabilities/<slug> で、表示文字がその capability の title と大文字小文字を無視して一致するときは、表示を下の title の英語そのものにする。一致しない表示文字は訳す。リンク先の title に取り替えない。
- 英語のまま残すものは、方針に書いてあるものだけである。
`

func systemPrompt(policy, glossary string, titles []capTitle) string {
	var b strings.Builder
	b.WriteString(outputContract)
	b.WriteString("\nケイパビリティの title。リンク表示がこれと一致するときは、この英語のまま残す。\n")
	for _, t := range titles {
		fmt.Fprintf(&b, "- %s: %s\n", t.slug, t.title)
	}
	b.WriteString("\n===== TRANSLATION_POLICY.md =====\n")
	b.WriteString(strings.TrimSpace(policy))
	b.WriteString("\n\n===== capabilities/GLOSSARY.md =====\n")
	b.WriteString(strings.TrimSpace(glossary))
	b.WriteByte('\n')
	return b.String()
}

func userPrompt(a article, problems []string) string {
	var b strings.Builder
	if len(problems) > 0 {
		b.WriteString("前回の訳は次の検査に落ちた。原文から訳し直し、指定の印だけを出す。\n\n")
		for _, p := range problems {
			b.WriteString("- ")
			b.WriteString(p)
			b.WriteByte('\n')
		}
		b.WriteByte('\n')
	}
	fmt.Fprintf(&b, "対象 slug: %s\n\n", a.slug)
	b.WriteString("--- headline ---\n")
	b.WriteString(a.headline)
	b.WriteString("\n\n--- summary ---\n")
	b.WriteString(a.summary)
	b.WriteString("\n\n--- body ---\n")
	b.WriteString(a.body)
	b.WriteByte('\n')
	return b.String()
}
