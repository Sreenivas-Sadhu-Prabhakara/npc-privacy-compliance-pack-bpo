package privacy

import (
	"errors"
	"fmt"
	"strings"
)

// Org is who the pack is for. None of it leaves the machine; it is here so the
// generated privacy manual and the breach notification draft say the right
// name instead of a placeholder.
type Org struct {
	Name string `json:"name"`
	// Trade is the trading or brand name, where it differs.
	Trade string `json:"trade"`
	// Address is the registered office.
	Address string `json:"address"`
	// SEC or DTI registration number, as applicable.
	Registration string `json:"registration"`
	// Headcount is the number of persons the organisation employs. It is one
	// of the two registration thresholds and the owner's own figure.
	Headcount int `json:"headcount"`
	// SensitiveSubjects is the number of individuals whose sensitive personal
	// information the organisation processes, counted across the business
	// without double-counting a person who appears in two activities. The
	// tool cannot work this out from the records of processing — adding the
	// per-activity figures would count the same person twice — so it is the
	// owner's figure and the records are shown beside it as a cross-check.
	SensitiveSubjects int `json:"sensitiveSubjects"`
	// RiskyProcessing is the owner's answer to the third registration
	// criterion of NPC Circular No. 2022-04, s. 5: is any processing likely to
	// pose a risk to the rights and freedoms of data subjects? "yes", "no",
	// "unsure", or "" when not answered (every file saved before 29 Dec 2026).
	RiskyProcessing string `json:"riskyProcessing"`
	// Email and Phone are the general contact, not the DPO's.
	Email string `json:"email"`
	Phone string `json:"phone"`
}

// DPO is the Data Protection Officer, and the Compliance Officers for Privacy
// where there are any.
//
// Every personal information controller and processor must designate a Data
// Protection Officer — RA 10173 and its Implementing Rules and Regulations,
// with the detail in NPC Advisory No. 2017-01 (Designation of Data Protection
// Officers, 14 March 2017). A Compliance Officer for Privacy may be designated
// for a branch or a regional office and reports to the DPO.
type DPO struct {
	Name     string `json:"name"`
	Position string `json:"position"`
	Email    string `json:"email"`
	Phone    string `json:"phone"`
	// Designated is the date of the designation instrument.
	Designated Stamp `json:"designated"`
	// Instrument is where the designation is written down — a board
	// resolution, a letter of appointment, an office order — in the owner's
	// own words, with where the paper is kept. No document is stored here.
	Instrument string `json:"instrument"`
	// Registered is whether the DPO has been registered with the Commission,
	// and RegisteredOn when.
	Registered   bool  `json:"registered"`
	RegisteredOn Stamp `json:"registeredOn"`
	// Published is where the DPO's contact details are published, so a data
	// subject can reach them.
	Published string `json:"published"`
	// COPs are the Compliance Officers for Privacy, one line each.
	COPs []string `json:"cops"`
	// Notes is anything else.
	Notes string `json:"notes"`
}

// Settings are the figures the tool refuses to assert and asks the owner for,
// each labelled "check current rules" in the interface.
type Settings struct {
	// EmployeeThreshold and SensitiveThreshold are the registration
	// thresholds. They ship at the figures the Commission's own announcements
	// state for NPC Circular No. 2022-04, section 5, and they are editable
	// because the Commission has revised the registration rules before.
	EmployeeThreshold  int `json:"employeeThreshold"`
	SensitiveThreshold int `json:"sensitiveThreshold"`

	// RegistrationStatus is the organisation's own state: "registered",
	// "declared" (the sworn declaration filed by a controller or processor
	// that is not covered by mandatory registration), "none" or "unknown".
	RegistrationStatus string `json:"registrationStatus"`
	// RegistrationRef is the registration or declaration reference.
	RegistrationRef string `json:"registrationRef"`
	// RegistrationFiled is when it was filed, and RegistrationExpires when it
	// runs out. The tool ships no validity period: it warns on the date the
	// owner puts in and on nothing else.
	RegistrationFiled   Stamp `json:"registrationFiled"`
	RegistrationExpires Stamp `json:"registrationExpires"`

	// AnnualReportDue is the submission date for the annual security incident
	// report, from the Commission's current notice. NPC Circular 16-03
	// section 22 requires the report; the Commission has announced the date
	// by notice in past years rather than fixing one permanently, so this
	// tool asserts none.
	AnnualReportDue string `json:"annualReportDue"`

	// ManualReviewed is when the privacy manual was last reviewed, and
	// PIAReviewed when the privacy impact assessment was.
	ManualReviewed Stamp `json:"manualReviewed"`
	PIAReviewed    Stamp `json:"piaReviewed"`

	// Ticks are the checklist items the owner has marked done, by key.
	Ticks map[string]bool `json:"ticks"`
}

