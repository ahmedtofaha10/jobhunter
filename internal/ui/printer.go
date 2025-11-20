package ui

import (
	"jobhunter/internal/models"
	"unicode"

	"github.com/pterm/pterm"
)

func PrintHeader() {
	pterm.DefaultHeader.WithFullWidth().WithBackgroundStyle(pterm.NewStyle(pterm.BgCyan)).
		WithTextStyle(pterm.NewStyle(pterm.FgBlack)).
		Println("🌍 REMOTE FREELANCE HUNTER")
	pterm.Info.Println("Scanning Upwork, Mostaql, RemoteOK, and WWR...")
	pterm.Println()
}

// isArabic checks if the string contains Arabic characters
func isArabic(text string) bool {
	for _, r := range text {
		if unicode.In(r, unicode.Arabic) {
			return true
		}
	}
	return false
}

func PrintJob(job models.Job) {
	var sourceStyle *pterm.Style

	// Assign colors per platform
	switch job.Source {
	case "WeWorkRemotely":
		sourceStyle = pterm.NewStyle(pterm.FgLightMagenta)
	case "RemoteOK":
		sourceStyle = pterm.NewStyle(pterm.FgLightRed)
	case "Upwork":
		sourceStyle = pterm.NewStyle(pterm.FgGreen)
	case "Mostaql":
		sourceStyle = pterm.NewStyle(pterm.FgLightBlue) // Hsoub Blue
	case "Freelancer.com":
		sourceStyle = pterm.NewStyle(pterm.FgWhite, pterm.BgBlue)
	case "HackerNews":
		sourceStyle = pterm.NewStyle(pterm.FgBlack, pterm.BgLightYellow)
	default:
		sourceStyle = pterm.NewStyle(pterm.FgLightYellow)
	}

	// Create the box
	panel := pterm.DefaultBox.WithTitle(sourceStyle.Sprint(job.Source)).WithTitleBottomRight()

	// Handle RTL for Arabic titles (Mostaql)
	title := job.Title
	if isArabic(title) {
		// Add a simple marker or padding for RTL visibility in some terminals
		title = "📢 " + title
	}

	content := pterm.NewStyle(pterm.FgCyan, pterm.Bold).Sprintln(title) +
		pterm.NewStyle(pterm.FgGray).Sprintf("Client: %s\n", job.Company) +
		pterm.NewStyle(pterm.FgLightGreen).Sprintf("Link: %s\n", job.URL) +
		pterm.NewStyle(pterm.FgDarkGray).Sprintf("Posted: %s", job.PublishedAt.Format("15:04 MST | 02 Jan"))

	panel.Println(content)
}

func PrintSummary(count int) {
	pterm.Println()
	pterm.DefaultSection.Printf("Found %d jobs matching your skills!", count)
}
