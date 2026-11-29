package mcp

import (
	"context"
	"errors"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"

	"github.com/pfrederiksen/vga-mcp/internal/portal"
	"github.com/pfrederiksen/vga-mcp/internal/validate"
)

var errMemberDisabled = errors.New("member mode not enabled")

func (s *Server) registerMemberTools() {
	s.MCP.AddTool(mcp.NewTool("auth_status",
		mcp.WithDescription("Report whether member mode is enabled and the session looks valid (no secrets)."),
	), s.handleAuthStatus)

	s.MCP.AddTool(mcp.NewTool("my_profile_summary",
		mcp.WithDescription("Read the member dashboard profile summary (member id omitted)."),
	), s.handleMyProfileSummary)

	s.MCP.AddTool(mcp.NewTool("my_stats",
		mcp.WithDescription("Read dashboard stats (best round, average, events, awards)."),
	), s.handleMyStats)

	s.MCP.AddTool(mcp.NewTool("my_rankings",
		mcp.WithDescription("Read dashboard rankings by year."),
		mcp.WithString("year", mcp.Description("Optional year filter")),
	), s.handleMyRankings)

	s.MCP.AddTool(mcp.NewTool("my_handicap_history",
		mcp.WithDescription("Parse handicap history chart series from the dashboard."),
	), s.handleMyHandicapHistory)

	s.MCP.AddTool(mcp.NewTool("my_recent_scores",
		mcp.WithDescription("Parse last-five gross scores from dashboard chart series."),
	), s.handleMyRecentScores)

	s.MCP.AddTool(mcp.NewTool("my_tournament_history",
		mcp.WithDescription("Paged tournament history from the dashboard HTML table."),
		mcp.WithString("page", mcp.Description("Page number (default 1)")),
		mcp.WithString("page_size", mcp.Description("Page size (default 25, max 100)")),
		mcp.WithString("query", mcp.Description("Optional tournament/course filter")),
		mcp.WithString("flight", mcp.Description("Optional flight filter")),
	), s.handleMyTournamentHistory)

	s.MCP.AddTool(mcp.NewTool("my_upcoming_events",
		mcp.WithDescription("List the member's upcoming events from the dashboard."),
	), s.handleMyUpcomingEvents)

	s.MCP.AddTool(mcp.NewTool("find_events",
		mcp.WithDescription("Upcoming VGA events from the member portal's Find Events page, sorted by date. "+
			"With resolve_links (default true) each event gets event_url, the public Golf Genius event site "+
			"(details, tee sheets, registration info). Read-only: never registers or pays."),
		mcp.WithString("state", mcp.Description("Two-letter state code (e.g. UT) or 'all'"), mcp.Required()),
		mcp.WithString("query", mcp.Description("Optional course/city/title substring")),
		mcp.WithString("date_from", mcp.Description("Optional YYYY-MM-DD lower bound")),
		mcp.WithString("date_to", mcp.Description("Optional YYYY-MM-DD upper bound")),
		mcp.WithString("resolve_links", mcp.Description("true (default) or false")),
		mcp.WithString("limit", mcp.Description("Max events returned (default 25, max 50)")),
	), s.handleFindEvents)

	s.MCP.AddTool(mcp.NewTool("find_results",
		mcp.WithDescription("Past VGA events from the member portal's View Results page, newest first, "+
			"with result_id (for tournament_results) and the portal results URL."),
		mcp.WithString("state", mcp.Description("Two-letter state code (e.g. NV) or 'all'"), mcp.Required()),
		mcp.WithString("query", mcp.Description("Optional course/city/title substring")),
		mcp.WithString("date_from", mcp.Description("Optional YYYY-MM-DD lower bound")),
		mcp.WithString("date_to", mcp.Description("Optional YYYY-MM-DD upper bound")),
		mcp.WithString("page", mcp.Description("Page number (default 1)")),
		mcp.WithString("page_size", mcp.Description("Page size (default 25, max 100)")),
	), s.handleFindResults)

	s.MCP.AddTool(mcp.NewTool("tournament_results",
		mcp.WithDescription("Past tournament scorecards (street addresses omitted). Get ids from find_results."),
		mcp.WithString("tournament_id", mcp.Description("Past tournament id (numeric, from find_results)"), mcp.Required()),
		mcp.WithString("round", mcp.Description("Optional round filter")),
		mcp.WithString("page", mcp.Description("Reserved for paging")),
	), s.handleTournamentResults)

	s.MCP.AddTool(mcp.NewTool("leaderboards",
		mcp.WithDescription("Official VGA leaderboards: rankings | afc | liberty."),
		mcp.WithString("kind", mcp.Description("rankings, afc, or liberty"), mcp.Required()),
		mcp.WithString("year", mcp.Description("Optional season year (default: current portal page)")),
		mcp.WithString("location", mcp.Description("Optional location filter")),
		mcp.WithString("region", mcp.Description("Optional region filter")),
		mcp.WithString("division", mcp.Description("Optional division filter")),
		mcp.WithString("flight", mcp.Description("Optional flight filter")),
		mcp.WithString("page", mcp.Description("Page number")),
		mcp.WithString("page_size", mcp.Description("Page size (max 100)")),
	), s.handleLeaderboards)

	if s.Cfg.EnableLookupMember {
		s.MCP.AddTool(mcp.NewTool("lookup_member",
			mcp.WithDescription("Opt-in short name search via memberlist-ajax (disabled by default)."),
			mcp.WithString("name", mcp.Description("Name search"), mcp.Required()),
			mcp.WithString("page", mcp.Description("Page number")),
			mcp.WithString("page_size", mcp.Description("Page size (max 25)")),
		), s.handleLookupMember)
	}
}