// Register is everything the tool holds, and everything in the data file.
//
// The breach register inside it is append-only: Incidents only ever grows, and
// the entries in it are never edited or removed by this package.
type Register struct {
	Org        Org        `json:"org"`
	DPO        DPO        `json:"dpo"`
	Settings   Settings   `json:"settings"`
	Activities []Activity `json:"activities"`
	Incidents  []Incident `json:"incidents"`
}

// New starts an empty pack.
func New() *Register {
	r := &Register{
		Activities: []Activity{},
		Incidents:  []Incident{},
		Settings: Settings{
			EmployeeThreshold:  DefaultEmployeeThreshold,
			SensitiveThreshold: DefaultSensitiveSubjectThreshold,
			RegistrationStatus: "unknown",
			Ticks:              map[string]bool{},
		},
	}
	return r
}

// Normalise tidies a register loaded from disk: fills in anything a
// hand-edited or older data file is missing, and trims every field.
//
// It does not touch a breach entry's reference, its RecordedAt, or any event,
// beyond trimming free text. An entry's identity and its timestamps are what
// the register is for.
func (r *Register) Normalise() {
	if r.Activities == nil {
		r.Activities = []Activity{}
	}
	if r.Incidents == nil {
		r.Incidents = []Incident{}
	}
	if r.Settings.Ticks == nil {
		r.Settings.Ticks = map[string]bool{}
	}
	if r.Settings.EmployeeThreshold <= 0 {
		r.Settings.EmployeeThreshold = DefaultEmployeeThreshold
	}
	if r.Settings.SensitiveThreshold <= 0 {
		r.Settings.SensitiveThreshold = DefaultSensitiveSubjectThreshold
	}
	switch r.Settings.RegistrationStatus {
	case "registered", "declared", "none", "unknown":
	default:
		r.Settings.RegistrationStatus = "unknown"
	}
	r.Settings.RegistrationRef = trimTo(r.Settings.RegistrationRef, MaxShortLen)
	r.Settings.AnnualReportDue = trimTo(r.Settings.AnnualReportDue, MaxShortLen)

	r.Org.Name = trimTo(r.Org.Name, MaxShortLen)
	r.Org.Trade = trimTo(r.Org.Trade, MaxShortLen)
	r.Org.Address = trimTo(r.Org.Address, MaxTextLen)
	r.Org.Registration = trimTo(r.Org.Registration, MaxShortLen)
	r.Org.Email = trimTo(r.Org.Email, MaxShortLen)
	r.Org.Phone = trimTo(r.Org.Phone, MaxShortLen)
	if r.Org.Headcount < 0 {
		r.Org.Headcount = 0
	}
	if r.Org.SensitiveSubjects < 0 {
		r.Org.SensitiveSubjects = 0
	}
	switch r.Org.RiskyProcessing {
	case "", "yes", "no", "unsure":
	default:
		r.Org.RiskyProcessing = "" // an unknown answer is no answer, never a "no"
	}

	r.DPO.Name = trimTo(r.DPO.Name, MaxShortLen)
	r.DPO.Position = trimTo(r.DPO.Position, MaxShortLen)
	r.DPO.Email = trimTo(r.DPO.Email, MaxShortLen)
	r.DPO.Phone = trimTo(r.DPO.Phone, MaxShortLen)
	r.DPO.Instrument = trimTo(r.DPO.Instrument, MaxTextLen)
	r.DPO.Published = trimTo(r.DPO.Published, MaxTextLen)
	r.DPO.Notes = trimTo(r.DPO.Notes, MaxTextLen)
	cops := make([]string, 0, len(r.DPO.COPs))
	for _, cop := range r.DPO.COPs {
		if cop = trimTo(cop, MaxShortLen); cop != "" && len(cops) < MaxList {
			cops = append(cops, cop)
		}
	}
	r.DPO.COPs = cops

	seen := map[string]bool{}
	activities := make([]Activity, 0, len(r.Activities))
	for i := range r.Activities {
		activity := r.Activities[i]
		activity.Normalise()
		if activity.Name == "" {
			continue
		}
		activity.ID = uniqueID(activity.ID, seen)
		seen[activity.ID] = true
		activities = append(activities, activity)
	}
	r.Activities = activities

	for i := range r.Incidents {
		r.Incidents[i].Title = trimTo(r.Incidents[i].Title, MaxShortLen)
		r.Incidents[i].Description = trimTo(r.Incidents[i].Description, MaxTextLen)
		r.Incidents[i].Systems = trimTo(r.Incidents[i].Systems, MaxTextLen)
		r.Incidents[i].Harm = trimTo(r.Incidents[i].Harm, MaxTextLen)
		r.Incidents[i].Measures = trimTo(r.Incidents[i].Measures, MaxTextLen)
		if r.Incidents[i].Events == nil {
			r.Incidents[i].Events = []Event{}
		}
		if r.Incidents[i].Activities == nil {
			r.Incidents[i].Activities = []string{}
		}
	}
}

