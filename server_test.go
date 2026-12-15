package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/sreenivas-sadhu-prabhakara/npc-privacy-compliance-pack-bpo/internal/privacy"
)

func newTestServer(t *testing.T) (*Server, *Store) {
	t.Helper()
	dir := t.TempDir()
	store, err := OpenStore(filepath.Join(dir, "pack.json"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	ui := fstest.MapFS{"index.html": &fstest.MapFile{Data: []byte("<!DOCTYPE html><title>x</title>")}}
	return NewServer(store, ui), store
}

func do(t *testing.T, server *Server, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	var reader *strings.Reader
	if body == "" {
		reader = strings.NewReader("")
	} else {
		reader = strings.NewReader(body)
	}
	request := httptest.NewRequest(method, path, reader)
	recorder := httptest.NewRecorder()
	server.ServeHTTP(recorder, request)
	return recorder
}

func TestStateServesTheWholePack(t *testing.T) {
	server, _ := newTestServer(t)
	response := do(t, server, "GET", "/api/state", "")
	if response.Code != http.StatusOK {
		t.Fatalf("state returned %d: %s", response.Code, response.Body.String())
	}
	var payload map[string]any
	if err := json.Unmarshal(response.Body.Bytes(), &payload); err != nil {
		t.Fatalf("state is not JSON: %v", err)
	}
	for _, key := range []string{"now", "dataFile", "org", "dpo", "settings", "activities", "bases", "starters", "checklists", "triage", "findings", "limits"} {
		if _, ok := payload[key]; !ok {
			t.Fatalf("state has no %q", key)
		}
	}
	limits := payload["limits"].(map[string]any)
	if limits["notifyHours"].(float64) != privacy.BreachNotifyHours {
		t.Fatalf("the state reports %v notify hours", limits["notifyHours"])
	}
	if response.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("the pack is being served cacheable")
	}
	if response.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatal("nosniff is missing")
	}
}

func TestActivityRoundTripThroughTheAPI(t *testing.T) {
	server, store := newTestServer(t)

	body := `{"name":"Payroll","purpose":"Paying staff","role":"pic",
	  "categories":[{"label":"TIN","sensitive":true}],"basis":"s13b","basisNote":"The tax statutes.",
	  "retention":"Ten years","security":"Encrypted share","sensitiveSubjectCount":40}`
	response := do(t, server, "PUT", "/api/activity", body)
	if response.Code != http.StatusOK {
		t.Fatalf("put returned %d: %s", response.Code, response.Body.String())
	}
	var saved privacy.Activity
	if err := json.Unmarshal(response.Body.Bytes(), &saved); err != nil {
		t.Fatalf("response is not an activity: %v", err)
	}
	if saved.ID != "payroll" {
		t.Fatalf("the activity came back with id %q", saved.ID)
	}

	// It is on disk, not only in memory.
	raw, err := os.ReadFile(store.Path())
	if err != nil {
		t.Fatalf("the data file was not written: %v", err)
	}
	if !strings.Contains(string(raw), "Payroll") {
		t.Fatal("the activity is not in the data file")
	}

	if response := do(t, server, "DELETE", "/api/activity?id=payroll", ""); response.Code != http.StatusOK {
		t.Fatalf("delete returned %d: %s", response.Code, response.Body.String())
	}
	if response := do(t, server, "DELETE", "/api/activity?id=payroll", ""); response.Code != http.StatusNotFound {
		t.Fatalf("deleting twice returned %d, want 404", response.Code)
	}
}

// Section 13 is enforced at the API boundary too, not only in the domain.
func TestAPIRefusesSensitiveDataOnASectionTwelveGround(t *testing.T) {
	server, _ := newTestServer(t)
	body := `{"name":"Payroll","purpose":"Paying staff","role":"pic",
	  "categories":[{"label":"TIN","sensitive":true}],"basis":"s12a"}`
	response := do(t, server, "PUT", "/api/activity", body)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("put returned %d, want 400", response.Code)
	}
	if !strings.Contains(response.Body.String(), "section 13") {
		t.Fatalf("the error does not name section 13: %s", response.Body.String())
	}
}

