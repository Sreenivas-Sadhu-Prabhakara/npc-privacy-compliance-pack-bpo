package privacy

import "fmt"

// Trigger is one reason registration with the Commission is or is not
// mandatory, with the figure it turned on and the provision behind it.
type Trigger struct {
	Key  string `json:"key"`
	Text string `json:"text"`
	// Met is whether this trigger is satisfied.
	Met bool `json:"met"`
	// Known is whether the organisation has given the tool enough to answer.
	Known bool   `json:"known"`
	Cite  string `json:"cite"`
}

// Triage is what the tool can say about whether the organisation must register
// its data processing systems and its Data Protection Officer.
//
// It is a triage and not a determination. It reports which named criterion is
// met on the figures the owner has given, and says plainly where it cannot
// answer. Whether an organisation must register is a question for the
// Commission and for counsel.
type Triage struct {
	// Verdict is "required", "not-required-on-these-criteria" or "unknown".
	Verdict  string `json:"verdict"`
	Headline string `json:"headline"`
	// Advice is what to do next on this verdict.
	Advice   string    `json:"advice"`
	Triggers []Trigger `json:"triggers"`
	// Status is the organisation's own recorded state, and StatusNote what
	// the tool makes of the combination.
	Status     string `json:"status"`
	StatusNote string `json:"statusNote"`
	// Expiring is set where a recorded registration or declaration has an
	// expiry date that has passed or is near.
	Expiring string `json:"expiring,omitempty"`
}

