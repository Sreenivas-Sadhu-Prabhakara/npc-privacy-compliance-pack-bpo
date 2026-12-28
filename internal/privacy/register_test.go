package privacy

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestTriageOnHeadcount(t *testing.T) {
	register := New()
	register.Org.Headcount = 249
	register.Org.SensitiveSubjects = 10
	register.Org.RiskyProcessing = "no"
	if got := register.Triage(Now()); got.Verdict != "not-required-on-these-criteria" {
		t.Fatalf("249 employees gave %q", got.Verdict)
	}
	register.Org.Headcount = 250
	triage := register.Triage(Now())
	if triage.Verdict != "required" {
		t.Fatalf("250 employees gave %q, want required", triage.Verdict)
	}
	if !strings.Contains(triage.Advice, "NPC Registration System") {
		t.Fatalf("the advice does not name the Commission's online system: %q", triage.Advice)
	}
	for _, trigger := range triage.Triggers {
		if trigger.Key == "headcount" && trigger.Cite != "NPC Circular No. 2022-04, s. 5" {
			t.Fatalf("the headcount trigger cites %q", trigger.Cite)
		}
	}
}

func TestTriageOnSensitiveSubjects(t *testing.T) {
	register := New()
	register.Org.Headcount = 30
	register.Org.SensitiveSubjects = 999
	register.Org.RiskyProcessing = "no"
	if got := register.Triage(Now()); got.Verdict != "not-required-on-these-criteria" {
		t.Fatalf("999 individuals gave %q", got.Verdict)
	}
	register.Org.SensitiveSubjects = 1000
	if got := register.Triage(Now()); got.Verdict != "required" {
		t.Fatalf("1,000 individuals gave %q, want required", got.Verdict)
	}
}

// A twelve-person agency running profiling is caught whatever its headcount.
func TestTriageOnAutomatedDecisionMaking(t *testing.T) {
	register := New()
	register.Org.Headcount = 12
	register.Org.SensitiveSubjects = 40
	activity := payroll()
	activity.Automated = true
	if _, err := register.PutActivity(activity); err != nil {
		t.Fatalf("put: %v", err)
	}
	triage := register.Triage(Now())
	if triage.Verdict != "required" {
		t.Fatalf("an automated decision-making system gave %q, want required", triage.Verdict)
	}
}

// The tool will not guess a figure it was not given.
func TestTriageSaysSoWhenItCannotAnswer(t *testing.T) {
	register := New()
	if got := register.Triage(Now()); got.Verdict != "unknown" {
		t.Fatalf("an empty pack gave %q, want unknown", got.Verdict)
	}

	// A pack with sensitive activities but no organisation-wide count is
	// still unknown, because the per-activity figures cannot be added without
	// counting the same person twice.
	register.Org.Headcount = 40
	if _, err := register.PutActivity(payroll()); err != nil {
		t.Fatalf("put: %v", err)
	}
	if got := register.Triage(Now()); got.Verdict != "unknown" {
		t.Fatalf("a pack with no organisation-wide sensitive count gave %q, want unknown", got.Verdict)
	}
	register.Org.SensitiveSubjects = 60
	if got := register.Triage(Now()); got.Verdict != "unknown" {
		t.Fatalf("with the risk criterion unanswered the triage said %q, want unknown", got.Verdict)
	}
	register.Org.RiskyProcessing = "no"
	if got := register.Triage(Now()); got.Verdict != "not-required-on-these-criteria" {
		t.Fatalf("with both figures given the triage said %q", got.Verdict)
	}
}

// A business with no sensitive processing at all legitimately has nought
// individuals, and that is an answer rather than a missing figure.
func TestTriageTreatsNoSensitiveProcessingAsAnswered(t *testing.T) {
	register := New()
	register.Org.Headcount = 15
	register.Org.RiskyProcessing = "no"
	activity := payroll()
	activity.Categories = []Category{{Label: "Name"}, {Label: "Contact number"}}
	activity.Basis = Sec12Contract
	activity.SensitiveSubjectCount = 0
	if _, err := register.PutActivity(activity); err != nil {
		t.Fatalf("put: %v", err)
	}
	if got := register.Triage(Now()); got.Verdict != "not-required-on-these-criteria" {
		t.Fatalf("a pack with no sensitive processing gave %q", got.Verdict)
	}
}

