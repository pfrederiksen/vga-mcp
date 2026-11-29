package portal

import (
	"fmt"
	"io"
	"regexp"
	"sort"
	"strings"
	"time"

	"golang.org/x/net/html"
)

// FindEventsURL is the member-portal page that lists upcoming events.
const FindEventsURL = "https://vgagolf.org/app/find-events"

// ViewResultsURL is the member-portal page that lists past results.
const ViewResultsURL = "https://vgagolf.org/app/view-results"

var (
	titleCodePrefix  = regexp.MustCompile(`^([A-Z]{2})\s*-\s*(.+)$`)
	pastTournamentRe = regexp.MustCompile(`^https://vgagolf\.org/app/past-tournaments/(\d{1,25})/?$`)
	parenOnly        = regexp.MustCompile(`^\(.*\)$`)
)

type parsedTitle struct {
	code string
	name string
	city string
}

// parseTitle splits "UT - Course 3/5 - City" into code, name and city.
func parseTitle(title string) parsedTitle {
	t := collapse(title)
	m := titleCodePrefix.FindStringSubmatch(t)
	if m == nil {
		return parsedTitle{name: t}
	}
	out := parsedTitle{code: m[1]}
	var parts []string
	for _, p := range strings.Split(m[2], " - ") {
		p = strings.TrimSpace(p)
		if p == "" || parenOnly.MatchString(p) {
			continue
		}
		parts = append(parts, p)
	}
	switch len(parts) {
	case 0:
	case 1:
		out.name = parts[0]
	default:
		out.city = parts[len(parts)-1]
		out.name = strings.Join(parts[:len(parts)-1], " - ")
	}
	return out
}

// ParseEventListing parses the Find Events or View Results listing with a
// streaming tokenizer (the results page is several MB). Golf Genius
// single-sign-on links are kept only in the unexported ssoURL field.
func ParseEventListing(r io.Reader) ([]ListingEvent, error) {
	z := html.NewTokenizer(r)
	p := &listingParser{}
	for {
		switch z.Next() {
		case html.ErrorToken:
			p.flush()
			if z.Err() == io.EOF {
				return p.out, nil
			}
			return p.out, z.Err()
		case html.StartTagToken, html.SelfClosingTagToken:
			tn, hasAttr := z.TagName()
			attrs := map[string]string{}
			for hasAttr {
				var k, v []byte
				k, v, hasAttr = z.TagAttr()
				attrs[string(k)] = string(v)
			}
			p.start(string(tn), attrs)
			if len(p.out) >= maxListingEvents {
				return p.out, nil
			}
		case html.TextToken:
			if (p.capture != "" || p.inH3) && p.buf.Len() < maxListingFieldBytes {
				t := z.Text()
				if room := maxListingFieldBytes - p.buf.Len(); len(t) > room {
					t = t[:room]
				}
				p.buf.Write(t)
			}
		case html.EndTagToken:
			tn, _ := z.TagName()
			p.end(string(tn))
		}
	}
}

// maxListingFieldBytes caps any captured title/date/heading text so a hostile
// page cannot grow one field without bound. maxListingEvents caps rows.
const (
	maxListingFieldBytes = 512
	maxListingEvents     = 20000
)

type listingParser struct {
	out             []ListingEvent
	section         string
	cur             *ListingEvent
	mon, day, year  string
	capture, capTag string
	buf             strings.Builder
	inH3            bool
}

func (p *listingParser) flush() {
	if p.cur == nil {
		return
	}
	e := p.cur
	e.Title = collapse(e.Title)
	if e.Title != "" {
		if d, err := time.Parse("Jan 2 2006", fmt.Sprintf("%s %s %s", p.mon, strings.TrimLeft(p.day, "0"), p.year)); err == nil {
			e.Date = d.Format("2006-01-02")
		}
		pt := parseTitle(e.Title)
		e.StateCode = pt.code
		if e.StateCode == "" {
			e.StateCode = StateCodeForName(e.State)
		}
		e.City = pt.city
		p.out = append(p.out, *e)
	}
	p.cur = nil
	p.mon, p.day, p.year = "", "", ""
}

// listingFields maps (tag, class) to the field captured from its text.
var listingFields = []struct{ tag, class, field string }{
	{"span", "month", "month"},
	{"span", "day", "day"},
	{"small", "year", "year"},
	{"span", "t-event-title", "title"},
}

