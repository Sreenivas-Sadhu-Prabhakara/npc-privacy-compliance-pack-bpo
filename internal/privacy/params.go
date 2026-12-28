// Package privacy holds the record-keeping logic behind the NPC Privacy
// Compliance Pack: the records of processing activities, the registration
// triage, the Data Protection Officer pack, and the append-only personal data
// breach register with its 72-hour clock.
//
// This package is a record-keeping and preparation aid. It is not legal
// advice. It does not make anyone compliant, certified or registered, it files
// nothing with the National Privacy Commission, and it is connected to no
// government system.
package privacy

import "time"

// Every figure this tool uses lives in this file. Each one carries the
// instrument it comes from, or says plainly that it is the owner's own
// parameter to set. Nothing here is invented: where the Data Privacy Act, its
// Implementing Rules and Regulations, or a numbered NPC circular fixes a
// figure, that figure is named with its source; where they do not, the tool
// ships no number and asks the owner for one, labelled "check current rules".
//
// Confirm every figure with the National Privacy Commission before relying on
// it. Circulars are revised: NPC Circular No. 2022-04 superseded NPC Circular
// 17-01 on registration, and NPC Circular No. 2023-06 repealed NPC Circular
// 16-01 on security, both within a few years of being issued.

// ---------- the 72-hour breach clock ----------

// BreachNotifyHours is the window inside which the Commission and the affected
// data subjects must be notified of a personal data breach requiring
// notification, counted from knowledge of — or reasonable belief in — the
// breach.
//
// Source: the Implementing Rules and Regulations of Republic Act No. 10173,
// Rule IX, section 38, and NPC Circular 16-03 (Personal Data Breach
// Management). This is a statutory figure, not a convention, and the tool does
// not let it be edited.
const BreachNotifyHours = 72

// BreachFullReportDays is the further window inside which the full breach
// report follows the notification, unless the Commission allows more time.
//
// Source: NPC Circular 16-03. The circular allows the Commission to extend it,
// so the tool reports the date as the ordinary one and says so.
const BreachFullReportDays = 5

// BreachNoDelaySubjects is the number of affected data subjects at or above
// which there shall be no delay in notification at all — the limited grounds
// for delay (determining the scope of the breach, preventing further
// disclosures, restoring reasonable integrity) stop being available.
//
// Source: NPC Circular 16-03.
const BreachNoDelaySubjects = 100

// phTime is Philippine Standard Time (UTC+8, no daylight saving), in which
// the Commission's effective dates are read.
var phTime = time.FixedZone("PHT", 8*60*60)

// FullReportFromDiscoverySince is when the tool starts counting the five days
// for the full breach report from DISCOVERY of the breach rather than from the
// notification. NPC Advisory No. 2026-02 (Clarification on the Submission of
// Personal Data Breach Notification through the Data Breach Notification
// Management System; issued 11 May 2026, published 18 May 2026), as summarised
// by a law firm, has the full report due within five days "from the discovery
// of breach", and a request for exemption, postponement, alternative
// notification or extension suspending nothing unless the Commission acts on
// it in writing. Source: Divina Law's summary of the advisory,
// https://www.divinalaw.com/wp-content/uploads/2026/09/NPC-03-NPC-Advisory-No.-2026-02.pdf
// (read 29 Dec 2026). The advisory itself was not read: the official copy at
// privacy.gov.ph refused to open. Discovery is the earlier, safe start.
// Incidents discovered earlier keep the tool's earlier reading of Circular
// 16-03 (five days from the notification), so old entries do not change.
var FullReportFromDiscoverySince = time.Date(2026, time.May, 11, 0, 0, 0, 0, phTime)

// BreachChannel is the Commission's channel for breach notifications and full
// reports, as named in NPC Advisory No. 2026-02 (same source).
const BreachChannel = "the NPC's Data Breach Notification Management System (DBNMS)"

// PIACircularFrom is when NPC Circular No. 2026-01 (privacy impact
// assessments) took effect, replacing NPC Advisory No. 2017-03 — issued
// 24 November 2026, effective 12 December 2026, with 120 calendar days to
// comply, to PIAComplyBy. Source: Baker McKenzie client alert,
// https://www.bakermckenzie.com/en/insights/philippines-npc-guidelines-on-privacy-impact-assessments-updated
// (read only as search extracts on 22 Dec 2026; the circular itself was not
// opened — check it). The circular lists when an assessment is mandatory;
// this tool encodes no such list and decides no system either way.
var PIACircularFrom = time.Date(2026, time.December, 12, 0, 0, 0, 0, phTime)

