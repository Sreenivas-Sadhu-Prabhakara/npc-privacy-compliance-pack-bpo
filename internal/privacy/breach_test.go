package privacy

import (
	"strings"
	"testing"
	"time"
)

// newIncident is a plausible entry for a small BPO: a laptop with a client's
// records on it, taken from a car.
func newIncident() Incident {
	return Incident{
		Title:       "Agent laptop taken from a car",
		Description: "A team leader's laptop was taken from a locked car overnight. It held an export of the client's customer list.",
		Discovered:  MustParseStamp("2026-03-02T08:00:00+08:00"),
		Systems:     "Local export on the laptop",
		Subjects:    40,
		Sensitive:   Yes,
		Acquired:    Yes,
		SeriousHarm: Yes,
		Harm:        "The export carries names, contact numbers and account numbers, enough to run a convincing support-desk impersonation.",
		Measures:    "Remote wipe issued, client informed, laptop encryption audited across the floor.",
	}
}

func TestAppendAssignsReferenceAndRecordTime(t *testing.T) {
	register := New()
	before := Now()
	saved, err := register.Append(newIncident())
	if err != nil {
		t.Fatalf("append: %v", err)
	}
	if want := "PDB-" + saved.RecordedAt.String()[:4] + "-001"; saved.Ref != want {
		t.Fatalf("reference is %q, want %q", saved.Ref, want)
	}
	if saved.RecordedAt.Before(before) {
		t.Fatalf("RecordedAt %s is before the call started at %s", saved.RecordedAt, before)
	}
	if len(register.Incidents) != 1 {
		t.Fatalf("the register holds %d entries, want 1", len(register.Incidents))
	}
}

// The register must not let an entry claim it was written at a time of the
// caller's choosing: a record of when something was written is worth nothing
// if the thing recorded picks the time.
func TestAppendIgnoresCallerSuppliedRecordTimeAndReference(t *testing.T) {
	register := New()
	incident := newIncident()
	incident.RecordedAt = MustParseStamp("2019-01-01T00:00:00+08:00")
	incident.Ref = "PDB-1999-999"

	saved, err := register.Append(incident)
	if err != nil {
		t.Fatalf("append: %v", err)
	}
	if saved.RecordedAt.Equal(MustParseStamp("2019-01-01T00:00:00+08:00")) {
		t.Fatal("the entry kept the back-dated RecordedAt the caller supplied")
	}
	if saved.Ref == "PDB-1999-999" {
		t.Fatal("the entry kept the reference the caller supplied")
	}
	if saved.RecordedAt.Year() != Now().Year() {
		t.Fatalf("RecordedAt year is %d, want this year", saved.RecordedAt.Year())
	}
}

func TestAppendRefusesFutureDiscovery(t *testing.T) {
	register := New()
	incident := newIncident()
	incident.Discovered = Now().Add(2 * time.Hour)
	if _, err := register.Append(incident); err == nil {
		t.Fatal("an entry recording knowledge in the future was accepted")
	}
}

func TestReferencesRunSequentiallyAndDrillsAreNumberedApart(t *testing.T) {
	register := New()
	first, _ := register.Append(newIncident())
	second, _ := register.Append(newIncident())
	drill := newIncident()
	drill.Drill = true
	exercise, _ := register.Append(drill)

	year := Now().Year()
	if want := refFor("PDB", year, 1); first.Ref != want {
		t.Fatalf("first reference %q, want %q", first.Ref, want)
	}
	if want := refFor("PDB", year, 2); second.Ref != want {
		t.Fatalf("second reference %q, want %q", second.Ref, want)
	}
	if want := refFor("DRILL", year, 1); exercise.Ref != want {
		t.Fatalf("drill reference %q, want %q", exercise.Ref, want)
	}
}

func refFor(prefix string, year, n int) string {
	return prefix + "-" + itoa(year) + "-" + pad3(n)
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	digits := ""
	for n > 0 {
		digits = string(rune('0'+n%10)) + digits
		n /= 10
	}
	return digits
}

func pad3(n int) string {
	s := itoa(n)
	for len(s) < 3 {
		s = "0" + s
	}
	return s
}

