package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "translate:", err)
		os.Exit(1)
	}
}

type stringsFlag []string

func (s *stringsFlag) String() string { return strings.Join(*s, ",") }

func (s *stringsFlag) Set(v string) error {
	for _, part := range strings.Split(v, ",") {
		part = strings.TrimSpace(part)
		if part != "" {
			*s = append(*s, part)
		}
	}
	return nil
}

func run(args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("translate", flag.ContinueOnError)
	fs.SetOutput(stderr)
	endpoint := fs.String("endpoint", "http://127.0.0.1:12341/v1/chat/completions", "OpenAI 互換の /v1/chat/completions")
	model := fs.String("model", "", "送る model。空ならサーバーが読み込んだモデル")
	var slugs stringsFlag
	fs.Var(&slugs, "slug", "訳す記事。繰り返すかカンマで区切る。省略時は全記事")
	timeout := fs.Duration("timeout", 20*time.Minute, "1回の推論の待ち時間")
	maxOutput := fs.Int("max-output", 65536, "max_tokens。推論トークンも含まれる")
	reasoning := fs.String("reasoning", "high", "chat_template_kwargs の reasoning_effort。low、medium、high")
	retries := fs.Int("retries", 2, "検査に落ちたときのやり直し回数")
	dryRun := fs.Bool("dry-run", false, "ファイルへ書かず標準出力へ出す")
	ping := fs.Bool("ping", false, "モデルが pong と返すか確認する")
	list := fs.Bool("list", false, "記事の slug を一覧する")
	rootFlag := fs.String("root", "", "リポジトリのルート。省略時はカレントから探す")
	fs.Usage = func() {
		fmt.Fprintf(stderr, "使い方: translate [flags]\n\ncapabilities/original を TRANSLATION_POLICY.md に従って capabilities/ja へ訳す。\n先に blum8 の mlx_lm.server をローカルへポートフォワードする。\n\n")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	root := *rootFlag
	if root == "" {
		var err error
		root, err = findRoot(".")
		if err != nil {
			return err
		}
	}
	if *list {
		found, err := listSlugs(root)
		if err != nil {
			return err
		}
		for _, slug := range found {
			fmt.Fprintln(stdout, slug)
		}
		return nil
	}
	if *ping {
		client := newAPIClient(*endpoint, *model, 4096, *reasoning, *timeout)
		text, stats, err := client.chat(context.Background(), "", "Reply with exactly the single word pong.")
		if err != nil {
			return err
		}
		fmt.Fprintf(stderr, "ping: %s\n", stats)
		fmt.Fprintln(stdout, strings.TrimSpace(text))
		return nil
	}
	if *retries < 0 {
		return fmt.Errorf("-retries は 0 以上")
	}
	policy, glossary, titles, err := loadCorpus(root)
	if err != nil {
		return err
	}
	system := systemPrompt(policy, glossary, titles)
	bySlug := titleMap(titles)
	if len(slugs) == 0 {
		slugs, err = listSlugs(root)
		if err != nil {
			return err
		}
	}
	client := newAPIClient(*endpoint, *model, *maxOutput, *reasoning, *timeout)
	var failed []string
	for _, slug := range slugs {
		if err := translateOne(context.Background(), client, root, system, bySlug, slug, *retries, *dryRun, stdout, stderr); err != nil {
			fmt.Fprintf(stderr, "%s: %v\n", slug, err)
			failed = append(failed, slug)
		}
	}
	if len(failed) > 0 {
		return fmt.Errorf("%d 件失敗: %s", len(failed), strings.Join(failed, ", "))
	}
	return nil
}

type chatter interface {
	chat(ctx context.Context, system, input string) (string, usage, error)
}

func translateOne(ctx context.Context, client chatter, root, system string, titles map[string]string, slug string, retries int, dryRun bool, stdout, stderr io.Writer) error {
	original := filepath.Join(root, "capabilities", "original")
	art, err := loadArticle(original, slug)
	if err != nil {
		return err
	}
	var problems []string
	var best string
	var bestWarnings []string
	haveBest := false
	attempts := retries + 1
	for attempt := 1; attempt <= attempts; attempt++ {
		fmt.Fprintf(stderr, "%s: attempt %d/%d\n", slug, attempt, attempts)
		text, stats, err := client.chat(ctx, system, userPrompt(art, problems))
		if stats.InputTokens > 0 || stats.OutputTokens > 0 {
			fmt.Fprintf(stderr, "%s: %s\n", slug, stats)
		}
		if err != nil {
			problems = []string{err.Error()}
			fmt.Fprintf(stderr, "%s: %v\n", slug, err)
			continue
		}
		headline, summary, body, err := parseTranslation(text)
		if err != nil {
			problems = []string{err.Error()}
			fmt.Fprintf(stderr, "%s: %v\n", slug, err)
			continue
		}
		problems = checkTranslation(art, headline, summary, body, titles)
		rendered, err := renderArticle(art, headline, summary, body)
		if err != nil {
			return err
		}
		warnings := englishLeftovers(summary + "\n" + body)
		if len(problems) > 0 {
			fmt.Fprintf(stderr, "%s: 検査に落ちた\n", slug)
			for _, problem := range problems {
				fmt.Fprintf(stderr, "  %s\n", problem)
			}
			continue
		}
		if !haveBest || len(warnings) < len(bestWarnings) {
			best = rendered
			bestWarnings = warnings
			haveBest = true
		}
		if len(warnings) == 0 {
			break
		}
		fmt.Fprintf(stderr, "%s: 英語の文が残っている\n", slug)
		for _, warning := range warnings {
			fmt.Fprintf(stderr, "  %s\n", warning)
		}
		problems = warnings
	}
	if !haveBest {
		if len(problems) == 0 {
			return fmt.Errorf("訳を得られなかった")
		}
		return fmt.Errorf("検査に落ちた:\n- %s", strings.Join(problems, "\n- "))
	}
	for _, warning := range bestWarnings {
		fmt.Fprintf(stderr, "%s: 警告: %s\n", slug, warning)
	}
	rendered := best
	if dryRun {
		fmt.Fprintln(stdout, rendered)
		return nil
	}
	dest := filepath.Join(root, "capabilities", "ja", slug, "index.md")
	if err := writeAtomic(dest, rendered); err != nil {
		return err
	}
	fmt.Fprintf(stderr, "%s: wrote %s\n", slug, dest)
	return nil
}
