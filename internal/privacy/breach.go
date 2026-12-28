package privacy

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

// Answer is a three-way answer to one of the conditions that decide whether a
// personal data breach has to be notified.
//
// Three values and not two, deliberately. In the first hours of a breach the
// honest answer to "was it acquired by an unauthorised person?" is usually
// that nobody knows yet, and a register that forces a yes or a no at that
// point records a guess as a finding. Unknown is a real state and the clock
// runs through it.
type Answer string

const (
	Yes     Answer = "yes"
	No      Answer = "no"
	Unknown Answer = "unknown"
)

// ParseAnswer reads one of the three, defaulting an empty field to unknown.
func ParseAnswer(raw string) (Answer, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "yes", "y", "true":
		return Yes, nil
	case "no", "n", "false":
		return No, nil
	case "", "unknown", "unsure", "?":
		return Unknown, nil
	default:
		return "", fmt.Errorf("%q is not yes, no or unknown", strings.TrimSpace(raw))
	}
}

// EventKind is a thing that happened in the handling of an incident and that
// the register records.
type EventKind string

const (
	EventContained       EventKind = "contained"
	EventNotifiedNPC     EventKind = "notified-npc"
	EventNotifiedSubject EventKind = "notified-subjects"
	EventFullReport      EventKind = "full-report"
	EventAssessed        EventKind = "assessed"
	EventNote            EventKind = "note"
)

// EventLabel names an event kind in the interface.
func EventLabel(k EventKind) string {
	switch k {
	case EventContained:
		return "Breach contained"
	case EventNotifiedNPC:
		return "Notified the National Privacy Commission"
	case EventNotifiedSubject:
		return "Notified the affected data subjects"
	case EventFullReport:
		return "Submitted the full report"
	case EventAssessed:
		return "Assessment completed"
	case EventNote:
		return "Note"
	default:
		return string(k)
	}
}

// ParseEventKind reads an event kind.
func ParseEventKind(raw string) (EventKind, error) {
	k := EventKind(strings.ToLower(strings.TrimSpace(raw)))
	switch k {
	case EventContained, EventNotifiedNPC, EventNotifiedSubject, EventFullReport, EventAssessed, EventNote:
		return k, nil
	default:
		return "", fmt.Errorf("%q is not something this register records", strings.TrimSpace(raw))
	}
}

// Event is one line appended to an incident. Events are only ever added: the
// slice on an incident grows and nothing in this package shortens it.
type Event struct {
	// RecordedAt is when this line was written, from the machine's clock.
	// It is never read from a request.
	RecordedAt Stamp `json:"recordedAt"`
	// At is when the thing being recorded actually happened, as stated by
	// the person recording it. It may be in the past — a notification sent at
	// four in the morning gets written up at nine — and it may not be in the
	// future.
	At   Stamp     `json:"at"`
	Kind EventKind `json:"kind"`
	Note string    `json:"note"`
	// By is who recorded it, in their own words. Free text: this tool has no
	// accounts and cannot verify a name, and it does not pretend to.
	By string `json:"by"`
}

// Lag is how long after the event the line was written.
func (e Event) Lag() time.Duration {
	if e.At.Zero() || e.RecordedAt.Zero() {
		return 0
	}
	return e.RecordedAt.Sub(e.At)
}