// The 72 hours is the whole point of the runbook, so the boundary is tested on
// both sides of it.
func TestSeventyTwoHourDeadline(t *testing.T) {
	register := New()
	saved, err := register.Append(newIncident())
	if err != nil {
		t.Fatalf("append: %v", err)
	}
	// Append stamps RecordedAt with the real clock, so read the entry back and
	// assess it against a fixed moment.
	saved.Discovered = MustParseStamp("2026-03-02T08:00:00+08:00")

	cases := []struct {
		asOf    string
		overdue bool
		want    string
	}{
		{"2026-03-02T08:00:00+08:00", false, "72 h left"},
		{"2026-03-04T08:00:00+08:00", false, "24 h left"},
		{"2026-03-05T06:59:00+08:00", false, "1 h 1 min left"},
		{"2026-03-06T08:00:00+08:00", true, "24 h past"},
	}
	for _, c := range cases {
		assessment := register.Assess(saved, MustParseStamp(c.asOf))
		if want := MustParseStamp("2026-03-05T08:00:00+08:00"); !assessment.Deadline.Equal(want) {
			t.Fatalf("deadline is %s, want %s", assessment.Deadline, want)
		}
		if assessment.Overdue != c.overdue {
			t.Fatalf("as of %s overdue is %v, want %v", c.asOf, assessment.Overdue, c.overdue)
		}
		if !strings.Contains(assessment.RemainingText, c.want) {
			t.Fatalf("as of %s remaining reads %q, want it to mention %q", c.asOf, assessment.RemainingText, c.want)
		}
	}
}

// The expiry moment itself: 72 hours after knowledge is not yet past.
func TestDeadlineMomentIsNotYetOverdue(t *testing.T) {
	register := New()
	incident := newIncident()
	incident.Discovered = MustParseStamp("2026-03-02T08:00:00+08:00")
	assessment := register.Assess(incident, MustParseStamp("2026-03-05T08:00:00+08:00"))
	if assessment.Overdue {
		t.Fatal("the deadline moment itself was reported as overdue")
	}
	assessment = register.Assess(incident, MustParseStamp("2026-03-05T08:00:01+08:00"))
	if !assessment.Overdue {
		t.Fatal("a second past the deadline was not reported as overdue")
	}
}

func TestThreeConditionTest(t *testing.T) {
	cases := []struct {
		sensitive, acquired, harm Answer
		want                      string
	}{
		{Yes, Yes, Yes, "required"},
		{No, Yes, Yes, "not-required"},
		{Yes, No, Yes, "not-required"},
		{Yes, Yes, No, "not-required"},
		{Unknown, Yes, Yes, "assume-required"},
		{Yes, Unknown, Unknown, "assume-required"},
		{Unknown, Unknown, Unknown, "assume-required"},
		// A definite no settles it even where the rest is unknown.
		{Unknown, No, Unknown, "not-required"},
	}
	for _, c := range cases {
		got, headline := notifiable(c.sensitive, c.acquired, c.harm)
		if got != c.want {
			t.Fatalf("(%s, %s, %s) gave %q, want %q", c.sensitive, c.acquired, c.harm, got, c.want)
		}
		if headline == "" {
			t.Fatalf("(%s, %s, %s) gave no headline", c.sensitive, c.acquired, c.harm)
		}
	}
}

// An entry with nothing decided yet still has the clock running against it.
func TestUnknownConditionsStillRunTheClock(t *testing.T) {
	register := New()
	incident := newIncident()
	incident.Sensitive, incident.Acquired, incident.SeriousHarm = Unknown, Unknown, Unknown
	assessment := register.Assess(incident, MustParseStamp("2026-03-06T08:00:00+08:00"))
	if assessment.Verdict != "assume-required" {
		t.Fatalf("verdict is %q, want assume-required", assessment.Verdict)
	}
	if !assessment.Overdue {
		t.Fatal("an undecided entry four days old is not overdue, so the clock stopped on unknown")
	}
}

// An entry where a condition is answered no is not overdue, because nothing is
// owed — but it still belongs in the register and the annual report.
func TestNotRequiredIsNeverOverdue(t *testing.T) {
	register := New()
	incident := newIncident()
	incident.SeriousHarm = No
	assessment := register.Assess(incident, MustParseStamp("2027-01-01T00:00:00+08:00"))
	if assessment.Overdue {
		t.Fatal("an entry that needs no notification was reported overdue")
	}
	if assessment.Steps[2].Due.String() != "" {
		t.Fatal("a notification deadline was still shown for an entry needing no notification")
	}
}

