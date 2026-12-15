package privacy

import (
	"fmt"
	"strings"
)

// Basis is a ground for lawful processing, named by the section and paragraph
// of Republic Act No. 10173 it comes from.
//
// The distinction this package enforces is the one the Act itself draws.
// Ordinary personal information may be processed on any of the grounds in
// section 12. Sensitive personal information may not: section 13 opens with a
// prohibition and then lists the only cases in which processing is permitted.
// A record of processing that lists sensitive personal information and cites a
// section 12 ground has cited the wrong provision, and the tool says so.
type Basis string

// The grounds in section 12 — criteria for lawful processing of personal
// information.
const (
	Sec12Consent         Basis = "s12a"
	Sec12Contract        Basis = "s12b"
	Sec12LegalObligation Basis = "s12c"
	Sec12VitalInterests  Basis = "s12d"
	Sec12PublicAuthority Basis = "s12e"
	Sec12LegitimateInt   Basis = "s12f"
)

// The cases in section 13 — sensitive personal information and privileged
// information. Processing is prohibited except in these.
const (
	Sec13Consent          Basis = "s13a"
	Sec13ExistingLaw      Basis = "s13b"
	Sec13LifeAndHealth    Basis = "s13c"
	Sec13PublicOrgs       Basis = "s13d"
	Sec13MedicalTreatment Basis = "s13e"
	Sec13LegalClaims      Basis = "s13f"
)

// Tier says which kind of personal data a ground may carry.
type Tier string

const (
	// TierPersonal is ordinary personal information — section 12.
	TierPersonal Tier = "personal"
	// TierSensitive is sensitive personal information and privileged
	// information — section 13.
	TierSensitive Tier = "sensitive"
)

// BasisInfo is one ground, as it is shown in the interface and written into
// the privacy manual.
type BasisInfo struct {
	Code Basis `json:"code"`
	Tier Tier  `json:"tier"`
	// Label is the short name the interface shows.
	Label string `json:"label"`
	// Summary paraphrases the ground in the words a reader will understand.
	// It is a paraphrase and the tool says so: the Act's own words govern.
	Summary string `json:"summary"`
	// Cite is the provision, named exactly.
	Cite string `json:"cite"`
	// Caution is what a small BPO most often gets wrong about this ground.
	// Empty where there is nothing in particular to say.
	Caution string `json:"caution,omitempty"`
}