func TestAPIRejectsUnknownFields(t *testing.T) {
	server, _ := newTestServer(t)
	body := `{"name":"Payroll","purpose":"p","role":"pic","basis":"s12a","sneaky":"value"}`
	if response := do(t, server, "PUT", "/api/activity", body); response.Code != http.StatusBadRequest {
		t.Fatalf("an unknown field returned %d, want 400", response.Code)
	}
}

// The API must not let a caller choose an entry's reference or its recorded
// time, which is the claim the whole register rests on.
func TestAppendIncidentIgnoresCallerSuppliedIdentity(t *testing.T) {
	server, _ := newTestServer(t)
	body := `{"ref":"PDB-1999-001","recordedAt":"2019-01-01T00:00:00+08:00",
	  "title":"Laptop taken","discovered":"2026-03-02T08:00:00+08:00",
	  "sensitive":"yes","acquired":"yes","seriousHarm":"yes","subjects":40}`
	response := do(t, server, "POST", "/api/incident", body)
	if response.Code != http.StatusOK {
		t.Fatalf("append returned %d: %s", response.Code, response.Body.String())
	}
	var saved privacy.Incident
	if err := json.Unmarshal(response.Body.Bytes(), &saved); err != nil {
		t.Fatalf("response is not an incident: %v", err)
	}
	if saved.Ref == "PDB-1999-001" {
		t.Fatal("the API let the caller choose the entry's reference")
	}
	if saved.RecordedAt.Year() != privacy.Now().Year() {
		t.Fatal("the API let the caller back-date the entry")
	}
}

// There is deliberately no route that edits or deletes a register entry.
func TestThereIsNoWayToEditOrDeleteARegisterEntry(t *testing.T) {
	server, _ := newTestServer(t)
	body := `{"title":"Laptop taken","sensitive":"yes","acquired":"yes","seriousHarm":"yes"}`
	if response := do(t, server, "POST", "/api/incident", body); response.Code != http.StatusOK {
		t.Fatalf("append returned %d: %s", response.Code, response.Body.String())
	}
	for _, method := range []string{"PUT", "DELETE", "PATCH"} {
		response := do(t, server, method, "/api/incident", body)
		if response.Code == http.StatusOK {
			t.Fatalf("%s /api/incident succeeded, so an entry can be rewritten", method)
		}
	}
	for _, method := range []string{"PUT", "DELETE"} {
		if response := do(t, server, method, "/api/event", `{"ref":"x"}`); response.Code == http.StatusOK {
			t.Fatalf("%s /api/event succeeded", method)
		}
	}
}

func TestEventAppendAndAssessment(t *testing.T) {
	server, _ := newTestServer(t)
	body := `{"title":"Laptop taken","discovered":"2026-03-02T08:00:00+08:00",
	  "sensitive":"yes","acquired":"yes","seriousHarm":"yes","subjects":40,
	  "description":"Taken from a car","measures":"Remote wipe","harm":"Identity fraud risk"}`
	var saved privacy.Incident
	if err := json.Unmarshal(do(t, server, "POST", "/api/incident", body).Body.Bytes(), &saved); err != nil {
		t.Fatalf("append: %v", err)
	}

	event := `{"ref":"` + saved.Ref + `","event":{"kind":"notified-npc","note":"Filed online"}}`
	if response := do(t, server, "POST", "/api/event", event); response.Code != http.StatusOK {
		t.Fatalf("event returned %d: %s", response.Code, response.Body.String())
	}

	response := do(t, server, "GET", "/api/incident?ref="+saved.Ref+"&asOf=2026-03-03T09:00:00%2B08:00", "")
	if response.Code != http.StatusOK {
		t.Fatalf("incident returned %d: %s", response.Code, response.Body.String())
	}
	var display privacy.Display
	if err := json.Unmarshal(response.Body.Bytes(), &display); err != nil {
		t.Fatalf("response is not a display: %v", err)
	}
	if display.Assessment.Verdict != "required" {
		t.Fatalf("verdict is %q", display.Assessment.Verdict)
	}
	if len(display.Incident.Events) != 1 {
		t.Fatalf("the entry has %d events", len(display.Incident.Events))
	}
	if display.Assessment.Deadline.String() != "2026-03-05T08:00:00+08:00" {
		t.Fatalf("the deadline is %s", display.Assessment.Deadline)
	}

	if response := do(t, server, "GET", "/api/incident?ref=PDB-1999-001", ""); response.Code != http.StatusNotFound {
		t.Fatalf("an entry that does not exist returned %d, want 404", response.Code)
	}
}

