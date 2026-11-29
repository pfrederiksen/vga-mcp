package portal

import (
	"strings"
	"testing"
)

func TestPortalParsersTolerateMalformedHTML(t *testing.T) {
	inputs := []string{
		"",
		"<html><div",
		"<table><tbody><tr><td>only one</td></tr></tbody></table>",
		strings.Repeat("<tr><td>x</td></tr>", 100),
		"<script>var data = [1,2,;</script>",
		`{"draw":1,"data":[["Sample Member","12.4","A"]]}`,
	}
	for _, html := range inputs {
		_, _ = ParseProfileSummary(strings.NewReader(html))
		_, _ = ParseStats(strings.NewReader(html))
		_, _ = ParseRankings(strings.NewReader(html), "2025")
		_, _ = ParseHandicapHistory(strings.NewReader(html))
		_, _ = ParseRecentScores(strings.NewReader(html))
		_, _ = ParseUpcomingEvents(strings.NewReader(html))
		_, _, _ = ParseTournamentHistory(strings.NewReader(html), HistoryFilter{Page: 1, PageSize: 10})
		_, _, _ = ParseLeaderboard(strings.NewReader(html), LeaderboardFilter{Page: 1, PageSize: 10})
		_, _ = ParseTournamentResults(strings.NewReader(html), "1", "")
		_, _ = ParseMemberListAjax(strings.NewReader(html))
	}
}

func FuzzParseProfileSummary(f *testing.F) {
	f.Add([]byte("<h1>Sample</h1><div class='stat-label'>Handicap</div><div class='stat-value'>10</div>"))
	f.Fuzz(func(t *testing.T, data []byte) {
		_, _ = ParseProfileSummary(strings.NewReader(string(data)))
	})
}

func FuzzParseLeaderboard(f *testing.F) {
	f.Add([]byte("<table><thead><tr><th>Rank</th><th>Name</th></tr></thead><tbody><tr><td>1</td><td>A</td></tr></tbody></table>"))
	f.Fuzz(func(t *testing.T, data []byte) {
		_, _, _ = ParseLeaderboard(strings.NewReader(string(data)), LeaderboardFilter{Page: 1, PageSize: 10})
	})
}