func TestNoDelayAtOneHundredSubjects(t *testing.T) {
	register := New()
	incident := newIncident()
	incident.Sensitive, incident.SeriousHarm = Unknown, Unknown
	incident.Subjects = 99
	if register.Assess(incident, Now()).NoDelay {
		t.Fatal("99 affected data subjects triggered the no-delay rule")
	}
	incident.Subjects = 100
	assessment := register.Assess(incident, Now())
	if !assessment.NoDelay {
		t.Fatal("100 affected data subjects did not trigger the no-delay rule")
	}
	if !strings.Contains(assessment.NoDelayWhy, "16-03") {
		t.Fatalf("the no-delay reason does not name the circular: %q", assessment.NoDelayWhy)
	}
}

func TestEventsOnlyAppendAndCannotBeFutureDated(t *testing.T) {
	register := New()
	saved, err := register.Append(newIncident())
	if err != nil {
		t.Fatalf("append: %v", err)
	}

	if _, err := register.AppendEvent(saved.Ref, Event{Kind: EventContained, At: Now().Add(time.Hour)}); err == nil {
		t.Fatal("an event in the future was accepted")
	}
	if _, err := register.AppendEvent(saved.Ref, Event{Kind: EventContained, At: MustParseStamp("2026-03-01T08:00:00+08:00")}); err == nil {
		t.Fatal("an event before the breach was discovered was accepted")
	}
	line, err := register.AppendEvent(saved.Ref, Event{Kind: EventNotifiedNPC, Note: "Filed through the Commission's online system", By: "DPO"})
	if err != nil {
		t.Fatalf("append event: %v", err)
	}
	if line.RecordedAt.Zero() {
		t.Fatal("the event has no recorded time")
	}

	entry, _ := register.Incident(saved.Ref)
	if len(entry.Events) != 1 {
		t.Fatalf("the entry has %d events, want 1", len(entry.Events))
	}
	if _, err := register.AppendEvent("PDB-1999-001", Event{Kind: EventNote, Note: "x"}); err == nil {
		t.Fatal("an event was accepted against an entry that does not exist")
	}
}

func TestNotificationEventsClearTheOverdueState(t *testing.T) {
	register := New()
	saved, _ := register.Append(newIncident())
	saved.Discovered = MustParseStamp("2026-03-02T08:00:00+08:00")
	late := MustParseStamp("2026-03-06T08:00:00+08:00")

	if !register.Assess(saved, late).Overdue {
		t.Fatal("an un-notified entry four days old is not overdue")
	}

	saved.Events = []Event{
		{RecordedAt: Now(), At: MustParseStamp("2026-03-03T10:00:00+08:00"), Kind: EventNotifiedNPC},
	}
	if !register.Assess(saved, late).Overdue {
		t.Fatal("notifying the Commission alone cleared the deadline; the data subjects must be notified too")
	}

	saved.Events = append(saved.Events, Event{RecordedAt: Now(), At: MustParseStamp("2026-03-03T16:00:00+08:00"), Kind: EventNotifiedSubject})
	assessment := register.Assess(saved, late)
	if assessment.Overdue {
		t.Fatal("both notifications recorded and the entry is still overdue")
	}
	if want := MustParseStamp("2026-03-08T10:00:00+08:00"); !assessment.FullReportDue.Equal(want) {
		t.Fatalf("the full report is due %s, want %s (five days from the notification)", assessment.FullReportDue, want)
	}
}

// Correcting an entry leaves the original in place. That is the whole claim the
// register makes about itself.
func TestCorrectionAppendsAndLeavesTheOriginal(t *testing.T) {
	register := New()
	original, _ := register.Append(newIncident())

	correction := newIncident()
	correction.Title = "Agent laptop taken from a car — corrected subject count"
	correction.Subjects = 410
	correction.Corrects = original.Ref
	fixed, err := register.Append(correction)
	if err != nil {
		t.Fatalf("append correction: %v", err)
	}
	if len(register.Incidents) != 2 {
		t.Fatalf("the register holds %d entries after a correction, want 2", len(register.Incidents))
	}
	still, ok := register.Incident(original.Ref)
	if !ok || still.Subjects != 40 {
		t.Fatal("the original entry was changed or removed by the correction")
	}
	if got := register.correctedBy(original.Ref); got != fixed.Ref {
		t.Fatalf("the original points at %q as its correction, want %q", got, fixed.Ref)
	}
	if register.Assess(still, Now()).CorrectedBy != fixed.Ref {
		t.Fatal("the assessment of the original does not name the correcting entry")
	}

	// A second correction of the same entry is refused, so the chain stays
	// readable.
	again := newIncident()
	again.Corrects = original.Ref
	if _, err := register.Append(again); err == nil {
		t.Fatal("a second correction of the same entry was accepted")
	}
	// And a correction of something that is not there.
	missing := newIncident()
	missing.Corrects = "PDB-1999-001"
	if _, err := register.Append(missing); err == nil {
		t.Fatal("a correction of an entry that does not exist was accepted")
	}
	// A drill cannot correct a real entry.
	crossed := newIncident()
	crossed.Drill = true
	crossed.Corrects = original.Ref
	if _, err := register.Append(crossed); err == nil {
		t.Fatal("a drill was allowed to correct a real entry")
	}
}