// Incident is one entry in the personal data breach register: a security
// incident or a personal data breach, or a drill of one.
//
// An entry is immutable once appended. Nothing in this package edits a saved
// incident's fields or removes it from the register. A mistake is put right by
// appending a correcting entry that names the one it corrects; both stay
// visible, because a register whose entries can be rewritten is evidence of
// nothing.
type Incident struct {
	// Ref is assigned by the register — PDB-2026-001, or DRILL-2026-001 for a
	// drill. It is never chosen by the person making the entry.
	Ref string `json:"ref"`
	// RecordedAt is when the entry was written, from the machine's clock.
	RecordedAt Stamp `json:"recordedAt"`
	// Drill marks an exercise. A drill is kept in the same register, numbered
	// separately, counted separately, and never included in the annual report
	// of actual incidents.
	Drill bool `json:"drill"`

	Title string `json:"title"`
	// Discovered is when the organisation knew of, or had reasonable belief
	// in, the breach. The seventy-two hours run from here.
	Discovered  Stamp  `json:"discovered"`
	Description string `json:"description"`
	// Activities are the IDs of the records of processing this touched.
	Activities []string `json:"activities"`
	// Systems is what was affected, in the owner's own words.
	Systems string `json:"systems"`
	// Subjects is the number of affected data subjects, best estimate at the
	// time of the entry. Zero means not yet estimated.
	Subjects int `json:"subjects"`

	// The three conditions. All three must concur for notification to be
	// mandatory — RA 10173, s. 20(f); IRR, Rule IX, s. 38; NPC Circular 16-03.
	Sensitive   Answer `json:"sensitive"`
	Acquired    Answer `json:"acquired"`
	SeriousHarm Answer `json:"seriousHarm"`
	// Harm is the reasoning behind the third condition. It is the part a
	// regulator reads, and the part nobody writes down at the time.
	Harm string `json:"harm"`
	// Measures are the steps taken to address the breach, which the
	// notification itself must describe.
	Measures string `json:"measures"`

	// Corrects names an earlier entry this one puts right. The earlier entry
	// stays in the register.
	Corrects string `json:"corrects,omitempty"`

	Events []Event `json:"events"`
}

// correctedBy is derived at read time rather than stored, so nothing has to be
// written back onto an entry that is supposed to be immutable.
func (r *Register) correctedBy(ref string) string {
	for _, incident := range r.Incidents {
		if incident.Corrects == ref {
			return incident.Ref
		}
	}
	return ""
}

// Condition is one of the three tests, as the assessment reports it.
type Condition struct {
	Key    string `json:"key"`
	Text   string `json:"text"`
	Answer Answer `json:"answer"`
	Cite   string `json:"cite"`
}

// Step is one action in the seventy-two hour runbook, with whether the
// register shows it done.
type Step struct {
	Key  string `json:"key"`
	Text string `json:"text"`
	Cite string `json:"cite,omitempty"`
	Done bool   `json:"done"`
	// At is when the register says it was done.
	At Stamp `json:"at"`
	// Due is the deadline for this step, where there is one.
	Due Stamp `json:"due,omitempty"`
	// Late is a step recorded after its due date; Overdue one not done and
	// past it. Both are read against the due date shown, so a full report
	// whose clock now runs from discovery says so rather than showing a tick.
	Late    bool `json:"late,omitempty"`
	Overdue bool `json:"overdue,omitempty"`
}

// Assessment is what the runbook says about one incident at a given moment.
type Assessment struct {
	Ref   string `json:"ref"`
	Drill bool   `json:"drill"`
	AsOf  Stamp  `json:"asOf"`

	// Verdict is "required", "not-required" or "assume-required".
	Verdict    string      `json:"verdict"`
	Headline   string      `json:"headline"`
	Conditions []Condition `json:"conditions"`

	// Deadline is Discovered + 72 hours.
	Deadline Stamp `json:"deadline"`
	// RemainingText is the time left, or how far past it is, in hours.
	RemainingText string `json:"remainingText"`
	// Overdue is true once the deadline has passed with no notification
	// recorded.
	Overdue bool `json:"overdue"`
	// FullReportDue is five days from discovery for an incident discovered on
	// or after FullReportFromDiscoverySince (NPC Advisory No. 2026-02). For an
	// earlier incident it keeps the tool's earlier reading: five days from the
	// notification where one is recorded, and from knowledge until then.
	FullReportDue  Stamp  `json:"fullReportDue"`
	FullReportFrom string `json:"fullReportFrom"`

	// NoDelay is set where the circular leaves no room to delay notification
	// at all, with the reason.
	NoDelay    bool   `json:"noDelay"`
	NoDelayWhy string `json:"noDelayWhy"`

	// RecordLag is how long after the stated discovery the entry itself was
	// written. Shown always: an entry written four days after the fact is a
	// fact about the register that the register must not hide.
	RecordLagText string `json:"recordLagText"`

	Steps []Step `json:"steps"`
	// Gaps are the things the notification itself must contain and that the
	// entry does not yet carry.
	Gaps []string `json:"gaps"`

	// CorrectedBy names a later entry that corrects this one, if any.
	CorrectedBy string `json:"correctedBy,omitempty"`
}

