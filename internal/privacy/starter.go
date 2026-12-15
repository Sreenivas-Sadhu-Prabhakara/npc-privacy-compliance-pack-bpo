package privacy

import "fmt"

// A starting set of processing activities, so an empty pack is not useless.
//
// These are the activities a small BPO or VA agency almost always runs, with
// the role, the categories and the ground this tool would expect — and every
// one of them is a starting point the owner edits or deletes, not a finding
// about their business. The grounds in particular are suggestions: which
// ground applies to a given activity is a question about that activity, and
// the note on each says what to check.
//
// Retention is deliberately blank everywhere. This tool ships no retention
// period for anything.

// Starter is one entry in the starting set.
type Starter struct {
	Label    string   `json:"label"`
	Note     string   `json:"note"`
	Activity Activity `json:"activity"`
}

func cats(pairs ...any) []Category {
	out := make([]Category, 0, len(pairs)/2)
	for i := 0; i+1 < len(pairs); i += 2 {
		out = append(out, Category{Label: pairs[i].(string), Sensitive: pairs[i+1].(bool)})
	}
	return out
}

var starters = []Starter{
	{
		Label: "Recruitment and applicant screening",
		Note:  "Almost always holds sensitive personal information: an NBI clearance, a pre-employment medical, an educational record. That is what pushes it onto a section 13 ground.",
		Activity: Activity{
			Name:     "Recruitment and applicant screening",
			Purpose:  "Assessing applicants for agent and support roles, and running pre-employment checks.",
			Role:     RoleController,
			System:   "Applicant tracking spreadsheet or system",
			Subjects: []string{"Job applicants"},
			Categories: cats(
				"Name", false, "Contact number", false, "E-mail address", false, "Home address", false,
				"Educational attainment", true, "Transcript of records", true,
				"NBI clearance", true, "Pre-employment medical result", true,
			),
			Basis:     Sec13Consent,
			BasisNote: "Check: consent to sensitive personal information must be specific to the purpose and given before the processing. Where a check is required by a law, s. 13(b) may be the better ground — name the law if you cite it.",
			Security:  "",
		},
	},
	{
		Label: "Employee records, payroll and statutory contributions",
		Note:  "The SSS, PhilHealth, Pag-IBIG and TIN numbers in a payroll file are sensitive personal information under s. 3(l)(3), which catches most small employers by surprise.",
		Activity: Activity{
			Name:     "Employee records, payroll and statutory contributions",
			Purpose:  "Paying staff, remitting statutory contributions, and keeping the employment record.",
			Role:     RoleController,
			System:   "Payroll system or spreadsheet",
			Subjects: []string{"Our employees", "Former employees"},
			Categories: cats(
				"Name", false, "Home address", false, "Date of birth", false, "Employee number", false,
				"Account number", false,
				"SSS number", true, "PhilHealth number", true, "Pag-IBIG number", true, "TIN", true,
				"Health record", true,
			),
			Basis:      Sec13ExistingLaw,
			BasisNote:  "Check and name the laws: the SSS, PhilHealth, Pag-IBIG and withholding tax statutes require the remittance and the records that go with it.",
			Recipients: "SSS, PhilHealth, Pag-IBIG, the Bureau of Internal Revenue, and the payroll bank",
		},
	},
	{
		Label: "Client customer support — voice",
		Note:  "The BPO is usually the personal information processor here and the client is the controller. Say whose instructions you act on, and check what the contract requires of you.",
		Activity: Activity{
			Name:     "Client customer support — voice",
			Purpose:  "Handling inbound and outbound calls for a client's customers to the client's instructions.",
			Role:     RoleProcessor,
			Client:   "",
			System:   "The client's CRM and the dialler",
			Subjects: []string{"The client's customers"},
			Categories: cats(
				"Name", false, "Contact number", false, "E-mail address", false,
				"Account number", false, "Order history", false, "Call recording", false,
			),
			Basis:     Sec12Contract,
			BasisNote: "Check with the client: as processor you act on the controller's ground, and the record should say which ground the client relies on and under which agreement you act.",
		},
	},
	{
		Label: "Quality monitoring of our own agents",
		Note:  "This is the BPO's own purpose, not the client's, which is why it is usually a separate record with a different role and a different ground.",
		Activity: Activity{
			Name:     "Quality monitoring of our own agents",
			Purpose:  "Scoring recorded interactions for quality, coaching and performance management of our own staff.",
			Role:     RoleController,
			System:   "Quality management tool",
			Subjects: []string{"Our employees", "The client's customers, incidentally, in the recordings"},
			Categories: cats(
				"Call recording", false, "Chat transcript", false, "Employee number", false,
			),
			Basis:     Sec12LegitimateInt,
			BasisNote: "Check and write the balancing: what the interest is, why monitoring is necessary for it, what the agents were told, and why their rights are not overridden.",
		},
	},
	{
		Label: "Site access, CCTV and attendance",
		Note:  "A biometric attendance record and the CCTV on a production floor are personal data. Whether a fingerprint template is sensitive personal information under s. 3(l) is a question worth asking of counsel; this tool does not decide it.",
		Activity: Activity{
			Name:     "Site access, CCTV and attendance",
			Purpose:  "Controlling access to the delivery centre and recording attendance.",
			Role:     RoleController,
			System:   "Access control and CCTV",
			Subjects: []string{"Our employees", "Visitors", "Contractors"},
			Categories: cats(
				"Name", false, "Employee number", false, "CCTV footage", false, "Biometric attendance record", false,
			),
			Basis:     Sec12LegitimateInt,
			BasisNote: "Check and write the balancing, and say what notice is given at the door. A client's security requirements are part of the interest; say which client requires what.",
		},
	},
	{
		Label: "Data subject requests and complaints",
		Note:  "Handling a request is itself processing, and it is the activity most often left out of a records-of-processing table.",
		Activity: Activity{
			Name:     "Data subject requests and complaints",
			Purpose:  "Receiving, identifying and answering requests under section 16 of the Data Privacy Act, and handling complaints.",
			Role:     RoleController,
			System:   "The DPO's inbox and request log",
			Subjects: []string{"Data subjects who contact us", "Our employees", "The client's customers"},
			Categories: cats(
				"Name", false, "Contact number", false, "E-mail address", false, "Government ID image", true,
			),
			Basis:     Sec13LegalClaims,
			BasisNote: "Check: where you hold an ID to identify a requester, say why and how long for. Collecting more personal data to answer a privacy request is the trap here.",
		},
	},
}

// AllStarters is the starting set, for the interface.
func AllStarters() []Starter {
	out := make([]Starter, len(starters))
	copy(out, starters)
	return out
}

// AddStarter puts one entry from the starting set into the records of
// processing. It fails if an activity of that name is already there, so a
// second click does not duplicate the record.
func (r *Register) AddStarter(label string) (Activity, error) {
	for _, starter := range starters {
		if starter.Label != label {
			continue
		}
		activity := starter.Activity
		activity.ID = Slug(activity.Name)
		if _, exists := r.Activity(activity.ID); exists {
			return Activity{}, errNamed(activity.Name)
		}
		return r.PutActivity(activity)
	}
	return Activity{}, errNoStarter(label)
}

func errNamed(name string) error {
	return fmt.Errorf("%q is already in your records of processing — edit that record instead of adding a second one", name)
}

func errNoStarter(label string) error {
	return fmt.Errorf("%q is not one of the starting activities", label)
}
