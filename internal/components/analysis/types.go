package analysis

import "strings"

// AnalysisTile represents a single analysis metric tile.
type AnalysisTile struct {
	MetricKey string
	Level     int16
	Score     int16
	I18nKey   string
}

// TileClasses returns the shared class list for a metric tile. isLink adds
// the block suffix needed when the tile renders as an anchor.
func TileClasses(tile AnalysisTile, isLink bool) string {
	classes := []string{
		"metric-ai-tile w-full max-w-full rounded-lg px-2.5 py-3 lg:px-1.5 lg:py-1.5 border transition-colors min-w-0 overflow-hidden text-left cursor-pointer",
		"hover:brightness-110 focus:outline-none focus-visible:ring-2 focus-visible:ring-july-500/50 focus-visible:ring-offset-2 focus-visible:ring-offset-surface",
	}
	switch {
	case tile.Level >= 3:
		classes = append(classes, "border-green-500/45 bg-green-500/[0.07]")
	case tile.Level >= 1:
		classes = append(classes, "border-blue-500/40 bg-blue-500/[0.06]")
	default:
		classes = append(classes, "border-white/10 bg-white/[0.02]")
	}
	if isLink {
		classes = append(classes, "block")
	}
	return strings.Join(classes, " ")
}

// BoardStats represents game board activity stats for a project.
type BoardStats struct {
	CommitCount      int
	ContributorCount int
}

// Max points for the analysis board (8 metrics × 60 pts each).
const AnalysisBoardMaxPts = 480
