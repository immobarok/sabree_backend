package cpm

import (
	"errors"
	"sort"
	"time"
)

var (
	ErrEmptyGraph    = errors.New("programme revision has no activities")
	ErrCycleDetected = errors.New("cycle detected in activity relationships")
)

type Node struct {
	ID           string
	Code         string
	Name         string
	IsMilestone  bool
	BaseStart    time.Time
	BaseFinish   time.Time
	DurationDays int
}

type Link struct {
	PredecessorID string
	SuccessorID   string
	Type          string
	LagDays       int
}

type Override struct {
	ActivityCode      string
	DurationDeltaDays int
	StartShiftDays    int
}

type ActivityResult struct {
	ID                 string
	ActivityCode       string
	ActivityName       string
	IsMilestone        bool
	ImpactStatus       string
	BaseStart          time.Time
	BaseFinish         time.Time
	ScenarioStart      time.Time
	ScenarioFinish     time.Time
	FinishVarianceDays int
	TotalFloatDays     int
	FreeFloatDays      int
	IsCritical         bool
}

type Simulation struct {
	BaseCompletionDate      time.Time
	ScenarioCompletionDate  time.Time
	CompletionVarianceDays  int
	FloatAbsorbedDays       int
	ActivitiesAffectedCount int
	MilestonesAffectedCount int
	CriticalPath            []string
	Results                 []ActivityResult
}