// Triage answers the registration question from the owner's own figures.
func (r *Register) Triage(asOf Stamp) Triage {
	if asOf.Zero() {
		asOf = Now()
	}
	out := Triage{Status: r.Settings.RegistrationStatus}

	headcount := Trigger{
		Key:   "headcount",
		Text:  fmt.Sprintf("The organisation employs %d persons; the threshold is %d or more.", r.Org.Headcount, r.Settings.EmployeeThreshold),
		Met:   r.Org.Headcount >= r.Settings.EmployeeThreshold,
		Known: r.Org.Headcount > 0,
		Cite:  "NPC Circular No. 2022-04, s. 5",
	}
	if !headcount.Known {
		headcount.Text = "The organisation's headcount is not filled in; the threshold is " + fmt.Sprint(r.Settings.EmployeeThreshold) + " persons or more."
	}

	sensitive := Trigger{
		Key:   "sensitive",
		Text:  fmt.Sprintf("Sensitive personal information of %d individuals is processed; the threshold is %d or more.", r.Org.SensitiveSubjects, r.Settings.SensitiveThreshold),
		Met:   r.Org.SensitiveSubjects >= r.Settings.SensitiveThreshold,
		Known: r.Org.SensitiveSubjects > 0 || r.SensitiveActivities() == 0,
		Cite:  "NPC Circular No. 2022-04, s. 5",
	}
	if !sensitive.Known {
		sensitive.Text = fmt.Sprintf("%d of your records of processing hold sensitive personal information, but the organisation-wide count of individuals is not filled in; the threshold is %d or more.", r.SensitiveActivities(), r.Settings.SensitiveThreshold)
	}

	automated := Trigger{
		Key:   "automated",
		Text:  "A data processing system involving automated decision-making or profiling is recorded. Such a system is to be registered in every case, whatever the headcount.",
		Met:   r.HasAutomated(),
		Known: true,
		Cite:  "NPC Circular No. 2022-04",
	}
	if !automated.Met {
		automated.Text = "No record of processing is marked as involving automated decision-making or profiling."
	}

	// NPC Circular No. 2022-04, s. 5 (c): processing likely to pose a risk to
	// the rights and freedoms of data subjects, whatever the headcount. The
	// tool cannot judge it, so it asks, and treats "not sure" as unanswered.
	risk := Trigger{
		Key:   "risk",
		Known: r.Org.RiskyProcessing == "yes" || r.Org.RiskyProcessing == "no",
		Met:   r.Org.RiskyProcessing == "yes",
		Cite:  "NPC Circular No. 2022-04, s. 5",
	}
	switch r.Org.RiskyProcessing {
	case "yes":
		risk.Text = "You have answered that the organisation processes personal data likely to pose a risk to the rights and freedoms of data subjects. That criterion applies whatever the headcount."
	case "no":
		risk.Text = "You have answered that the organisation's processing is not likely to pose a risk to the rights and freedoms of data subjects. That is your judgement, not the tool's; read the circular's wording before you rely on it."
	case "unsure":
		risk.Text = "You are not sure whether the organisation's processing is likely to pose a risk to the rights and freedoms of data subjects. That criterion applies whatever the headcount."
	default:
		risk.Text = "Not answered yet: is any of the organisation's processing likely to pose a risk to the rights and freedoms of data subjects? That criterion applies whatever the headcount."
	}

	out.Triggers = []Trigger{headcount, sensitive, risk, automated}

	switch {
	case headcount.Met || sensitive.Met || risk.Met || automated.Met:
		out.Verdict = "required"
		out.Headline = "On the figures you have given, registration with the National Privacy Commission appears to be mandatory."
		out.Advice = "Register the data processing systems and the Data Protection Officer through the NPC Registration System, the Commission's online platform — since 3 February 2023 the Commission does not accept registration through other channels. A newly implemented data processing system is to be registered within " + fmt.Sprint(NewSystemRegistrationDays) + " days of the date it starts operating."
	case !headcount.Known || !sensitive.Known:
		out.Verdict = "unknown"
		out.Headline = "The tool cannot answer yet: one of the two figures the criteria are counted on is missing."
		out.Advice = "Fill in the headcount and the number of individuals whose sensitive personal information you process. Both are counted across the organisation, not per activity, and the tool will not guess either of them."
	case r.Org.RiskyProcessing == "unsure":
		out.Verdict = "unknown"
		out.Headline = "The tool cannot answer: you are not sure whether your processing is likely to pose a risk to the rights and freedoms of data subjects."
		out.Advice = "That criterion in NPC Circular No. 2022-04, s. 5 applies whatever the headcount, and this tool cannot judge it for you. Register, or ask the National Privacy Commission. Do not file the sworn declaration of exemption while this is open."
	case !risk.Known:
		out.Verdict = "unknown"
		out.Headline = "The tool cannot answer yet: the third criterion, processing likely to pose a risk to the rights and freedoms of data subjects, is not answered."
		out.Advice = "Answer the risk question under Data & settings. NPC Circular No. 2022-04, s. 5 makes registration mandatory on that criterion whatever the headcount, so being below 250 persons and 1,000 individuals is not enough on its own."
	default:
		out.Verdict = "not-required-on-these-criteria"
		out.Headline = "On the figures you have given, none of the criteria this tool checks is met."
		out.Advice = "A personal information controller or processor that meets none of the criteria in NPC Circular No. 2022-04, s. 5 must instead file the Sworn Declaration and Undertaking for Exemption (Annex 1 of the circular) — that filing is itself required — and may register voluntarily. The Data Protection Officer, the records of processing, the security measures and the breach duties all still apply."
	}

	switch r.Settings.RegistrationStatus {
	case "registered":
		out.StatusNote = "You have recorded that the organisation is registered."
		if out.Verdict == "not-required-on-these-criteria" {
			out.StatusNote += " Voluntary registration is open to a controller or processor below the thresholds, so there is nothing inconsistent in that."
		}
	case "declared":
		out.StatusNote = "You have recorded that a sworn declaration has been filed."
		if out.Verdict == "required" {
			out.StatusNote += " That does not meet a mandatory registration duty: the sworn declaration is for a controller or processor that is not covered by one."
		}
		if out.Verdict == "unknown" {
			out.StatusNote += " Until every criterion is answered, including the risk criterion, the tool cannot say the declaration was the right filing; if any criterion applies, it does not meet the registration duty."
		}
	case "none":
		out.StatusNote = "You have recorded that nothing has been filed with the Commission."
		if out.Verdict == "required" {
			out.StatusNote += " On your own figures something is owed. The Commission has issued show-cause orders to businesses that did not register."
		}
	default:
		out.StatusNote = "The organisation's own registration state is not recorded."
	}

	if !r.Settings.RegistrationExpires.Zero() {
		days := int(r.Settings.RegistrationExpires.Sub(asOf).Hours() / 24)
		switch {
		case days < 0:
			out.Expiring = fmt.Sprintf("The registration or declaration you recorded expired %d days ago, on %s.", -days, r.Settings.RegistrationExpires.Day())
		case days <= 60:
			out.Expiring = fmt.Sprintf("The registration or declaration you recorded expires in %d days, on %s.", days, r.Settings.RegistrationExpires.Day())
		}
	}
	return out
}

