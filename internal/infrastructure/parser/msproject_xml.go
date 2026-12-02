package parser

import (
	"encoding/xml"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var isoDurationRegex = regexp.MustCompile(`PT(?:(\d+)H)?(?:(\d+)M)?`)

type msProjectXML struct {
	StartDate  string       `xml:"StartDate"`
	FinishDate string       `xml:"FinishDate"`
	StatusDate string       `xml:"StatusDate"`
	Tasks      []msTaskXML  `xml:"Tasks>Task"`
}

type msTaskXML struct {
	UID               string               `xml:"UID"`
	WBS               string               `xml:"WBS"`
	OutlineLevel      int                  `xml:"OutlineLevel"`
	Name              string               `xml:"Name"`
	Summary           int                  `xml:"Summary"`
	Milestone         int                  `xml:"Milestone"`
	Start             string               `xml:"Start"`
	Finish            string               `xml:"Finish"`
	ActualStart       string               `xml:"ActualStart"`
	ActualFinish      string               `xml:"ActualFinish"`
	Duration          string               `xml:"Duration"`
	RemainingDuration string               `xml:"RemainingDuration"`
	PercentComplete   float64              `xml:"PercentComplete"`
	TotalSlack        int                  `xml:"TotalSlack"`
	FreeSlack         int                  `xml:"FreeSlack"`
	Critical          int                  `xml:"Critical"`
	Predecessors      []msPredecessorXML   `xml:"PredecessorLink"`
}

type msPredecessorXML struct {
	PredecessorUID string `xml:"PredecessorUID"`
	Type           int    `xml:"Type"`
	LinkLag        int    `xml:"LinkLag"`
}

func ParseMSProjectXML(data []byte) (*ParsedProgramme, error) {
	var doc msProjectXML
	if err := xml.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("parse ms project xml: %w", err)
	}

	today := time.Now().UTC().Format("2006-01-02")
	dataDate := parseDateOr(doc.StatusDate, parseDateOr(doc.StartDate, today))
	finishDate := parseDateOr(doc.FinishDate, dataDate)

	uidToCode := make(map[string]string, len(doc.Tasks))
	for _, t := range doc.Tasks {
		if t.UID == "" || t.UID == "0" || t.Summary == 1 {
			continue
		}
		code := strings.TrimSpace(t.WBS)
		if code == "" {
			code = "T-" + t.UID
		}
		uidToCode[t.UID] = code
	}

	wbsGroups := make([]ParsedWBS, 0)
	wbsStack := make(map[int]string)
	activities := make([]ParsedActivity, 0)
	relationships := make([]ParsedRelationship, 0)

	for idx, t := range doc.Tasks {
		if t.UID == "" || t.UID == "0" || strings.TrimSpace(t.Name) == "" {
			continue
		}

		start := parseDateOr(t.Start, dataDate)
		finish := parseDateOr(t.Finish, start)

		if t.Summary == 1 {
			code := strings.TrimSpace(t.WBS)
			if code == "" {
				code = "WBS-" + t.UID
			}
			var parentCode *string
			if p, ok := wbsStack[t.OutlineLevel-1]; ok && p != "" {
				pc := p
				parentCode = &pc
			}
			sCopy, fCopy := start, finish
			wbsGroups = append(wbsGroups, ParsedWBS{
				Code:        code,
				ParentCode:  parentCode,
				Name:        strings.TrimSpace(t.Name),
				SortOrder:   idx,
				StartDate:   &sCopy,
				FinishDate:  &fCopy,
				ProgressPct: clampPct(t.PercentComplete),
			})
			wbsStack[t.OutlineLevel] = code
			continue
		}

		code := uidToCode[t.UID]
		var wbsCode *string
		for lvl := t.OutlineLevel - 1; lvl >= 1; lvl-- {
			if p, ok := wbsStack[lvl]; ok && p != "" {
				pc := p
				wbsCode = &pc
				break
			}
		}

		var actualStart, actualFinish *string
		if d := parseDateOr(t.ActualStart, ""); d != "" {
			actualStart = &d
		}
		if d := parseDateOr(t.ActualFinish, ""); d != "" {
			actualFinish = &d
		}

		origDur := parseISODurationDays(t.Duration)
		remDur := parseISODurationDays(t.RemainingDuration)
		totalFloat := slackToDays(t.TotalSlack)
		freeFloat := slackToDays(t.FreeSlack)
		isCritical := t.Critical == 1 || totalFloat <= 0
		pct := clampPct(t.PercentComplete)

		status := "planned"
		switch {
		case pct >= 100 || actualFinish != nil:
			status = "completed"
		case isCritical:
			status = "critical"
		case pct > 0 || actualStart != nil:
			status = "on_track"
		}

		activities = append(activities, ParsedActivity{
			WBSCode:               wbsCode,
			ActivityCode:          code,
			Name:                  strings.TrimSpace(t.Name),
			IsMilestone:           t.Milestone == 1,
			SortOrder:             idx,
			PlannedStart:          start,
			PlannedFinish:         finish,
			ActualStart:           actualStart,
			ActualFinish:          actualFinish,
			ForecastStart:         start,
			ForecastFinish:        finish,
			OriginalDurationDays:  origDur,
			RemainingDurationDays: remDur,
			TotalFloatDays:        totalFloat,
			FreeFloatDays:         freeFloat,
			ProgressPct:           pct,
			Status:                status,
			IsCritical:            isCritical,
		})

		if finish > finishDate {
			finishDate = finish
		}

		for _, pred := range t.Predecessors {
			predCode, ok := uidToCode[pred.PredecessorUID]
			if !ok || predCode == code {
				continue
			}
			relationships = append(relationships, ParsedRelationship{
				PredecessorCode: predCode,
				SuccessorCode:   code,
				LinkType:        msLinkType(pred.Type),
				LagDays:         slackToDays(pred.LinkLag),
			})
		}
	}

	return &ParsedProgramme{
		DataDate:       dataDate,
		ContractFinish: finishDate,
		ForecastFinish: finishDate,
		WBSGroups:      wbsGroups,
		Activities:     activities,
		Relationships:  relationships,
	}, nil
}

func parseDateOr(raw, fallback string) string {
	raw = strings.TrimSpace(raw)
	if len(raw) >= 10 {
		candidate := raw[:10]
		if _, err := time.Parse("2006-01-02", candidate); err == nil {
			return candidate
		}
	}
	return fallback
}

func parseISODurationDays(raw string) int {
	m := isoDurationRegex.FindStringSubmatch(strings.TrimSpace(raw))
	if len(m) < 3 {
		return 0
	}
	hours, _ := strconv.Atoi(m[1])
	mins, _ := strconv.Atoi(m[2])
	totalHours := float64(hours) + float64(mins)/60.0
	if totalHours <= 0 {
		return 0
	}
	return int(math.Round(totalHours / 8.0))
}

func slackToDays(tenthsOfMinute int) int {
	if tenthsOfMinute == 0 {
		return 0
	}
	return int(math.Round(float64(tenthsOfMinute) / 4800.0))
}

func msLinkType(code int) string {
	switch code {
	case 0:
		return "FF"
	case 2:
		return "SF"
	case 3:
		return "SS"
	default:
		return "FS"
	}
}

func clampPct(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 100 {
		return 100
	}
	return v
}
