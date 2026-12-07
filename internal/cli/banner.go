package cli

import (
	"fmt"
	"io"
	"os"
	"strings"
)

var bannerArt = []string{
	"__        __ _             _       _____                     _",
	"\\ \\      / /| |__    ___  (_) ___ |  ___| _ __   ___   __ _ | | __ ___",
	" \\ \\ /\\ / / | '_ \\  / _ \\ | |/ __|| |_   | '__| / _ \\ / _` || |/ // __|",
	"  \\ V  V /  | | | || (_) || |\\__ \\|  _|  | |   |  __/| (_| ||   < \\__ \\",
	"   \\_/\\_/   |_| |_| \\___/ |_||___/|_|    |_|    \\___| \\__,_||_|\\_\\|___/",
}

const (
	ansiBlue  = "\x1b[38;5;33m"
	ansiBold  = "\x1b[1m"
	ansiDim   = "\x1b[2m"
	ansiReset = "\x1b[0m"
)

func banner(colour bool) string {
	paint := func(code, s string) string {
		if !colour {
			return s
		}
		return code + s + ansiReset
	}
	width := 0
	for _, l := range bannerArt {
		width = max(width, len(l))
	}
	var b strings.Builder
	b.WriteString("\n")
	for _, l := range bannerArt {
		b.WriteString(paint(ansiBlue, l) + "\n")
	}
	name, ver := " :: WhoisFreaks CLI ::", "(v"+Version+")"
	pad := max(1, width-len(name)-len(ver))
	fmt.Fprintf(&b, "\n%s%s%s\n", paint(ansiBold, name), strings.Repeat(" ", pad), ver)
	b.WriteString(paint(ansiDim, " WHOIS · DNS · IP · SSL · Databases   https://whoisfreaks.com") + "\n\n")
	return b.String()
}

func useColour() bool {
	return os.Getenv("NO_COLOR") == "" && os.Getenv("TERM") != "dumb"
}

func isTerminal(w io.Writer) bool {
	f, ok := w.(*os.File)
	if !ok {
		return false
	}
	st, err := f.Stat()
	return err == nil && st.Mode()&os.ModeCharDevice != 0
}
