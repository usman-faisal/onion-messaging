package ui

import (
	"encoding/hex"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"
)

const (
	reset   = "\033[0m"
	bold    = "\033[1m"
	dim     = "\033[2m"
	red     = "\033[31m"
	green   = "\033[32m"
	yellow  = "\033[33m"
	magenta = "\033[35m"
	cyan    = "\033[36m"

	clearLine = "\r\033[2K"
	lineUp    = "\033[1A"

	promptText = "› "
	width      = 52
)

var (
	mu          sync.Mutex
	color       = isTerminal(os.Stdout) && os.Getenv("NO_COLOR") == ""
	interactive = color && isTerminal(os.Stdin)
	promptShown bool
)

func isTerminal(f *os.File) bool {
	st, err := f.Stat()
	return err == nil && st.Mode()&os.ModeCharDevice != 0
}

func paint(code, s string) string {
	if !color {
		return s
	}
	return code + s + reset
}

func print(line string) {
	mu.Lock()
	defer mu.Unlock()

	if promptShown {
		fmt.Print(clearLine)
	}
	fmt.Println(line)
	if promptShown {
		fmt.Print(paint(bold+cyan, promptText))
	}
}

func Header(title string, fields [][2]string) {
	fmt.Println()
	fmt.Println("  " + paint(bold, title))
	for _, f := range fields {
		fmt.Printf("  %s %s\n", paint(dim, fmt.Sprintf("%-10s", f[0])), f[1])
	}
	Divider()
}

func Divider() {
	print(paint(dim, "  "+strings.Repeat("─", width)))
}

func Fingerprint(pub []byte) string {
	h := hex.EncodeToString(pub)
	if len(h) < 12 {
		return h
	}
	return h[:6] + "…" + h[len(h)-6:]
}

func Info(format string, args ...any) {
	print(paint(dim, "  · "+fmt.Sprintf(format, args...)))
}

func Success(format string, args ...any) {
	print("  " + paint(green, "✓") + " " + fmt.Sprintf(format, args...))
}

func Warn(format string, args ...any) {
	print("  " + paint(yellow, "!") + " " + paint(yellow, fmt.Sprintf(format, args...)))
}

func Error(format string, args ...any) {
	print("  " + paint(red, "✗") + " " + paint(red, fmt.Sprintf(format, args...)))
}

func message(who, whoColor, text string) string {
	stamp := paint(dim, time.Now().Format("15:04"))
	name := paint(bold+whoColor, fmt.Sprintf("%-4s", who))
	return fmt.Sprintf("  %s  %s  %s", stamp, name, strings.TrimRight(text, "\r\n"))
}

func Incoming(text string) {
	print(message("peer", magenta, text))
}

func Outgoing(text string) {
	mu.Lock()
	defer mu.Unlock()

	if interactive {
		fmt.Print(lineUp + clearLine)
	}
	fmt.Println(message("you", cyan, text))
	promptShown = false
}

func ClearInput() {
	mu.Lock()
	defer mu.Unlock()

	if interactive {
		fmt.Print(lineUp + clearLine)
	}
	promptShown = false
}

func Prompt() {
	if !interactive {
		return
	}

	mu.Lock()
	defer mu.Unlock()

	fmt.Print(paint(bold+cyan, promptText))
	promptShown = true
}

func EndPrompt() {
	mu.Lock()
	defer mu.Unlock()

	if promptShown {
		fmt.Print(clearLine)
		promptShown = false
	}
}