// A late entry is a fact about the register, and the register must say so
// rather than quietly letting the entry look contemporaneous.
func TestRecordLagIsReported(t *testing.T) {
	register := New()
	incident := newIncident()
	incident.Discovered = Now().Add(-30 * time.Hour)
	saved, err := register.Append(incident)
	if err != nil {
		t.Fatalf("append: %v", err)
	}
	assessment := register.Assess(saved, Now())
	if !strings.Contains(assessment.RecordLagText, "after the stated time of discovery") {
		t.Fatalf("the lag is not reported: %q", assessment.RecordLagText)
	}
	if !strings.Contains(assessment.RecordLagText, "30 h") {
		t.Fatalf("the lag reads %q, want it to say about 30 hours", assessment.RecordLagText)
	}
}

func TestAssessmentListsWhatTheNotificationStillNeeds(t *testing.T) {
	register := New()
	bare := Incident{Title: "Something happened", Sensitive: Unknown, Acquired: Unknown, SeriousHarm: Unknown}
	saved, err := register.Append(bare)
	if err != nil {
		t.Fatalf("append: %v", err)
	}
	gaps := strings.Join(register.Assess(saved, Now()).Gaps, " | ")
	for _, want := range []string{"No time of discovery", "nature of the breach", "measures taken", "Data Protection Officer"} {
		if !strings.Contains(gaps, want) {
			t.Fatalf("the gaps do not mention %q: %s", want, gaps)
		}
	}
}

func TestAnnualReportCountsAndExcludesDrills(t *testing.T) {
	register := New()
	for _, c := range []struct {
		harm  Answer
		drill bool
	}{
		{Yes, false}, {Yes, false}, {No, false}, {Unknown, false}, {Yes, true},
	} {
		incident := newIncident()
		incident.SeriousHarm = c.harm
		incident.Drill = c.drill
		incident.Discovered = Now().Add(-time.Hour)
		if _, err := register.Append(incident); err != nil {
			t.Fatalf("append: %v", err)
		}
	}
	report := register.Annual(Now().Year(), Now())
	if report.Total != 4 {
		t.Fatalf("the report counts %d entries, want 4 (the drill excluded)", report.Total)
	}
	if report.Drills != 1 {
		t.Fatalf("the report counts %d drills, want 1", report.Drills)
	}
	if report.Notifiable != 2 || report.NotRequired != 1 || report.Undecided != 1 {
		t.Fatalf("report split is notifiable=%d notRequired=%d undecided=%d, want 2/1/1",
			report.Notifiable, report.NotRequired, report.Undecided)
	}
	if other := register.Annual(Now().Year()-5, Now()); other.Total != 0 {
		t.Fatalf("a year with nothing in it reports %d entries", other.Total)
	}
}

func TestOpenListsOnlyWhatIsStillOwed(t *testing.T) {
	register := New()
	owed, _ := register.Append(newIncident())
	settled := newIncident()
	settled.SeriousHarm = No
	if _, err := register.Append(settled); err != nil {
		t.Fatalf("append: %v", err)
	}

	open := register.Open(Now())
	if len(open) != 1 || open[0].Incident.Ref != owed.Ref {
		t.Fatalf("Open returned %d entries, want only %s", len(open), owed.Ref)
	}
}

func TestParseAnswerAndEventKind(t *testing.T) {
	for raw, want := range map[string]Answer{"Yes": Yes, "no": No, "": Unknown, "unknown": Unknown, "TRUE": Yes} {
		got, err := ParseAnswer(raw)
		if err != nil || got != want {
			t.Fatalf("ParseAnswer(%q) = %q, %v; want %q", raw, got, err, want)
		}
	}
	if _, err := ParseAnswer("maybe"); err == nil {
		t.Fatal("ParseAnswer accepted \"maybe\"")
	}
	if _, err := ParseEventKind("notified-npc"); err != nil {
		t.Fatalf("ParseEventKind: %v", err)
	}
	if _, err := ParseEventKind("filed-taxes"); err == nil {
		t.Fatal("ParseEventKind accepted something it does not record")
	}
}