func TestTickRouteGuardsItsKeys(t *testing.T) {
	server, _ := newTestServer(t)
	if response := do(t, server, "PUT", "/api/tick", `{"key":"dpo-designate","done":true}`); response.Code != http.StatusOK {
		t.Fatalf("a real key returned %d: %s", response.Code, response.Body.String())
	}
	if response := do(t, server, "PUT", "/api/tick", `{"key":"made-up","done":true}`); response.Code != http.StatusBadRequest {
		t.Fatalf("a made-up key returned %d, want 400", response.Code)
	}
}

// A settings save must not be able to wipe the checklist.
func TestSettingsSaveKeepsTheTicks(t *testing.T) {
	server, store := newTestServer(t)
	if response := do(t, server, "PUT", "/api/tick", `{"key":"dpo-designate","done":true}`); response.Code != http.StatusOK {
		t.Fatalf("tick: %s", response.Body.String())
	}
	body := `{"settings":{"employeeThreshold":250,"sensitiveThreshold":1000,"registrationStatus":"declared",
	  "registrationRef":"","registrationFiled":null,"registrationExpires":null,"annualReportDue":"31 March — check",
	  "manualReviewed":null,"piaReviewed":null,"ticks":{}}}`
	if response := do(t, server, "PUT", "/api/settings", body); response.Code != http.StatusOK {
		t.Fatalf("settings returned %d: %s", response.Code, response.Body.String())
	}
	kept := false
	store.Read(func(register *privacy.Register) {
		kept = register.Settings.Ticks["dpo-designate"]
		if register.Settings.AnnualReportDue != "31 March — check" {
			t.Fatalf("the annual report date did not save: %q", register.Settings.AnnualReportDue)
		}
		if register.Settings.RegistrationStatus != "declared" {
			t.Fatalf("the status did not save: %q", register.Settings.RegistrationStatus)
		}
	})
	if !kept {
		t.Fatal("a settings save wiped the checklist ticks")
	}
}

func TestSettingsRefusesAStatusItDoesNotKnow(t *testing.T) {
	server, _ := newTestServer(t)
	body := `{"settings":{"employeeThreshold":250,"sensitiveThreshold":1000,"registrationStatus":"definitely-fine",
	  "registrationRef":"","registrationFiled":null,"registrationExpires":null,"annualReportDue":"",
	  "manualReviewed":null,"piaReviewed":null,"ticks":{}}}`
	if response := do(t, server, "PUT", "/api/settings", body); response.Code != http.StatusBadRequest {
		t.Fatalf("an unknown registration status returned %d, want 400", response.Code)
	}
}

func TestStarterRoute(t *testing.T) {
	server, _ := newTestServer(t)
	label := privacy.AllStarters()[0].Label
	path := "/api/starter?label=" + strings.ReplaceAll(label, " ", "%20")
	if response := do(t, server, "POST", path, ""); response.Code != http.StatusOK {
		t.Fatalf("starter returned %d: %s", response.Code, response.Body.String())
	}
	if response := do(t, server, "POST", path, ""); response.Code != http.StatusBadRequest {
		t.Fatalf("adding the same starter twice returned %d, want 400", response.Code)
	}
}