// uniqueID keeps two activities with the same name apart.
func uniqueID(id string, taken map[string]bool) string {
	if id == "" {
		id = "activity"
	}
	if !taken[id] {
		return id
	}
	for n := 2; n < 1000; n++ {
		candidate := fmt.Sprintf("%s-%d", id, n)
		if !taken[candidate] {
			return candidate
		}
	}
	return id
}

// Activity finds a record of processing by ID.
func (r *Register) Activity(id string) (Activity, bool) {
	for _, activity := range r.Activities {
		if activity.ID == id {
			return activity, true
		}
	}
	return Activity{}, false
}

// PutActivity adds a record of processing or replaces one by ID.
//
// Unlike the breach register, the records of processing are meant to be
// edited: a record of processing activities is a live document that tracks
// what the business actually does, and freezing it would be wrong.
func (r *Register) PutActivity(activity Activity) (Activity, error) {
	// An edit arrives carrying the ID of the record it is editing. A new
	// record arrives with none, and gets one derived from its name — so two
	// activities called the same thing sit side by side rather than the
	// second silently replacing the first, which on a records-of-processing
	// table would lose a whole client account.
	fresh := strings.TrimSpace(activity.ID) == ""
	activity.Normalise()
	if err := activity.Validate(); err != nil {
		return Activity{}, err
	}
	activity.UpdatedAt = Now()

	if !fresh {
		for i := range r.Activities {
			if r.Activities[i].ID == activity.ID {
				r.Activities[i] = activity
				return activity, nil
			}
		}
	}
	if len(r.Activities) >= MaxActivities {
		return Activity{}, fmt.Errorf("this pack already holds %d processing activities, which is as many as the tool keeps in one file", MaxActivities)
	}
	taken := map[string]bool{}
	for _, existing := range r.Activities {
		taken[existing.ID] = true
	}
	activity.ID = uniqueID(activity.ID, taken)
	r.Activities = append(r.Activities, activity)
	return activity, nil
}

// RemoveActivity drops a record of processing.
func (r *Register) RemoveActivity(id string) bool {
	for i := range r.Activities {
		if r.Activities[i].ID == id {
			r.Activities = append(r.Activities[:i], r.Activities[i+1:]...)
			return true
		}
	}
	return false
}

// SetTick marks a checklist item done or undone.
func (r *Register) SetTick(key string, done bool) error {
	key = trimTo(key, MaxShortLen)
	if key == "" {
		return errors.New("which checklist item?")
	}
	if !knownTick(key) {
		return fmt.Errorf("%q is not a checklist item in this tool", key)
	}
	if r.Settings.Ticks == nil {
		r.Settings.Ticks = map[string]bool{}
	}
	if done {
		r.Settings.Ticks[key] = true
	} else {
		delete(r.Settings.Ticks, key)
	}
	return nil
}