// Item is one line of a checklist, with the basis it rests on.
type Item struct {
	Key  string `json:"key"`
	Text string `json:"text"`
	// Basis is "statute" where a named instrument requires it, "guidance"
	// where an NPC advisory or circular sets it out, and "practice" where it
	// is this tool's own suggestion and nothing more.
	Basis string `json:"basis"`
	Cite  string `json:"cite,omitempty"`
	Done  bool   `json:"done"`
}

// registrationItems is the registration checklist: what a small BPO has to put
// together before it can file, and what filing involves.
//
// Nothing here is a form number or a fee. The Commission's registration runs
// through its own online system and the fields it asks for are the system's,
// not this tool's, to state.
var registrationItems = []Item{
	{Key: "reg-dpo", Basis: "statute", Cite: "RA 10173 and its IRR; NPC Advisory No. 2017-01",
		Text: "Designate a Data Protection Officer in writing, before you file: the registration covers the DPO as well as the data processing systems."},
	{Key: "reg-inventory", Basis: "practice",
		Text: "Write down every data processing system you run, under the names you use internally. The records of processing in this tool are that inventory; the registration asks for the systems, so the inventory has to exist first."},
	{Key: "reg-count-head", Basis: "guidance", Cite: "NPC Circular No. 2022-04, s. 5",
		Text: "Count the persons the organisation employs, and keep the basis of the count. This is one of the two numeric thresholds; the risk criterion below applies whatever the count."},
	{Key: "reg-count-sensitive", Basis: "guidance", Cite: "NPC Circular No. 2022-04, s. 5",
		Text: "Count the individuals whose sensitive personal information you process, across the whole organisation and without counting the same person twice. This is the other numeric threshold, and it is the one that catches a small BPO on a healthcare or financial account."},
	{Key: "reg-risk", Basis: "guidance", Cite: "NPC Circular No. 2022-04, s. 5",
		Text: "Decide whether any of your processing is likely to pose a risk to the rights and freedoms of data subjects. That criterion makes registration mandatory whatever the headcount. If you are not sure, register or ask the Commission; do not file the sworn declaration of exemption."},
	{Key: "reg-automated", Basis: "guidance", Cite: "NPC Circular No. 2022-04",
		Text: "Identify any system involving automated decision-making or profiling. Such a system is registered in every case, whatever the headcount."},
	{Key: "reg-account", Basis: "practice",
		Text: "Create the account on the NPC Registration System. Since 3 February 2023 the Commission does not accept registration through other channels."},
	{Key: "reg-file", Basis: "guidance", Cite: "NPC Circular No. 2022-04",
		Text: "File the registration, or — only if none of the criteria applies — the Sworn Declaration and Undertaking for Exemption at Annex 1 of the circular, which is notarised. One or the other is required."},
	{Key: "reg-new-systems", Basis: "guidance", Cite: "NPC Circular No. 2022-04",
		Text: "Set a habit for new systems: a newly implemented data processing system is to be registered within twenty days of the date it starts operating. That window is short enough to miss while a project is still being signed off."},
	{Key: "reg-renew", Basis: "practice",
		Text: "Record the date your registration or declaration runs out and put the renewal in the diary. This tool ships no validity period of its own — confirm the current one with the Commission and type it in."},
	{Key: "reg-confirm", Basis: "practice",
		Text: "Confirm the thresholds and the mechanics against the Commission's current circular before you rely on this triage. NPC Circular No. 2022-04 replaced NPC Circular 17-01 within six years of it being issued."},
}

