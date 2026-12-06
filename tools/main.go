package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"os/signal"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"syscall"
	"time"
)

func main() {
	ctx, stop := cancelOnSignal(context.Background())
	defer stop()
	if err := dispatch(ctx, os.Args[1:], os.Stdout, os.Stderr); err != nil {
		if errors.Is(err, context.Canceled) {
			fmt.Fprintln(os.Stderr, "translate: 中断した")
			os.Exit(130)
		}
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func dispatch(ctx context.Context, args []string, stdout, stderr io.Writer) error {
	if len(args) == 0 || args[0] == "-h" || args[0] == "--help" || args[0] == "help" {
		fmt.Fprintf(stderr, "使い方: tools <command>\n\nlist       original/ のディレクトリと記事を出す\ntranslate  記事を訳して ja/ に書く\n")
		return nil
	}
	switch args[0] {
	case "list":
		return runList(args[1:], stdout, stderr)
	case "translate":
		return run(ctx, args[1:], stdout, stderr)
	default:
		return fmt.Errorf("不明なコマンド %s", args[0])
	}
}

// cancelOnSignal cancels ctx on the first SIGINT or SIGTERM so the HTTP
// request closes and mlx_lm.server stops generation. A second signal exits.
func cancelOnSignal(parent context.Context) (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithCancel(parent)
	sigs := make(chan os.Signal, 2)
	signal.Notify(sigs, os.Interrupt, syscall.SIGTERM)
	go func() {
		select {
		case <-sigs:
			cancel()
			<-sigs
			os.Exit(130)
		case <-ctx.Done():
			signal.Stop(sigs)
		}
	}()
	return ctx, cancel
}

func run(ctx context.Context, args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("translate", flag.ContinueOnError)
	fs.SetOutput(stderr)
	endpoint := fs.String("endpoint", "http://127.0.0.1:12341/v1/chat/completions", "OpenAI 互換の /v1/chat/completions")
	model := fs.String("model", "plamo-3-translate-31b", "送る model")
	timeout := fs.Duration("timeout", 40*time.Minute, "1回の推論の待ち時間")
	maxOutput := fs.Int("max-output", 65536, "max_tokens")
	batch := fs.Int("batch", 0, "章をまとめる原文の最大文字数。0 なら段落ごとに訳す")
	jobs := fs.Int("jobs", 1, "同時に訳す記事数。1記事の中は順番に訳す")
	throttle := fs.Float64("throttle", 0, "各推論のあと、その推論時間にこの割合を掛けた時間だけ待つ。0 で待たない")
	reasoning := fs.String("reasoning", "", "chat_template_kwargs の reasoning_effort。空なら送らない")
	retries := fs.Int("retries", 2, "通信に失敗したときのやり直し回数")
	dryRun := fs.Bool("dry-run", false, "ファイルへ書かず標準出力へ出す")
	outPath := fs.String("out", "", "成功した訳の出力先ディレクトリ。ファイルは <パス>-<番号>.md。省略時は ja/<パス>/ の原文と同じファイル名")
	failOut := fs.String("fail-out", "", "検査に落ちた訳の出力先ディレクトリ。ファイルは <パス>-<番号>.md。省略時は書かない")
	skipCheck := fs.Bool("skip-check", false, "検査をしない")
	showStream := fs.Bool("stream", true, "記事ごとに1行で thinking と output を標準エラーへ出す。端末では古い文字を消して1行に保つ。止めるときは -stream=false")
	showStats := fs.Bool("stats", false, "記事ごとに入力・生成トークン数と tok/s を出す")
	ping := fs.Bool("ping", false, "短い英文を訳して接続を確認する")
	rootFlag := fs.String("root", "", "リポジトリのルート。省略時はカレントから探す")
	fs.Usage = func() {
		fmt.Fprintf(stderr, "使い方: tools translate [flags] <パス>...\n\nパスは original/ からの相対パスで、段は / で区切る。その位置とそれより下の記事を訳す。\n先に blum8 の mlx_lm.server をローカルへポートフォワードする。\n\n")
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
	if *ping {
		client := newAPIClient(*endpoint, *model, 128, *reasoning, *timeout, streamLog(*showStream, stderr))
		client.stop = plamoStop
		text, stats, err := client.chat(ctx, plamoSystem, plamoPing)
		if err != nil {
			return err
		}
		if *showStats {
			fmt.Fprintf(stderr, "ping: %s\n", stats)
		}
		fmt.Fprintln(stdout, stripPlamoTail(text))
		return nil
	}
	if *retries < 0 {
		return fmt.Errorf("-retries は 0 以上")
	}
	if *batch < 0 {
		return fmt.Errorf("-batch は 0 以上")
	}
	if *jobs < 1 {
		return fmt.Errorf("-jobs は 1 以上")
	}
	if math.IsNaN(*throttle) || math.IsInf(*throttle, 0) || *throttle < 0 {
		return fmt.Errorf("-throttle は 0 以上")
	}
	if *outPath != "" && *dryRun {
		return fmt.Errorf("-out と -dry-run は同時に指定できない")
	}
	if *failOut != "" && *dryRun {
		return fmt.Errorf("-fail-out と -dry-run は同時に指定できない")
	}
	if *outPath != "" && *failOut != "" && sameDir(*outPath, *failOut) {
		return fmt.Errorf("-out と -fail-out は別のディレクトリにしてください")
	}
	if *outPath != "" {
		if err := ensureOutDir("-out", *outPath); err != nil {
			return err
		}
	}
	if *failOut != "" {
		if err := ensureOutDir("-fail-out", *failOut); err != nil {
			return err
		}
	}
	paths := fs.Args()
	if len(paths) == 0 {
		return fmt.Errorf("訳すパスを指定してください")
	}
	rels, err := expandPaths(root, paths)
	if err != nil {
		return err
	}
	_, _, err = loadCorpus(root)
	if err != nil {
		return err
	}
	base := newAPIClient(*endpoint, *model, *maxOutput, *reasoning, *timeout, io.Discard)
	base.stop = plamoStop
	disp := newLiveDisplay(stderr, *showStream && isTerminal(stderr), func() int { return terminalWidth(stderr) })
	defer disp.finish()
	out := &lockedWriter{w: stdout}
	return translateSlugs(ctx, rels, *jobs, func(ctx context.Context, slug string) error {
		log := io.Writer(io.Discard)
		if *showStream {
			if disp.live {
				disp.open(slug)
				defer disp.close(slug)
				log = disp.stream(slug)
			} else {
				log = disp.raw()
			}
		}
		client := base.withLog(log)
		err := translateOne(ctx, client, root, slug, *retries, *batch, *throttle, *dryRun, *showStats, *skipCheck, *outPath, *failOut, out, disp)
		if err != nil && !errors.Is(err, context.Canceled) {
			fmt.Fprintf(disp, "%s: %v\n", slug, err)
		}
		return err
	})
}

// translateSlugs runs articles with at most jobs in flight. One article stays
// on a single goroutine so its fields and chapters stay in order.
func translateSlugs(ctx context.Context, slugs []string, jobs int, fn func(context.Context, string) error) error {
	if jobs < 1 {
		jobs = 1
	}
	if jobs > len(slugs) {
		jobs = len(slugs)
	}
	sem := make(chan struct{}, jobs)
	var wg sync.WaitGroup
	var mu sync.Mutex
	var failed []string
	var cancelErr error
	for _, slug := range slugs {
		if err := ctx.Err(); err != nil {
			mu.Lock()
			if cancelErr == nil {
				cancelErr = err
			}
			mu.Unlock()
			break
		}
		wg.Add(1)
		go func(slug string) {
			defer wg.Done()
			select {
			case <-ctx.Done():
				mu.Lock()
				if cancelErr == nil {
					cancelErr = ctx.Err()
				}
				mu.Unlock()
				return
			case sem <- struct{}{}:
			}
			defer func() { <-sem }()
			if err := ctx.Err(); err != nil {
				mu.Lock()
				if cancelErr == nil {
					cancelErr = err
				}
				mu.Unlock()
				return
			}
			err := fn(ctx, slug)
			if err == nil {
				return
			}
			mu.Lock()
			defer mu.Unlock()
			if errors.Is(err, context.Canceled) {
				if cancelErr == nil {
					cancelErr = err
				}
				return
			}
			failed = append(failed, slug)
		}(slug)
	}
	wg.Wait()
	mu.Lock()
	err := cancelErr
	failed = append([]string(nil), failed...)
	mu.Unlock()
	if err != nil {
		return err
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if len(failed) == 0 {
		return nil
	}
	sort.Strings(failed)
	return fmt.Errorf("%d 件失敗: %s", len(failed), strings.Join(failed, ", "))
}

type lockedWriter struct {
	mu sync.Mutex
	w  io.Writer
}

func (w *lockedWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.w.Write(p)
}

type chatter interface {
	chat(ctx context.Context, system, input string) (string, usage, error)
}

func throttlePause(spent time.Duration, ratio float64) time.Duration {
	if ratio <= 0 || spent <= 0 || math.IsNaN(ratio) || math.IsInf(ratio, 0) {
		return 0
	}
	pause := time.Duration(float64(spent) * ratio)
	if pause <= 0 {
		return 0
	}
	return pause
}

func throttleAfter(ctx context.Context, slug, part string, spent time.Duration, ratio float64, stderr io.Writer) error {
	pause := throttlePause(spent, ratio)
	if pause <= 0 || ctx.Err() != nil {
		return nil
	}
	fmt.Fprintf(stderr, "%s: %s %.1fs 待機\n", slug, part, pause.Seconds())
	return waitFn(ctx, pause)
}

var waitFn = sleepCtx

var monoNow = time.Now

func sleepCtx(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func streamLog(enabled bool, w io.Writer) io.Writer {
	if !enabled {
		return nil
	}
	return w
}

func expandPaths(root string, paths []string) ([]string, error) {
	refs, err := walkArticles(root)
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	var rels []string
	for _, path := range paths {
		rel, err := cleanRel(path)
		if err != nil {
			return nil, err
		}
		matched := articlesUnder(refs, rel)
		if len(matched) == 0 {
			return nil, fmt.Errorf("%s の記事がない", rel)
		}
		for _, ref := range matched {
			if seen[ref.rel] {
				continue
			}
			seen[ref.rel] = true
			rels = append(rels, ref.rel)
		}
	}
	sort.Strings(rels)
	return rels, nil
}

func runList(args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("list", flag.ContinueOnError)
	fs.SetOutput(stderr)
	dir := fs.String("dir", "", "original/ からの相対パス。段は / で区切る。省略時は直下のディレクトリ名")
	rootFlag := fs.String("root", "", "リポジトリのルート。省略時はカレントから探す")
	fs.Usage = func() {
		fmt.Fprintf(stderr, "使い方: tools list [-dir パス]\n\n-dir が無いときは original/ 直下のディレクトリ名を出す。あるときは、その位置とそれより下の記事を出す。ja/ に同じファイルがある行は末尾にタブと ja を付ける。\n\n")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if fs.NArg() != 0 {
		return fmt.Errorf("list はパスを引数に取らない")
	}
	root := *rootFlag
	if root == "" {
		var err error
		root, err = findRoot(".")
		if err != nil {
			return err
		}
	}
	if strings.TrimSpace(*dir) == "" {
		names, err := topDirs(root)
		if err != nil {
			return err
		}
		for _, name := range names {
			fmt.Fprintln(stdout, name)
		}
		return nil
	}
	rel, err := cleanRel(*dir)
	if err != nil {
		return err
	}
	info, err := os.Stat(filepath.Join(root, "original", filepath.FromSlash(rel)))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("%s がない", rel)
		}
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("%s はディレクトリではない", rel)
	}
	refs, err := walkArticles(root)
	if err != nil {
		return err
	}
	for _, ref := range articlesUnder(refs, rel) {
		line := ref.rel
		if jaHas(root, ref) {
			line += "\tja"
		}
		fmt.Fprintln(stdout, line)
	}
	return nil
}

func translateOne(ctx context.Context, client chatter, root, rel string, retries, batch int, throttle float64, dryRun, showStats, skipCheck bool, outPath, failOut string, stdout, stderr io.Writer) error {
	art, err := loadArticle(root, rel)
	if err != nil {
		return err
	}
	var headline, summary, subhead string
	if frontHas(art.front, "headline") {
		headline, err = translateSource(ctx, client, art.headline, retries, throttle, showStats, rel, "headline", stderr)
		if err != nil {
			return err
		}
		headline = strings.Join(strings.Fields(headline), " ")
	}
	if frontHas(art.front, "summary") {
		summary, err = translateBlocks(ctx, client, art.summary, retries, batch, throttle, showStats, rel, "summary", stderr)
		if err != nil {
			return err
		}
		summary = trimLineSpaces(summary)
	}
	if frontHas(art.front, "subhead") {
		subhead, err = translateBlocks(ctx, client, art.subhead, retries, batch, throttle, showStats, rel, "subhead", stderr)
		if err != nil {
			return err
		}
		subhead = trimLineSpaces(subhead)
	}
	body, err := translateBlocks(ctx, client, art.body, retries, batch, throttle, showStats, rel, "body", stderr)
	if err != nil {
		return err
	}
	body = trimLineSpaces(body)
	var problems []string
	if !skipCheck {
		problems = checkTranslation(art, headline, summary, subhead, body)
	}
	rendered, err := renderArticle(art, headline, summary, subhead, body)
	if err != nil {
		return err
	}
	name := strings.ReplaceAll(rel, "/", "-")
	if len(problems) > 0 {
		fmt.Fprintf(stderr, "%s: 検査に落ちた\n", rel)
		for _, problem := range problems {
			fmt.Fprintf(stderr, "  %s\n", problem)
		}
		if failOut != "" {
			if err := writeOut("-fail-out", failOut, name, rendered, stderr); err != nil {
				return err
			}
		}
		return fmt.Errorf("検査に落ちた:\n- %s", strings.Join(problems, "\n- "))
	}
	for _, warning := range englishLeftovers(joinLead(summary, subhead) + "\n" + body) {
		fmt.Fprintf(stderr, "%s: 警告: %s\n", rel, warning)
	}
	if outPath == "" && dryRun {
		fmt.Fprintln(stdout, rendered)
		return nil
	}
	if outPath != "" {
		return writeOut("-out", outPath, name, rendered, stderr)
	}
	dest := filepath.Join(root, "ja", filepath.FromSlash(rel), art.file)
	if err := writeAtomic(dest, rendered); err != nil {
		return err
	}
	fmt.Fprintf(stderr, "%s: wrote %s\n", rel, dest)
	return nil
}

// translateBlocks sends chapters together while they fit in batch runes.
// batch <= 0 keeps one paragraph per request.
func translateBlocks(ctx context.Context, client chatter, source string, retries, batch int, throttle float64, showStats bool, slug, label string, stderr io.Writer) (string, error) {
	blocks := packSourceBlocks(splitSourceBlocks(source), batch)
	if len(blocks) == 0 {
		return "", nil
	}
	parts := make([]string, len(blocks))
	for i, block := range blocks {
		part := label
		if len(blocks) > 1 {
			part = fmt.Sprintf("%s %d/%d", label, i+1, len(blocks))
		}
		text, err := translateSource(ctx, client, block.text, retries, throttle, showStats, slug, part, stderr)
		if err != nil {
			return "", err
		}
		parts[i] = text
	}
	return joinSourceBlocks(blocks, parts), nil
}

// translateSource sends one source field as the user message. Retries cover
// transport and API errors only. The same temperature-0 text is not retried
// after a check failure, because plamo-translate would translate the complaint.
func translateSource(ctx context.Context, client chatter, source string, retries int, throttle float64, showStats bool, slug, part string, stderr io.Writer) (string, error) {
	if strings.TrimSpace(source) == "" {
		return "", nil
	}
	attempts := retries + 1
	if attempts < 1 {
		attempts = 1
	}
	var last error
	for attempt := 1; attempt <= attempts; attempt++ {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		fmt.Fprintf(stderr, "%s: %s attempt %d/%d\n", slug, part, attempt, attempts)
		start := monoNow()
		text, stats, err := client.chat(ctx, plamoSystem, source)
		spent := monoNow().Sub(start)
		if showStats && (stats.InputTokens > 0 || stats.OutputTokens > 0) {
			fmt.Fprintf(stderr, "%s: %s\n", slug, stats)
		}
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		if sleepErr := throttleAfter(ctx, slug, part, spent, throttle, stderr); sleepErr != nil {
			return "", sleepErr
		}
		if err == nil {
			text = stripPlamoTail(text)
			if strings.TrimSpace(text) != "" {
				return text, nil
			}
			err = fmt.Errorf("%s の訳が空", part)
		}
		last = err
		fmt.Fprintf(stderr, "%s: %v\n", slug, err)
	}
	return "", last
}

func stripPlamoTail(text string) string {
	cut := len(text)
	for _, marker := range plamoStop {
		if i := strings.Index(text, marker); i >= 0 && i < cut {
			cut = i
		}
	}
	return strings.TrimSpace(text[:cut])
}

func ensureOutDir(flagName, dir string) error {
	info, err := os.Stat(dir)
	if errors.Is(err, os.ErrNotExist) {
		return os.MkdirAll(dir, 0o755)
	}
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("%s はディレクトリにしてください", flagName)
	}
	return nil
}

func sameDir(a, b string) bool {
	aa, errA := filepath.Abs(a)
	bb, errB := filepath.Abs(b)
	if errA != nil || errB != nil {
		return filepath.Clean(a) == filepath.Clean(b)
	}
	return aa == bb
}

// outFile is <dir>/<slug>-<index>.md. index starts at 1 and skips names that exist.
func outFile(flagName, dir, slug string) (string, error) {
	if err := ensureOutDir(flagName, dir); err != nil {
		return "", err
	}
	for n := 1; n < 10000; n++ {
		candidate := filepath.Join(dir, fmt.Sprintf("%s-%d.md", slug, n))
		_, err := os.Stat(candidate)
		if errors.Is(err, os.ErrNotExist) {
			return candidate, nil
		}
		if err != nil {
			return "", err
		}
	}
	return "", fmt.Errorf("空きファイル名がない: %s", slug)
}

func writeOut(flagName, dir, slug, content string, stderr io.Writer) error {
	dest, err := outFile(flagName, dir, slug)
	if err != nil {
		return err
	}
	if err := writeAtomic(dest, content); err != nil {
		return err
	}
	fmt.Fprintf(stderr, "%s: wrote %s\n", slug, dest)
	return nil
}