func TestTriageCallsOutAStatusThatDoesNotMatch(t *testing.T) {
	register := New()
	register.Org.Headcount = 400
	register.Settings.RegistrationStatus = "declared"
	note := register.Triage(Now()).StatusNote
	if !strings.Contains(note, "does not meet a mandatory registration duty") {
		t.Fatalf("a sworn declaration against a mandatory duty was not called out: %q", note)
	}

	// A declaration filed while the risk criterion is unanswered is questioned.
	register.Org.Headcount = 20
	register.Org.SensitiveSubjects = 5
	if !strings.Contains(register.Triage(Now()).StatusNote, "including the risk criterion") {
		t.Fatal("a sworn declaration with the risk criterion open was not questioned")
	}
	register.Org.Headcount = 400

	register.Settings.RegistrationStatus = "none"
	if !strings.Contains(register.Triage(Now()).StatusNote, "something is owed") {
		t.Fatal("nothing filed against a mandatory duty was not called out")
	}

	// Voluntary registration below the threshold is not an inconsistency.
	register.Org.Headcount = 10
	register.Org.SensitiveSubjects = 5
	register.Org.RiskyProcessing = "no"
	register.Settings.RegistrationStatus = "registered"
	if !strings.Contains(register.Triage(Now()).StatusNote, "Voluntary registration") {
		t.Fatal("voluntary registration below the thresholds was not recognised as fine")
	}
}

// NPC Circular No. 2022-04, s. 5: processing likely to pose a risk to the
// rights and freedoms of data subjects makes registration mandatory whatever
// the headcount. A twenty-person BPO below both thresholds must not be told
// to file the sworn declaration of exemption until that is answered no.
func TestTriageOnRiskToRightsAndFreedoms(t *testing.T) {
	register := New()
	register.Org.Headcount = 20
	register.Org.SensitiveSubjects = 50

	cases := []struct {
		answer, verdict, advice string
	}{
		{"", "unknown", "Answer the risk question"},
		{"unsure", "unknown", "Register, or ask the National Privacy Commission"},
		{"yes", "required", "NPC Registration System"},
		{"no", "not-required-on-these-criteria", "Sworn Declaration and Undertaking for Exemption"},
		{"perhaps", "unknown", "Answer the risk question"}, // an unknown value is no answer, never a no
	}
	for _, c := range cases {
		register.Org.RiskyProcessing = c.answer
		register.Normalise()
		triage := register.Triage(Now())
		if triage.Verdict != c.verdict || !strings.Contains(triage.Advice, c.advice) {
			t.Errorf("answer %q: verdict %q advice %q", c.answer, triage.Verdict, triage.Advice)
		}
		if strings.Contains(triage.Advice, "removes the registration duty") {
			t.Errorf("answer %q: the advice still says being below the thresholds removes the duty", c.answer)
		}
		if c.verdict != "not-required-on-these-criteria" && strings.Contains(triage.Advice, "must instead file the Sworn Declaration") {
			t.Errorf("answer %q: the sworn declaration was suggested with the risk criterion open", c.answer)
		}
	}
}

func TestTriageWarnsOnAnExpiringRegistration(t *testing.T) {
	register := New()
	register.Org.Headcount = 400
	asOf := MustParseStamp("2026-06-01T09:00:00+08:00")

	register.Settings.RegistrationExpires = MustParseStamp("2026-06-20")
	if got := register.Triage(asOf).Expiring; !strings.Contains(got, "expires in") {
		t.Fatalf("a registration expiring in nineteen days gave %q", got)
	}
	register.Settings.RegistrationExpires = MustParseStamp("2026-01-20")
	if got := register.Triage(asOf).Expiring; !strings.Contains(got, "expired") {
		t.Fatalf("a registration that lapsed in January gave %q", got)
	}
	register.Settings.RegistrationExpires = MustParseStamp("2027-06-20")
	if got := register.Triage(asOf).Expiring; got != "" {
		t.Fatalf("a registration a year out gave %q", got)
	}
}

// Thresholds are editable because the Commission revises them, and the triage
// must follow the owner's figure.
func TestTriageFollowsEditedThresholds(t *testing.T) {
	register := New()
	register.Org.Headcount = 100
	register.Org.SensitiveSubjects = 5
	if got := register.Triage(Now()); got.Verdict == "required" {
		t.Fatal("100 employees is below the shipped threshold")
	}
	register.Settings.EmployeeThreshold = 50
	if got := register.Triage(Now()); got.Verdict != "required" {
		t.Fatalf("with the threshold set to 50, 100 employees gave %q", got.Verdict)
	}
}

