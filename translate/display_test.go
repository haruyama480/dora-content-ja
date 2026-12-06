package main

import (
	"bytes"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestFitLineDropsOldCharacters(t *testing.T) {
	got := fitLine("vc", strings.Repeat("a", 50), 10)
	if got != "vc: "+strings.Repeat("a", 6) {
		t.Fatalf("ascii = %q", got)
	}
	if stringWidth(got) != 10 {
		t.Fatalf("width = %d", stringWidth(got))
	}
	wide := fitLine("vc", strings.Repeat("あ", 20), 10)
	if !strings.HasPrefix(wide, "vc: ") || !strings.HasSuffix(wide, "あ") {
		t.Fatalf("wide = %q", wide)
	}
	if stringWidth(wide) > 10 {
		t.Fatalf("wide width = %d %q", stringWidth(wide), wide)
	}
	if strings.Count(wide, "あ") >= 20 {
		t.Fatalf("old wide characters stayed: %q", wide)
	}
}

func TestLiveDisplayKeepsStatsAndOneStatusLine(t *testing.T) {
	var buf bytes.Buffer
	d := newLiveDisplay(&buf, true, func() int { return 21 })
	d.open("vc")
	d.open("dq")
	_, _ = ioWrite(d.stream("vc"), "output: "+strings.Repeat("あ", 40))
	fmtFprintln(d, "vc: in 3 out 4 11.0 tok/s")
	_, _ = ioWrite(d.stream("vc"), "続き")
	_, _ = ioWrite(d.stream("dq"), "output: 本文")
	screen := renderANSI(buf.String())
	var stats int
	var status []string
	for _, line := range screen {
		if strings.Contains(line, "in 3 out 4") {
			stats++
		}
		if strings.Contains(line, "tok/s") {
			continue
		}
		if strings.HasPrefix(line, "vc: ") || strings.HasPrefix(line, "dq: ") {
			status = append(status, line)
		}
	}
	if stats != 1 {
		t.Fatalf("stats lines = %d\n%s", stats, buf.String())
	}
	if len(status) != 2 {
		t.Fatalf("status = %#v\nscreen %#v", status, screen)
	}
	for _, line := range status {
		if stringWidth(line) > 20 {
			t.Fatalf("wrapped %d %q", stringWidth(line), line)
		}
	}
	if !strings.Contains(status[0], "続き") {
		t.Fatalf("tail missing: %#v", status)
	}
	if strings.Count(status[0], "あ") > 8 {
		t.Fatalf("old characters stayed: %q", status[0])
	}
	if !strings.Contains(status[1], "本文") {
		t.Fatalf("second article = %q", status[1])
	}
}

func ioWrite(w interface{ Write([]byte) (int, error) }, s string) (int, error) {
	return w.Write([]byte(s))
}

func fmtFprintln(w interface{ Write([]byte) (int, error) }, s string) {
	_, _ = w.Write([]byte(s + "\n"))
}

func renderANSI(s string) []string {
	lines := []string{""}
	row := 0
	for i := 0; i < len(s); {
		if strings.HasPrefix(s[i:], "\033[") {
			j := strings.IndexAny(s[i+2:], "AJ")
			if j < 0 {
				break
			}
			cmd := s[i+2 : i+2+j]
			op := s[i+2+j]
			i = i + 2 + j + 1
			n := 1
			if cmd != "" {
				n, _ = strconv.Atoi(cmd)
			}
			switch op {
			case 'A':
				row -= n
				if row < 0 {
					row = 0
				}
			case 'J':
				if row < 0 {
					row = 0
				}
				if row >= len(lines) {
					for len(lines) <= row {
						lines = append(lines, "")
					}
				}
				lines = lines[:row+1]
				lines[row] = ""
			}
			continue
		}
		if s[i] == '\n' {
			row++
			for len(lines) <= row {
				lines = append(lines, "")
			}
			i++
			continue
		}
		r, size := utf8.DecodeRuneInString(s[i:])
		for len(lines) <= row {
			lines = append(lines, "")
		}
		lines[row] += string(r)
		i += size
	}
	for len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	return lines
}
