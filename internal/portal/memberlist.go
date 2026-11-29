package portal

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

// MemberListResponse is a DataTables-style memberlist-ajax payload.
type MemberListResponse struct {
	Draw            int           `json:"draw"`
	RecordsTotal    int           `json:"recordsTotal"`
	RecordsFiltered int           `json:"recordsFiltered"`
	Data            []MemberMatch `json:"data"`
}

// rawMemberList allows flexible column shapes from DataTables.
type rawMemberList struct {
	Draw            int             `json:"draw"`
	RecordsTotal    int             `json:"recordsTotal"`
	RecordsFiltered int             `json:"recordsFiltered"`
	Data            [][]interface{} `json:"data"`
}

// ParseMemberListAjax parses memberlist-ajax JSON into short matches.
// Max page size is capped by the caller.
func ParseMemberListAjax(r io.Reader) (*MemberListResponse, error) {
	body, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	// Real portal shape: legacy DataTables keys with object rows
	// (id, first_name, last_name, handicap, flight, edit). id/edit are dropped.
	var legacy struct {
		Draw                 json.Number `json:"draw"`
		ITotalRecords        json.Number `json:"iTotalRecords"`
		ITotalDisplayRecords json.Number `json:"iTotalDisplayRecords"`
		AAData               []struct {
			FirstName string `json:"first_name"`
			LastName  string `json:"last_name"`
			Handicap  any    `json:"handicap"`
			Flight    string `json:"flight"`
		} `json:"aaData"`
	}
	if err := json.Unmarshal(body, &legacy); err == nil && legacy.AAData != nil {
		atoi := func(n json.Number) int { v, _ := n.Int64(); return int(v) }
		out := &MemberListResponse{
			Draw:            atoi(legacy.Draw),
			RecordsTotal:    atoi(legacy.ITotalRecords),
			RecordsFiltered: atoi(legacy.ITotalDisplayRecords),
			Data:            []MemberMatch{},
		}
		for _, d := range legacy.AAData {
			name := collapse(d.FirstName + " " + d.LastName)
			if name == "" {
				continue
			}
			hc := ""
			if d.Handicap != nil {
				hc = stringify(d.Handicap)
			}
			out.Data = append(out.Data, MemberMatch{Name: name, Handicap: hc, Flight: collapse(d.Flight)})
		}
		return out, nil
	}

	// Try object-row shape first
	var obj struct {
		Draw            int `json:"draw"`
		RecordsTotal    int `json:"recordsTotal"`
		RecordsFiltered int `json:"recordsFiltered"`
		Data            []struct {
			Name     string `json:"name"`
			Handicap string `json:"handicap"`
			Flight   string `json:"flight"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &obj); err == nil && len(obj.Data) > 0 {
		out := &MemberListResponse{
			Draw:            obj.Draw,
			RecordsTotal:    obj.RecordsTotal,
			RecordsFiltered: obj.RecordsFiltered,
		}
		for _, d := range obj.Data {
			out.Data = append(out.Data, MemberMatch{
				Name: d.Name, Handicap: d.Handicap, Flight: d.Flight,
			})
		}
		return out, nil
	}

	var raw rawMemberList
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, fmt.Errorf("parse memberlist ajax: %w", err)
	}
	out := &MemberListResponse{
		Draw:            raw.Draw,
		RecordsTotal:    raw.RecordsTotal,
		RecordsFiltered: raw.RecordsFiltered,
	}
	for _, row := range raw.Data {
		m := MemberMatch{}
		if len(row) > 0 {
			m.Name = stringify(row[0])
		}
		if len(row) > 1 {
			m.Handicap = stringify(row[1])
		}
		if len(row) > 2 {
			m.Flight = stringify(row[2])
		}
		if strings.TrimSpace(m.Name) == "" {
			continue
		}
		out.Data = append(out.Data, m)
	}
	return out, nil
}

func stringify(v interface{}) string {
	switch t := v.(type) {
	case string:
		return collapse(t)
	case float64:
		return fmt.Sprintf("%v", t)
	default:
		return collapse(fmt.Sprintf("%v", t))
	}
}

// MaxLookupPageSize is the hard cap for lookup_member.
const MaxLookupPageSize = 25