func TestPutActivityReplacesByIDAndKeepsTheRestAlone(t *testing.T) {
	register := New()
	first, err := register.PutActivity(payroll())
	if err != nil {
		t.Fatalf("put: %v", err)
	}
	support := payroll()
	support.Name = "Client support"
	support.Categories = []Category{{Label: "Name"}}
	support.Basis = Sec12Contract
	support.SensitiveSubjectCount = 0
	if _, err := register.PutActivity(support); err != nil {
		t.Fatalf("put: %v", err)
	}

	edited := first
	edited.Purpose = "Paying staff, nothing else."
	if _, err := register.PutActivity(edited); err != nil {
		t.Fatalf("put again: %v", err)
	}
	if len(register.Activities) != 2 {
		t.Fatalf("the pack holds %d activities after an edit, want 2", len(register.Activities))
	}
	again, _ := register.Activity(first.ID)
	if again.Purpose != "Paying staff, nothing else." {
		t.Fatal("the edit did not land")
	}
	if !register.RemoveActivity(first.ID) {
		t.Fatal("remove did not find the activity")
	}
	if register.RemoveActivity(first.ID) {
		t.Fatal("remove found the activity twice")
	}
}

func TestTwoActivitiesWithTheSameNameAreKeptApart(t *testing.T) {
	register := New()
	first, _ := register.PutActivity(payroll())
	second := payroll()
	second.ID = ""
	second.Client = "Another account"
	saved, err := register.PutActivity(second)
	if err != nil {
		t.Fatalf("put: %v", err)
	}
	if saved.ID == first.ID {
		t.Fatal("two activities of the same name took the same id, so the second overwrote the first")
	}
	if len(register.Activities) != 2 {
		t.Fatalf("the pack holds %d activities, want 2", len(register.Activities))
	}
}

func TestTicksAreGuardedAgainstKeysThatMeanNothing(t *testing.T) {
	register := New()
	if err := register.SetTick("reg-dpo", true); err != nil {
		t.Fatalf("a real key was refused: %v", err)
	}
	if !register.Checklists().Registration[0].Done {
		t.Fatal("the tick did not land on the checklist")
	}
	if err := register.SetTick("reg-made-up", true); err == nil {
		t.Fatal("a key that is not a checklist item was accepted")
	}
	if err := register.SetTick("", true); err == nil {
		t.Fatal("an empty key was accepted")
	}
	if err := register.SetTick("reg-dpo", false); err != nil {
		t.Fatalf("un-ticking failed: %v", err)
	}
	if _, still := register.Settings.Ticks["reg-dpo"]; still {
		t.Fatal("un-ticking left the key behind")
	}
}

func TestEveryChecklistItemCarriesABasis(t *testing.T) {
	register := New()
	lists := register.Checklists()
	keys := map[string]bool{}
	for _, list := range [][]Item{lists.Registration, lists.DPO, lists.Manual} {
		if len(list) == 0 {
			t.Fatal("a checklist is empty")
		}
		for _, item := range list {
			if keys[item.Key] {
				t.Fatalf("%q appears in two checklists", item.Key)
			}
			keys[item.Key] = true
			switch item.Basis {
			case "statute", "guidance", "practice":
			default:
				t.Fatalf("%q has basis %q", item.Key, item.Basis)
			}
			if item.Basis != "practice" && item.Cite == "" {
				t.Fatalf("%q claims a basis of %q with no citation", item.Key, item.Basis)
			}
			if item.Text == "" {
				t.Fatalf("%q has no text", item.Key)
			}
		}
	}
}

func TestReviewNamesTheRegisterWideGaps(t *testing.T) {
	register := New()
	text := findingText(register.Review())
	for _, want := range []string{"Data Protection Officer", "no records of processing", "annual security incident report"} {
		if !strings.Contains(text, want) {
			t.Fatalf("the review does not mention %q:\n%s", want, text)
		}
	}
	counts := CountFindings(register.Review())
	if counts["gap"] == 0 {
		t.Fatal("an empty pack produced no gaps")
	}
}

func TestReviewUsesTheRecordsAsAFloorForTheSensitiveCount(t *testing.T) {
	register := New()
	if _, err := register.PutActivity(payroll()); err != nil {
		t.Fatalf("put: %v", err)
	}
	if !strings.Contains(findingText(register.Review()), "at least 60") {
		t.Fatal("the review did not use the per-activity figure as a floor for the organisation-wide count")
	}
}