// dpoItems is the Data Protection Officer appointment pack.
//
// The duties and the arrangements come from NPC Advisory No. 2017-01
// (Designation of Data Protection Officers, 14 March 2017) and from the Act
// and its Implementing Rules and Regulations. Where this tool is adding a
// practical step of its own it says so.
var dpoItems = []Item{
	{Key: "dpo-designate", Basis: "statute", Cite: "RA 10173 and its IRR; NPC Advisory No. 2017-01",
		Text: "Designate a Data Protection Officer. Every personal information controller and every personal information processor must have one — there is no small-business exemption from this."},
	{Key: "dpo-writing", Basis: "guidance", Cite: "NPC Advisory No. 2017-01",
		Text: "Put the designation in writing — a board resolution, an office order or a letter of appointment — and keep it where you can produce it. Record in this tool where the paper is kept; the tool stores no document."},
	{Key: "dpo-employee", Basis: "guidance", Cite: "NPC Advisory No. 2017-01",
		Text: "Designate a full-time or organic employee. The advisory contemplates the DPO being one; where the role is outsourced or shared, read the advisory's conditions on that before you commit to the arrangement."},
	{Key: "dpo-independent", Basis: "guidance", Cite: "NPC Advisory No. 2017-01",
		Text: "Give the DPO independence in performing the role, and no duty that puts them in conflict with it. In a small BPO the usual conflict is the person who runs the operation also policing it."},
	{Key: "dpo-reports", Basis: "guidance", Cite: "NPC Advisory No. 2017-01",
		Text: "Have the DPO report directly to the highest management, and give them the resources and the access the role needs."},
	{Key: "dpo-publish", Basis: "guidance", Cite: "NPC Advisory No. 2017-01",
		Text: "Publish the DPO's contact details so a data subject can reach them — on the website, in the privacy notice, and wherever personal data is collected."},
	{Key: "dpo-register", Basis: "guidance", Cite: "NPC Circular No. 2022-04",
		Text: "Register the DPO with the Commission where registration applies to you, and keep the registration up to date when the person changes."},
	{Key: "dpo-cop", Basis: "guidance", Cite: "NPC Advisory No. 2017-01",
		Text: "Where the business has branches or sites, consider designating a Compliance Officer for Privacy for each, reporting to the DPO. For a BPO with a second delivery centre this is the arrangement the advisory contemplates."},
	{Key: "dpo-handover", Basis: "practice",
		Text: "Write down what happens when the DPO leaves or is away: who covers the role, and how the published contact details change. A DPO in name only, uncontactable for a month, is the state most small packs end up in."},
	{Key: "dpo-training", Basis: "practice",
		Text: "Record what training the DPO has had and when. The Commission runs its own programmes; the point of recording it is that the knowledge the role needs is demonstrable."},
}

