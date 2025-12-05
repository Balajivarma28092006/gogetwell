package journal

import (
	"encoding/json"
	"fmt"
	Entry "getwel/Entry"
	"getwel/colors"
	utils "getwel/utils"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/jung-kurt/gofpdf"
)

type Journal struct {
	DatDir   string
	Datafile string
	Entries  []Entry.Entry
}

func (j *Journal) LoadData() error {
	data, err := os.ReadFile(j.Datafile)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	return json.Unmarshal(data, &j.Entries)
}

func (j *Journal) SaveData() error {
	data, err := json.MarshalIndent(j.Entries, "", " ")
	if err != nil {
		return err
	}

	return os.WriteFile(j.Datafile, data, 0644)
}

func (j *Journal) NewJournalEntry() {
	utils.ClearScreen()
	colors.Yellow.Println("═══════════════════════════════════════")
	colors.Yellow.Println("        ✍️  NEW JOURNAL ENTRY")
	colors.Yellow.Println("═══════════════════════════════════════")
	fmt.Println()

	colors.Cyan.Print("Entry Title: ")
	title := utils.GetInput("")

	fmt.Println()
	content := utils.GetMultilineInput()

	fmt.Println()
	colors.Cyan.Println("Current Mood:")
	colors.White.Println("1 😢 - Very Low")
	colors.White.Println("2 😔 - Low")
	colors.White.Println("3 😐 - Neutral")
	colors.White.Println("4 🙂 - Good")
	colors.White.Println("5 😊 - Excellent")
	fmt.Println()

	mood := utils.GetMoodInput("Select mood (1-5): ")
	enrty := Entry.Entry{
		Type:      "journal",
		Timestamp: time.Now(),
		Title:     title,
		Content:   content,
		Mood:      mood,
	}

	j.Entries = append(j.Entries, enrty)
	j.SaveData()

	fmt.Println()
	colors.Green.Printf("✅ Entry saved successfully! %s\n", colors.MoodEmojis[mood])
	utils.GetInput("\nPress Enter to continue...")
}

func (j *Journal) LogMood() {
	utils.ClearScreen()
	colors.Magenta.Println("═══════════════════════════════════════")
	colors.Magenta.Println("           🎭 MOOD TRACKER")
	colors.Magenta.Println("═══════════════════════════════════════")
	fmt.Println()

	colors.Cyan.Println("How are you feeling right now?")
	fmt.Println()
	colors.White.Println("1 😢 - Very Low")
	colors.White.Println("2 😔 - Low")
	colors.White.Println("3 😐 - Neutral")
	colors.White.Println("4 🙂 - Good")
	colors.White.Println("5 😊 - Excellent")
	fmt.Println()

	mood := utils.GetMoodInput("Select mood (1-5): ")
	note := utils.GetInput("Quick note (optional): ")

	entry := Entry.Entry{
		Type:      "mood",
		Timestamp: time.Now(),
		Mood:      mood,
		Note:      note,
	}

	j.Entries = append(j.Entries, entry)
	j.SaveData()

	fmt.Println()
	colors.Green.Printf("✅ Mood logged! %s\n", colors.MoodEmojis[mood])
	utils.GetInput("\nPress Enter to continue....")
}

func (j *Journal) GratitudeEntry() {
	utils.ClearScreen()
	colors.Green.Println("═══════════════════════════════════════")
	colors.Green.Println("         🙏 GRATITUDE JOURNAL")
	colors.Green.Println("═══════════════════════════════════════")
	fmt.Println()

	colors.Cyan.Println("What are you grateful for today?")
	fmt.Println()

	items := []string{}
	for i := 1; i <= 3; i++ {
		colors.Yellow.Printf("%d. ", i)
		item := utils.GetInput("")
		if item != "" {
			items = append(items, item)
		}
	}

	if len(items) > 0 {
		entry := Entry.Entry{
			Type:      "gratitude",
			Timestamp: time.Now(),
			Items:     items,
		}

		j.Entries = append(j.Entries, entry)
		j.SaveData()

		fmt.Println()
		colors.Green.Println("✨ Gratitude recorded! Remember these positive moments.")
	} else {
		fmt.Println()
		colors.Yellow.Println("No entries recorded.")
	}

	utils.GetInput("\nPress Enter to continue...")
}

