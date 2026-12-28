package privacy

import (
	"bytes"
	"strings"
	"testing"
)

func filledPack(t *testing.T) *Register {
	t.Helper()
	register := New()
	register.Org = Org{
		Name: "Example Support Services Inc.", Address: "Unit 5, Cebu City",
		Headcount: 48, SensitiveSubjects: 120, Email: "admin@example.test",
	}
	register.DPO = DPO{
		Name: "A. Reyes", Position: "Operations Manager", Email: "dpo@example.test",
		Phone: "+63 32 000 0000", Designated: MustParseStamp("2026-01-15"),
		Instrument: "Board resolution 2026-02, in the corporate book",
		Published:  "On the website's privacy notice",
		COPs:       []string{"B. Cruz, Davao site"},
	}
	register.Settings.AnnualReportDue = "31 March, per the Commission's notice — check"
	if _, err := register.PutActivity(payroll()); err != nil {
		t.Fatalf("put: %v", err)
	}
	support := Activity{
		Name: "Client customer support", Purpose: "Handling calls for a client.",
		Role: RoleProcessor, Client: "Northwind Retail",
		Subjects:     []string{"The client's customers"},
		Categories:   []Category{{Label: "Name"}, {Label: "Account number"}},
		Basis:        Sec12Contract,
		Recipients:   "The client",
		Offshore:     true,
		OffshoreNote: "The client's CRM is hosted in Singapore, under the services agreement.",
		Retention:    "We hold nothing; the records live in the client's system.",
		Security:     "No local storage, clear-desk floor, no removable media.",
	}
	if _, err := register.PutActivity(support); err != nil {
		t.Fatalf("put: %v", err)
	}
	return register
}

func TestManualIsBuiltFromTheRecords(t *testing.T) {
	register := filledPack(t)
	manual := register.Manual(MustParseStamp("2026-04-01"))

	for _, want := range []string{
		"Example Support Services Inc.",
		"A. Reyes",
		"Employee records and payroll",
		"Client customer support",
		"Northwind Retail",
		"RA 10173, s. 13(b)",
		"RA 10173, s. 12(b)",
		"NPC Advisory No. 2017-01",
		"NPC Circular No. 2023-06",
		"NPC Circular 16-03",
		"Rule IX, section 38",
		"B. Cruz, Davao site",
		"Singapore",
		"not legal advice",
	} {
		if !strings.Contains(manual, want) {
			t.Fatalf("the manual does not mention %q", want)
		}
	}
	if !strings.Contains(manual, "72 hours of") {
		t.Fatal("the manual does not state the 72-hour notification window")
	}
	if strings.Contains(manual, "compliant") && !strings.Contains(manual, "does not make this organisation compliant") {
		t.Fatal("the manual claims compliance")
	}
}

// Where the pack has no fact, the generator writes a visible hole rather than
// a plausible invention. That is the whole discipline of this tool.
func TestManualMarksWhatIsMissingRatherThanInventingIt(t *testing.T) {
	register := New()
	manual := register.Manual(MustParseStamp("2026-04-01"))

	if !strings.Contains(manual, "[TO FILL IN:") {
		t.Fatal("an empty pack produced a manual with no fill-in markers")
	}
	for _, want := range []string{
		"the registered name of the organisation",
		"the name of the Data Protection Officer",
		"the records of processing activities",
		"the organisational measures",
		"the technical measures",
	} {
		if !strings.Contains(manual, want) {
			t.Fatalf("an empty pack's manual does not ask for %q", want)
		}
	}
	// And it invents no retention period anywhere.
	if strings.Contains(strings.ToLower(manual), "retained for") {
		t.Fatal("the manual asserted a retention period")
	}
}

func TestManualNeverShipsARetentionPeriodOfItsOwn(t *testing.T) {
	register := filledPack(t)
	manual := register.Manual(MustParseStamp("2026-04-01"))
	if !strings.Contains(manual, "Ten years after separation, per our own policy.") {
		t.Fatal("the owner's own retention period is missing from the manual")
	}
	if !strings.Contains(manual, "asserts no period of its own") {
		t.Fatal("the manual does not say it asserts no retention period")
	}
}

