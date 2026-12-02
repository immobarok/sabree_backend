package cpm

import (
	"errors"
	"testing"
	"time"
)

func date(y int, m time.Month, d int) time.Time {
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func TestSimulateFloatAbsorptionAndSlip(t *testing.T) {
	nodes := []Node{
		{ID: "1", Code: "A100", Name: "Enabling", BaseStart: date(2026, 1, 1), BaseFinish: date(2026, 1, 11), DurationDays: 10},
		{ID: "2", Code: "A200", Name: "Drainage", BaseStart: date(2026, 1, 1), BaseFinish: date(2026, 1, 6), DurationDays: 5},
		{ID: "3", Code: "A300", Name: "Paving", BaseStart: date(2026, 1, 11), BaseFinish: date(2026, 1, 21), DurationDays: 10},
		{ID: "4", Code: "M100", Name: "Handover", IsMilestone: true, BaseStart: date(2026, 1, 21), BaseFinish: date(2026, 1, 21), DurationDays: 0},
	}

	links := []Link{
		{PredecessorID: "1", SuccessorID: "3", Type: "FS"},
		{PredecessorID: "2", SuccessorID: "3", Type: "FS"},
		{PredecessorID: "3", SuccessorID: "4", Type: "FS"},
	}

	t.Run("delay within float does not slip completion", func(t *testing.T) {
		sim, err := Simulate(nodes, links, []Override{
			{ActivityCode: "A200", DurationDeltaDays: 4},
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if sim.CompletionVarianceDays != 0 {
			t.Fatalf("expected 0 variance, got %d", sim.CompletionVarianceDays)
		}
		if sim.FloatAbsorbedDays != 4 {
			t.Fatalf("expected 4 float absorbed, got %d", sim.FloatAbsorbedDays)
		}
		if sim.MilestonesAffectedCount != 0 {
			t.Fatalf("expected 0 milestones affected, got %d", sim.MilestonesAffectedCount)
		}
	})

	t.Run("delay exceeding float slips completion and milestone", func(t *testing.T) {
		sim, err := Simulate(nodes, links, []Override{
			{ActivityCode: "A200", DurationDeltaDays: 8},
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if sim.CompletionVarianceDays != 3 {
			t.Fatalf("expected 3 days slip, got %d", sim.CompletionVarianceDays)
		}
		if sim.FloatAbsorbedDays != 5 {
			t.Fatalf("expected 5 float absorbed, got %d", sim.FloatAbsorbedDays)
		}
		if sim.MilestonesAffectedCount != 1 {
			t.Fatalf("expected 1 milestone affected, got %d", sim.MilestonesAffectedCount)
		}
	})
}

func TestSimulateCycleDetection(t *testing.T) {
	nodes := []Node{
		{ID: "1", Code: "A1", Name: "One", BaseStart: date(2026, 1, 1), BaseFinish: date(2026, 1, 5), DurationDays: 4},
		{ID: "2", Code: "A2", Name: "Two", BaseStart: date(2026, 1, 5), BaseFinish: date(2026, 1, 10), DurationDays: 5},
	}
	links := []Link{
		{PredecessorID: "1", SuccessorID: "2", Type: "FS"},
		{PredecessorID: "2", SuccessorID: "1", Type: "FS"},
	}

	_, err := Simulate(nodes, links, nil)
	if !errors.Is(err, ErrCycleDetected) {
		t.Fatalf("expected ErrCycleDetected, got %v", err)
	}
}