// statistics shows journal statistics
func (j *Journal) ViewStatistics() {
	utils.ClearScreen()
	colors.Cyan.Println("═══════════════════════════════════════")
	colors.Cyan.Println("    📊 MENTAL HEALTH STATISTICS")
	colors.Cyan.Println("═══════════════════════════════════════")
	fmt.Println()

	if len(j.Entries) == 0 {
		colors.Yellow.Println("No entries yet. Start journaling to see your stats!")
		utils.GetInput("\nPress Enter to continue...")
		return
	}

	journalCount := 0
	moodCount := 0
	gratitudeCount := 0
	moodTotals := make(map[int]int)

	for _, entry := range j.Entries {
		switch entry.Type {
		case "journal":
			journalCount++
		case "mood":
			moodCount++
			moodTotals[entry.Mood]++
		case "gratitude":
			gratitudeCount++
		}
	}

	colors.Cyan.Println("┌────────────────────────────┬────────┐")
	colors.Cyan.Println("│ Metric                     │ Count  │")
	colors.Cyan.Println("├────────────────────────────┼────────┤")
	fmt.Printf("│ 📝 Journal Entries         │ %6d │\n", journalCount)
	fmt.Printf("│ 🎭 Mood Logs               │ %6d │\n", moodCount)
	fmt.Printf("│ 🙏 Gratitude Entries       │ %6d │\n", gratitudeCount)
	colors.Cyan.Println("└────────────────────────────┴────────┘")

	if moodCount > 0 {
		fmt.Println()
		colors.Cyan.Println("Recent Mood Trends:")
		fmt.Println()

		for mood := 5; mood >= 1; mood-- {
			count := moodTotals[mood]
			if count > 0 {
				bars := strings.Repeat("█", count)
				emoji := colors.MoodEmojis[mood]

				switch mood {
				case 5:
					colors.Green.Printf("%s %s %d\n", emoji, bars, count)
				case 4:
					colors.Cyan.Printf("%s %s %d\n", emoji, bars, count)
				case 3:
					colors.White.Printf("%s %s %d\n", emoji, bars, count)
				case 2:
					colors.Yellow.Printf("%s %s %d\n", emoji, bars, count)
				case 1:
					colors.Red.Printf("%s %s %d\n", emoji, bars, count)
				}
			}
		}
	}

	utils.GetInput("\n\nPress Enter to continue...")
}

// ReadEntries displays past entries
func (j *Journal) ReadEntries() {
	utils.ClearScreen()
	colors.Yellow.Println("═══════════════════════════════════════")
	colors.Yellow.Println("           📖 PAST ENTRIES")
	colors.Yellow.Println("═══════════════════════════════════════")
	fmt.Println()

	if len(j.Entries) == 0 {
		colors.Yellow.Println("No entries yet. Start journaling!")
		utils.GetInput("\nPress Enter to continue...")
		return
	}

	// Show last 10 entries
	start := max(len(j.Entries)-10, 0)

	recentEntries := j.Entries[start:]
	// Reverse order (newest first)
	for i := len(recentEntries) - 1; i >= 0; i-- {
		entry := recentEntries[i]
		dateStr := entry.Timestamp.Format("2006-01-02 15:04")

		fmt.Println()
		colors.Cyan.Printf("━━━ %s ━━━\n", dateStr)

		switch entry.Type {
		case "journal":
			colors.Yellow.Printf("📝 %s\n", entry.Title)
			fmt.Printf("%s Mood: %d/5\n", colors.MoodEmojis[entry.Mood], entry.Mood)
			fmt.Println()
			content := entry.Content
			if len(content) > 200 {
				content = content[:200] + "..."
			}
			colors.White.Println(content)

		case "mood":
			fmt.Printf("%s Mood Log: %d/5\n", colors.MoodEmojis[entry.Mood], entry.Mood)
			if entry.Note != "" {
				colors.White.Println(entry.Note)
			}

		case "gratitude":
			colors.Green.Println("🙏 Gratitude:")
			for _, item := range entry.Items {
				colors.White.Printf("  • %s\n", item)
			}
		}
	}

	utils.GetInput("\n\nPress Enter to continue...")
}