func (p *listingParser) start(tag string, attrs map[string]string) {
	classes := " " + attrs["class"] + " "
	has := func(c string) bool { return strings.Contains(classes, " "+c+" ") }
	switch {
	case tag == "div" && has("show-by-state"):
		p.flush()
		p.section = strings.TrimSpace(attrs["data-show"])
		return
	case tag == "div" && has("t-event"):
		p.flush()
		st := strings.TrimSpace(attrs["data-show"])
		if st == "" {
			st = p.section
		}
		p.cur = &ListingEvent{State: st}
		return
	case tag == "h3" && p.cur == nil:
		p.inH3 = true
		p.buf.Reset()
		return
	}
	if p.cur == nil {
		return
	}
	if tag == "a" && has("t-event-modal-trigger") {
		p.link(strings.TrimSpace(attrs["href"]))
		return
	}
	for _, f := range listingFields {
		if tag == f.tag && has(f.class) {
			p.capture, p.capTag = f.field, tag
			p.buf.Reset()
			return
		}
	}
}

func (p *listingParser) link(href string) {
	if m := pastTournamentRe.FindStringSubmatch(href); m != nil {
		p.cur.ResultID = m[1]
		p.cur.PortalURL = PastTournamentURL(m[1])
		return
	}
	if strings.HasPrefix(href, "https://") || strings.HasPrefix(href, "http://") {
		// Registration single-sign-on link. Kept private; the resolver
		// only ever contacts the Golf Genius SSO path.
		p.cur.ssoURL = href
		p.cur.PortalURL = FindEventsURL
	}
}

func (p *listingParser) end(tag string) {
	if p.inH3 && tag == "h3" {
		p.inH3 = false
		if p.section == "" {
			p.section = collapse(p.buf.String())
		}
		return
	}
	if p.capture == "" || tag != p.capTag {
		return
	}
	v := collapse(p.buf.String())
	switch p.capture {
	case "month":
		p.mon = v
	case "day":
		p.day = v
	case "year":
		p.year = v
	case "title":
		if p.cur != nil {
			p.cur.Title = v
		}
	}
	p.capture, p.capTag = "", ""
}

// ListingFilter narrows listing results.
type ListingFilter struct {
	State    string // two-letter code, or "" / "all"
	Query    string
	DateFrom string // YYYY-MM-DD
	DateTo   string // YYYY-MM-DD
}

// FilterAndSortListing filters events and sorts them by date, then title.
func FilterAndSortListing(events []ListingEvent, f ListingFilter, descending bool) []ListingEvent {
	st := strings.ToUpper(strings.TrimSpace(f.State))
	q := strings.ToLower(strings.TrimSpace(f.Query))
	out := make([]ListingEvent, 0, len(events))
	for _, e := range events {
		if st != "" && st != "ALL" && e.StateCode != st && StateCodeForName(e.State) != st {
			continue
		}
		if q != "" && !strings.Contains(strings.ToLower(e.Title+" "+e.City+" "+e.State), q) {
			continue
		}
		if f.DateFrom != "" && e.Date != "" && e.Date < f.DateFrom {
			continue
		}
		if f.DateTo != "" && e.Date != "" && e.Date > f.DateTo {
			continue
		}
		out = append(out, e)
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.Date != b.Date {
			if a.Date == "" {
				return false
			}
			if b.Date == "" {
				return true
			}
			if descending {
				return a.Date > b.Date
			}
			return a.Date < b.Date
		}
		return a.Title < b.Title
	})
	return out
}

var stateNames = map[string]string{
	"alabama": "AL", "alaska": "AK", "arizona": "AZ", "arkansas": "AR", "california": "CA",
	"colorado": "CO", "connecticut": "CT", "delaware": "DE", "district of columbia": "DC",
	"florida": "FL", "georgia": "GA", "hawaii": "HI", "idaho": "ID", "illinois": "IL",
	"indiana": "IN", "iowa": "IA", "kansas": "KS", "kentucky": "KY", "louisiana": "LA",
	"maine": "ME", "maryland": "MD", "massachusetts": "MA", "michigan": "MI", "minnesota": "MN",
	"mississippi": "MS", "missouri": "MO", "montana": "MT", "nebraska": "NE", "nevada": "NV",
	"new hampshire": "NH", "new jersey": "NJ", "new mexico": "NM", "new york": "NY",
	"north carolina": "NC", "north dakota": "ND", "ohio": "OH", "oklahoma": "OK", "oregon": "OR",
	"pennsylvania": "PA", "puerto rico": "PR", "rhode island": "RI", "south carolina": "SC",
	"south dakota": "SD", "tennessee": "TN", "texas": "TX", "utah": "UT", "vermont": "VT",
	"virginia": "VA", "washington": "WA", "west virginia": "WV", "wisconsin": "WI", "wyoming": "WY",
}

// StateCodeForName maps a US state name to its two-letter code ("" if unknown).
func StateCodeForName(name string) string {
	return stateNames[strings.ToLower(strings.TrimSpace(name))]
}