func (s *Server) requirePortal() error {
	if s.Portal == nil || s.Session == nil || !s.Session.Enabled() {
		return errMemberDisabled
	}
	return nil
}

func (s *Server) handleAuthStatus(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	_ = ctx
	_ = req
	if s.Session == nil {
		return toolResultJSON(map[string]any{
			"member_mode_enabled": false,
			"session_valid":       false,
		})
	}
	return toolResultJSON(s.Session.AuthStatus())
}

func (s *Server) handleMyProfileSummary(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	_ = ctx
	_ = req
	if err := s.requirePortal(); err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	p, err := s.Portal.ProfileSummary()
	if err != nil {
		return toolErr(err)
	}
	return toolResultJSON(p)
}

func (s *Server) handleMyStats(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	_ = ctx
	_ = req
	if err := s.requirePortal(); err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	st, err := s.Portal.Stats()
	if err != nil {
		return toolErr(err)
	}
	return toolResultJSON(st)
}

func (s *Server) handleMyRankings(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	_ = ctx
	if err := s.requirePortal(); err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	year, err := validate.YearString(argString(req, "year"))
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	ranks, err := s.Portal.Rankings(year)
	if err != nil {
		return toolErr(err)
	}
	return toolResultJSON(map[string]any{"rankings": ranks})
}

func (s *Server) handleMyHandicapHistory(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	_ = ctx
	_ = req
	if err := s.requirePortal(); err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	pts, err := s.Portal.HandicapHistory()
	if err != nil {
		return toolErr(err)
	}
	return toolResultJSON(map[string]any{"points": pts})
}

func (s *Server) handleMyRecentScores(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	_ = ctx
	_ = req
	if err := s.requirePortal(); err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	pts, err := s.Portal.RecentScores()
	if err != nil {
		return toolErr(err)
	}
	return toolResultJSON(map[string]any{"scores": pts})
}

func (s *Server) handleMyTournamentHistory(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	_ = ctx
	if err := s.requirePortal(); err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	page, err := validate.Page(argString(req, "page"), 1)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	pageSize, err := validate.PageSize(argString(req, "page_size"), 25, validate.MaxPageSize)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	query, err := validate.Query(argString(req, "query"), false)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	flight, err := validate.BoundedString(argString(req, "flight"), 32)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	f := portal.HistoryFilter{
		Query:    query,
		Flight:   flight,
		Page:     page,
		PageSize: pageSize,
	}
	rows, total, err := s.Portal.TournamentHistory(f)
	if err != nil {
		return toolErr(err)
	}
	return toolResultJSON(map[string]any{
		"total": total,
		"page":  f.Page,
		"rows":  rows,
	})
}

func (s *Server) handleMyUpcomingEvents(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	_ = ctx
	_ = req
	if err := s.requirePortal(); err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	ev, err := s.Portal.UpcomingEvents()
	if err != nil {
		return toolErr(err)
	}
	return toolResultJSON(map[string]any{"events": ev})
}

func (s *Server) handleTournamentResults(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	_ = ctx
	if err := s.requirePortal(); err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	id, err := validate.TournamentID(argString(req, "tournament_id"))
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	round, err := validate.BoundedString(argString(req, "round"), 64)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	res, err := s.Portal.TournamentResults(id, round)
	if err != nil {
		return toolErr(err)
	}
	return toolResultJSON(res)
}

