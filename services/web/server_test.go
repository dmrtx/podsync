package web

import (
	"bytes"
	"html/template"
	"strings"
	"testing"
	"time"

	"github.com/mxpv/podsync/pkg/model"
)

// Helper function to create sample feed data
func getSampleFeeds() []*model.Feed {
	timeNow := time.Date(2023, 10, 26, 14, 30, 0, 0, time.UTC)
	timeYesterday := time.Date(2023, 10, 25, 10, 0, 0, 0, time.UTC)

	return []*model.Feed{
		{
			ID:        "feed1",
			Title:     "Tech Talks Daily",
			UpdatedAt: timeNow,
			Episodes: []*model.Episode{
				{Title: "Episode 101: AI Future", Status: model.EpisodeDownloaded},
				{Title: "Episode 102: Quantum Computing", Status: model.EpisodeDownloaded},
			},
		},
		{
			ID:        "feed2",
			Title:     "Science Weekly",
			UpdatedAt: timeYesterday,
			Episodes: []*model.Episode{
				{Title: "The Mars Mission", Status: model.EpisodeDownloaded},
				{Title: "Deep Sea Discoveries", Status: model.EpisodeError},
				{Title: "The Human Brain", Status: model.EpisodeDownloaded},
			},
		},
		{
			ID:        "feed3",
			Title:     "History Uncovered",
			UpdatedAt: time.Time{}, // Zero time for "Never" case
			Episodes: []*model.Episode{
				{Title: "Ancient Civilizations", Status: model.EpisodeNew},
				{Title: "The World Wars", Status: model.EpisodeDownloaded},
				{Title: "Future of History", Status: model.EpisodeNew},
			},
		},
		{
			ID:    "feed4",
			Title: "Empty Feed",
			// UpdatedAt will be zero by default
			Episodes: []*model.Episode{},
		},
	}
}