// manualItems is the privacy manual and management programme checklist, built
// around the Commission's own five pillars of compliance.
var manualItems = []Item{
	{Key: "man-dpo", Basis: "guidance", Cite: "NPC five pillars of compliance",
		Text: "Pillar one — appoint a Data Protection Officer. The DPO pack in this tool covers it."},
	{Key: "man-pia", Basis: "guidance", Cite: "NPC Circular No. 2026-01 (from 12 December 2026; replaced NPC Advisory No. 2017-03)",
		Text: "Pillar two — privacy impact assessments. From 12 December 2026 NPC Circular No. 2026-01 governs them, replacing NPC Advisory No. 2017-03, and organisations have until " + PIAComplyBy + " to comply. The circular sets out when an assessment is mandatory: check each data processing system against its list. This tool decides neither that a system needs one nor that it is exempt, and does not generate one — a PIA is an assessment of your own systems and risks. The two dates come from a law firm's alert, not from the circular itself: check them against it."},
	{Key: "man-manual", Basis: "guidance", Cite: "NPC five pillars of compliance",
		Text: "Pillar three — write the privacy manual and the privacy management programme. The generator here produces the manual's structure and fills in what your records of processing already say; the judgement in it is yours."},
	{Key: "man-measures", Basis: "statute", Cite: "RA 10173, s. 20; NPC Circular No. 2023-06",
		Text: "Pillar four — implement the privacy and data protection measures: organisational, physical and technical. NPC Circular No. 2023-06 sets minimum requirements for the security of personal data and applies to the private sector as well as to government; confirm its current requirements against your own systems."},
	{Key: "man-breach", Basis: "statute", Cite: "NPC Circular 16-03",
		Text: "Pillar five — the breach reporting procedure, exercised and not only written. The runbook and the register in this tool are for that, and the register takes drills."},
	{Key: "man-notice", Basis: "statute", Cite: "RA 10173, ss. 11 and 16",
		Text: "Write the privacy notice the data subject actually sees, which is a different document from the manual. Transparency is one of the general data privacy principles, and section 16 sets out what a data subject is entitled to be informed of."},
	{Key: "man-rights", Basis: "statute", Cite: "RA 10173, s. 16",
		Text: "Write down how a data subject exercises each of the rights in section 16, who handles the request, and how long you take. The response time is yours to set and this tool asserts none."},
	{Key: "man-contracts", Basis: "statute", Cite: "RA 10173, s. 14; IRR Rule VII",
		Text: "For every client account, check the contract says what the law requires of an outsourcing arrangement, and that your own sub-processors are covered in turn. For a BPO this is the one that bites: you are usually the processor, and the terms are the client's."},
	{Key: "man-review", Basis: "practice",
		Text: "Set a review date for the manual and the records of processing, and keep it. A record of processing that has not been looked at since the account launched describes a business that no longer exists."},
	{Key: "man-annual", Basis: "statute", Cite: "NPC Circular 16-03, s. 22",
		Text: "Diary the annual security incident report, covering every incident and breach in the calendar year including the ones that required no notification. Take the submission date from the Commission's current notice — this tool asserts none."},
}

// Checklists are the three lists, with the owner's ticks applied.
type Checklists struct {
	Registration []Item `json:"registration"`
	DPO          []Item `json:"dpo"`
	Manual       []Item `json:"manual"`
}

// applyTicks copies a list with the owner's ticks filled in.
func applyTicks(items []Item, ticks map[string]bool) []Item {
	out := make([]Item, len(items))
	copy(out, items)
	for i := range out {
		out[i].Done = ticks[out[i].Key]
	}
	return out
}

// Checklists returns all three with the ticks applied.
func (r *Register) Checklists() Checklists {
	return Checklists{
		Registration: applyTicks(registrationItems, r.Settings.Ticks),
		DPO:          applyTicks(dpoItems, r.Settings.Ticks),
		Manual:       applyTicks(manualItems, r.Settings.Ticks),
	}
}

// knownTick guards the tick API, so a typo cannot fill the data file with keys
// that mean nothing.
func knownTick(key string) bool {
	for _, list := range [][]Item{registrationItems, dpoItems, manualItems} {
		for _, item := range list {
			if item.Key == key {
				return true
			}
		}
	}
	return false
}

// Progress counts the ticks in a list, for the progress bars.
func Progress(items []Item) (done, total int) {
	for _, item := range items {
		total++
		if item.Done {
			done++
		}
	}
	return done, total
}