func TestExportsAndGenerators(t *testing.T) {
	server, _ := newTestServer(t)
	body := `{"name":"Payroll","purpose":"Paying staff","role":"pic",
	  "categories":[{"label":"TIN","sensitive":true}],"basis":"s13b","basisNote":"The tax statutes.",
	  "retention":"Ten years","security":"Encrypted share","sensitiveSubjectCount":40}`
	if response := do(t, server, "PUT", "/api/activity", body); response.Code != http.StatusOK {
		t.Fatalf("put: %s", response.Body.String())
	}

	csv := do(t, server, "GET", "/api/activities.csv", "")
	if csv.Code != http.StatusOK || !strings.Contains(csv.Body.String(), "Payroll") {
		t.Fatalf("activities.csv returned %d: %s", csv.Code, csv.Body.String())
	}
	if !strings.Contains(csv.Header().Get("Content-Disposition"), "processing-activities.csv") {
		t.Fatalf("the CSV is not offered as a download: %q", csv.Header().Get("Content-Disposition"))
	}

	manual := do(t, server, "GET", "/api/manual.md", "")
	if manual.Code != http.StatusOK || !strings.Contains(manual.Body.String(), "Privacy manual") {
		t.Fatalf("manual.md returned %d", manual.Code)
	}
	if !strings.Contains(manual.Body.String(), "not legal advice") {
		t.Fatal("the generated manual does not say it is not legal advice")
	}

	ledger := do(t, server, "GET", "/api/ledger", "")
	if ledger.Code != http.StatusOK || !strings.Contains(ledger.Body.String(), `"entries"`) {
		t.Fatalf("ledger returned %d: %s", ledger.Code, ledger.Body.String())
	}

	breaches := do(t, server, "GET", "/api/breach-register.csv", "")
	if breaches.Code != http.StatusOK || !strings.Contains(breaches.Body.String(), "recorded_after_discovery") {
		t.Fatalf("breach-register.csv returned %d: %s", breaches.Code, breaches.Body.String())
	}

	if response := do(t, server, "GET", "/api/notification.md?ref=PDB-1999-001", ""); response.Code != http.StatusNotFound {
		t.Fatalf("a notification for an entry that does not exist returned %d", response.Code)
	}
	if response := do(t, server, "GET", "/api/annual?year=notayear", ""); response.Code != http.StatusBadRequest {
		t.Fatalf("a nonsense year returned %d, want 400", response.Code)
	}
	if response := do(t, server, "GET", "/api/ledger?asOf=last%20tuesday", ""); response.Code != http.StatusBadRequest {
		t.Fatalf("a nonsense asOf returned %d, want 400", response.Code)
	}
}

// Importing processing activities must never touch the breach register.
func TestCSVImportLeavesTheBreachRegisterAlone(t *testing.T) {
	server, store := newTestServer(t)
	incident := `{"title":"Laptop taken","sensitive":"yes","acquired":"yes","seriousHarm":"yes"}`
	if response := do(t, server, "POST", "/api/incident", incident); response.Code != http.StatusOK {
		t.Fatalf("append: %s", response.Body.String())
	}

	csv := "name,purpose,role,basis,personal_data\nImported,A purpose,pip,s12b,Name\n"
	response := do(t, server, "POST", "/api/activities.csv?mode=replace", csv)
	if response.Code != http.StatusOK {
		t.Fatalf("import returned %d: %s", response.Code, response.Body.String())
	}

	store.Read(func(register *privacy.Register) {
		if len(register.Incidents) != 1 {
			t.Fatalf("a replace import left %d register entries, want 1", len(register.Incidents))
		}
		if len(register.Activities) != 1 || register.Activities[0].Name != "Imported" {
			t.Fatalf("the import did not replace the activities: %+v", register.Activities)
		}
	})

	if response := do(t, server, "POST", "/api/activities.csv?mode=sideways", csv); response.Code != http.StatusBadRequest {
		t.Fatalf("an unknown import mode returned %d, want 400", response.Code)
	}
}

func TestIndexIsServed(t *testing.T) {
	server, _ := newTestServer(t)
	response := do(t, server, "GET", "/", "")
	if response.Code != http.StatusOK {
		t.Fatalf("the interface returned %d", response.Code)
	}
}