// notifiable decides the three-condition test.
//
// RA 10173, s. 20(f), the Implementing Rules and Regulations Rule IX s. 38,
// and NPC Circular 16-03 require notification where all three concur:
// sensitive personal information or information that may be used to enable
// identity fraud is involved; there is reason to believe it may have been
// acquired by an unauthorised person; and the personal information controller
// or the Commission believes the acquisition is likely to give rise to a real
// risk of serious harm to an affected data subject.
//
// A definite no to any one of them means notification is not mandatory on this
// test. Anything short of a definite no, with no yes-yes-yes either, leaves
// the question open — and the Commission is to be notified on the information
// available even where the full extent of the breach is not yet known, so the
// open state is "assume it is required and keep the clock running", never
// "wait and see".
func notifiable(sensitive, acquired, harm Answer) (verdict, headline string) {
	if sensitive == No || acquired == No || harm == No {
		return "not-required", "Notification is not mandatory on the three-condition test — one condition is answered no. The incident still belongs in this register and in the annual report."
	}
	if sensitive == Yes && acquired == Yes && harm == Yes {
		return "required", "All three conditions concur. The Commission and the affected data subjects must be notified within 72 hours of knowledge of the breach."
	}
	return "assume-required", "At least one condition is still unknown. Treat notification as required and keep the clock running: the Commission is to be notified on the information available even where the full extent is not yet known."
}