// allBases is the full list, in the order the Act sets them out.
var allBases = []BasisInfo{
	{
		Code: Sec12Consent, Tier: TierPersonal,
		Label:   "Consent of the data subject",
		Summary: "The data subject has given consent.",
		Cite:    "RA 10173, s. 12(a)",
		Caution: "A client's end-customers did not consent to you. If you process on consent, say whose consent it is and who obtained it — usually the client, as controller, and not the BPO.",
	},
	{
		Code: Sec12Contract, Tier: TierPersonal,
		Label:   "Necessary for a contract with the data subject",
		Summary: "Processing is necessary and related to the fulfilment of a contract with the data subject, or to take steps at the data subject's request before entering into one.",
		Cite:    "RA 10173, s. 12(b)",
		Caution: "This is a contract with the data subject. A service agreement with your client is not one, however central it is to the work.",
	},
	{
		Code: Sec12LegalObligation, Tier: TierPersonal,
		Label:   "Compliance with a legal obligation",
		Summary: "Processing is necessary for compliance with a legal obligation to which the personal information controller is subject.",
		Cite:    "RA 10173, s. 12(c)",
		Caution: "Name the obligation and the law it comes from in the note. \"We have to\" is not a legal obligation.",
	},
	{
		Code: Sec12VitalInterests, Tier: TierPersonal,
		Label:   "Vitally important interests of the data subject",
		Summary: "Processing is necessary to protect vitally important interests of the data subject, including life and health.",
		Cite:    "RA 10173, s. 12(d)",
	},
	{
		Code: Sec12PublicAuthority, Tier: TierPersonal,
		Label:   "Public order, safety or a function of public authority",
		Summary: "Processing is necessary to respond to a national emergency, to comply with the requirements of public order and safety, or to fulfil functions of public authority.",
		Cite:    "RA 10173, s. 12(e)",
		Caution: "A private BPO relies on this only where it is processing on behalf of a public authority. Say which one.",
	},
	{
		Code: Sec12LegitimateInt, Tier: TierPersonal,
		Label:   "Legitimate interests",
		Summary: "Processing is necessary for the legitimate interests of the personal information controller or a third party, except where those interests are overridden by the fundamental rights and freedoms of the data subject.",
		Cite:    "RA 10173, s. 12(f)",
		Caution: "This ground carries a balancing test on its face. Record in the note what the interest is and why it is not overridden — this tool requires that note and will not let the ground stand without it.",
	},
	{
		Code: Sec13Consent, Tier: TierSensitive,
		Label:   "Consent, specific to the purpose and given before processing",
		Summary: "The data subject has given consent, specific to the purpose, before the processing; for privileged information, the consent of all parties.",
		Cite:    "RA 10173, s. 13(a)",
		Caution: "Consent to sensitive personal information must be specific to the purpose and given before the processing starts. Consent collected afterwards does not cure processing already done.",
	},
	{
		Code: Sec13ExistingLaw, Tier: TierSensitive,
		Label:   "Provided for by existing laws and regulations",
		Summary: "Processing is provided for by existing laws and regulations, which must guarantee the protection of the sensitive personal information and of the privileged information.",
		Cite:    "RA 10173, s. 13(b)",
		Caution: "Name the law. This is the ground most often cited without one.",
	},
	{
		Code: Sec13LifeAndHealth, Tier: TierSensitive,
		Label:   "Life and health, where consent cannot be given",
		Summary: "Processing is necessary to protect the life and health of the data subject or another person, and the data subject is not legally or physically able to express consent before the processing.",
		Cite:    "RA 10173, s. 13(c)",
	},
	{
		Code: Sec13PublicOrgs, Tier: TierSensitive,
		Label:   "Lawful and non-commercial objectives of a public organisation",
		Summary: "Processing is necessary to achieve the lawful and non-commercial objectives of public organisations and their associations, subject to the conditions the section sets.",
		Cite:    "RA 10173, s. 13(d)",
		Caution: "Non-commercial. A BPO's own processing is commercial and this ground is almost never the right one for it.",
	},
	{
		Code: Sec13MedicalTreatment, Tier: TierSensitive,
		Label:   "Medical treatment",
		Summary: "Processing is necessary for purposes of medical treatment, carried out by a medical practitioner or a medical treatment institution, with an adequate level of protection in place.",
		Cite:    "RA 10173, s. 13(e)",
		Caution: "A healthcare BPO is not a medical practitioner or a medical treatment institution. Whether this ground reaches a contractor is a question for counsel, and the tool does not decide it for you.",
	},
	{
		Code: Sec13LegalClaims, Tier: TierSensitive,
		Label:   "Legal claims and court proceedings",
		Summary: "Processing concerns data necessary for the protection of lawful rights and interests in court proceedings, or the establishment, exercise or defence of legal claims, or is provided to government or a public authority.",
		Cite:    "RA 10173, s. 13(f)",
	},
}

// AllBases is every ground, for the interface's picker and the manual.
func AllBases() []BasisInfo {
	out := make([]BasisInfo, len(allBases))
	copy(out, allBases)
	return out
}

// LookupBasis finds a ground by its code.
func LookupBasis(code Basis) (BasisInfo, bool) {
	for _, info := range allBases {
		if info.Code == code {
			return info, true
		}
	}
	return BasisInfo{}, false
}

// ParseBasis reads a ground from a form or a CSV cell. An empty string is not
// a ground: every processing activity must cite one, and a record with no
// ground is exactly what the records of processing exist to surface.
func ParseBasis(raw string) (Basis, error) {
	trimmed := strings.ToLower(strings.TrimSpace(raw))
	trimmed = strings.NewReplacer(" ", "", ".", "", "(", "", ")", "", "s.", "s").Replace(trimmed)
	if trimmed == "" {
		return "", fmt.Errorf("a processing activity has to cite the ground it relies on, from section 12 or section 13 of RA 10173")
	}
	for _, info := range allBases {
		if string(info.Code) == trimmed {
			return info.Code, nil
		}
	}
	return "", fmt.Errorf("%q is not one of the grounds in sections 12 and 13 of RA 10173", strings.TrimSpace(raw))
}

// RequiresNote reports whether this ground cannot stand on its own in the
// records of processing. Two of them cannot: legitimate interests carries a
// balancing test on the face of the section, and "provided for by existing
// laws and regulations" is meaningless without the law.
func (b Basis) RequiresNote() bool {
	switch b {
	case Sec12LegitimateInt, Sec13ExistingLaw, Sec12LegalObligation:
		return true
	default:
		return false
	}
}

// Tier is the kind of personal data this ground may carry.
func (b Basis) Tier() Tier {
	if info, ok := LookupBasis(b); ok {
		return info.Tier
	}
	return ""
}
