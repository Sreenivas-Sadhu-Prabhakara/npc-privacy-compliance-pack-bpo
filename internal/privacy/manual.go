package privacy

import (
	"fmt"
	"sort"
	"strings"
)

// The generators in this file turn what the owner has recorded into two
// documents: the privacy manual, and the draft of a breach notification.
//
// Both are drafts. Neither is filed by this tool, neither is legal advice, and
// neither is complete on its own — where the pack has no fact, the generator
// writes a marker saying what is missing rather than inventing something
// plausible, because a plausible invention in a privacy manual is worse than a
// visible hole.

// fillMarker is what the generators write where the pack has no fact. It is
// deliberately ugly: it has to survive being pasted into a word processor and
// still be noticed.
const fillMarker = "[TO FILL IN: %s]"

func fill(what string) string { return fmt.Sprintf(fillMarker, what) }

// orDefault returns value, or a fill marker naming what is missing.
func orDefault(value, what string) string {
	if strings.TrimSpace(value) == "" {
		return fill(what)
	}
	return value
}

// Manual writes the privacy manual as Markdown.
//
// The structure follows the Commission's five pillars of compliance and the
// parts of the Act a manual has to deal with. The content is the owner's own
// records of processing, laid out; nothing is asserted about the business that
// the business has not recorded.
func (r *Register) Manual(asOf Stamp) string {
	var b strings.Builder
	w := func(format string, args ...any) {
		fmt.Fprintf(&b, format, args...)
		b.WriteString("\n")
	}

	name := orDefault(r.Org.Name, "the registered name of the organisation")
	w("# Privacy manual — %s", name)
	w("")
	w("Generated %s by the NPC Privacy Compliance Pack for BPO (Open MSME).", asOf.Day())
	w("")
	w("> **This is a draft for the Data Protection Officer to complete and for counsel to review.**")
	w("> It is generated from the records of processing kept in the tool. It is not legal advice, it")
	w("> has not been reviewed by anyone, and it does not make this organisation compliant,")
	w("> certified or registered. Every passage marked `[TO FILL IN: …]` is a fact the tool does")
	w("> not have, and every citation should be checked against the current text of the instrument")
	w("> named. Nothing here was filed with the National Privacy Commission.")
	w("")

	w("## 1. Purpose and scope")
	w("")
	w("This manual sets out how %s processes personal data, under Republic Act No. 10173, the Data", name)
	w("Privacy Act of 2012, and its Implementing Rules and Regulations.")
	w("")
	if r.Org.Address != "" {
		w("Registered office: %s", r.Org.Address)
	} else {
		w("Registered office: %s", fill("the registered office address"))
	}
	if r.Org.Registration != "" {
		w("")
		w("Registration: %s", r.Org.Registration)
	}
	w("")
	w("It covers every processing activity recorded in the organisation's records of processing")
	w("activities, reproduced at section 3 below, and binds every person who processes personal data")
	w("for the organisation, whether employed, engaged or seconded.")
	w("")

	w("## 2. The Data Protection Officer")
	w("")
	if r.DPO.Name == "" {
		w("%s", fill("the name of the Data Protection Officer — every personal information controller and processor must designate one"))
	} else {
		w("| | |")
		w("| --- | --- |")
		w("| Data Protection Officer | %s |", r.DPO.Name)
		w("| Position | %s |", orDefault(r.DPO.Position, "the DPO's position in the organisation"))
		w("| E-mail | %s |", orDefault(r.DPO.Email, "the DPO's e-mail address"))
		w("| Contact number | %s |", orDefault(r.DPO.Phone, "the DPO's contact number"))
		if !r.DPO.Designated.Zero() {
			w("| Designated on | %s |", r.DPO.Designated.Day())
		}
		w("| Designation recorded in | %s |", orDefault(r.DPO.Instrument, "the board resolution, office order or letter of appointment, and where it is kept"))
		w("| Contact details published at | %s |", orDefault(r.DPO.Published, "where a data subject can find the DPO's contact details"))
	}
	w("")
	if len(r.DPO.COPs) > 0 {
		w("Compliance Officers for Privacy:")
		w("")
		for _, cop := range r.DPO.COPs {
			w("- %s", cop)
		}
		w("")
	}
	w("The DPO is designated under Republic Act No. 10173 and its Implementing Rules and Regulations,")
	w("with the detail of the role in NPC Advisory No. 2017-01 (Designation of Data Protection")
	w("Officers). The DPO performs the role independently, reports directly to the highest")
	w("management, and is to be given the resources and the access the role requires.")
	w("")

	w("## 3. Records of processing activities")
	w("")
	if len(r.Activities) == 0 {
		w("%s", fill("the records of processing activities — nothing has been recorded yet, and the rest of this manual rests on them"))
		w("")
	} else {
		activities := make([]Activity, len(r.Activities))
		copy(activities, r.Activities)
		SortActivities(activities)
		for i, activity := range activities {
			w("### 3.%d %s", i+1, activity.Name)
			w("")
			w("| | |")
			w("| --- | --- |")
			w("| Purpose | %s |", activity.Purpose)
			w("| Our role | %s |", RoleLabel(activity.Role))
			if activity.Client != "" {
				w("| Processed for | %s |", activity.Client)
			}
			if activity.System != "" {
				w("| Data processing system | %s |", activity.System)
			}
			w("| Categories of data subject | %s |", orDefault(strings.Join(activity.Subjects, "; "), "whose personal data this is"))
			w("| Categories of personal data | %s |", orDefault(categoryText(activity.Categories), "what personal data is held"))
			if activity.HasSensitive() {
				w("| Sensitive personal information | yes — %s |", orDefault(sensitiveText(activity.Categories), "the categories concerned"))
			} else {
				w("| Sensitive personal information | none recorded |")
			}
			if info, ok := LookupBasis(activity.Basis); ok {
				w("| Ground relied on | %s — %s |", info.Cite, info.Label)
				if activity.BasisNote != "" {
					w("| Why that ground applies | %s |", activity.BasisNote)
				} else if activity.Basis.RequiresNote() {
					w("| Why that ground applies | %s |", fill("the reasoning this ground requires"))
				}
			}
			w("| Recipients | %s |", orDefault(activity.Recipients, "who the personal data is disclosed to"))
			if activity.Offshore {
				w("| Transferred outside the Philippines | yes — %s |", orDefault(activity.OffshoreNote, "where to, and under what arrangement"))
			} else {
				w("| Transferred outside the Philippines | none recorded |")
			}
			w("| Retention | %s |", orDefault(activity.Retention, "how long this data is kept and what ends the retention"))
			w("| Security measures | %s |", orDefault(activity.Security, "the organisational, physical and technical measures for this activity"))
			if activity.Automated {
				w("| Automated decision-making or profiling | yes |")
			}
			if activity.SubjectCount > 0 {
				w("| Individuals | %d |", activity.SubjectCount)
			}
			if activity.SensitiveSubjectCount > 0 {
				w("| Individuals whose sensitive personal information is processed | %d |", activity.SensitiveSubjectCount)
			}
			w("")
		}
	}

	w("## 4. The grounds relied on")
	w("")
	w("Personal information is processed only on a ground in section 12 of the Act. Sensitive")
	w("personal information is processed only in a case listed in section 13, which otherwise")
	w("prohibits it. The grounds this organisation relies on, and the activities they cover:")
	w("")
	used := map[Basis][]string{}
	for _, activity := range r.Activities {
		used[activity.Basis] = append(used[activity.Basis], activity.Name)
	}
	if len(used) == 0 {
		w("%s", fill("the grounds relied on — add the records of processing first"))
		w("")
	} else {
		codes := make([]string, 0, len(used))
		for code := range used {
			codes = append(codes, string(code))
		}
		sort.Strings(codes)
		for _, code := range codes {
			info, ok := LookupBasis(Basis(code))
			if !ok {
				continue
			}
			w("**%s — %s**", info.Cite, info.Label)
			w("")
			w("%s", info.Summary)
			w("")
			for _, activityName := range used[Basis(code)] {
				w("- %s", activityName)
			}
			w("")
		}
	}

	w("## 5. Security measures")
	w("")
	w("Section 20 of the Act requires reasonable and appropriate organisational, physical and")
	w("technical measures for the protection of personal data. NPC Circular No. 2023-06 sets minimum")
	w("requirements for the security of personal data and applies to personal information")
	w("controllers and processors in the private sector as well as in government; it repealed NPC")
	w("Circular 16-01, which covered government agencies only.")
	w("")
	w("### Organisational")
	w("")
	w("%s", fill("the organisational measures: who is accountable, what the staff are told, what the contracts say, how access is approved and reviewed"))
	w("")
	w("### Physical")
	w("")
	w("%s", fill("the physical measures: the floor, the lockers, the clear-desk rule, the device policy, what may be brought onto the production floor"))
	w("")
	w("### Technical")
	w("")
	w("%s", fill("the technical measures: access control, encryption, logging, backups, the review of logs, and how a departing agent's access is removed"))
	w("")
	if measures := securityFromActivities(r.Activities); measures != "" {
		w("Measures already recorded against individual processing activities:")
		w("")
		w("%s", measures)
		w("")
	}

	w("## 6. The rights of the data subject")
	w("")
	w("Section 16 of the Act gives a data subject the rights to be informed, to object, to access, to")
	w("rectification, to erasure or blocking, and to damages; sections 17 and 18 add the")
	w("transmissibility of those rights to the lawful heirs and assigns, and the right to data")
	w("portability. This organisation handles a request as follows.")
	w("")
	w("| | |")
	w("| --- | --- |")
	w("| Where a request is received | %s |", fill("the address, inbox or form a data subject uses"))
	w("| Who handles it | %s |", orDefault(r.DPO.Name, "the person who handles a data subject request"))
	w("| How the requester is identified | %s |", fill("how you satisfy yourself the requester is the data subject, without collecting more personal data than you need"))
	w("| How long we take | %s |", fill("the response time the organisation sets itself — this tool asserts none; check the Commission's current guidance"))
	w("| Where the request is recorded | %s |", fill("the request register"))
	w("")
	w("Where the organisation is a personal information processor for a client, a request from one of")
	w("the client's data subjects is passed to the client, as the controller, and answered to the")
	w("client's instructions. Say in the contract how quickly.")
	w("")

	w("## 7. Personal data breach management")
	w("")
	w("The National Privacy Commission and the affected data subjects are notified within %d hours of", BreachNotifyHours)
	w("knowledge of, or reasonable belief in, a personal data breach requiring notification — the")
	w("Implementing Rules and Regulations, Rule IX, section 38, and NPC Circular 16-03 (Personal Data")
	w("Breach Management).")
	w("")
	w("Notification is mandatory where all three of the following concur: sensitive personal")
	w("information, or other information that may be used to enable identity fraud, is involved;")
	w("there is reason to believe the information may have been acquired by an unauthorised person;")
	w("and the organisation or the Commission believes the acquisition is likely to give rise to a")
	w("real risk of serious harm to an affected data subject.")
	w("")
	w("Every security incident and personal data breach is entered in the organisation's breach")
	w("register, whether or not it required notification, and carried into the annual security")
	w("incident report under section 22 of NPC Circular 16-03.")
	w("")
	w("| | |")
	w("| --- | --- |")
	w("| Breach response team | %s |", fill("who is on it and how they are reached out of hours"))
	w("| Who may declare a breach | %s |", fill("the person who starts the clock"))
	w("| Where the register is kept | the breach register in this tool, in the data file named when it starts |")
	w("| Annual report due | %s |", orDefault(r.Settings.AnnualReportDue, "the submission date from the Commission's current notice"))
	w("")

	w("## 8. Outsourcing and data sharing")
	w("")
	if clients := clientList(r.Activities); len(clients) > 0 {
		w("Personal data is processed on the instructions of:")
		w("")
		for _, client := range clients {
			w("- %s", client)
		}
		w("")
	}
	if offshore := r.OffshoreActivities(); len(offshore) > 0 {
		w("Personal data is transferred outside the Philippines in these activities:")
		w("")
		for _, activityName := range offshore {
			w("- %s", activityName)
		}
		w("")
	}
	w("Section 14 of the Act deals with subcontracting by a personal information controller, and Rule")
	w("VII of the Implementing Rules and Regulations with outsourcing and subcontracting agreements.")
	w("For each client account and each sub-processor, record where the agreement is and what it")
	w("requires: %s", fill("the agreements, by client, with where each is kept"))
	w("")

	w("## 9. Retention and disposal")
	w("")
	w("Retention periods are set per processing activity at section 3 and come from the client")
	w("contract, from the law the client is subject to, and from the purpose of the processing. This")
	w("manual asserts no period of its own.")
	w("")
	w("%s", fill("how personal data is disposed of at the end of its retention, and who witnesses it"))
	w("")

	w("## 10. Review")
	w("")
	if r.Settings.ManualReviewed.Zero() {
		w("Last reviewed: %s", fill("the date this manual was last reviewed"))
	} else {
		w("Last reviewed: %s", r.Settings.ManualReviewed.Day())
	}
	w("")
	if r.Settings.PIAReviewed.Zero() {
		w("Privacy impact assessment last reviewed: %s", fill("the date of the last privacy impact assessment — "+PIAInstrument(asOf)))
	} else {
		w("Privacy impact assessment last reviewed: %s", r.Settings.PIAReviewed.Day())
	}
	if !asOf.Time().Before(PIACircularFrom) {
		w("")
		w("Privacy impact assessments are governed by NPC Circular No. 2026-01 from %s, replacing NPC Advisory", PIACircularFrom.Format("2 January 2006"))
		w("No. 2017-03; organisations have until %s to comply. The circular sets out when an assessment", PIAComplyBy)
		w("is mandatory. Check each data processing system against its list: this manual decides neither")
		w("that a system needs one nor that it is exempt. Both dates are from a law firm's alert, not from")
		w("the circular itself: check them against it.")
	}
	w("")
	w("This manual, and the records of processing it is generated from, are to be reviewed whenever a")
	w("new client account starts, a system changes, or a breach is handled, and on a fixed date at")
	w("least once a year.")
	w("")

	w("---")
	w("")
	w("Drafted with the NPC Privacy Compliance Pack for BPO, part of Open MSME. A record-keeping and")
	w("preparation aid, not legal advice. Confirm every citation against the current text of the Act,")
	w("its Implementing Rules and Regulations, and the National Privacy Commission's current")
	w("circulars and advisories before relying on anything in this document.")
	return b.String()
}

