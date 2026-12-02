package parser

import "testing"

func TestParseMSProjectXML(t *testing.T) {
	sample := `<?xml version="1.0" encoding="UTF-8"?>
<Project>
  <StartDate>2026-01-05T08:00:00</StartDate>
  <FinishDate>2026-01-25T17:00:00</FinishDate>
  <StatusDate>2026-01-10T08:00:00</StatusDate>
  <Tasks>
    <Task>
      <UID>0</UID>
      <Name>Project Root</Name>
      <Summary>1</Summary>
    </Task>
    <Task>
      <UID>1</UID>
      <WBS>1</WBS>
      <OutlineLevel>1</OutlineLevel>
      <Name>Enabling Works</Name>
      <Summary>1</Summary>
      <Start>2026-01-05T08:00:00</Start>
      <Finish>2026-01-25T17:00:00</Finish>
      <PercentComplete>50</PercentComplete>
    </Task>
    <Task>
      <UID>2</UID>
      <WBS>1.1</WBS>
      <OutlineLevel>2</OutlineLevel>
      <Name>Site Clearance</Name>
      <Summary>0</Summary>
      <Milestone>0</Milestone>
      <Start>2026-01-05T08:00:00</Start>
      <Finish>2026-01-15T17:00:00</Finish>
      <Duration>PT80H0M0S</Duration>
      <RemainingDuration>PT0H0M0S</RemainingDuration>
      <PercentComplete>100</PercentComplete>
      <TotalSlack>0</TotalSlack>
      <Critical>1</Critical>
    </Task>
    <Task>
      <UID>3</UID>
      <WBS>1.2</WBS>
      <OutlineLevel>2</OutlineLevel>
      <Name>Drainage Installation</Name>
      <Summary>0</Summary>
      <Milestone>0</Milestone>
      <Start>2026-01-16T08:00:00</Start>
      <Finish>2026-01-25T17:00:00</Finish>
      <Duration>PT64H0M0S</Duration>
      <RemainingDuration>PT40H0M0S</RemainingDuration>
      <PercentComplete>37.5</PercentComplete>
      <TotalSlack>9600</TotalSlack>
      <Critical>0</Critical>
      <PredecessorLink>
        <PredecessorUID>2</PredecessorUID>
        <Type>1</Type>
        <LinkLag>4800</LinkLag>
      </PredecessorLink>
    </Task>
  </Tasks>
</Project>`

	parsed, err := ParseMSProjectXML([]byte(sample))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if parsed.DataDate != "2026-01-10" {
		t.Fatalf("expected data date 2026-01-10, got %s", parsed.DataDate)
	}
	if len(parsed.WBSGroups) != 1 {
		t.Fatalf("expected 1 wbs group, got %d", len(parsed.WBSGroups))
	}
	if len(parsed.Activities) != 2 {
		t.Fatalf("expected 2 activities, got %d", len(parsed.Activities))
	}
	if parsed.Activities[0].OriginalDurationDays != 10 {
		t.Fatalf("expected 10 days duration, got %d", parsed.Activities[0].OriginalDurationDays)
	}
	if parsed.Activities[1].TotalFloatDays != 2 {
		t.Fatalf("expected 2 days total float, got %d", parsed.Activities[1].TotalFloatDays)
	}
	if len(parsed.Relationships) != 1 || parsed.Relationships[0].LinkType != "FS" || parsed.Relationships[0].LagDays != 1 {
		t.Fatalf("unexpected relationships: %+v", parsed.Relationships)
	}
}