func (j *Journal) ExportToPDF() {
	utils.ClearScreen()
	colors.Cyan.Println("═══════════════════════════════════════")
	colors.Cyan.Println("          💾 EXPORT TO PDF")
	colors.Cyan.Println("═══════════════════════════════════════")
	fmt.Println()

	if len(j.Entries) == 0 {
		colors.Yellow.Println("No entries to export yet!")
		utils.GetInput("\nPress Enter to continue...")
		return
	}

	filename := fmt.Sprintf("mindful_journal_%s.pdf", time.Now().Format("20060102_150405"))
	filepath := filepath.Join(j.DatDir, filename)

	colors.Cyan.Println("Generating your beautiful PDF report...")
	fmt.Println()

	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.AddPage()

	// Colors
	primaryR, primaryG, primaryB := 90, 100, 255        // soft indigo
	accentR, accentG, accentB := 120, 120, 120          // muted grey
	sectionBgR, sectionBgG, sectionBgB := 245, 245, 255 // very light lavender

	// Title
	pdf.SetFont("Helvetica", "B", 26)
	pdf.SetTextColor(primaryR, primaryG, primaryB)
	pdf.Cell(0, 15, "Mindful Journal Report")
	pdf.Ln(12)

	// Subtitle
	pdf.SetFont("Helvetica", "", 12)
	pdf.SetTextColor(accentR, accentG, accentB)
	pdf.Cell(0, 8, fmt.Sprintf("Generated on %s", time.Now().Format("January 2, 2006")))
	pdf.Ln(10)

	// Divider line
	pdf.SetDrawColor(primaryR, primaryG, primaryB)
	pdf.SetLineWidth(0.8)
	pdf.Line(10, pdf.GetY(), 200, pdf.GetY())
	pdf.Ln(8)

	// --- SECTION: Statistics Box ---
	pdf.SetFillColor(sectionBgR, sectionBgG, sectionBgB)
	pdf.Rect(10, pdf.GetY(), 190, 50, "F")

	pdf.SetXY(15, pdf.GetY()+5)
	pdf.SetFont("Helvetica", "B", 16)
	pdf.SetTextColor(primaryR, primaryG, primaryB)
	pdf.Cell(0, 10, "Statistics")
	pdf.Ln(12)

	pdf.SetX(20)
	pdf.SetFont("Helvetica", "", 12)
	pdf.SetTextColor(30, 30, 30)
	pdf.Cell(0, 6, fmt.Sprintf("Total Entries: %d", len(j.Entries)))
	pdf.Ln(6)

	// Add more stats here:
	pdf.SetX(20)
	pdf.Cell(0, 6, "Average Entry Length: coming soon...")
	pdf.Ln(14)

	// Divider line
	pdf.SetDrawColor(accentR, accentG, accentB)
	pdf.SetLineWidth(0.3)
	pdf.Line(10, pdf.GetY(), 200, pdf.GetY())
	pdf.Ln(8)

	// --- SECTION: Entries ---
	pdf.SetFont("Helvetica", "B", 18)
	pdf.SetTextColor(primaryR, primaryG, primaryB)
	pdf.Cell(0, 10, "Journal Entries")
	pdf.Ln(12)

	pdf.SetFont("Arial", "", 11)
	pdf.SetTextColor(0, 0, 0)

	journalCount := 0
	moodCount := 0
	gratitudeCount := 0

	for _, entry := range j.Entries {
		switch entry.Type {
		case "journal":
			journalCount++
		case "mood":
			moodCount++
		case "gratitude":
			gratitudeCount++
		}
	}
	pdf.CellFormat(0, 8, fmt.Sprintf("Total Entries: %d", len(j.Entries)), "", 1, "L", false, 0, "")
	pdf.CellFormat(0, 8, fmt.Sprintf("Journal Entries: %d", journalCount), "", 1, "L", false, 0, "")
	pdf.CellFormat(0, 8, fmt.Sprintf("Mood Logs: %d", moodCount), "", 1, "L", false, 0, "")
	pdf.CellFormat(0, 8, fmt.Sprintf("Gratitude Entries: %d", gratitudeCount), "", 1, "L", false, 0, "")
	pdf.Ln(10)

	// Entries
	pdf.SetFont("Arial", "B", 16)
	pdf.SetTextColor(139, 92, 246)
	pdf.CellFormat(0, 10, "Your Entries", "", 1, "L", false, 0, "")
	pdf.Ln(5)

	// Sort entries by timestamp
	sortedEntries := make([]Entry.Entry, len(j.Entries))
	copy(sortedEntries, j.Entries)
	sort.Slice(sortedEntries, func(i, j int) bool {
		return sortedEntries[i].Timestamp.After(sortedEntries[j].Timestamp)
	})

	// Last 50 entries
	if len(sortedEntries) > 50 {
		sortedEntries = sortedEntries[:50]
	}

	for _, entry := range sortedEntries {
		dateStr := entry.Timestamp.Format("January 2, 2006 at 3:04 PM")

		pdf.SetFont("Arial", "B", 12)
		pdf.SetTextColor(0, 0, 0)

		switch entry.Type {
		case "journal":
			pdf.CellFormat(0, 8, entry.Title, "", 1, "L", false, 0, "")
			pdf.SetFont("Arial", "", 10)
			pdf.SetTextColor(100, 100, 100)
			pdf.CellFormat(0, 6, fmt.Sprintf("%s | Mood: %d/5", dateStr, entry.Mood), "", 1, "L", false, 0, "")
			pdf.Ln(2)
			pdf.SetFont("Arial", "", 11)
			pdf.SetTextColor(0, 0, 0)
			pdf.MultiCell(0, 6, entry.Content, "", "L", false)
			pdf.Ln(5)

		case "mood":
			pdf.CellFormat(0, 8, "Mood Check-in", "", 1, "L", false, 0, "")
			pdf.SetFont("Arial", "", 10)
			pdf.SetTextColor(100, 100, 100)
			pdf.CellFormat(0, 6, fmt.Sprintf("%s | Mood: %d/5", dateStr, entry.Mood), "", 1, "L", false, 0, "")
			if entry.Note != "" {
				pdf.Ln(2)
				pdf.SetFont("Arial", "", 11)
				pdf.SetTextColor(0, 0, 0)
				pdf.MultiCell(0, 6, "Note: "+entry.Note, "", "L", false)
			}
			pdf.Ln(5)

		case "gratitude":
			pdf.CellFormat(0, 8, "Gratitude Entry", "", 1, "L", false, 0, "")
			pdf.SetFont("Arial", "", 10)
			pdf.SetTextColor(100, 100, 100)
			pdf.CellFormat(0, 6, dateStr, "", 1, "L", false, 0, "")
			pdf.Ln(2)
			pdf.SetFont("Arial", "", 11)
			pdf.SetTextColor(0, 0, 0)
			for _, item := range entry.Items {
				pdf.CellFormat(0, 6, "  - "+item, "", 1, "L", false, 0, "")
			}
			pdf.Ln(5)
		}

		// Add new page if needed
		if pdf.GetY() > 250 {
			pdf.AddPage()
		}
	}

	err := pdf.OutputFileAndClose(filepath)
	if err != nil {
		colors.Red.Printf("Error generating PDF: %v\n", err)
		utils.GetInput("\nPress Enter to continue...")
		return
	}

	fmt.Println()
	colors.Green.Println("✅ PDF exported successfully!")
	colors.Cyan.Printf("📁 Location: %s\n", filepath)
	utils.GetInput("\nPress Enter to continue...")
}