func TestNotificationDraftCarriesWhatTheNotificationMustContain(t *testing.T) {
	register := filledPack(t)
	incident := newIncident()
	incident.Activities = []string{"employee-records-and-payroll"}
	saved, err := register.Append(incident)
	if err != nil {
		t.Fatalf("append: %v", err)
	}
	draft := register.Notification(saved, MustParseStamp("2026-03-02T12:00:00+08:00"))

	for _, want := range []string{
		saved.Ref,
		"Example Support Services Inc.",
		"A. Reyes",
		"dpo@example.test",
		"Nature of the breach",
		"Personal data possibly involved",
		"Measures taken to address the breach",
		"SSS number",
		"Employee records and payroll",
		"This tool files nothing",
	} {
		if !strings.Contains(draft, want) {
			t.Fatalf("the draft does not carry %q", want)
		}
	}
	if !strings.Contains(draft, "40") {
		t.Fatal("the draft does not state the number of affected data subjects")
	}
}

// A drill must never produce something that could be mistaken for a real
// notification.
func TestDrillDraftSaysSoAtTheTop(t *testing.T) {
	register := filledPack(t)
	drill := newIncident()
	drill.Drill = true
	saved, err := register.Append(drill)
	if err != nil {
		t.Fatalf("append: %v", err)
	}
	draft := register.Notification(saved, Now())
	if !strings.HasPrefix(draft, "# DRILL") {
		t.Fatalf("a drill draft does not open by saying so: %.60q", draft)
	}
	if !strings.Contains(draft, "Do not send it") {
		t.Fatal("a drill draft does not say not to send it")
	}
}

func TestNotificationDraftOfAnEmptyEntryAsksForEverything(t *testing.T) {
	register := New()
	saved, err := register.Append(Incident{Title: "Reported by an agent", Sensitive: Unknown, Acquired: Unknown, SeriousHarm: Unknown})
	if err != nil {
		t.Fatalf("append: %v", err)
	}
	draft := register.Notification(saved, Now())
	if strings.Count(draft, "[TO FILL IN:") < 4 {
		t.Fatalf("a bare entry's draft has only %d fill-in markers", strings.Count(draft, "[TO FILL IN:"))
	}
	if !strings.Contains(draft, "Still missing from this draft") {
		t.Fatal("the draft does not list what is still missing")
	}
}

func TestActivitiesCSVRoundTrips(t *testing.T) {
	register := filledPack(t)
	var out bytes.Buffer
	if err := WriteActivitiesCSV(&out, register); err != nil {
		t.Fatalf("write: %v", err)
	}
	text := out.String()
	if !strings.Contains(text, "SSS number") || !strings.Contains(text, "s13b") {
		t.Fatalf("the export is missing the record:\n%s", text)
	}

	back, warnings, err := ReadActivitiesCSV(strings.NewReader(text))
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if len(warnings) != 0 {
		t.Fatalf("a clean round trip produced warnings: %v", warnings)
	}
	if len(back) != 2 {
		t.Fatalf("%d activities came back, want 2", len(back))
	}

	byID := map[string]Activity{}
	for _, activity := range back {
		byID[activity.ID] = activity
	}
	again, ok := byID["employee-records-and-payroll"]
	if !ok {
		t.Fatalf("the payroll record did not come back; got %v", byID)
	}
	if !again.HasSensitive() {
		t.Fatal("the sensitive classification was lost in the round trip")
	}
	if again.Basis != Sec13ExistingLaw {
		t.Fatalf("the ground came back as %q", again.Basis)
	}
	if again.Retention == "" || again.Security == "" {
		t.Fatal("the retention or the security note was lost")
	}
	support := byID["client-customer-support"]
	if !support.Offshore || support.OffshoreNote == "" {
		t.Fatal("the offshore transfer was lost in the round trip")
	}
	if support.Role != RoleProcessor {
		t.Fatalf("the role came back as %q", support.Role)
	}
}