// Review looks over the whole pack — every record of processing plus the
// register-wide questions — and says what is missing. It changes nothing.
func (r *Register) Review() []Finding {
	out := []Finding{}
	if r.Org.Name == "" {
		out = append(out, Finding{Level: "gap", Text: "The organisation's name is not filled in, so the generated privacy manual and any notification draft will carry a placeholder."})
	}
	if r.DPO.Name == "" {
		out = append(out, Finding{Level: "gap", Text: "No Data Protection Officer is recorded. Every personal information controller and processor must designate one.", Cite: "RA 10173 and its IRR; NPC Advisory No. 2017-01"})
	} else if r.DPO.Email == "" && r.DPO.Phone == "" {
		out = append(out, Finding{Level: "gap", Text: "The Data Protection Officer has no contact details recorded. A breach notification must carry them, and a data subject has to be able to reach the DPO.", Cite: "NPC Advisory No. 2017-01"})
	}
	if r.DPO.Name != "" && r.DPO.Instrument == "" {
		out = append(out, Finding{Level: "gap", Text: "The designation of the Data Protection Officer is not recorded anywhere — no board resolution, letter of appointment or office order. A designation nobody can produce is hard to evidence.", Cite: "NPC Advisory No. 2017-01"})
	}
	if len(r.Activities) == 0 {
		out = append(out, Finding{Level: "gap", Text: "There are no records of processing yet. Everything else in this pack is built from them: the registration triage counts individuals from your own figure against these records, and the privacy manual is written out of them."})
	}
	if r.Org.SensitiveSubjects == 0 {
		floor := 0
		for _, activity := range r.Activities {
			if activity.SensitiveSubjectCount > floor {
				floor = activity.SensitiveSubjectCount
			}
		}
		if floor > 0 {
			out = append(out, Finding{
				Level: "gap",
				Text:  fmt.Sprintf("The organisation-wide count of individuals whose sensitive personal information you process is not set. Your records of processing already show at least %d in a single activity, so the figure is not nought.", floor),
				Cite:  "NPC Circular No. 2022-04, s. 5",
			})
		}
	}
	if r.Settings.AnnualReportDue == "" {
		out = append(out, Finding{Level: "gap", Text: "The submission date for the annual security incident report is not set. This tool asserts none — take it from the Commission's current notice.", Cite: "NPC Circular 16-03, s. 22"})
	}
	for _, activity := range r.Activities {
		out = append(out, activity.Review()...)
	}
	return out
}

// CountFindings splits the review by level, for the summary strip.
func CountFindings(findings []Finding) map[string]int {
	counts := map[string]int{"gap": 0, "question": 0, "note": 0}
	for _, finding := range findings {
		counts[finding.Level]++
	}
	return counts
}

// SensitiveActivities is how many records of processing hold sensitive
// personal information, shown beside the registration triage.
func (r *Register) SensitiveActivities() int {
	n := 0
	for _, activity := range r.Activities {
		if activity.HasSensitive() {
			n++
		}
	}
	return n
}

// HasAutomated reports whether any record of processing involves automated
// decision-making or profiling.
func (r *Register) HasAutomated() bool {
	for _, activity := range r.Activities {
		if activity.Automated {
			return true
		}
	}
	return false
}

// OffshoreActivities lists the records of processing that transfer personal
// data outside the Philippines, by name.
func (r *Register) OffshoreActivities() []string {
	var out []string
	for _, activity := range r.Activities {
		if activity.Offshore {
			out = append(out, activity.Name)
		}
	}
	return out
}

// Display is a register entry prepared for the interface: the entry itself
// with its assessment beside it.
type Display struct {
	Incident   Incident   `json:"incident"`
	Assessment Assessment `json:"assessment"`
}

// Ledger is the whole breach register, newest entry first, each with its
// assessment as at asOf.
func (r *Register) Ledger(asOf Stamp, includeDrills bool) []Display {
	out := []Display{}
	for i := len(r.Incidents) - 1; i >= 0; i-- {
		incident := r.Incidents[i]
		if incident.Drill && !includeDrills {
			continue
		}
		out = append(out, Display{Incident: incident, Assessment: r.Assess(incident, asOf)})
	}
	return out
}

// Open is the entries that still have something owed on them, which is what
// the runbook screen opens on.
func (r *Register) Open(asOf Stamp) []Display {
	out := []Display{}
	for _, entry := range r.Ledger(asOf, true) {
		if entry.Assessment.CorrectedBy != "" {
			continue
		}
		if entry.Assessment.Verdict == "not-required" {
			continue
		}
		owed := false
		for _, step := range entry.Assessment.Steps {
			if step.Key == "annual" {
				continue
			}
			if !step.Done {
				owed = true
			}
		}
		if owed {
			out = append(out, entry)
		}
	}
	return out
}

// ParseRegistrationStatus reads the organisation's own registration state.
func ParseRegistrationStatus(raw string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "registered":
		return "registered", nil
	case "declared", "declaration", "sworn-declaration":
		return "declared", nil
	case "none", "not-filed":
		return "none", nil
	case "", "unknown":
		return "unknown", nil
	default:
		return "", fmt.Errorf("%q is not a registration state: use registered, declared, none or unknown", strings.TrimSpace(raw))
	}
}
