package main

import (
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"unicode"
)

// liveDisplay keeps one status line per article that is translating.
// On a terminal the lines sit under the permanent log and are rewritten in
// place. A line that would wrap loses characters from the left. Stats and
// other log lines are permanent and are not rewritten.
type liveDisplay struct {
	mu      sync.Mutex
	out     io.Writer
	live    bool
	width   func() int
	slots   []*articleLine
	index   map[string]int
	drawn   int
	pending strings.Builder
}

type articleLine struct {
	slug string
	text string
}

func newLiveDisplay(out io.Writer, live bool, width func() int) *liveDisplay {
	if width == nil {
		width = func() int { return 80 }
	}
	return &liveDisplay{
		out:   out,
		live:  live,
		width: width,
		index: map[string]int{},
	}
}

func isTerminal(w io.Writer) bool {
	f, ok := w.(*os.File)
	if !ok {
		return false
	}
	st, err := f.Stat()
	return err == nil && st.Mode()&os.ModeCharDevice != 0
}

func terminalWidth(w io.Writer) int {
	f, ok := w.(*os.File)
	if !ok {
		return 80
	}
	if n := termColumns(int(f.Fd())); n > 0 {
		return n
	}
	return 80
}

func (d *liveDisplay) open(slug string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if _, ok := d.index[slug]; ok {
		return
	}
	d.index[slug] = len(d.slots)
	d.slots = append(d.slots, &articleLine{slug: slug})
	d.paintLocked("")
}

func (d *liveDisplay) close(slug string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	i, ok := d.index[slug]
	if !ok {
		return
	}
	d.slots = append(d.slots[:i], d.slots[i+1:]...)
	delete(d.index, slug)
	for j := i; j < len(d.slots); j++ {
		d.index[d.slots[j].slug] = j
	}
	d.paintLocked("")
}

func (d *liveDisplay) finish() {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.slots = nil
	d.index = map[string]int{}
	d.paintLocked("")
	if rest := d.pending.String(); rest != "" {
		fmt.Fprintln(d.out, rest)
		d.pending.Reset()
	}
}

func (d *liveDisplay) stream(slug string) io.Writer {
	return &slugStream{d: d, slug: slug}
}

// raw is the stream writer used when stderr is not a terminal. Writes are
// serialized with the permanent log so two articles do not split a line.
func (d *liveDisplay) raw() io.Writer {
	return rawWriter{d: d}
}

type rawWriter struct {
	d *liveDisplay
}

func (r rawWriter) Write(p []byte) (int, error) {
	r.d.mu.Lock()
	defer r.d.mu.Unlock()
	return r.d.out.Write(p)
}

func (d *liveDisplay) Write(p []byte) (int, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.pending.Write(p)
	for {
		s := d.pending.String()
		i := strings.IndexByte(s, '\n')
		if i < 0 {
			break
		}
		line := strings.TrimRight(s[:i], "\r")
		d.pending.Reset()
		d.pending.WriteString(s[i+1:])
		d.paintLocked(line)
	}
	return len(p), nil
}

type slugStream struct {
	d    *liveDisplay
	slug string
}

func (s *slugStream) Write(p []byte) (int, error) {
	s.d.appendStream(s.slug, string(p))
	return len(p), nil
}

func (d *liveDisplay) appendStream(slug, text string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	i, ok := d.index[slug]
	if !ok {
		return
	}
	slot := d.slots[i]
	var b strings.Builder
	b.WriteString(slot.text)
	for _, r := range text {
		switch r {
		case '\n', '\r':
			if b.Len() > 0 && !strings.HasSuffix(b.String(), " ") {
				b.WriteByte(' ')
			}
		default:
			b.WriteRune(r)
		}
	}
	slot.text = trimStored(b.String(), 8192)
	if d.live {
		d.paintLocked("")
	}
}

func trimStored(s string, maxRunes int) string {
	rs := []rune(s)
	if len(rs) <= maxRunes {
		return s
	}
	return string(rs[len(rs)-maxRunes:])
}

func (d *liveDisplay) paintLocked(extra string) {
	if !d.live {
		if extra != "" {
			fmt.Fprintln(d.out, extra)
		}
		return
	}
	if d.drawn > 0 {
		fmt.Fprintf(d.out, "\033[%dA\033[J", d.drawn)
	}
	if extra != "" {
		fmt.Fprintln(d.out, extra)
	}
	width := d.width()
	if width > 1 {
		width--
	}
	for _, slot := range d.slots {
		fmt.Fprintln(d.out, fitLine(slot.slug, slot.text, width))
	}
	d.drawn = len(d.slots)
}

func fitLine(slug, text string, width int) string {
	if width < 1 {
		width = 1
	}
	prefix := slug + ": "
	if stringWidth(prefix) >= width {
		return trimLeftWidth(prefix, width)
	}
	room := width - stringWidth(prefix)
	return prefix + trimLeftWidth(text, room)
}

func trimLeftWidth(s string, width int) string {
	if width <= 0 || s == "" {
		return ""
	}
	rs := []rune(s)
	total := 0
	for _, r := range rs {
		total += runeWidth(r)
	}
	i := 0
	for total > width && i < len(rs) {
		total -= runeWidth(rs[i])
		i++
	}
	return string(rs[i:])
}

func stringWidth(s string) int {
	n := 0
	for _, r := range s {
		n += runeWidth(r)
	}
	return n
}

func runeWidth(r rune) int {
	if r < 0x20 || r == 0x7f {
		return 0
	}
	if unicode.Is(unicode.Mn, r) || unicode.Is(unicode.Me, r) {
		return 0
	}
	if isWideRune(r) {
		return 2
	}
	return 1
}

func isWideRune(r rune) bool {
	switch {
	case r >= 0x1100 && r <= 0x115F,
		r >= 0x2E80 && r <= 0xA4CF,
		r >= 0xAC00 && r <= 0xD7A3,
		r >= 0xF900 && r <= 0xFAFF,
		r >= 0xFE10 && r <= 0xFE19,
		r >= 0xFE30 && r <= 0xFE6F,
		r >= 0xFF00 && r <= 0xFF60,
		r >= 0xFFE0 && r <= 0xFFE6,
		r >= 0x1F300 && r <= 0x1F64F,
		r >= 0x1F900 && r <= 0x1F9FF,
		r >= 0x20000 && r <= 0x3FFFD:
		return true
	default:
		return false
	}
}