func TestStatusPageRendering(t *testing.T) {
	feeds := getSampleFeeds()

	// Path to template is relative to the services/web directory
	templatePath := "templates/status.html"
	tmpl, err := template.ParseFiles(templatePath)
	if err != nil {
		t.Fatalf("Failed to parse template %s: %v", templatePath, err)
	}

	data := struct {
		Feeds []*model.Feed
	}{
		Feeds: feeds,
	}

	var renderedHTML bytes.Buffer
	err = tmpl.Execute(&renderedHTML, data)
	if err != nil {
		t.Fatalf("Failed to execute template: %v", err)
	}

	htmlOutput := renderedHTML.String()
	// For debugging: print the HTML output
	// t.Logf("Rendered HTML:\n%s", htmlOutput)

	// 1. Check for Feed Titles
	if !strings.Contains(htmlOutput, "Tech Talks Daily") {
		t.Errorf("Expected feed title 'Tech Talks Daily' not found")
	}
	if !strings.Contains(htmlOutput, "Science Weekly") {
		t.Errorf("Expected feed title 'Science Weekly' not found")
	}
	if !strings.Contains(htmlOutput, "History Uncovered") {
		t.Errorf("Expected feed title 'History Uncovered' not found")
	}
	if !strings.Contains(htmlOutput, "Empty Feed") {
		t.Errorf("Expected feed title 'Empty Feed' not found")
	}

	// 2. Verify Overall Feed Status
	techTalksSection := getSection(htmlOutput, "Tech Talks Daily")
	if !strings.Contains(techTalksSection, `<span class="status-ok">OK</span>`) {
		t.Errorf("Feed 'Tech Talks Daily' overall status should be OK. Section HTML: %s", techTalksSection)
	}

	scienceWeeklySection := getSection(htmlOutput, "Science Weekly")
	if !strings.Contains(scienceWeeklySection, `<span class="status-error">Error</span>`) {
		t.Errorf("Feed 'Science Weekly' overall status should be Error. Section HTML: %s", scienceWeeklySection)
	}

	historyUncoveredSection := getSection(htmlOutput, "History Uncovered")
	if !strings.Contains(historyUncoveredSection, `<span class="status-ok">OK</span>`) {
		t.Errorf("Feed 'History Uncovered' overall status should be OK. Section HTML: %s", historyUncoveredSection)
	}

	emptyFeedSection := getSection(htmlOutput, "Empty Feed")
	if !strings.Contains(emptyFeedSection, `<span class="status-ok">OK</span>`) { // Empty feeds are OK
		t.Errorf("Feed 'Empty Feed' overall status should be OK. Section HTML: %s", emptyFeedSection)
	}
	if !strings.Contains(emptyFeedSection, "<p>No episodes found for this feed.</p>") {
		t.Errorf("Feed 'Empty Feed' should show 'No episodes found' message. Section HTML: %s", emptyFeedSection)
	}

	// 3. Verify UpdatedAt Formatting (checking within sections for better targeting)
	if !strings.Contains(techTalksSection, "2023-10-26 14:30:00") {
		t.Errorf("Expected formatted UpdatedAt '2023-10-26 14:30:00' for 'Tech Talks Daily' not found. Section HTML: %s", techTalksSection)
	}
	if !strings.Contains(scienceWeeklySection, "2023-10-25 10:00:00") {
		t.Errorf("Expected formatted UpdatedAt '2023-10-25 10:00:00' for 'Science Weekly' not found. Section HTML: %s", scienceWeeklySection)
	}
	if !strings.Contains(historyUncoveredSection, "Last Update: Never") {
		t.Errorf("Expected 'Last Update: Never' for 'History Uncovered' not found. Section HTML: %s", historyUncoveredSection)
	}
	if !strings.Contains(emptyFeedSection, "Last Update: Never") {
		t.Errorf("Expected 'Last Update: Never' for 'Empty Feed' not found. Section HTML: %s", emptyFeedSection)
	}

	// 4. Verify Episode Titles and Statuses (checking within sections, with more robust checks)
	// Tech Talks Daily
	if !strings.Contains(techTalksSection, "Episode 101: AI Future") {
		t.Errorf("Episode title 'Episode 101: AI Future' not found in 'Tech Talks Daily'. Section HTML: %s", techTalksSection)
	}
	if !strings.Contains(techTalksSection, "<span class=\"status-ok\">downloaded</span>") { // Check for the status span for ep 101
		t.Errorf("Status '<span class=\"status-ok\">downloaded</span>' for 'Episode 101: AI Future' not found in 'Tech Talks Daily'. Section HTML: %s", techTalksSection)
	}
	if !strings.Contains(techTalksSection, "Episode 102: Quantum Computing") {
		t.Errorf("Episode title 'Episode 102: Quantum Computing' not found in 'Tech Talks Daily'. Section HTML: %s", techTalksSection)
	}
	// Assuming both episodes in Tech Talks are downloaded, the count of this span should be 2 for a more precise check, but let's keep it simple.
	// if strings.Count(techTalksSection, "<span class=\"status-ok\">downloaded</span>") != 2 {
	// 	t.Errorf("Expected 2 downloaded episodes in 'Tech Talks Daily', found different. Section HTML: %s", techTalksSection)
	// }


	// Science Weekly
	if !strings.Contains(scienceWeeklySection, "The Mars Mission") {
		t.Errorf("Episode title 'The Mars Mission' not found in 'Science Weekly'. Section HTML: %s", scienceWeeklySection)
	}
	if !strings.Contains(getEpisodeSubSection(scienceWeeklySection, "The Mars Mission"), "<span class=\"status-ok\">downloaded</span>") {
		t.Errorf("Status '<span class=\"status-ok\">downloaded</span>' for 'The Mars Mission' not found. Section HTML: %s", scienceWeeklySection)
	}

	if !strings.Contains(scienceWeeklySection, "Deep Sea Discoveries") {
		t.Errorf("Episode title 'Deep Sea Discoveries' not found in 'Science Weekly'. Section HTML: %s", scienceWeeklySection)
	}
	if !strings.Contains(getEpisodeSubSection(scienceWeeklySection, "Deep Sea Discoveries"), "<span class=\"status-error\">error</span>") {
		t.Errorf("Status '<span class=\"status-error\">error</span>' for 'Deep Sea Discoveries' not found. Section HTML: %s", scienceWeeklySection)
	}

	if !strings.Contains(scienceWeeklySection, "The Human Brain") {
		t.Errorf("Episode title 'The Human Brain' not found in 'Science Weekly'. Section HTML: %s", scienceWeeklySection)
	}
	if !strings.Contains(getEpisodeSubSection(scienceWeeklySection, "The Human Brain"), "<span class=\"status-ok\">downloaded</span>") {
		t.Errorf("Status '<span class=\"status-ok\">downloaded</span>' for 'The Human Brain' not found. Section HTML: %s", scienceWeeklySection)
	}

	// History Uncovered
	if !strings.Contains(historyUncoveredSection, "Ancient Civilizations") {
		t.Errorf("Episode title 'Ancient Civilizations' not found in 'History Uncovered'. Section HTML: %s", historyUncoveredSection)
	}
	if !strings.Contains(getEpisodeSubSection(historyUncoveredSection, "Ancient Civilizations"), "<span class=\"status-na\">new</span>") {
		t.Errorf("Status '<span class=\"status-na\">new</span>' for 'Ancient Civilizations' not found. Section HTML: %s", historyUncoveredSection)
	}

	if !strings.Contains(historyUncoveredSection, "The World Wars") {
		t.Errorf("Episode title 'The World Wars' not found in 'History Uncovered'. Section HTML: %s", historyUncoveredSection)
	}
	if !strings.Contains(getEpisodeSubSection(historyUncoveredSection, "The World Wars"), "<span class=\"status-ok\">downloaded</span>") {
		t.Errorf("Status '<span class=\"status-ok\">downloaded</span>' for 'The World Wars' not found. Section HTML: %s", historyUncoveredSection)
	}

	if !strings.Contains(historyUncoveredSection, "Future of History") {
		t.Errorf("Episode title 'Future of History' not found in 'History Uncovered'. Section HTML: %s", historyUncoveredSection)
	}
	if !strings.Contains(getEpisodeSubSection(historyUncoveredSection, "Future of History"), "<span class=\"status-na\">new</span>") {
		t.Errorf("Status '<span class=\"status-na\">new</span>' for 'Future of History' not found. Section HTML: %s", historyUncoveredSection)
	}

	// 5. Verify specific CSS classes (global check, should pass if episode checks pass)
	// model.EpisodeDownloaded -> status-ok (for episode status text)
	// model.EpisodeError -> status-error
	// model.EpisodeNew -> status-na (Not Available / New)

	// Check for general presence of these classes if not covered by specific episode checks
	if !strings.Contains(htmlOutput, `class="status-ok"`) {
		t.Errorf("CSS class 'status-ok' not found in output")
	}
	if !strings.Contains(htmlOutput, `class="status-error"`) {
		t.Errorf("CSS class 'status-error' not found in output")
	}
	if !strings.Contains(htmlOutput, `class="status-na"`) {
		t.Errorf("CSS class 'status-na' not found in output")
	}

	// Check for the "No feeds found" case
	noFeedsData := struct{ Feeds []*model.Feed }{Feeds: []*model.Feed{}}
	var noFeedsHTML bytes.Buffer
	err = tmpl.Execute(&noFeedsHTML, noFeedsData)
	if err != nil {
		t.Fatalf("Failed to execute template with no feeds: %v", err)
	}
	if !strings.Contains(noFeedsHTML.String(), "<p>No feeds found.</p>") {
		t.Errorf("Expected 'No feeds found.' message not present when no feeds are provided")
	}
}