// categoryText lists every category of personal data in an activity.
func categoryText(categories []Category) string {
	parts := make([]string, 0, len(categories))
	for _, c := range categories {
		parts = append(parts, c.Label)
	}
	return strings.Join(parts, "; ")
}

// sensitiveText lists only the sensitive ones.
func sensitiveText(categories []Category) string {
	parts := make([]string, 0, len(categories))
	for _, c := range categories {
		if c.Sensitive {
			parts = append(parts, c.Label)
		}
	}
	return strings.Join(parts, "; ")
}

// clientList is every client named in the records of processing, once each.
func clientList(activities []Activity) []string {
	seen := map[string]bool{}
	var out []string
	for _, activity := range activities {
		if activity.Client == "" || seen[activity.Client] {
			continue
		}
		seen[activity.Client] = true
		out = append(out, activity.Client)
	}
	sort.Strings(out)
	return out
}

// securityFromActivities gathers the per-activity security notes.
func securityFromActivities(activities []Activity) string {
	var b strings.Builder
	for _, activity := range activities {
		if activity.Security == "" {
			continue
		}
		fmt.Fprintf(&b, "- **%s** — %s\n", activity.Name, activity.Security)
	}
	return b.String()
}

// Notification writes the draft of a breach notification from a register
// entry, in the shape the notification has to take: the nature of the breach,
// the personal data possibly involved, the measures taken, and the Data
// Protection Officer's contact details.
//
// It is a draft to be checked and completed. This tool files nothing: the
// Commission's notification goes through its Data Breach Notification
// Management System (NPC Advisory No. 2026-02).
func (r *Register) Notification(incident Incident, asOf Stamp) string {
	assessment := r.Assess(incident, asOf)
	var b strings.Builder
	w := func(format string, args ...any) {
		fmt.Fprintf(&b, format, args...)
		b.WriteString("\n")
	}

	if incident.Drill {
		w("# DRILL — not a real breach notification")
		w("")
		w("This draft was generated from drill entry %s. It is an exercise. Do not send it.", incident.Ref)
		w("")
	} else {
		w("# Draft notification of a personal data breach — %s", incident.Ref)
		w("")
		w("> **Draft. Check it, complete it, and have the Data Protection Officer send it through**")
		w("> **%s.** This tool files nothing and notifies nobody.", BreachChannel)
		w("")
	}

	w("| | |")
	w("| --- | --- |")
	w("| Personal information controller / processor | %s |", orDefault(r.Org.Name, "the registered name of the organisation"))
	w("| Reference | %s |", incident.Ref)
	w("| Entry written | %s |", incident.RecordedAt.String())
	w("| Knowledge of the breach | %s |", orDefault(incident.Discovered.String(), "when the organisation knew of, or had reasonable belief in, the breach — the 72 hours run from here"))
	if !assessment.Deadline.Zero() {
		w("| %d hours from knowledge | %s |", BreachNotifyHours, assessment.Deadline.String())
	}
	w("| Data Protection Officer | %s |", orDefault(r.DPO.Name, "the name of the Data Protection Officer"))
	w("| DPO e-mail | %s |", orDefault(r.DPO.Email, "the DPO's e-mail address"))
	w("| DPO contact number | %s |", orDefault(r.DPO.Phone, "the DPO's contact number"))
	w("")

	w("## Nature of the breach")
	w("")
	w("%s", orDefault(incident.Description, "what happened, in plain terms: how the personal data was exposed, lost or taken"))
	w("")
	if incident.Systems != "" {
		w("Systems and records affected: %s", incident.Systems)
		w("")
	}

	w("## Personal data possibly involved")
	w("")
	if len(incident.Activities) == 0 {
		w("%s", orDefault(incident.Systems, "the categories of personal data involved — link the entry to a record of processing, or describe them here"))
		w("")
	} else {
		for _, id := range incident.Activities {
			activity, ok := r.Activity(id)
			if !ok {
				w("- %s (no longer in the records of processing)", id)
				continue
			}
			line := "- **" + activity.Name + "** — " + orDefault(categoryText(activity.Categories), "the categories of personal data")
			if activity.HasSensitive() {
				line += " (sensitive personal information: " + sensitiveText(activity.Categories) + ")"
			}
			if activity.Client != "" {
				line += ", processed for " + activity.Client
			}
			w("%s", line)
		}
		w("")
	}
	if incident.Subjects > 0 {
		w("Affected data subjects: %d (estimate at the time of this entry).", incident.Subjects)
	} else {
		w("Affected data subjects: %s", fill("the number of affected data subjects, or the best estimate available"))
	}
	w("")

	w("## Likely consequences and the assessment")
	w("")
	w("%s", orDefault(incident.Harm, "the reasoning on whether the unauthorised acquisition is likely to give rise to a real risk of serious harm to an affected data subject"))
	w("")
	for _, condition := range assessment.Conditions {
		w("- %s — **%s** (%s)", condition.Text, strings.ToUpper(string(condition.Answer)), condition.Cite)
	}
	w("")
	w("Assessment: %s", assessment.Headline)
	w("")

	w("## Measures taken to address the breach")
	w("")
	w("%s", orDefault(incident.Measures, "the measures taken to address the breach, and the measures to prevent a recurrence"))
	w("")
	if len(incident.Events) > 0 {
		w("Recorded in the register:")
		w("")
		for _, event := range incident.Events {
			line := fmt.Sprintf("- %s — %s", event.At.String(), EventLabel(event.Kind))
			if event.Note != "" {
				line += ": " + event.Note
			}
			if event.By != "" {
				line += " (recorded by " + event.By + ")"
			}
			w("%s", line)
		}
		w("")
	}

	w("## Assistance to the data subjects")
	w("")
	w("%s", fill("what the affected data subjects are being told to do, and what help they are being offered"))
	w("")

	if len(assessment.Gaps) > 0 {
		w("## Still missing from this draft")
		w("")
		for _, gap := range assessment.Gaps {
			w("- %s", gap)
		}
		w("")
	}

	w("---")
	w("")
	w("Generated by the NPC Privacy Compliance Pack for BPO (Open MSME) on %s. A record-keeping and", asOf.Day())
	w("preparation aid, not legal advice. Nothing here has been sent to the National Privacy")
	w("Commission or to anybody else.")
	return b.String()
}