// run the journal
func (j *Journal) Run() {
	for {
		utils.ShowBanner()
		utils.ShowMenu()

		choice := utils.GetInput(colors.Cyan.Sprint("Choose an option (1-7): "))

		switch choice {
		case "1":
			j.NewJournalEntry()
		case "2":
			j.LogMood()
		case "3":
			j.GratitudeEntry()
		case "4":
			j.ViewStatistics()
		case "5":
			j.ReadEntries()
		case "6":
			j.ExportToPDF()
		case "7":
			utils.ClearScreen()
			colors.Cyan.Println("╔═══════════════════════════════════════╗")
			colors.Cyan.Println("║                                       ║")
			colors.Cyan.Println("║  Thank you for using Mindful CLI! 💙  ║")
			colors.Cyan.Println("║                                       ║")
			colors.Cyan.Println("║  Remember: Taking care of your mental ║")
			colors.Cyan.Println("║  health is a journey, not a           ║")
			colors.Cyan.Println("║  destination.                         ║")
			colors.Cyan.Println("║                                       ║")
			colors.Cyan.Println("╚═══════════════════════════════════════╝")
			fmt.Println()
			return
		default:
			colors.Red.Println("Invalid choice. Please select 1-7.")
			time.Sleep(1 * time.Second)
		}
	}
}
