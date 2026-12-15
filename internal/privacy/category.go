package privacy

import "strings"

// Limb is the paragraph of section 3(l) of Republic Act No. 10173 under which
// a category of personal data is sensitive personal information.
//
// This matters more than it looks. Everything downstream turns on it: if an
// activity touches sensitive personal information it needs a ground from
// section 13 rather than section 12, and a breach involving it is far more
// likely to require notification. A BPO that records "employee records" as
// ordinary personal information, when those records hold SSS and PhilHealth
// numbers, has mis-stated the one fact its whole privacy manual rests on.
type Limb string

const (
	// LimbNone is ordinary personal information.
	LimbNone Limb = ""
	// Limb1 — race, ethnic origin, marital status, age, colour, and religious,
	// philosophical or political affiliations.
	Limb1 Limb = "s3l1"
	// Limb2 — health, education, genetic or sexual life, and any proceeding
	// for an offence committed or alleged, its disposal, or the sentence.
	Limb2 Limb = "s3l2"
	// Limb3 — information issued by government agencies peculiar to an
	// individual, including but not limited to social security numbers,
	// previous or current health records, licences and their denial,
	// suspension or revocation, and tax returns.
	Limb3 Limb = "s3l3"
	// Limb4 — information specifically established by an executive order or an
	// act of Congress to be kept classified.
	Limb4 Limb = "s3l4"
)

// LimbText is the paragraph of section 3(l), paraphrased, with the citation.
func LimbText(l Limb) string {
	switch l {
	case Limb1:
		return "race, ethnic origin, marital status, age, colour, and religious, philosophical or political affiliations — RA 10173, s. 3(l)(1)"
	case Limb2:
		return "health, education, genetic or sexual life, or any proceeding for an offence committed or alleged, its disposal or the sentence — RA 10173, s. 3(l)(2)"
	case Limb3:
		return "issued by a government agency and peculiar to an individual, including social security numbers, health records, licences and their denial, suspension or revocation, and tax returns — RA 10173, s. 3(l)(3)"
	case Limb4:
		return "specifically established by an executive order or an act of Congress to be kept classified — RA 10173, s. 3(l)(4)"
	default:
		return ""
	}
}

// Suggestion is a category of personal data a small BPO commonly holds,
// shipped so the records of processing start from something recognisable
// rather than an empty box. The owner edits, deletes and adds to them.
type Suggestion struct {
	Label string `json:"label"`
	Limb  Limb   `json:"limb"`
	// Why is shown next to a sensitive suggestion so the classification is
	// never asserted without its reason.
	Why string `json:"why,omitempty"`
}

