package scraper

import (
	"fmt"
	"io"
	"net/mail"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// ParseLeaders extracts publicly listed leaders from HTML.
func ParseLeaders(r io.Reader) ([]Leader, error) {
	doc, err := goquery.NewDocumentFromReader(r)
	if err != nil {
		return nil, fmt.Errorf("parsing HTML: %w", err)
	}

	var leaders []Leader

	// Team page style: .mix.team__member.is-*
	doc.Find(".mix.team__member, .team__member").Each(func(_ int, s *goquery.Selection) {
		name := strings.TrimSpace(s.Find(".name b, .name strong").First().Text())
		if name == "" {
			name = strings.TrimSpace(s.Find(".name").First().Text())
		}
		roleSmall := strings.TrimSpace(s.Find(".name small").First().Text())
		typeText := ""
		class, _ := s.Attr("class")
		switch {
		case strings.Contains(class, "is-board"):
			typeText = "board"
		case strings.Contains(class, "is-staff"):
			typeText = "staff"
		case strings.Contains(class, "is-region"):
			typeText = "region"
		case strings.Contains(class, "is-state"):
			typeText = "state"
		}
		if typeText == "" {
			span := s.Find(".name span").First()
			raw := strings.TrimSpace(span.Clone().Children().Remove().End().Text())
			typeText = strings.ToLower(strings.TrimSpace(strings.Split(raw, "\n")[0]))
		}
		email := extractMailto(s)
		if name == "" {
			return
		}
		leaders = append(leaders, Leader{
			Name:  collapseWS(name),
			Role:  roleSmall,
			Type:  typeText,
			Email: email,
		})
	})

	// Chapters-style leader cards if present on leaders page variants
	doc.Find(".leader").Each(func(_ int, s *goquery.Selection) {
		name := strings.TrimSpace(s.Find("h1, .leader__details h1, b").First().Text())
		name = strings.TrimSpace(strings.Split(name, "\n")[0])
		role := strings.TrimSpace(s.Find("p").First().Text())
		email := extractMailto(s)
		if name == "" {
			return
		}
		// Avoid duplicates from team__member already collected
		for _, existing := range leaders {
			if existing.Name == name && existing.Email == email {
				return
			}
		}
		leaders = append(leaders, Leader{
			Name:  collapseWS(name),
			Role:  role,
			Type:  "state",
			Email: email,
		})
	})

	return leaders, nil
}

func extractMailto(s *goquery.Selection) string {
	href, ok := s.Find(`a[href^="mailto:"]`).First().Attr("href")
	if !ok {
		return ""
	}
	addr := strings.TrimPrefix(href, "mailto:")
	addr = strings.Split(addr, "?")[0]
	if _, err := mail.ParseAddress(addr); err != nil {
		// Still return raw if it looks like an email
		if strings.Contains(addr, "@") {
			return strings.TrimSpace(addr)
		}
		return ""
	}
	return strings.TrimSpace(addr)
}

func collapseWS(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// FilterLeaders filters by optional state or region/type keyword.
func FilterLeaders(leaders []Leader, stateOrRegion string) []Leader {
	q := strings.ToLower(strings.TrimSpace(stateOrRegion))
	if q == "" {
		return leaders
	}
	out := make([]Leader, 0)
	for _, l := range leaders {
		if strings.Contains(strings.ToLower(l.State), q) ||
			strings.Contains(strings.ToLower(l.Region), q) ||
			strings.Contains(strings.ToLower(l.Type), q) ||
			strings.Contains(strings.ToLower(l.Role), q) ||
			strings.Contains(strings.ToLower(l.Name), q) {
			out = append(out, l)
		}
	}
	return out
}