// NPC Advisory No. 2026-02 (11 May 2026): the full report is due five days
// from discovery. An incident discovered the second before keeps the tool's
// earlier reading, five days from the notification, so old entries do not move.
func TestFullReportClockFollowsAdvisory2026_02(t *testing.T) {
	register := New()
	saved, _ := register.Append(newIncident())
	notified := func(discovered, npc string) Assessment {
		saved.Discovered = MustParseStamp(discovered)
		saved.Events = []Event{{RecordedAt: Now(), At: MustParseStamp(npc), Kind: EventNotifiedNPC}}
		return register.Assess(saved, MustParseStamp(npc))
	}

	before := notified("2026-05-10T23:59:59+08:00", "2026-05-12T09:00:00+08:00")
	if want := MustParseStamp("2026-05-17T09:00:00+08:00"); !before.FullReportDue.Equal(want) {
		t.Errorf("last second before the advisory: due %s, want %s", before.FullReportDue, want)
	}
	from := notified("2026-05-11T00:00:00+08:00", "2026-05-12T09:00:00+08:00")
	if want := MustParseStamp("2026-05-16T00:00:00+08:00"); !from.FullReportDue.Equal(want) {
		t.Errorf("first second of the advisory: due %s, want %s", from.FullReportDue, want)
	}
	if !strings.Contains(from.FullReportFrom, "discovery") || !strings.Contains(from.FullReportFrom, "in writing") {
		t.Errorf("the basis does not say discovery and written answer: %q", from.FullReportFrom)
	}
	for _, step := range from.Steps {
		if step.Key == "notify-npc" && !strings.Contains(step.Text, "Data Breach Notification Management System") {
			t.Errorf("the notify step does not name the DBNMS: %q", step.Text)
		}
	}
	// 2026-05-10T16:00Z is 2026-05-11 00:00 in Manila: the switch is read in Philippine time.
	utc := notified("2026-05-10T16:00:00Z", "2026-05-12T09:00:00+08:00")
	if !strings.Contains(utc.FullReportFrom, "discovery") {
		t.Errorf("a UTC stamp at Manila midnight was not under the advisory: %q", utc.FullReportFrom)
	}
}

// A full report sent on the sixth day after discovery was on time under the
// tool's earlier reading (five days from the notification) and is late under
// Advisory 2026-02. The step must say so, not just show a tick; an unsent one
// past its date is overdue even when both 72-hour notices went out on time.
func TestFullReportStepSaysLateOrOverdue(t *testing.T) {
	register := New()
	saved, _ := register.Append(newIncident())
	saved.Discovered = MustParseStamp("2026-12-20T14:00:00+08:00")
	sent := []Event{
		{RecordedAt: Now(), At: MustParseStamp("2026-12-22T09:00:00+08:00"), Kind: EventNotifiedNPC},
		{RecordedAt: Now(), At: MustParseStamp("2026-12-22T09:30:00+08:00"), Kind: EventNotifiedSubject},
	}
	step := func(a Assessment) Step {
		for _, s := range a.Steps {
			if s.Key == "full-report" {
				return s
			}
		}
		t.Fatal("no full-report step")
		return Step{}
	}
	saved.Events = sent
	if s := step(register.Assess(saved, MustParseStamp("2026-12-25T14:00:00+08:00"))); s.Overdue {
		t.Errorf("overdue at the due moment itself: %+v", s)
	}
	if s := step(register.Assess(saved, MustParseStamp("2026-12-25T14:00:01+08:00"))); !s.Overdue {
		t.Errorf("not overdue a second past the due date: %+v", s)
	}
	saved.Events = append(sent, Event{RecordedAt: Now(), At: MustParseStamp("2026-12-26T10:00:00+08:00"), Kind: EventFullReport})
	if s := step(register.Assess(saved, MustParseStamp("2026-12-29T09:00:00+08:00"))); !s.Done || !s.Late || s.Overdue {
		t.Errorf("full report sent on day six: %+v", s)
	}
	saved.Events = append(sent, Event{RecordedAt: Now(), At: MustParseStamp("2026-12-25T13:59:00+08:00"), Kind: EventFullReport})
	if s := step(register.Assess(saved, MustParseStamp("2026-12-29T09:00:00+08:00"))); s.Late {
		t.Errorf("full report sent in time marked late: %+v", s)
	}
}