// A bad row warns and is skipped; the rest of the file still loads.
func TestCSVImportWarnsPerRowRatherThanRefusingTheFile(t *testing.T) {
	csvText := "name,purpose,role,basis,personal_data,sensitive_personal_data\n" +
		"Good one,A purpose,pip,s12b,Name; Account number,\n" +
		"Bad ground,A purpose,pip,s99z,Name,\n" +
		"Bad role,A purpose,wizard,s12b,Name,\n" +
		"Sensitive on the wrong ground,A purpose,pic,s12a,Name; TIN,TIN\n" +
		"Another good one,A purpose,pic,s13a,Name; Health record,Health record\n"

	activities, warnings, err := ReadActivitiesCSV(strings.NewReader(csvText))
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if len(activities) != 2 {
		t.Fatalf("%d activities loaded, want 2: %v", len(activities), activities)
	}
	if len(warnings) != 3 {
		t.Fatalf("%d warnings, want 3: %v", len(warnings), warnings)
	}
	joined := strings.Join(warnings, " | ")
	for _, want := range []string{"line 3", "line 4", "line 5", "section 13"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("the warnings do not mention %q: %s", want, joined)
		}
	}

	// The sensitive category comes through even when it is only in the
	// sensitive column.
	csvText = "name,purpose,role,basis,sensitive_personal_data\nOnly sensitive,A purpose,pic,s13a,NBI clearance\n"
	activities, _, err = ReadActivitiesCSV(strings.NewReader(csvText))
	if err != nil || len(activities) != 1 {
		t.Fatalf("read: %v, %d activities", err, len(activities))
	}
	if !activities[0].HasSensitive() {
		t.Fatal("a category listed only in the sensitive column was dropped")
	}
}

func TestCSVImportRefusesAFileWithNoColumns(t *testing.T) {
	if _, _, err := ReadActivitiesCSV(strings.NewReader("a,b,c\n1,2,3\n")); err == nil {
		t.Fatal("a file with no name column was accepted")
	}
	if _, _, err := ReadActivitiesCSV(strings.NewReader("")); err == nil {
		t.Fatal("an empty file was accepted")
	}
}

func TestBreachCSVCarriesTheClockAndTheLag(t *testing.T) {
	register := filledPack(t)
	incident := newIncident()
	saved, err := register.Append(incident)
	if err != nil {
		t.Fatalf("append: %v", err)
	}
	if _, err := register.AppendEvent(saved.Ref, Event{Kind: EventNotifiedNPC, Note: "filed"}); err != nil {
		t.Fatalf("event: %v", err)
	}

	var out bytes.Buffer
	if err := WriteBreachCSV(&out, register, Now()); err != nil {
		t.Fatalf("write: %v", err)
	}
	text := out.String()
	for _, want := range []string{
		"ref,drill,recorded_at,discovered,recorded_after_discovery",
		saved.Ref,
		"required",
		"notified_npc",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("the breach export does not carry %q:\n%s", want, text)
		}
	}
	lines := strings.Split(strings.TrimSpace(text), "\n")
	if len(lines) != 2 {
		t.Fatalf("the export has %d lines, want a header and one entry", len(lines))
	}
}

// NPC Circular No. 2026-01 replaced NPC Advisory No. 2017-03 on privacy impact
// assessments from 12 December 2026.
func TestManualCitesThePIAInstrumentInForce(t *testing.T) {
	register := New()
	before := register.Manual(MustParseStamp("2026-12-11T23:59:59+08:00"))
	if !strings.Contains(before, "NPC Advisory No. 2017-03") || strings.Contains(before, "2026-01") {
		t.Error("a manual generated on 11 December 2026 should cite Advisory 2017-03 only")
	}
	from := register.Manual(MustParseStamp("2026-12-12T00:00:00+08:00"))
	if !strings.Contains(from, "NPC Circular No. 2026-01") || !strings.Contains(from, "11 April 2027") {
		t.Errorf("a manual generated on 12 December 2026 does not cite Circular 2026-01:\n%s", from)
	}
	if !strings.Contains(from, "check them against it") {
		t.Error("the Circular 2026-01 dates rest on a law firm's alert and must be marked as such")
	}
	if !strings.Contains(from, "decides neither") {
		t.Error("the manual should say it decides no system needs or is exempt from a PIA")
	}
	draft := register.Notification(newIncident(), MustParseStamp("2026-12-12T00:00:00+08:00"))
	if strings.Contains(draft, "own channels") || !strings.Contains(draft, "Data Breach Notification Management System") {
		t.Error("the notification draft does not name the DBNMS")
	}
}