// Assess runs the runbook over one incident as at a given moment.
func (r *Register) Assess(incident Incident, asOf Stamp) Assessment {
	if asOf.Zero() {
		asOf = Now()
	}
	out := Assessment{
		Ref:         incident.Ref,
		Drill:       incident.Drill,
		AsOf:        asOf,
		CorrectedBy: r.correctedBy(incident.Ref),
	}
	out.Verdict, out.Headline = notifiable(incident.Sensitive, incident.Acquired, incident.SeriousHarm)

	out.Conditions = []Condition{
		{
			Key:    "sensitive",
			Text:   "Sensitive personal information, or other information that may be used to enable identity fraud, is involved.",
			Answer: incident.Sensitive,
			Cite:   "RA 10173, s. 20(f); NPC Circular 16-03",
		},
		{
			Key:    "acquired",
			Text:   "There is reason to believe the information may have been acquired by an unauthorised person.",
			Answer: incident.Acquired,
			Cite:   "RA 10173, s. 20(f); NPC Circular 16-03",
		},
		{
			Key:    "harm",
			Text:   "The unauthorised acquisition is likely to give rise to a real risk of serious harm to an affected data subject.",
			Answer: incident.SeriousHarm,
			Cite:   "RA 10173, s. 20(f); NPC Circular 16-03",
		},
	}

	// The clock.
	if !incident.Discovered.Zero() {
		out.Deadline = incident.Discovered.Add(BreachNotifyHours * time.Hour)
		remaining := out.Deadline.Sub(asOf)
		if remaining >= 0 {
			out.RemainingText = HumanDuration(remaining) + " left of the 72 hours"
		} else {
			out.RemainingText = HumanDuration(-remaining) + " past the 72 hours"
		}
		if !incident.RecordedAt.Zero() {
			lag := incident.RecordedAt.Sub(incident.Discovered)
			if lag > 0 {
				out.RecordLagText = "This entry was written " + HumanDuration(lag) + " after the stated time of discovery."
			} else {
				out.RecordLagText = "This entry was written at the time of discovery."
			}
		}
	}

	// Which steps the register shows done.
	done := map[EventKind]Stamp{}
	for _, event := range incident.Events {
		if _, already := done[event.Kind]; !already {
			when := event.At
			if when.Zero() {
				when = event.RecordedAt
			}
			done[event.Kind] = when
		}
	}
	npcAt, npcDone := done[EventNotifiedNPC]
	subjectsAt, subjectsDone := done[EventNotifiedSubject]
	fullAt, fullDone := done[EventFullReport]
	containedAt, containedDone := done[EventContained]
	assessedAt, assessedDone := done[EventAssessed]

	out.Overdue = !incident.Discovered.Zero() && out.Verdict != "not-required" &&
		asOf.After(out.Deadline) && !(npcDone && subjectsDone)

	// The full report: five days from discovery since NPC Advisory No.
	// 2026-02; an older incident keeps the reading it was recorded under.
	switch {
	case !incident.Discovered.Zero() && !incident.Discovered.Time().Before(FullReportFromDiscoverySince):
		out.FullReportDue = incident.Discovered.AddDays(BreachFullReportDays)
		out.FullReportFrom = "five days from the discovery of the breach (NPC Advisory No. 2026-02). A request to the Commission for an exemption, postponement, alternative notification or more time does not stop this clock unless the Commission acts on it in writing; check NPC Circular 16-03 as well"
	case npcDone:
		out.FullReportDue = npcAt.AddDays(BreachFullReportDays)
		out.FullReportFrom = "five days from the notification recorded on " + npcAt.Day()
	case !incident.Discovered.Zero():
		out.FullReportDue = incident.Discovered.AddDays(BreachFullReportDays)
		out.FullReportFrom = "five days counted from the date of knowledge, until a notification is recorded — the circular counts it from the notification, and the Commission may allow more time"
	}

	// Where the circular leaves no room to delay at all.
	switch {
	case incident.Subjects >= BreachNoDelaySubjects:
		out.NoDelay = true
		out.NoDelayWhy = fmt.Sprintf("%d data subjects are affected. NPC Circular 16-03 allows no delay in notification where the breach involves at least %d data subjects.", incident.Subjects, BreachNoDelaySubjects)
	case incident.Sensitive == Yes && incident.SeriousHarm == Yes:
		out.NoDelay = true
		out.NoDelayWhy = "Sensitive personal information is involved and the disclosure is assessed as likely to harm a data subject. NPC Circular 16-03 allows no delay in notification in that case."
	}

	out.Steps = []Step{
		{
			Key:  "contain",
			Text: "Contain the breach and secure the system: stop the loss, close the access, preserve the evidence.",
			Cite: "NPC Circular 16-03", Done: containedDone, At: containedAt,
		},
		{
			Key:  "assess",
			Text: "Assess the three conditions and write down the reasoning on the third — the real risk of serious harm. That reasoning is what the Commission reads.",
			Cite: "RA 10173, s. 20(f); NPC Circular 16-03", Done: assessedDone, At: assessedAt,
		},
		{
			Key:  "notify-npc",
			Text: "Notify the National Privacy Commission through " + BreachChannel + ", on the information available, even if the full extent of the breach is not yet known. If you ask the Commission for an exemption, a postponement, another way of notifying or more time, keep to every deadline until it answers in writing: its silence is not approval. Do not ask for an exemption together with a postponement or with alternative notification for the same breach; conflicting requests may all be refused.",
			Cite: "IRR of RA 10173, Rule IX, s. 38; NPC Circular 16-03; NPC Advisory No. 2026-02",
			Done: npcDone, At: npcAt, Due: out.Deadline,
		},
		{
			Key:  "notify-subjects",
			Text: "Notify the affected data subjects, describing the nature of the breach, the personal data possibly involved, and the measures taken to address it.",
			Cite: "RA 10173, s. 20(f); IRR, Rule IX, s. 38; NPC Circular 16-03",
			Done: subjectsDone, At: subjectsAt, Due: out.Deadline,
		},
		{
			Key:  "full-report",
			Text: "Submit the full report through " + BreachChannel + ". The Commission may allow more time, but only its written answer does: a pending request does not stop the clock.",
			Cite: "NPC Circular 16-03; NPC Advisory No. 2026-02",
			Done: fullDone, At: fullAt, Due: out.FullReportDue,
		},
		{
			Key:  "annual",
			Text: "Carry this incident into the annual security incident report for " + yearText(incident.Discovered) + ", whether or not it required notification.",
			Cite: "NPC Circular 16-03, s. 22",
			Done: false,
		},
	}
	if out.Verdict == "not-required" {
		out.Steps[2].Text = "Notification is not mandatory on the three-condition test. Keep the assessment that reached that conclusion: it is the answer to the question of why you did not notify."
		out.Steps[2].Due = Stamp{}
		out.Steps[3].Due = Stamp{}
	} else {
		for i := range out.Steps {
			step := &out.Steps[i]
			if step.Due.Zero() {
				continue
			}
			step.Late = step.Done && step.At.After(step.Due)
			step.Overdue = !step.Done && asOf.After(step.Due)
		}
	}

	// What the notification itself has to contain and the entry does not have.
	if incident.Discovered.Zero() {
		out.Gaps = append(out.Gaps, "No time of discovery, so the 72 hours cannot be counted. This is the single most important field in the entry.")
	}
	if strings.TrimSpace(incident.Description) == "" {
		out.Gaps = append(out.Gaps, "No description of the nature of the breach, which the notification must describe.")
	}
	if len(incident.Activities) == 0 && strings.TrimSpace(incident.Systems) == "" {
		out.Gaps = append(out.Gaps, "Nothing records which personal data was possibly involved — neither a record of processing nor a system.")
	}
	if strings.TrimSpace(incident.Measures) == "" {
		out.Gaps = append(out.Gaps, "No measures taken to address the breach, which the notification must describe.")
	}
	if out.Verdict != "not-required" && strings.TrimSpace(incident.Harm) == "" {
		out.Gaps = append(out.Gaps, "No reasoning on the real risk of serious harm. Write it down now rather than reconstruct it later.")
	}
	if r.DPO.Name == "" || r.DPO.Email == "" {
		out.Gaps = append(out.Gaps, "The notification must carry the name and contact details of the Data Protection Officer, and the DPO pack does not have them yet.")
	}
	return out
}