// PIAComplyBy is the end of the circular's 120-day compliance window.
const PIAComplyBy = "11 April 2027"

// PIAInstrument names the instrument governing privacy impact assessments on
// a given day.
func PIAInstrument(asOf Stamp) string {
	if asOf.Time().Before(PIACircularFrom) {
		return "NPC Advisory No. 2017-03"
	}
	return "NPC Circular No. 2026-01"
}

// ---------- registration with the Commission ----------
//
// NPC Circular No. 2022-04 (Registration of Personal Data Processing Systems,
// Notification Regarding Automated Decision-Making or Profiling, Designation
// of Data Protection Officer, and the NPC Seal of Registration), issued
// 5 December 2022 and effective 11 January 2023, superseding NPC Circular
// 17-01.
//
// These two thresholds are the ones the Commission's own announcements state.
// They are shipped as defaults rather than as fixed constants because the
// Commission has revised the registration rules once already, and an
// out-of-date threshold in a tool is worse than a field the owner checks.

const (
	// DefaultEmployeeThreshold is the headcount at or above which a personal
	// information controller or processor must register — two hundred and
	// fifty persons. NPC Circular No. 2022-04, section 5.
	DefaultEmployeeThreshold = 250

	// DefaultSensitiveSubjectThreshold is the number of individuals whose
	// sensitive personal information is processed at or above which
	// registration is mandatory — one thousand. NPC Circular No. 2022-04,
	// section 5.
	DefaultSensitiveSubjectThreshold = 1000

	// NewSystemRegistrationDays is the window inside which a newly implemented
	// data processing system is to be registered, counted from the date it
	// starts operating — twenty days. NPC Circular No. 2022-04.
	NewSystemRegistrationDays = 20
)

// ---------- what this tool deliberately does not ship ----------
//
// No penalty figure. Chapter VIII of Republic Act No. 10173 creates criminal
// offences — among them section 30, concealment of a security breach
// involving sensitive personal information — each carrying imprisonment and a
// fine, and the Commission may impose administrative fines separately. This
// tool names the offences it is relevant to and quotes no amount and no term
// of imprisonment for any of them. Penalties are a matter for counsel and for
// the current text of the law, not for a checklist.
//
// No registration fee, and no registration validity period. The tool asks the
// owner for the date their own registration or sworn declaration expires and
// warns on it; it asserts no period of its own, because we could not source a
// current one.
//
// No Annual Security Incident Report deadline. NPC Circular 16-03, section 22,
// requires an annual report of every security incident and personal data
// breach in a calendar year, including the ones that did not require
// notification. The Commission has announced the submission date by circular
// and by advisory in past years rather than fixing one permanently, so the
// date is a field the owner fills in from the Commission's current notice and
// the tool labels it "check current rules".
//
// No retention periods. How long a BPO may keep a client's personal data is
// set by the contract with that client, by the law the client is subject to,
// and by the purpose of the processing. There is no national table and this
// tool ships none: every retention period in the records of processing is the
// owner's own words.

// ---------- sanity caps ----------

const (
	// MaxTextLen caps every free-text field, so a pasted document cannot
	// bloat the data file.
	MaxTextLen = 2000

	// MaxShortLen caps a name, a reference or an e-mail address.
	MaxShortLen = 200

	// MaxActivities caps the records of processing. A small BPO runs tens of
	// processing activities, not thousands; the cap stops a broken import
	// filling the disk.
	MaxActivities = 500

	// MaxIncidents caps the breach register. The register is append-only and
	// never pruned by the tool, so the cap is generous.
	MaxIncidents = 5000

	// MaxList caps a list field — the categories of data subjects, the
	// categories of personal data — per activity.
	MaxList = 60

	// MaxSubjects caps a count of individuals at a hundred million, far above
	// the population of the Philippines, so a mistyped figure is refused
	// rather than quietly skewing the registration triage.
	MaxSubjects = 100_000_000
)