func (s *Server) handleLeaderboards(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	_ = ctx
	if err := s.requirePortal(); err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	kind, err := validate.LeaderboardKind(argString(req, "kind"))
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	year, err := validate.YearString(argString(req, "year"))
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	location, err := validate.BoundedString(argString(req, "location"), validate.MaxQueryLen)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	region, err := validate.BoundedString(argString(req, "region"), validate.MaxQueryLen)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	division, err := validate.BoundedString(argString(req, "division"), 64)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	flight, err := validate.BoundedString(argString(req, "flight"), 32)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	page, err := validate.Page(argString(req, "page"), 1)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	pageSize, err := validate.PageSize(argString(req, "page_size"), 50, validate.MaxPageSize)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	f := portal.LeaderboardFilter{
		Location: location,
		Region:   region,
		Division: division,
		Flight:   flight,
		Page:     page,
		PageSize: pageSize,
	}
	rows, total, err := s.Portal.Leaderboard(kind, year, f)
	if err != nil {
		return toolErr(err)
	}
	return toolResultJSON(map[string]any{
		"kind":  kind,
		"total": total,
		"page":  f.Page,
		"rows":  rows,
	})
}

func (s *Server) handleLookupMember(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	_ = ctx
	if err := s.requirePortal(); err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	name, err := validate.Query(argString(req, "name"), true)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	page, err := validate.Page(argString(req, "page"), 1)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	size, err := validate.PageSize(argString(req, "page_size"), 10, validate.MaxLookupPageSize)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	res, err := s.Portal.LookupMember(name, page, size)
	if err != nil {
		return toolErr(err)
	}
	return toolResultJSON(res)
}

const (
	defaultFindLimit = 25
	maxFindLimit     = 50
	maxResolveLinks  = 25
)

func (s *Server) handleFindEvents(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	_ = ctx
	if err := s.requirePortal(); err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	f, err := listingFilterArgs(req)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	limit, err := validate.PageSize(argString(req, "limit"), defaultFindLimit, maxFindLimit)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	resolve := true
	switch strings.ToLower(strings.TrimSpace(argString(req, "resolve_links"))) {
	case "", "true", "yes", "1":
	case "false", "no", "0":
		resolve = false
	default:
		return mcp.NewToolResultError("resolve_links must be true or false"), nil
	}
	events, err := s.Portal.FindEvents()
	if err != nil {
		return toolErr(err)
	}
	filtered := portal.FilterAndSortListing(events, f, false)
	total := len(filtered)
	if len(filtered) > limit {
		filtered = filtered[:limit]
	}
	if resolve {
		filtered = s.Portal.ResolveEventLinks(filtered, maxResolveLinks)
	}
	return toolResultJSON(map[string]any{
		"total":       total,
		"portal_page": portal.FindEventsURL,
		"events":      filtered,
	})
}

func (s *Server) handleFindResults(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	_ = ctx
	if err := s.requirePortal(); err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	f, err := listingFilterArgs(req)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	page, err := validate.Page(argString(req, "page"), 1)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	size, err := validate.PageSize(argString(req, "page_size"), 25, validate.MaxPageSize)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	events, err := s.Portal.ViewResults()
	if err != nil {
		return toolErr(err)
	}
	filtered := portal.FilterAndSortListing(events, f, true)
	total := len(filtered)
	start := (page - 1) * size
	if start > total {
		start = total
	}
	end := start + size
	if end > total {
		end = total
	}
	return toolResultJSON(map[string]any{
		"total":       total,
		"page":        page,
		"portal_page": portal.ViewResultsURL,
		"results":     filtered[start:end],
	})
}

func listingFilterArgs(req mcp.CallToolRequest) (portal.ListingFilter, error) {
	state, err := validate.StateCode(argString(req, "state"))
	if err != nil {
		return portal.ListingFilter{}, err
	}
	query, err := validate.Query(argString(req, "query"), false)
	if err != nil {
		return portal.ListingFilter{}, err
	}
	from, err := validate.DateYYYYMMDD(argString(req, "date_from"))
	if err != nil {
		return portal.ListingFilter{}, err
	}
	to, err := validate.DateYYYYMMDD(argString(req, "date_to"))
	if err != nil {
		return portal.ListingFilter{}, err
	}
	return portal.ListingFilter{State: state, Query: query, DateFrom: from, DateTo: to}, nil
}