func TestNormaliseRepairsAHandEditedFile(t *testing.T) {
	raw := `{
	  "org": {"name": "  Example BPO  ", "headcount": -4},
	  "settings": {"employeeThreshold": 0, "registrationStatus": "weird"},
	  "activities": [
	    {"name": "One", "purpose": "p", "role": "pic", "basis": "s12a"},
	    {"name": "One", "purpose": "p", "role": "pic", "basis": "s12a"},
	    {"name": "   ", "purpose": "p", "role": "pic", "basis": "s12a"}
	  ]
	}`
	register := New()
	if err := json.Unmarshal([]byte(raw), register); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	register.Normalise()

	if register.Org.Name != "Example BPO" {
		t.Fatalf("name is %q", register.Org.Name)
	}
	if register.Org.Headcount != 0 {
		t.Fatalf("a negative headcount survived: %d", register.Org.Headcount)
	}
	if register.Settings.EmployeeThreshold != DefaultEmployeeThreshold {
		t.Fatalf("the threshold was not restored: %d", register.Settings.EmployeeThreshold)
	}
	if register.Settings.RegistrationStatus != "unknown" {
		t.Fatalf("an unknown status was kept: %q", register.Settings.RegistrationStatus)
	}
	if len(register.Activities) != 2 {
		t.Fatalf("%d activities survived, want 2 (the nameless one dropped)", len(register.Activities))
	}
	if register.Activities[0].ID == register.Activities[1].ID {
		t.Fatal("two activities share an id after normalisation")
	}
	if register.Settings.Ticks == nil {
		t.Fatal("the ticks map was left nil")
	}
}

// Stamps have to survive the data file unchanged, because the breach register
// is the data file.
func TestStampRoundTripsThroughJSON(t *testing.T) {
	type holder struct {
		At Stamp `json:"at"`
	}
	original := holder{At: MustParseStamp("2026-03-02T08:00:00+08:00")}
	raw, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var back holder
	if err := json.Unmarshal(raw, &back); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if !back.At.Equal(original.At) {
		t.Fatalf("%s came back as %s", original.At, back.At)
	}

	var empty holder
	raw, _ = json.Marshal(empty)
	if string(raw) != `{"at":null}` {
		t.Fatalf("an unset stamp marshalled as %s", raw)
	}
	if err := json.Unmarshal([]byte(`{"at":null}`), &back); err != nil || !back.At.Zero() {
		t.Fatalf("null did not come back as an unset stamp: %v", err)
	}
	// A hand-edited file saying just the date still loads.
	if err := json.Unmarshal([]byte(`{"at":"2026-03-02"}`), &back); err != nil {
		t.Fatalf("a bare date was refused: %v", err)
	}
	if back.At.Day() != "2026-03-02" {
		t.Fatalf("a bare date loaded as %s", back.At)
	}
	if err := json.Unmarshal([]byte(`{"at":"last tuesday"}`), &back); err == nil {
		t.Fatal("nonsense was accepted as a timestamp")
	}
	if err := json.Unmarshal([]byte(`{"at":42}`), &back); err == nil {
		t.Fatal("a number was accepted as a timestamp")
	}
}

func TestHumanDurationReadsInHours(t *testing.T) {
	cases := map[time.Duration]string{
		0:                                 "0 min",
		90 * time.Minute:                  "1 h 30 min",
		72 * time.Hour:                    "72 h",
		-(2*time.Hour + 5*time.Minute):    "-2 h 5 min",
		45 * time.Second:                  "0 min",
		25*time.Hour + 30*time.Minute + 1: "25 h 30 min",
	}
	for d, want := range cases {
		if got := HumanDuration(d); got != want {
			t.Fatalf("HumanDuration(%s) = %q, want %q", d, got, want)
		}
	}
}

func TestAddStarterIsIdempotentPerActivity(t *testing.T) {
	register := New()
	starters := AllStarters()
	if len(starters) == 0 {
		t.Fatal("no starting activities are shipped")
	}
	for _, starter := range starters {
		saved, err := register.AddStarter(starter.Label)
		if err != nil {
			t.Fatalf("adding %q: %v", starter.Label, err)
		}
		if err := saved.Validate(); err != nil {
			t.Fatalf("the shipped activity %q does not pass its own validation: %v", starter.Label, err)
		}
		if saved.Retention != "" {
			t.Fatalf("%q ships a retention period, and this tool ships none", starter.Label)
		}
	}
	if _, err := register.AddStarter(starters[0].Label); err == nil {
		t.Fatal("adding the same starting activity twice was allowed")
	}
	if _, err := register.AddStarter("Something else entirely"); err == nil {
		t.Fatal("a starting activity that does not exist was added")
	}
}

func TestEveryStarterWithSensitiveDataCitesSectionThirteen(t *testing.T) {
	for _, starter := range AllStarters() {
		if !starter.Activity.HasSensitive() {
			continue
		}
		if starter.Activity.Basis.Tier() != TierSensitive {
			t.Fatalf("%q holds sensitive personal information on a section 12 ground", starter.Label)
		}
		if starter.Activity.BasisNote == "" {
			t.Fatalf("%q ships a ground with no note telling the owner what to check", starter.Label)
		}
	}
}