func yearText(s Stamp) string {
	if s.Zero() {
		return "the year of the breach"
	}
	return fmt.Sprintf("%d", s.Year())
}

// nextRef works out the reference for a new entry: PDB or DRILL, the year of
// the entry, and the next number in that year.
func (r *Register) nextRef(drill bool, at Stamp) string {
	prefix := "PDB"
	if drill {
		prefix = "DRILL"
	}
	year := at.Year()
	highest := 0
	want := fmt.Sprintf("%s-%d-", prefix, year)
	for _, incident := range r.Incidents {
		if !strings.HasPrefix(incident.Ref, want) {
			continue
		}
		var n int
		if _, err := fmt.Sscanf(incident.Ref[len(want):], "%d", &n); err == nil && n > highest {
			highest = n
		}
	}
	return fmt.Sprintf("%s%03d", want, highest+1)
}

// Append adds an entry to the breach register.
//
// The entry's reference and its RecordedAt come from the register and the
// machine's clock, not from the caller: whatever the request said about either
// is discarded. Nothing already in the register is touched.
func (r *Register) Append(incident Incident) (Incident, error) {
	if len(r.Incidents) >= MaxIncidents {
		return Incident{}, fmt.Errorf("this register already holds %d entries, which is as many as the tool keeps in one file", MaxIncidents)
	}
	now := Now()

	incident.Title = trimTo(incident.Title, MaxShortLen)
	incident.Description = trimTo(incident.Description, MaxTextLen)
	incident.Systems = trimTo(incident.Systems, MaxTextLen)
	incident.Harm = trimTo(incident.Harm, MaxTextLen)
	incident.Measures = trimTo(incident.Measures, MaxTextLen)
	incident.Corrects = trimTo(incident.Corrects, MaxShortLen)

	if incident.Title == "" {
		return Incident{}, errors.New("an entry needs a short title — what happened, in a line")
	}
	for _, field := range []*Answer{&incident.Sensitive, &incident.Acquired, &incident.SeriousHarm} {
		parsed, err := ParseAnswer(string(*field))
		if err != nil {
			return Incident{}, err
		}
		*field = parsed
	}
	if incident.Subjects < 0 || incident.Subjects > MaxSubjects {
		return Incident{}, fmt.Errorf("a count of affected data subjects must be between nought and %d", MaxSubjects)
	}
	if incident.Discovered.After(now) {
		return Incident{}, errors.New("the time of discovery is in the future — an entry cannot record knowledge the organisation does not have yet")
	}
	if incident.Corrects != "" {
		original, ok := r.Incident(incident.Corrects)
		if !ok {
			return Incident{}, fmt.Errorf("there is no entry %s in this register to correct", incident.Corrects)
		}
		if original.Drill != incident.Drill {
			return Incident{}, errors.New("a drill cannot correct a real entry, and a real entry cannot correct a drill")
		}
		if existing := r.correctedBy(incident.Corrects); existing != "" {
			return Incident{}, fmt.Errorf("%s has already been corrected by %s — correct that entry instead, so the chain stays readable", incident.Corrects, existing)
		}
	}

	activities := make([]string, 0, len(incident.Activities))
	for _, id := range incident.Activities {
		if id = trimTo(id, MaxShortLen); id != "" && len(activities) < MaxList {
			activities = append(activities, id)
		}
	}
	incident.Activities = activities
	incident.Events = []Event{}

	incident.RecordedAt = now
	incident.Ref = r.nextRef(incident.Drill, now)
	r.Incidents = append(r.Incidents, incident)
	return incident, nil
}