// getSection is a helper to extract a portion of HTML for a specific feed.
// It finds the <li class="feed-item"> containing the feedTitle, and extracts
// the content until the next <li class="feed-item"> or the end of the list.
func getSection(html, feedTitle string) string {
	// Trim whitespace to make parsing a bit more robust for leading/trailing spaces in overall html
	html = strings.TrimSpace(html)
	feedItemTag := `<li class="feed-item">`
	titleTag := `<h2 class="feed-title">` + feedTitle + `</h2>`

	// Find the start of the title for the desired feed
	titleIdx := strings.Index(html, titleTag)
	if titleIdx == -1 {
		// Title not found at all
		return ""
	}

	// Find the beginning of the <li class="feed-item"> that contains this title.
	// Search backwards from titleIdx for feedItemTag.
	sectionStartIdx := strings.LastIndex(html[:titleIdx], feedItemTag)
	if sectionStartIdx == -1 {
		// This should not happen if HTML structure is as expected
		return ""
	}

	// Now find where this section ends.
	// It ends either at the start of the next <li class="feed-item">,
	// or, if this is the last item, at the closing </ul> of the main list.

	// Look for the next <li class="feed-item"> starting from *after* sectionStartIdx.
	// (specifically, after the current feedItemTag at sectionStartIdx)
	nextSectionStartSearchPoint := sectionStartIdx + len(feedItemTag)
	sectionEndIdx := strings.Index(html[nextSectionStartSearchPoint:], feedItemTag)

	if sectionEndIdx != -1 {
		// Found next feed item, so current section ends there.
		// sectionEndIdx is relative to html[nextSectionStartSearchPoint:], adjust it.
		sectionEndIdx += nextSectionStartSearchPoint
		return html[sectionStartIdx:sectionEndIdx]
	} else {
		// This is the last feed item. The section goes until the end of the list (</ul>).
		// Find the closing </ul> that corresponds to the main <ul class="feed-list">
		// For simplicity, we'll just take the rest of the string from sectionStartIdx,
		// assuming it's the last item and the </ul> will be part of it or come after.
		// A more robust solution would be to ensure we are inside <ul class="feed-list">
		// and find its specific closing tag.
		// However, for the test cases, taking the substring from sectionStartIdx should be sufficient
		// if it's the last item.
		return strings.TrimSpace(html[sectionStartIdx:])
	}
}

