package colors

import "github.com/fatih/color"

var (
	Cyan    = color.New(color.FgCyan, color.Bold)
	Yellow  = color.New(color.FgYellow, color.Bold)
	Green   = color.New(color.FgGreen, color.Bold)
	Magenta = color.New(color.FgMagenta, color.Bold)
	Red     = color.New(color.FgRed, color.Bold)
	White   = color.New(color.FgWhite)
)

var MoodEmojis = map[int]string{
	1: "😢",
	2: "😔",
	3: "😐",
	4: "🙂",
	5: "😊",
}