// AppendEvent adds a line to an entry. Nothing already recorded changes.
func (r *Register) AppendEvent(ref string, event Event) (Event, error) {
	index := -1
	for i := range r.Incidents {
		if r.Incidents[i].Ref == ref {
			index = i
			break
		}
	}
	if index < 0 {
		return Event{}, fmt.Errorf("there is no entry %s in this register", ref)
	}
	if len(r.Incidents[index].Events) >= MaxList {
		return Event{}, fmt.Errorf("entry %s already has %d lines, which is as many as the tool keeps", ref, MaxList)
	}

	kind, err := ParseEventKind(string(event.Kind))
	if err != nil {
		return Event{}, err
	}
	now := Now()
	line := Event{
		RecordedAt: now,
		Kind:       kind,
		At:         event.At,
		Note:       trimTo(event.Note, MaxTextLen),
		By:         trimTo(event.By, MaxShortLen),
	}
	if line.At.Zero() {
		line.At = now
	}
	if line.At.After(now) {
		return Event{}, errors.New("that time is in the future — a register records what has happened, not what is planned")
	}
	discovered := r.Incidents[index].Discovered
	if !discovered.Zero() && line.At.Before(discovered) {
		return Event{}, fmt.Errorf("that time is before the breach was discovered on %s — check which of the two dates is wrong", discovered.String())
	}
	if kind == EventNote && line.Note == "" {
		return Event{}, errors.New("a note needs something in it")
	}
	r.Incidents[index].Events = append(r.Incidents[index].Events, line)
	return line, nil
}

// Incident finds an entry by reference.
func (r *Register) Incident(ref string) (Incident, bool) {
	for _, incident := range r.Incidents {
		if incident.Ref == ref {
			return incident, true
		}
	}
	return Incident{}, false
}

// AnnualReport is the summary NPC Circular 16-03 section 22 asks for: every
// security incident and personal data breach in a calendar year, including the
// ones that did not require notification.
type AnnualReport struct {
	Year int `json:"year"`
	// Entries are the real entries for the year, newest first. Drills are
	// never in here.
	Entries []Assessment `json:"entries"`
	Total   int          `json:"total"`
	// Notifiable is the count whose three conditions concur, and Open the
	// count still unresolved.
	Notifiable  int `json:"notifiable"`
	Undecided   int `json:"undecided"`
	NotRequired int `json:"notRequired"`
	Overdue     int `json:"overdue"`
	Drills      int `json:"drills"`
	// DueNote is the submission date, which the owner sets from the
	// Commission's current notice. The tool asserts none.
	DueNote string `json:"dueNote"`
}

// Annual builds the year's summary.
func (r *Register) Annual(year int, asOf Stamp) AnnualReport {
	out := AnnualReport{Year: year, Entries: []Assessment{}, DueNote: r.Settings.AnnualReportDue}
	for i := len(r.Incidents) - 1; i >= 0; i-- {
		incident := r.Incidents[i]
		when := incident.Discovered
		if when.Zero() {
			when = incident.RecordedAt
		}
		if when.Year() != year {
			continue
		}
		if incident.Drill {
			out.Drills++
			continue
		}
		assessment := r.Assess(incident, asOf)
		out.Entries = append(out.Entries, assessment)
		out.Total++
		switch assessment.Verdict {
		case "required":
			out.Notifiable++
		case "assume-required":
			out.Undecided++
		default:
			out.NotRequired++
		}
		if assessment.Overdue {
			out.Overdue++
		}
	}
	return out
}