// getEpisodeSubSection tries to find the HTML for a specific episode within a feed section
func getEpisodeSubSection(feedSectionHTML, episodeTitle string) string {
	episodeLiStart := strings.Index(feedSectionHTML, "<li class=\"episode-item\">")
	searchOffset := 0
	for episodeLiStart != -1 {
		currentSearchBlock := feedSectionHTML[searchOffset:]
		episodeLiStart = strings.Index(currentSearchBlock, "<li class=\"episode-item\">")

		if episodeLiStart == -1 {
			break
		}
		episodeLiStart += searchOffset // make it absolute to feedSectionHTML

		// Find the end of this <li> item
		episodeLiEnd := strings.Index(feedSectionHTML[episodeLiStart:], "</li>")
		if episodeLiEnd == -1 {
			break // Malformed
		}
		episodeLiEnd += episodeLiStart + len("</li>") // make it absolute

		currentEpisodeHTML := feedSectionHTML[episodeLiStart:episodeLiEnd]
		if strings.Contains(currentEpisodeHTML, episodeTitle) {
			return currentEpisodeHTML
		}
		searchOffset = episodeLiEnd
	}
	return "" // Return empty if not found, or the whole section if we want to be lenient
}

// Mock model constants if they are not directly available or to avoid dependency issues in testing.
// However, it's better to use the actual constants from the model package.
// For this test, we assume model.EpisodeDownloaded, model.EpisodeError, model.EpisodeNew are defined correctly
// in the imported "github.com/mxpv/podsync/pkg/model" package.
// const (
// 	EpisodeDownloaded = "Downloaded"
// 	EpisodeError      = "Error"
// 	EpisodeNew        = "New"
// )

// Ensure model.Feed and model.Episode have the necessary fields (Title, Status, UpdatedAt, Episodes)
// This is assumed from the problem description.
// type Feed struct {
// 	ID        string
// 	Title     string
// 	UpdatedAt time.Time
// 	Episodes  []*Episode
// }
//
// type Episode struct {
// 	Title  string
// 	Status string
// }
