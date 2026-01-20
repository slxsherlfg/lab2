package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type Color string

const (
	Reset  Color = "\033[0m"
	Red    Color = "\033[31m"
	Green  Color = "\033[32m"
	Yellow Color = "\033[33m"
	Blue   Color = "\033[34m"
)

type Printer struct {
	color    Color
	x, y     int
	symbol   string
	font     map[rune][]string
	fontSize int
}

func loadFont(path string) (map[rune][]string, int, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, 0, err
	}
	defer file.Close()

	font := make(map[rune][]string)
	scanner := bufio.NewScanner(file)

	var letter rune
	var lines []string

	for scanner.Scan() {
		line := scanner.Text()

		if strings.HasPrefix(line, "#") {
			if letter != 0 {
				font[letter] = lines
			}
			letter = rune(line[1])
			lines = []string{}
			continue
		}
		if letter != 0 {
			lines = append(lines, line)
		}
	}
	if letter != 0 {
		font[letter] = lines
	}

	return font, len(lines), nil
}

func moveCursor(x, y int) {
	fmt.Printf("\033[%d;%dH", y, x)
}

func PrintStatic(text string, color Color, posX, posY int, symbol, fontFile string) {
	font, _, _ := loadFont(fontFile)

	lines := make([]string, 0)
	height := len(font['A'])

	for i := 0; i < height; i++ {
		var line strings.Builder
		for _, ch := range text {
			if pattern, ok := font[ch]; ok {
				line.WriteString(strings.ReplaceAll(pattern[i], "*", symbol))
				line.WriteRune(' ')
			}
		}
		lines = append(lines, line.String())
	}

	for i, ln := range lines {
		moveCursor(posX, posY+i)
		fmt.Print(string(color) + ln)
	}
}

func NewPrinter(color Color, x, y int, symbol, fontFile string) *Printer {
	fnt, h, _ := loadFont(fontFile)
	return &Printer{color, x, y, symbol, fnt, h}
}

func (p *Printer) Print(text string) {
	for row := 0; row < p.fontSize; row++ {
		moveCursor(p.x, p.y+row)
		var line strings.Builder

		for _, ch := range text {
			pattern := p.font[ch]
			line.WriteString(strings.ReplaceAll(pattern[row], "*", p.symbol))
			line.WriteRune(' ')
		}

		fmt.Print(string(p.color) + line.String())
	}
}

func (p *Printer) Close() {
	fmt.Print(Reset)
}

func main() {
	PrintStatic("AB", Red, 2, 2, "#", "fonts/font5.txt")

	printer := NewPrinter(Blue, 2, 2, "@", "fonts/font7.txt")
	printer.Print("AB")
	printer.Close()
}