// suggestions are matched against what the owner types, so a category typed as
// "SSS Number" is recognised as the one shipped as "SSS number".
//
// Nothing here is a finding. The owner's own classification always wins and is
// what the records of processing hold; a mismatch produces a question in the
// review, not a refusal.
var suggestions = []Suggestion{
	// ordinary personal information
	{Label: "Name", Limb: LimbNone},
	{Label: "Contact number", Limb: LimbNone},
	{Label: "E-mail address", Limb: LimbNone},
	{Label: "Home address", Limb: LimbNone},
	{Label: "Date of birth", Limb: LimbNone},
	{Label: "Employee number", Limb: LimbNone},
	{Label: "Job title", Limb: LimbNone},
	{Label: "Call recording", Limb: LimbNone},
	{Label: "Chat transcript", Limb: LimbNone},
	{Label: "Account number", Limb: LimbNone},
	{Label: "Order history", Limb: LimbNone},
	{Label: "Payment card details", Limb: LimbNone},
	{Label: "IP address", Limb: LimbNone},
	{Label: "CCTV footage", Limb: LimbNone},
	{Label: "Biometric attendance record", Limb: LimbNone},

	// sensitive personal information, each with the limb it falls under
	{Label: "Age", Limb: Limb1, Why: "age is named in s. 3(l)(1)"},
	{Label: "Marital status", Limb: Limb1, Why: "named in s. 3(l)(1)"},
	{Label: "Religion", Limb: Limb1, Why: "religious affiliation is named in s. 3(l)(1)"},
	{Label: "Nationality or ethnic origin", Limb: Limb1, Why: "ethnic origin is named in s. 3(l)(1)"},
	{Label: "Health record", Limb: Limb2, Why: "health is named in s. 3(l)(2)"},
	{Label: "Medical certificate", Limb: Limb2, Why: "health is named in s. 3(l)(2)"},
	{Label: "Pre-employment medical result", Limb: Limb2, Why: "health is named in s. 3(l)(2)"},
	{Label: "Educational attainment", Limb: Limb2, Why: "education is named in s. 3(l)(2)"},
	{Label: "Transcript of records", Limb: Limb2, Why: "education is named in s. 3(l)(2)"},
	{Label: "NBI clearance", Limb: Limb2, Why: "it concerns proceedings for an offence committed or alleged — s. 3(l)(2)"},
	{Label: "Police clearance", Limb: Limb2, Why: "it concerns proceedings for an offence committed or alleged — s. 3(l)(2)"},
	{Label: "Barangay clearance", Limb: Limb2, Why: "it is issued on a record of complaints and offences — s. 3(l)(2); confirm how your own barangay issues it"},
	{Label: "SSS number", Limb: Limb3, Why: "a government-issued number peculiar to an individual — s. 3(l)(3)"},
	{Label: "PhilHealth number", Limb: Limb3, Why: "a government-issued number peculiar to an individual — s. 3(l)(3)"},
	{Label: "Pag-IBIG number", Limb: Limb3, Why: "a government-issued number peculiar to an individual — s. 3(l)(3)"},
	{Label: "TIN", Limb: Limb3, Why: "a government-issued number peculiar to an individual — s. 3(l)(3)"},
	{Label: "Tax return", Limb: Limb3, Why: "tax returns are named in s. 3(l)(3)"},
	{Label: "Passport number", Limb: Limb3, Why: "issued by a government agency and peculiar to an individual — s. 3(l)(3)"},
	{Label: "Driver's licence", Limb: Limb3, Why: "licences are named in s. 3(l)(3)"},
	{Label: "UMID or PhilSys number", Limb: Limb3, Why: "issued by a government agency and peculiar to an individual — s. 3(l)(3)"},
	{Label: "Government ID image", Limb: Limb3, Why: "it carries a government-issued number peculiar to an individual — s. 3(l)(3)"},
}

// AllSuggestions is the shipped list, for the interface's picker.
func AllSuggestions() []Suggestion {
	out := make([]Suggestion, len(suggestions))
	copy(out, suggestions)
	return out
}

// normaliseLabel folds a typed category to something comparable: lower case,
// no punctuation, single spaces. "SSS No." and "sss no" both reach "sss no".
func normaliseLabel(label string) string {
	var b strings.Builder
	space := false
	for _, r := range strings.ToLower(label) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			if space && b.Len() > 0 {
				b.WriteByte(' ')
			}
			space = false
			b.WriteRune(r)
		default:
			space = true
		}
	}
	return b.String()
}

// aliases map the short forms people actually type onto a shipped suggestion.
var aliases = map[string]string{
	"sss":                       "SSS number",
	"sss no":                    "SSS number",
	"sss id":                    "SSS number",
	"philhealth":                "PhilHealth number",
	"philhealth no":             "PhilHealth number",
	"pagibig":                   "Pag-IBIG number",
	"hdmf":                      "Pag-IBIG number",
	"hdmf number":               "Pag-IBIG number",
	"tin no":                    "TIN",
	"tax identification number": "TIN",
	"itr":                       "Tax return",
	"nbi":                       "NBI clearance",
	"medical":                   "Health record",
	"medical record":            "Health record",
	"medical records":           "Health record",
	"health records":            "Health record",
	"drivers license":           "Driver's licence",
	"drivers licence":           "Driver's licence",
	"passport":                  "Passport number",
	"philsys":                   "UMID or PhilSys number",
	"national id":               "UMID or PhilSys number",
	"umid":                      "UMID or PhilSys number",
	"birth certificate":         "Date of birth",
	"transcript":                "Transcript of records",
	"diploma":                   "Educational attainment",
}

// Classify matches a typed category against the shipped list and returns the
// suggestion it recognises, if any. It never changes what the owner recorded:
// the caller uses it to raise a question, which the owner answers.
func Classify(label string) (Suggestion, bool) {
	key := normaliseLabel(label)
	if key == "" {
		return Suggestion{}, false
	}
	if canonical, ok := aliases[key]; ok {
		key = normaliseLabel(canonical)
	}
	for _, s := range suggestions {
		if normaliseLabel(s.Label) == key {
			return s, true
		}
	}
	return Suggestion{}, false
}
