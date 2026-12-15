package privacy

import (
	"errors"
	"fmt"
	"sort"
	"strings"
)

// Role is whether the organisation is the controller of a processing activity
// or processes on somebody else's behalf.
//
// For a BPO this is the question the whole record turns on, and the one
// answered wrongly most often. Work done for a client, to the client's
// instructions, is almost always processing as a personal information
// processor; the BPO's own payroll and recruitment is processing as a personal
// information controller. The duties differ and so does who must notify a
// breach.
type Role string

const (
	// RoleController — personal information controller: the organisation
	// decides the purposes and means.
	RoleController Role = "pic"
	// RoleProcessor — personal information processor: the organisation
	// processes on behalf of a controller, under instructions.
	RoleProcessor Role = "pip"
	// RoleBoth — both, for an activity where the BPO acts on instructions for
	// the client's data but decides its own purposes for part of it, such as
	// quality monitoring of its own agents.
	RoleBoth Role = "both"
)

// RoleLabel names a role in the interface and in the manual.
func RoleLabel(r Role) string {
	switch r {
	case RoleController:
		return "Personal information controller (we decide the purpose)"
	case RoleProcessor:
		return "Personal information processor (we act on a client's instructions)"
	case RoleBoth:
		return "Both, for different parts of this activity"
	default:
		return string(r)
	}
}

// ParseRole reads a role from a form or a CSV cell.
func ParseRole(raw string) (Role, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "pic", "controller", "personal information controller":
		return RoleController, nil
	case "pip", "processor", "personal information processor":
		return RoleProcessor, nil
	case "both":
		return RoleBoth, nil
	case "":
		return "", errors.New("say whether this activity is processing you control or processing you do on a client's instructions")
	default:
		return "", fmt.Errorf("%q is not a role: use pic, pip or both", strings.TrimSpace(raw))
	}
}

// Category is one kind of personal data an activity holds, in the owner's own
// words, with the owner's own classification.
type Category struct {
	Label     string `json:"label"`
	Sensitive bool   `json:"sensitive"`
}

// Activity is one record of processing: one thing the organisation does with
// personal data, recorded in enough detail to answer the Commission's
// registration questions and to write the privacy manual from.
//
// The fields are the ones a record of processing activities is expected to
// carry. Where the tool cannot source a requirement it asks for the fact and
// does not claim the field is mandated.
type Activity struct {
	// ID is a stable slug derived from the name when the activity is first
	// saved, so the interface and the CSV can refer to the same record.
	ID string `json:"id"`

	Name    string `json:"name"`
	Purpose string `json:"purpose"`
	Role    Role   `json:"role"`

	// Client is whose account this is, for processing done on instructions.
	// Empty for the BPO's own processing.
	Client string `json:"client"`

	// System is the data processing system this activity runs in — the name
	// the Commission's registration asks for.
	System string `json:"system"`

	// Subjects are the categories of data subject: "our employees",
	// "the client's cardholders", "job applicants".
	Subjects []string `json:"subjects"`

	// Categories are the kinds of personal data, each classified by the owner
	// as sensitive personal information or not.
	Categories []Category `json:"categories"`

	// Basis is the ground relied on, and BasisNote is the explanation the
	// ground needs where it needs one.
	Basis     Basis  `json:"basis"`
	BasisNote string `json:"basisNote"`

	// Recipients is who the data goes to: the client, a sub-processor, a
	// courier, a government agency.
	Recipients string `json:"recipients"`

	// Offshore records whether personal data is transferred outside the
	// Philippines, and to where. A BPO almost always has one of these and it
	// belongs in the record.
	Offshore     bool   `json:"offshore"`
	OffshoreNote string `json:"offshoreNote"`

	// Retention is how long the data is kept and what ends it, in the owner's
	// own words. This tool ships no retention period for anything.
	Retention string `json:"retention"`

	// Security is the organisational, physical and technical measures for
	// this activity, in the owner's own words.
	Security string `json:"security"`

	// Automated records whether this activity involves automated
	// decision-making or profiling, which the Commission requires to be
	// registered in every case under NPC Circular No. 2022-04.
	Automated bool `json:"automated"`

	// Subjects counts. The registration triage needs how many individuals'
	// sensitive personal information is processed, and this is where the
	// per-activity figure lives.
	SubjectCount          int `json:"subjectCount"`
	SensitiveSubjectCount int `json:"sensitiveSubjectCount"`

	// UpdatedAt is when the record was last changed. A record of processing
	// that has not been looked at in years is worth saying so about.
	UpdatedAt Stamp `json:"updatedAt"`
}