func Simulate(nodes []Node, links []Link, overrides []Override) (*Simulation, error) {
	if len(nodes) == 0 {
		return nil, ErrEmptyGraph
	}

	idxByID := make(map[string]int, len(nodes))
	epoch := nodes[0].BaseStart
	for i, n := range nodes {
		idxByID[n.ID] = i
		if n.BaseStart.Before(epoch) {
			epoch = n.BaseStart
		}
	}

	overrideByCode := make(map[string]Override, len(overrides))
	for _, ov := range overrides {
		overrideByCode[ov.ActivityCode] = ov
	}

	type edge struct {
		from    int
		to      int
		typ     string
		lagDays int
	}

	preds := make([][]edge, len(nodes))
	succs := make([][]edge, len(nodes))
	inDegree := make([]int, len(nodes))

	for _, l := range links {
		u, okU := idxByID[l.PredecessorID]
		v, okV := idxByID[l.SuccessorID]
		if !okU || !okV || u == v {
			continue
		}
		typ := l.Type
		if typ == "" {
			typ = "FS"
		}
		e := edge{from: u, to: v, typ: typ, lagDays: l.LagDays}
		succs[u] = append(succs[u], e)
		preds[v] = append(preds[v], e)
		inDegree[v]++
	}

	queue := make([]int, 0, len(nodes))
	for i, deg := range inDegree {
		if deg == 0 {
			queue = append(queue, i)
		}
	}

	topo := make([]int, 0, len(nodes))
	for len(queue) > 0 {
		u := queue[0]
		queue = queue[1:]
		topo = append(topo, u)
		for _, e := range succs[u] {
			inDegree[e.to]--
			if inDegree[e.to] == 0 {
				queue = append(queue, e.to)
			}
		}
	}

	if len(topo) != len(nodes) {
		return nil, ErrCycleDetected
	}

	baseStart := make([]int, len(nodes))
	baseFinish := make([]int, len(nodes))
	baseDur := make([]int, len(nodes))
	dur := make([]int, len(nodes))
	selected := make([]bool, len(nodes))

	baseProjFinish := 0
	for i, n := range nodes {
		bs := daysBetween(epoch, n.BaseStart)
		bf := daysBetween(epoch, n.BaseFinish)
		if bf < bs {
			bf = bs
		}
		d := n.DurationDays
		if d <= 0 && !n.IsMilestone {
			d = bf - bs
		}
		if n.IsMilestone {
			d = 0
		}

		baseStart[i] = bs
		baseFinish[i] = bf
		baseDur[i] = d
		if bf > baseProjFinish {
			baseProjFinish = bf
		}

		if ov, ok := overrideByCode[n.Code]; ok {
			selected[i] = true
			nd := d + ov.DurationDeltaDays
			if nd < 0 {
				nd = 0
			}
			dur[i] = nd
		} else {
			dur[i] = d
		}
	}

	es := make([]int, len(nodes))
	ef := make([]int, len(nodes))
	projFinish := 0

	for _, u := range topo {
		ov, hasOv := overrideByCode[nodes[u].Code]
		start := baseStart[u]
		if hasOv {
			start += ov.StartShiftDays
		}

		if len(preds[u]) > 0 {
			predStart := 0
			hasPredStart := false
			for _, e := range preds[u] {
				var cand int
				switch e.typ {
				case "SS":
					cand = es[e.from] + e.lagDays
				case "FF":
					cand = ef[e.from] + e.lagDays - dur[u]
				case "SF":
					cand = es[e.from] + e.lagDays - dur[u]
				default:
					cand = ef[e.from] + e.lagDays
				}
				if !hasPredStart || cand > predStart {
					predStart = cand
					hasPredStart = true
				}
			}
			if hasOv && ov.StartShiftDays != 0 {
				if start > predStart {
					predStart = start
				}
			}
			if predStart < baseStart[u] && !hasOv {
				predStart = baseStart[u]
			}
			start = predStart
		}

		es[u] = start
		ef[u] = start + dur[u]
		if ef[u] > projFinish {
			projFinish = ef[u]
		}
	}

	ls := make([]int, len(nodes))
	lf := make([]int, len(nodes))
	for i := range nodes {
		lf[i] = projFinish
		ls[i] = projFinish - dur[i]
	}

	for idx := len(topo) - 1; idx >= 0; idx-- {
		u := topo[idx]
		if len(succs[u]) == 0 {
			lf[u] = projFinish
			ls[u] = lf[u] - dur[u]
			continue
		}

		minLF := projFinish
		first := true
		for _, e := range succs[u] {
			var candLF int
			switch e.typ {
			case "SS":
				candLF = ls[e.to] - e.lagDays + dur[u]
			case "FF":
				candLF = lf[e.to] - e.lagDays
			case "SF":
				candLF = lf[e.to] - e.lagDays + dur[u]
			default:
				candLF = ls[e.to] - e.lagDays
			}
			if first || candLF < minLF {
				minLF = candLF
				first = false
			}
		}
		lf[u] = minLF
		ls[u] = minLF - dur[u]
	}

	results := make([]ActivityResult, len(nodes))
	criticalPath := make([]string, 0)
	affectedCount := 0
	milestonesAffected := 0
	maxDelayInput := 0

	for _, u := range topo {
		totalFloat := ls[u] - es[u]
		freeFloat := totalFloat
		if len(succs[u]) > 0 {
			first := true
			for _, e := range succs[u] {
				var slack int
				switch e.typ {
				case "SS":
					slack = es[e.to] - es[u] - e.lagDays
				case "FF":
					slack = ef[e.to] - ef[u] - e.lagDays
				case "SF":
					slack = ef[e.to] - es[u] - e.lagDays
				default:
					slack = es[e.to] - ef[u] - e.lagDays
				}
				if first || slack < freeFloat {
					freeFloat = slack
					first = false
				}
			}
		}

		finishVar := ef[u] - baseFinish[u]
		startVar := es[u] - baseStart[u]
		status := "unaffected"
		if selected[u] {
			status = "selected"
			if ov := overrideByCode[nodes[u].Code]; ov.DurationDeltaDays+ov.StartShiftDays > maxDelayInput {
				maxDelayInput = ov.DurationDeltaDays + ov.StartShiftDays
			}
		} else if finishVar != 0 || startVar != 0 {
			status = "moved"
		}

		if status != "unaffected" {
			affectedCount++
			if nodes[u].IsMilestone {
				milestonesAffected++
			}
		}

		isCritical := totalFloat <= 0
		if isCritical {
			criticalPath = append(criticalPath, nodes[u].Code)
		}

		results[u] = ActivityResult{
			ID:                 nodes[u].ID,
			ActivityCode:       nodes[u].Code,
			ActivityName:       nodes[u].Name,
			IsMilestone:        nodes[u].IsMilestone,
			ImpactStatus:       status,
			BaseStart:          epoch.AddDate(0, 0, baseStart[u]),
			BaseFinish:         epoch.AddDate(0, 0, baseFinish[u]),
			ScenarioStart:      epoch.AddDate(0, 0, es[u]),
			ScenarioFinish:     epoch.AddDate(0, 0, ef[u]),
			FinishVarianceDays: finishVar,
			TotalFloatDays:     totalFloat,
			FreeFloatDays:      freeFloat,
			IsCritical:         isCritical,
		}
	}

	sort.SliceStable(results, func(i, j int) bool {
		if results[i].FinishVarianceDays != results[j].FinishVarianceDays {
			return results[i].FinishVarianceDays > results[j].FinishVarianceDays
		}
		return results[i].ActivityCode < results[j].ActivityCode
	})

	completionVar := projFinish - baseProjFinish
	floatAbsorbed := maxDelayInput - completionVar
	if floatAbsorbed < 0 {
		floatAbsorbed = 0
	}

	return &Simulation{
		BaseCompletionDate:      epoch.AddDate(0, 0, baseProjFinish),
		ScenarioCompletionDate:  epoch.AddDate(0, 0, projFinish),
		CompletionVarianceDays:  completionVar,
		FloatAbsorbedDays:       floatAbsorbed,
		ActivitiesAffectedCount: affectedCount,
		MilestonesAffectedCount: milestonesAffected,
		CriticalPath:            criticalPath,
		Results:                 results,
	}, nil
}

func daysBetween(a, b time.Time) int {
	aUTC := time.Date(a.Year(), a.Month(), a.Day(), 0, 0, 0, 0, time.UTC)
	bUTC := time.Date(b.Year(), b.Month(), b.Day(), 0, 0, 0, 0, time.UTC)
	return int(bUTC.Sub(aUTC) / (24 * time.Hour))
}
