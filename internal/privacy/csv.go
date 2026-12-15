package privacy

import (
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// The records of processing go out and come back as one CSV, so a pack can be
// kept in a spreadsheet, reviewed by somebody who will not install a tool, and
// loaded back in.
//
// The breach register goes out only. It is append-only by design and importing
// over it would defeat the point: an entry whose reference and recorded time
// came out of a spreadsheet is evidence of nothing. If you need the register
// elsewhere, export it.

// activityHeader is the CSV's columns, in order.
var activityHeader = []string{
	"id", "name", "purpose", "role", "client", "system",
	"data_subjects", "personal_data", "sensitive_personal_data",
	"basis", "basis_cite", "basis_note",
	"recipients", "offshore", "offshore_note",
	"retention", "security", "automated",
	"individuals", "individuals_sensitive", "updated_at",
}

// WriteActivitiesCSV writes the records of processing.
func WriteActivitiesCSV(out io.Writer, register *Register) error {
	writer := csv.NewWriter(out)
	if err := writer.Write(activityHeader); err != nil {
		return err
	}
	activities := make([]Activity, len(register.Activities))
	copy(activities, register.Activities)
	SortActivities(activities)
	for _, activity := range activities {
		cite := ""
		if info, ok := LookupBasis(activity.Basis); ok {
			cite = info.Cite
		}
		row := []string{
			activity.ID, activity.Name, activity.Purpose, string(activity.Role), activity.Client, activity.System,
			strings.Join(activity.Subjects, "; "),
			categoryText(activity.Categories),
			sensitiveText(activity.Categories),
			string(activity.Basis), cite, activity.BasisNote,
			activity.Recipients, yesNo(activity.Offshore), activity.OffshoreNote,
			activity.Retention, activity.Security, yesNo(activity.Automated),
			strconv.Itoa(activity.SubjectCount), strconv.Itoa(activity.SensitiveSubjectCount),
			activity.UpdatedAt.String(),
		}
		if err := writer.Write(row); err != nil {
			return err
		}
	}
	writer.Flush()
	return writer.Error()
}

// ReadActivitiesCSV reads records of processing back.
//
// A row that cannot be read produces a warning naming the line and is skipped;
// the rest of the file still loads. A refused file over a typo in row forty is
// how a spreadsheet import earns its reputation.
func ReadActivitiesCSV(in io.Reader) ([]Activity, []string, error) {
	reader := csv.NewReader(in)
	reader.FieldsPerRecord = -1
	rows, err := reader.ReadAll()
	if err != nil {
		return nil, nil, fmt.Errorf("that file is not readable as CSV: %w", err)
	}
	if len(rows) == 0 {
		return nil, nil, fmt.Errorf("that file is empty")
	}

	index := map[string]int{}
	for i, column := range rows[0] {
		index[strings.ToLower(strings.TrimSpace(column))] = i
	}
	if _, ok := index["name"]; !ok {
		return nil, nil, fmt.Errorf("the first row of the file has to be the column names, and there is no \"name\" column")
	}
	cell := func(row []string, column string) string {
		i, ok := index[column]
		if !ok || i >= len(row) {
			return ""
		}
		return strings.TrimSpace(row[i])
	}

	var out []Activity
	var warnings []string
	for n, row := range rows[1:] {
		line := n + 2
		if len(row) == 0 || strings.TrimSpace(strings.Join(row, "")) == "" {
			continue
		}
		activity := Activity{
			ID:           cell(row, "id"),
			Name:         cell(row, "name"),
			Purpose:      cell(row, "purpose"),
			Client:       cell(row, "client"),
			System:       cell(row, "system"),
			BasisNote:    cell(row, "basis_note"),
			Recipients:   cell(row, "recipients"),
			OffshoreNote: cell(row, "offshore_note"),
			Retention:    cell(row, "retention"),
			Security:     cell(row, "security"),
			Offshore:     truthy(cell(row, "offshore")),
			Automated:    truthy(cell(row, "automated")),
			Subjects:     splitList(cell(row, "data_subjects")),
		}

		role, err := ParseRole(cell(row, "role"))
		if err != nil {
			warnings = append(warnings, fmt.Sprintf("line %d (%s): %v", line, activity.Name, err))
			continue
		}
		activity.Role = role

		basis, err := ParseBasis(cell(row, "basis"))
		if err != nil {
			warnings = append(warnings, fmt.Sprintf("line %d (%s): %v", line, activity.Name, err))
			continue
		}
		activity.Basis = basis

		sensitive := map[string]bool{}
		for _, label := range splitList(cell(row, "sensitive_personal_data")) {
			sensitive[normaliseLabel(label)] = true
		}
		for _, label := range splitList(cell(row, "personal_data")) {
			activity.Categories = append(activity.Categories, Category{Label: label, Sensitive: sensitive[normaliseLabel(label)]})
		}
		// A sensitive category listed only in the sensitive column still
		// belongs in the record.
		for _, label := range splitList(cell(row, "sensitive_personal_data")) {
			found := false
			for _, existing := range activity.Categories {
				if normaliseLabel(existing.Label) == normaliseLabel(label) {
					found = true
					break
				}
			}
			if !found {
				activity.Categories = append(activity.Categories, Category{Label: label, Sensitive: true})
			}
		}

		activity.SubjectCount = atoi(cell(row, "individuals"))
		activity.SensitiveSubjectCount = atoi(cell(row, "individuals_sensitive"))

		activity.Normalise()
		if err := activity.Validate(); err != nil {
			warnings = append(warnings, fmt.Sprintf("line %d (%s): %v", line, activity.Name, err))
			continue
		}
		out = append(out, activity)
	}
	return out, warnings, nil
}

// breachHeader is the breach register's columns.
var breachHeader = []string{
	"ref", "drill", "recorded_at", "discovered", "recorded_after_discovery",
	"title", "description", "systems", "activities", "data_subjects",
	"sensitive", "acquired", "serious_harm", "harm_reasoning", "measures",
	"verdict", "deadline_72h", "overdue", "no_delay",
	"notified_npc", "notified_subjects", "full_report", "corrects", "corrected_by",
}

// WriteBreachCSV writes the breach register, oldest entry first — the order it
// was written in, which is the order that matters for a register.
func WriteBreachCSV(out io.Writer, register *Register, asOf Stamp) error {
	writer := csv.NewWriter(out)
	if err := writer.Write(breachHeader); err != nil {
		return err
	}
	for _, incident := range register.Incidents {
		assessment := register.Assess(incident, asOf)
		lag := ""
		if !incident.Discovered.Zero() && !incident.RecordedAt.Zero() {
			lag = HumanDuration(incident.RecordedAt.Sub(incident.Discovered))
		}
		stamps := map[EventKind]string{}
		for _, event := range incident.Events {
			if _, already := stamps[event.Kind]; !already {
				stamps[event.Kind] = event.At.String()
			}
		}
		row := []string{
			incident.Ref, yesNo(incident.Drill), incident.RecordedAt.String(), incident.Discovered.String(), lag,
			incident.Title, incident.Description, incident.Systems,
			strings.Join(incident.Activities, "; "), strconv.Itoa(incident.Subjects),
			string(incident.Sensitive), string(incident.Acquired), string(incident.SeriousHarm),
			incident.Harm, incident.Measures,
			assessment.Verdict, assessment.Deadline.String(), yesNo(assessment.Overdue), yesNo(assessment.NoDelay),
			stamps[EventNotifiedNPC], stamps[EventNotifiedSubject], stamps[EventFullReport],
			incident.Corrects, assessment.CorrectedBy,
		}
		if err := writer.Write(row); err != nil {
			return err
		}
	}
	writer.Flush()
	return writer.Error()
}

func yesNo(b bool) string {
	if b {
		return "yes"
	}
	return "no"
}

func truthy(raw string) bool {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "yes", "y", "true", "1":
		return true
	default:
		return false
	}
}

func splitList(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	separator := "; "
	if !strings.Contains(raw, ";") && strings.Contains(raw, ",") {
		separator = ","
	}
	parts := strings.Split(raw, strings.TrimSpace(separator))
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		if part = strings.TrimSpace(part); part != "" {
			out = append(out, part)
		}
	}
	return out
}

func atoi(raw string) int {
	n, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil || n < 0 {
		return 0
	}
	return n
}