// Slug makes a stable identifier out of a name.
func Slug(name string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(strings.TrimSpace(name)) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			if dash && b.Len() > 0 {
				b.WriteByte('-')
			}
			dash = false
			b.WriteRune(r)
		default:
			dash = true
		}
	}
	slug := b.String()
	if len(slug) > 60 {
		slug = slug[:60]
	}
	return slug
}

// HasSensitive reports whether the activity holds sensitive personal
// information, as the owner has classified it.
func (a Activity) HasSensitive() bool {
	for _, c := range a.Categories {
		if c.Sensitive {
			return true
		}
	}
	return false
}

// trimTo trims a field and caps its length, so a pasted contract cannot land
// in the data file whole.
func trimTo(value string, limit int) string {
	value = strings.TrimSpace(value)
	if len(value) > limit {
		value = strings.TrimSpace(value[:limit])
	}
	return value
}

// Normalise tidies an activity in place: trims every field, drops blank list
// entries, and derives the ID from the name if it has none.
func (a *Activity) Normalise() {
	a.Name = trimTo(a.Name, MaxShortLen)
	a.Purpose = trimTo(a.Purpose, MaxTextLen)
	a.Client = trimTo(a.Client, MaxShortLen)
	a.System = trimTo(a.System, MaxShortLen)
	a.BasisNote = trimTo(a.BasisNote, MaxTextLen)
	a.Recipients = trimTo(a.Recipients, MaxTextLen)
	a.OffshoreNote = trimTo(a.OffshoreNote, MaxTextLen)
	a.Retention = trimTo(a.Retention, MaxTextLen)
	a.Security = trimTo(a.Security, MaxTextLen)

	subjects := make([]string, 0, len(a.Subjects))
	for _, s := range a.Subjects {
		if s = trimTo(s, MaxShortLen); s != "" && len(subjects) < MaxList {
			subjects = append(subjects, s)
		}
	}
	a.Subjects = subjects

	categories := make([]Category, 0, len(a.Categories))
	seen := map[string]bool{}
	for _, c := range a.Categories {
		c.Label = trimTo(c.Label, MaxShortLen)
		key := normaliseLabel(c.Label)
		if c.Label == "" || seen[key] || len(categories) >= MaxList {
			continue
		}
		seen[key] = true
		categories = append(categories, c)
	}
	a.Categories = categories

	if a.SubjectCount < 0 {
		a.SubjectCount = 0
	}
	if a.SensitiveSubjectCount < 0 {
		a.SensitiveSubjectCount = 0
	}
	if a.ID == "" {
		a.ID = Slug(a.Name)
	}
}

// Validate refuses a record that cannot stand. The things it refuses are the
// things that would make the rest of the pack wrong — a missing name, a
// missing purpose, no ground at all, or a section 12 ground cited over
// sensitive personal information. Everything softer is a review finding
// instead, so the owner can save a half-finished record and come back to it.
func (a Activity) Validate() error {
	if a.Name == "" {
		return errors.New("a processing activity needs a name — what the activity is called inside the business")
	}
	if a.Purpose == "" {
		return errors.New("a processing activity needs a purpose — what the personal data is used for, in your own words")
	}
	if _, ok := LookupBasis(a.Basis); !ok {
		return fmt.Errorf("%q is not one of the grounds in sections 12 and 13 of RA 10173", string(a.Basis))
	}
	if _, err := ParseRole(string(a.Role)); err != nil {
		return err
	}
	if a.SubjectCount > MaxSubjects || a.SensitiveSubjectCount > MaxSubjects {
		return fmt.Errorf("a count of individuals above %d is almost certainly a typing slip", MaxSubjects)
	}
	if a.SensitiveSubjectCount > 0 && !a.HasSensitive() {
		return errors.New("this activity records a count of individuals whose sensitive personal information is processed, but no category of personal data is marked sensitive — mark the category or set the count to nought")
	}
	if a.HasSensitive() && a.Basis.Tier() != TierSensitive {
		info, _ := LookupBasis(a.Basis)
		return fmt.Errorf("this activity holds sensitive personal information, so it needs a ground from section 13 of RA 10173 — %s is a section 12 ground, and section 13 prohibits the processing of sensitive personal information except in the cases it lists", info.Cite)
	}
	return nil
}

