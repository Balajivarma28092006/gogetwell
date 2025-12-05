package utils

import (
	"bufio"
	"fmt"
	colors "getwel/colors"
	"os"
	"strings"
)

func ClearScreen() {
	fmt.Print("\033[H\033[2J")
}

func ShowBanner() {
	ClearScreen()
	colors.Cyan.Println("╔═══════════════════════════════════════╗")
	colors.Cyan.Println("║                                       ║")
	colors.Cyan.Print("║        ")
	colors.Magenta.Print("✨ MINDFUL CLI ✨")
	colors.Cyan.Println("         ║")
	colors.Cyan.Println("║                                       ║")
	colors.Cyan.Println("║   Your Personal Mental Health Space  ║")
	colors.Cyan.Println("║                                       ║")
	colors.Cyan.Println("╚═══════════════════════════════════════╝")
	fmt.Println()
}

func ShowMenu() {
	colors.Cyan.Println("┌─────────────────────────────────────┐")
	colors.Cyan.Println("│           MAIN MENU                 │")
	colors.Cyan.Println("├─────────────────────────────────────┤")
	colors.Yellow.Print("│ 1. ")
	colors.White.Println("📝 New Journal Entry            │")
	colors.Yellow.Print("│ 2. ")
	colors.White.Println("🎭 Log Your Mood                │")
	colors.Yellow.Print("│ 3. ")
	colors.White.Println("🙏 Gratitude Entry              │")
	colors.Yellow.Print("│ 4. ")
	colors.White.Println("📊 View Statistics              │")
	colors.Yellow.Print("│ 5. ")
	colors.White.Println("📖 Read Past Entries            │")
	colors.Yellow.Print("│ 6. ")
	colors.White.Println("💾 Export to PDF                │")
	colors.Yellow.Print("│ 7. ")
	colors.White.Println("🚪 Exit                         │")
	colors.Cyan.Println("└─────────────────────────────────────┘")
	fmt.Println()
}

func GetInput(prompt string) string {
	fmt.Print(prompt)
	reader := bufio.NewReader(os.Stdin)
	input, _ := reader.ReadString('\n')
	return strings.TrimSpace(input)
}

func GetMultilineInput() string {
	reader := bufio.NewReader(os.Stdin)
	var lines []string

	colors.White.Println("Write your thoughts (press Enter twice when done):")
	fmt.Println()

	emptyCount := 0
	for {
		line, _ := reader.ReadString('\n')
		line = strings.TrimRight(line, "\n")

		if line == "" {
			emptyCount++
		} else {
			emptyCount = 0
			lines = append(lines, line)
		}

		if emptyCount == 2 {
			break
		}
	}
	return strings.Join(lines, "\n")
}

func GetMoodInput(prompt string) int {
	for {
		input := GetInput(prompt)
		if input >= "1" && input <= "5" {
			return int(input[0] - '0')
		}
		colors.Red.Println("Please Enter a number between 1 and 5")
	}
}
