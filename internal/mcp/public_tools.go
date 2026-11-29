package mcp

import (
	"context"
	"time"

	"github.com/mark3labs/mcp-go/mcp"

	"github.com/pfrederiksen/vga-mcp/internal/scraper"
	"github.com/pfrederiksen/vga-mcp/internal/validate"
)

func (s *Server) registerPublicTools() {
	s.MCP.AddTool(mcp.NewTool("list_state_events",
		mcp.WithDescription("List public VGA state events. state is a 2-letter code or 'all'."),
		mcp.WithString("state", mcp.Description("State code (XX) or 'all'"), mcp.Required()),
		mcp.WithString("date_from", mcp.Description("Optional YYYY-MM-DD lower bound")),
		mcp.WithString("date_to", mcp.Description("Optional YYYY-MM-DD upper bound")),
		mcp.WithString("city", mcp.Description("Optional city filter")),
		mcp.WithString("course", mcp.Description("Optional course/title substring")),
	), s.handleListStateEvents)

	s.MCP.AddTool(mcp.NewTool("list_national_events",
		mcp.WithDescription("List public VGA national championships."),
		mcp.WithString("series", mcp.Description("Optional series filter (AFC, Liberty Cup, Senior, Regionals, Nationals)")),
	), s.handleListNationalEvents)

	s.MCP.AddTool(mcp.NewTool("search_events",
		mcp.WithDescription("Search cached public state events by query."),
		mcp.WithString("query", mcp.Description("Search query"), mcp.Required()),
		mcp.WithString("state", mcp.Description("Optional state filter")),
		mcp.WithString("date_from", mcp.Description("Optional YYYY-MM-DD lower bound")),
		mcp.WithString("date_to", mcp.Description("Optional YYYY-MM-DD upper bound")),
	), s.handleSearchEvents)

	s.MCP.AddTool(mcp.NewTool("get_event",
		mcp.WithDescription("Get one public state event by id or stable key."),
		mcp.WithString("id", mcp.Description("Event id or stable key"), mcp.Required()),
	), s.handleGetEvent)

	s.MCP.AddTool(mcp.NewTool("list_new_events",
		mcp.WithDescription("List events not present in the previous local snapshot."),
		mcp.WithString("state", mcp.Description("State code or 'all'"), mcp.Required()),
		mcp.WithString("since", mcp.Description("Optional YYYY-MM-DD since-date hint")),
	), s.handleListNewEvents)

	s.MCP.AddTool(mcp.NewTool("list_leaders",
		mcp.WithDescription("List publicly published VGA leaders."),
		mcp.WithString("state_or_region", mcp.Description("Optional state/region/type filter")),
	), s.handleListLeaders)

	s.MCP.AddTool(mcp.NewTool("list_chapters",
		mcp.WithDescription("List published VGA chapters."),
		mcp.WithString("state", mcp.Description("Optional state name or code")),
	), s.handleListChapters)

	s.MCP.AddTool(mcp.NewTool("list_nationals_results",
		mcp.WithDescription("List public nationals championship result summaries."),
		mcp.WithString("year", mcp.Description("Optional year (default latest published)")),
	), s.handleListNationalsResults)

	if s.Course != nil {
		s.MCP.AddTool(mcp.NewTool("get_course_info",
			mcp.WithDescription("Look up golf course tees/ratings via Golf Course API."),
			mcp.WithString("course", mcp.Description("Course name"), mcp.Required()),
			mcp.WithString("city", mcp.Description("Optional city")),
			mcp.WithString("state", mcp.Description("Optional state")),
		), s.handleGetCourseInfo)
	}
}

func (s *Server) handleListStateEvents(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	_ = ctx
	state, err := validate.StateCode(argString(req, "state"))
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	dateFrom, err := validate.DateYYYYMMDD(argString(req, "date_from"))
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	dateTo, err := validate.DateYYYYMMDD(argString(req, "date_to"))
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	city, err := validate.BoundedString(argString(req, "city"), validate.MaxQueryLen)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	course, err := validate.BoundedString(argString(req, "course"), validate.MaxQueryLen)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	events, err := s.Scraper.FetchStateEvents()
	if err != nil {
		return toolErr(err)
	}
	filtered := scraper.FilterEvents(events, state, city, course, dateFrom, dateTo)
	return toolResultJSON(map[string]any{
		"count":  len(filtered),
		"events": filtered,
	})
}

