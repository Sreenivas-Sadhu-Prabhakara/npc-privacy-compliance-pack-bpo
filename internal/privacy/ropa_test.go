package privacy

import (
	"strings"
	"testing"
)

func payroll() Activity {
	return Activity{
		Name:     "Employee records and payroll",
		Purpose:  "Paying staff and remitting statutory contributions.",
		Role:     RoleController,
		Subjects: []string{"Our employees"},
		Categories: []Category{
			{Label: "Name"},
			{Label: "SSS number", Sensitive: true},
			{Label: "TIN", Sensitive: true},
		},
		Basis:                 Sec13ExistingLaw,
		BasisNote:             "The SSS, PhilHealth, Pag-IBIG and withholding tax statutes require the remittance.",
		Retention:             "Ten years after separation, per our own policy.",
		Security:              "Payroll file on an encrypted share, access limited to two people.",
		SensitiveSubjectCount: 60,
	}
}

// The rule the whole pack rests on: section 13 prohibits the processing of
// sensitive personal information except in the cases it lists, so an activity
// holding sensitive personal information cannot stand on a section 12 ground.
func TestSensitiveDataNeedsASectionThirteenGround(t *testing.T) {
	activity := payroll()
	activity.Basis = Sec12LegalObligation
	activity.BasisNote = "The statutes require it."

	err := activity.Validate()
	if err == nil {
		t.Fatal("a section 12 ground was accepted over sensitive personal information")
	}
	if !strings.Contains(err.Error(), "section 13") {
		t.Fatalf("the refusal does not name section 13: %v", err)
	}

	activity.Basis = Sec13ExistingLaw
	if err := activity.Validate(); err != nil {
		t.Fatalf("the same activity on a section 13 ground was refused: %v", err)
	}
}

// Ordinary personal information on a section 13 ground is not refused: the
// prohibition runs one way, and plenty of activities legitimately rely on, say,
// section 13(f) for records that happen to hold nothing sensitive.
func TestOrdinaryDataOnASectionThirteenGroundIsAllowed(t *testing.T) {
	activity := payroll()
	activity.Categories = []Category{{Label: "Name"}, {Label: "Contact number"}}
	activity.SensitiveSubjectCount = 0
	if err := activity.Validate(); err != nil {
		t.Fatalf("ordinary data on a section 13 ground was refused: %v", err)
	}
}

func TestValidateRefusesTheThingsThatBreakTheRest(t *testing.T) {
	cases := map[string]func(*Activity){
		"no name":            func(a *Activity) { a.Name = "" },
		"no purpose":         func(a *Activity) { a.Purpose = "" },
		"no ground":          func(a *Activity) { a.Basis = "" },
		"unknown ground":     func(a *Activity) { a.Basis = "s12z" },
		"no role":            func(a *Activity) { a.Role = "" },
		"absurd count":       func(a *Activity) { a.SubjectCount = MaxSubjects + 1 },
		"count without data": func(a *Activity) { a.Categories = []Category{{Label: "Name"}}; a.Basis = Sec12Consent },
	}
	for name, break_ := range cases {
		activity := payroll()
		break_(&activity)
		activity.Normalise()
		if err := activity.Validate(); err == nil {
			t.Fatalf("%s was accepted", name)
		}
	}
}

func TestNormaliseTrimsDeduplicatesAndSlugs(t *testing.T) {
	activity := Activity{
		Name:     "  Client  support  ",
		Purpose:  " Handling calls. ",
		Role:     RoleProcessor,
		Subjects: []string{" The client's customers ", "", "   "},
		Categories: []Category{
			{Label: " Name "}, {Label: "name"}, {Label: ""}, {Label: "Call recording"},
		},
		SubjectCount: -5,
	}
	activity.Normalise()

	if activity.Name != "Client  support" {
		t.Fatalf("name is %q", activity.Name)
	}
	if activity.ID != "client-support" {
		t.Fatalf("id is %q, want client-support", activity.ID)
	}
	if len(activity.Subjects) != 1 {
		t.Fatalf("subjects kept %d entries, want 1", len(activity.Subjects))
	}
	if len(activity.Categories) != 2 {
		t.Fatalf("categories kept %d, want 2 — \"Name\" and \"name\" are the same category", len(activity.Categories))
	}
	if activity.SubjectCount != 0 {
		t.Fatalf("a negative count survived normalisation: %d", activity.SubjectCount)
	}
}

func TestLongFieldsAreCapped(t *testing.T) {
	activity := payroll()
	activity.Purpose = strings.Repeat("x", MaxTextLen+500)
	activity.Name = strings.Repeat("y", MaxShortLen+100)
	activity.Normalise()
	if len(activity.Purpose) > MaxTextLen {
		t.Fatalf("purpose is %d characters, cap is %d", len(activity.Purpose), MaxTextLen)
	}
	if len(activity.Name) > MaxShortLen {
		t.Fatalf("name is %d characters, cap is %d", len(activity.Name), MaxShortLen)
	}
}