// Finding is something the review has to say about a record: a question, a gap,
// or a classification worth looking at again. A finding is never a ruling.
type Finding struct {
	// Activity is the record the finding is about, empty for a
	// register-wide finding.
	Activity string `json:"activity"`
	// Level is "gap" (something a record of processing is expected to carry
	// and this one does not), "question" (something worth checking), or
	// "note".
	Level string `json:"level"`
	Text  string `json:"text"`
	// Cite is the provision behind the finding, where there is one. A finding
	// with no citation is this tool's own view and says so.
	Cite string `json:"cite,omitempty"`
}

// Review looks over one record and says what is missing or questionable. It
// changes nothing.
func (a Activity) Review() []Finding {
	var out []Finding
	add := func(level, text, cite string) {
		out = append(out, Finding{Activity: a.ID, Level: level, Text: text, Cite: cite})
	}

	if len(a.Categories) == 0 {
		add("gap", "No category of personal data is recorded. Until there is one, nothing downstream — the sensitivity, the ground, the breach assessment — can be right.", "")
	}
	if len(a.Subjects) == 0 {
		add("gap", "No category of data subject is recorded: whose personal data this is.", "")
	}
	if a.Retention == "" {
		add("gap", "No retention period. This tool ships none for anything — how long a BPO may keep a client's personal data comes from the contract with that client and from the law the client is subject to.", "")
	}
	if a.Security == "" {
		add("gap", "No security measures recorded for this activity. Section 20 of RA 10173 requires organisational, physical and technical measures; NPC Circular No. 2023-06 sets minimum requirements.", "RA 10173, s. 20")
	}
	if a.Role == RoleProcessor && a.Client == "" {
		add("gap", "This is recorded as processing on a client's instructions, but no client is named. The record of processing has to say whose controller you are acting for.", "")
	}
	if a.Role == RoleController && a.Client != "" {
		add("question", "This is recorded as processing you control, but a client is named. For work done to a client's instructions the role is usually personal information processor — check which this is, because the duties differ.", "RA 10173, s. 3(h) and 3(i)")
	}
	if a.Offshore && a.OffshoreNote == "" {
		add("gap", "Personal data is transferred outside the Philippines but the record does not say where or under what arrangement.", "")
	}
	if a.Basis.RequiresNote() && a.BasisNote == "" {
		info, _ := LookupBasis(a.Basis)
		add("gap", "The ground cited needs a note and has none: "+info.Caution, info.Cite)
	}
	if a.Automated {
		add("note", "This activity involves automated decision-making or profiling. Under NPC Circular No. 2022-04 a data processing system involving automated decision-making or profiling is to be registered in every case, whatever the organisation's headcount.", "NPC Circular No. 2022-04")
	}

	// The classification check: compare what the owner marked against the
	// shipped list, in both directions.
	for _, c := range a.Categories {
		known, ok := Classify(c.Label)
		if !ok {
			continue
		}
		sensitiveByList := known.Limb != LimbNone
		if sensitiveByList && !c.Sensitive {
			add("question", fmt.Sprintf("%q is recorded as ordinary personal information. On the face of section 3(l) it looks like sensitive personal information — %s. If it is, this activity needs a section 13 ground.", c.Label, known.Why), "RA 10173, s. 3(l)")
		}
		if !sensitiveByList && c.Sensitive {
			add("note", fmt.Sprintf("%q is recorded as sensitive personal information. It is not one of the kinds named in section 3(l), so keep the reason with the record — there may well be one in context.", c.Label), "RA 10173, s. 3(l)")
		}
	}

	if a.HasSensitive() && a.SensitiveSubjectCount == 0 {
		add("gap", "This activity holds sensitive personal information but records no count of the individuals concerned. The registration threshold in NPC Circular No. 2022-04 is counted in individuals, so without the figure the registration triage cannot answer.", "NPC Circular No. 2022-04, s. 5")
	}
	return out
}

// SortActivities orders records the way the interface shows them: the ones
// holding sensitive personal information first, because those are the ones
// that carry the heavier duties, then by name.
func SortActivities(list []Activity) {
	sort.SliceStable(list, func(i, j int) bool {
		si, sj := list[i].HasSensitive(), list[j].HasSensitive()
		if si != sj {
			return si
		}
		return strings.ToLower(list[i].Name) < strings.ToLower(list[j].Name)
	})
}