func (s *Server) handleListNationalEvents(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	_ = ctx
	series, err := validate.BoundedString(argString(req, "series"), validate.MaxQueryLen)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	events, err := s.Scraper.FetchNationalEvents()
	if err != nil {
		return toolErr(err)
	}
	filtered := scraper.FilterNationalEvents(events, series)
	return toolResultJSON(map[string]any{
		"count":  len(filtered),
		"events": filtered,
	})
}

func (s *Server) handleSearchEvents(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	_ = ctx
	query, err := validate.Query(argString(req, "query"), true)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	state, err := validate.OptionalState(argString(req, "state"))
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	dateFrom, err := validate.DateYYYYMMDD(argString(req, "date_from"))
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	dateTo, err := validate.DateYYYYMMDD(argString(req, "date_to"))
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	events, err := s.Scraper.FetchStateEvents()
	if err != nil {
		return toolErr(err)
	}
	hits := scraper.SearchEvents(events, query, state, dateFrom, dateTo)
	return toolResultJSON(map[string]any{
		"count":  len(hits),
		"events": hits,
	})
}

func (s *Server) handleGetEvent(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	_ = ctx
	id, err := validate.EventIDOrKey(argString(req, "id"))
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	events, err := s.Scraper.FetchStateEvents()
	if err != nil {
		return toolErr(err)
	}
	evt := scraper.FindEvent(events, id)
	if evt == nil {
		return mcp.NewToolResultError("event not found"), nil
	}
	return toolResultJSON(evt)
}

func (s *Server) handleListNewEvents(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	_ = ctx
	state, err := validate.StateCode(argString(req, "state"))
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	if _, err := validate.DateYYYYMMDD(argString(req, "since")); err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	events, err := s.Scraper.FetchStateEvents()
	if err != nil {
		return toolErr(err)
	}
	filtered := scraper.FilterEvents(events, state, "", "", "", "")
	prev, err := s.Snapshot.Load(state)
	if err != nil {
		return toolErr(err)
	}
	newer := scraper.DiffNew(prev, filtered)
	_ = s.Snapshot.Save(state, scraper.FromEvents(filtered))
	return toolResultJSON(map[string]any{
		"count":       len(newer),
		"events":      newer,
		"snapshot_at": time.Now().UTC().Format(time.RFC3339),
	})
}

func (s *Server) handleListLeaders(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	_ = ctx
	filter, err := validate.BoundedString(argString(req, "state_or_region"), validate.MaxQueryLen)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	leaders, err := s.Scraper.FetchLeaders()
	if err != nil {
		return toolErr(err)
	}
	filtered := scraper.FilterLeaders(leaders, filter)
	return toolResultJSON(map[string]any{
		"count":   len(filtered),
		"leaders": filtered,
	})
}

func (s *Server) handleListChapters(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	_ = ctx
	state, err := validate.BoundedString(argString(req, "state"), validate.MaxQueryLen)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	chapters, err := s.Scraper.FetchChapters()
	if err != nil {
		return toolErr(err)
	}
	filtered := scraper.FilterChapters(chapters, state)
	return toolResultJSON(map[string]any{
		"count":    len(filtered),
		"chapters": filtered,
	})
}

func (s *Server) handleListNationalsResults(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	_ = ctx
	year, err := validate.Year(argString(req, "year"))
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	results, err := s.Scraper.FetchNationalsResults(year)
	if err != nil {
		return toolErr(err)
	}
	return toolResultJSON(results)
}

func (s *Server) handleGetCourseInfo(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	_ = ctx
	if s.Course == nil {
		return mcp.NewToolResultError("course API not configured"), nil
	}
	name, err := validate.Query(argString(req, "course"), true)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	city, err := validate.BoundedString(argString(req, "city"), validate.MaxQueryLen)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	state, err := validate.OptionalState(argString(req, "state"))
	if err != nil {
		// Allow full state names for course filter; fall back to bounded string.
		state, err = validate.BoundedString(argString(req, "state"), 64)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
	}
	courses, err := s.Course.Search(name, city, state)
	if err != nil {
		return toolErr(err)
	}
	return toolResultJSON(map[string]any{
		"count":   len(courses),
		"courses": courses,
	})
}