// The classification check reads the owner's own label against section 3(l)
// and raises a question. It never changes the record.
func TestReviewQuestionsAMisclassifiedCategory(t *testing.T) {
	activity := payroll()
	activity.Categories = []Category{{Label: "Name"}, {Label: "SSS No.", Sensitive: false}}
	activity.Basis = Sec12Consent
	activity.SensitiveSubjectCount = 0
	activity.Normalise()

	findings := activity.Review()
	found := false
	for _, finding := range findings {
		if strings.Contains(finding.Text, "SSS No.") && strings.Contains(finding.Text, "sensitive personal information") {
			found = true
			if finding.Cite != "RA 10173, s. 3(l)" {
				t.Fatalf("the finding cites %q", finding.Cite)
			}
		}
	}
	if !found {
		t.Fatalf("an SSS number recorded as ordinary personal information raised no question: %+v", findings)
	}
	// And the record itself is untouched.
	if activity.Categories[1].Sensitive {
		t.Fatal("the review changed the owner's classification")
	}
}

func TestReviewNamesTheGaps(t *testing.T) {
	activity := Activity{
		Name: "Bare record", Purpose: "Something", Role: RoleProcessor,
		Basis: Sec12LegitimateInt,
	}
	activity.Normalise()
	text := findingText(activity.Review())
	for _, want := range []string{"No category of personal data", "No category of data subject", "No retention period", "No security measures", "no client is named", "needs a note"} {
		if !strings.Contains(text, want) {
			t.Fatalf("the review does not mention %q:\n%s", want, text)
		}
	}
}

func TestReviewFlagsAutomatedDecisionMaking(t *testing.T) {
	activity := payroll()
	activity.Automated = true
	if !strings.Contains(findingText(activity.Review()), "2022-04") {
		t.Fatal("an automated decision-making activity does not mention the registration circular")
	}
}

func findingText(findings []Finding) string {
	parts := make([]string, 0, len(findings))
	for _, finding := range findings {
		parts = append(parts, finding.Text)
	}
	return strings.Join(parts, "\n")
}

func TestClassifyMatchesAliasesAndPunctuation(t *testing.T) {
	cases := map[string]Limb{
		"SSS number":     Limb3,
		"sss":            Limb3,
		"SSS No.":        Limb3,
		"philhealth":     Limb3,
		"HDMF":           Limb3,
		"NBI":            Limb2,
		"medical record": Limb2,
		"Name":           LimbNone,
		"name":           LimbNone,
	}
	for label, want := range cases {
		got, ok := Classify(label)
		if !ok {
			t.Fatalf("%q was not recognised at all", label)
		}
		if got.Limb != want {
			t.Fatalf("%q classified under %q, want %q", label, got.Limb, want)
		}
	}
	if _, ok := Classify("the client's internal widget score"); ok {
		t.Fatal("something that is in no list was matched")
	}
	if _, ok := Classify("   "); ok {
		t.Fatal("an empty label was matched")
	}
}

func TestEverySensitiveSuggestionCarriesItsLimbAndReason(t *testing.T) {
	for _, suggestion := range AllSuggestions() {
		if suggestion.Limb == LimbNone {
			continue
		}
		if suggestion.Why == "" {
			t.Fatalf("%q is shipped as sensitive with no reason", suggestion.Label)
		}
		if LimbText(suggestion.Limb) == "" {
			t.Fatalf("%q cites limb %q, which has no text", suggestion.Label, suggestion.Limb)
		}
	}
}

func TestEveryBasisCitesARealProvision(t *testing.T) {
	for _, info := range AllBases() {
		if info.Cite == "" || info.Label == "" || info.Summary == "" {
			t.Fatalf("%q is incomplete: %+v", info.Code, info)
		}
		if !strings.HasPrefix(info.Cite, "RA 10173, s. 1") {
			t.Fatalf("%q cites %q, which is not a section of the Act", info.Code, info.Cite)
		}
		switch info.Tier {
		case TierPersonal, TierSensitive:
		default:
			t.Fatalf("%q has tier %q", info.Code, info.Tier)
		}
	}
}

func TestParseBasisIsForgivingAboutFormatting(t *testing.T) {
	for _, raw := range []string{"s12a", "S12A", " s12a ", "s.12(a)"} {
		got, err := ParseBasis(raw)
		if err != nil || got != Sec12Consent {
			t.Fatalf("ParseBasis(%q) = %q, %v", raw, got, err)
		}
	}
	if _, err := ParseBasis(""); err == nil {
		t.Fatal("an empty ground was accepted")
	}
	if _, err := ParseBasis("s12z"); err == nil {
		t.Fatal("a ground that does not exist was accepted")
	}
}

func TestSortPutsSensitiveActivitiesFirst(t *testing.T) {
	list := []Activity{
		{Name: "Zebra", Categories: []Category{{Label: "Name"}}},
		{Name: "Alpha", Categories: []Category{{Label: "Name"}}},
		{Name: "Payroll", Categories: []Category{{Label: "TIN", Sensitive: true}}},
	}
	SortActivities(list)
	if list[0].Name != "Payroll" {
		t.Fatalf("the sensitive activity sorted to position of %q", list[0].Name)
	}
	if list[1].Name != "Alpha" || list[2].Name != "Zebra" {
		t.Fatalf("the rest did not sort by name: %q, %q", list[1].Name, list[2].Name)
	}
}
