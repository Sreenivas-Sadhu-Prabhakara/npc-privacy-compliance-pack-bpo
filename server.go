package main

import (
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"strconv"
	"strings"

	"github.com/sreenivas-sadhu-prabhakara/npc-privacy-compliance-pack-bpo/internal/privacy"
)

// maxBodyBytes caps every request body. The interface never sends anything
// large, and a CSV of a few hundred processing activities is well inside this.
const maxBodyBytes = 4 << 20 // 4 MiB

// Server wires the local web interface and the JSON API over one Store.
//
// Everything is same-origin: the interface is served from the binary and talks
// to /api on the same loopback address. There is no other origin involved and
// no outbound request of any kind.
type Server struct {
	store *Store
	ui    fs.FS
	mux   *http.ServeMux
}

// NewServer builds the router.
func NewServer(store *Store, ui fs.FS) *Server {
	s := &Server{store: store, ui: ui, mux: http.NewServeMux()}
	s.routes()
	return s
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// A local tool still sets the headers that stop a stray page in another
	// tab from reading somebody's breach register.
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("Cache-Control", "no-store")
	s.mux.ServeHTTP(w, r)
}

func (s *Server) routes() {
	s.mux.Handle("GET /", http.FileServerFS(s.ui))

	s.mux.HandleFunc("GET /api/state", s.handleState)
	s.mux.HandleFunc("GET /api/triage", s.handleTriage)
	s.mux.HandleFunc("GET /api/review", s.handleReview)
	s.mux.HandleFunc("GET /api/ledger", s.handleLedger)
	s.mux.HandleFunc("GET /api/incident", s.handleIncident)
	s.mux.HandleFunc("GET /api/annual", s.handleAnnual)
	s.mux.HandleFunc("GET /api/manual.md", s.handleManual)
	s.mux.HandleFunc("GET /api/notification.md", s.handleNotification)
	s.mux.HandleFunc("GET /api/activities.csv", s.handleExportActivities)
	s.mux.HandleFunc("GET /api/breach-register.csv", s.handleExportBreaches)

	s.mux.HandleFunc("PUT /api/activity", s.handlePutActivity)
	s.mux.HandleFunc("DELETE /api/activity", s.handleDeleteActivity)
	s.mux.HandleFunc("POST /api/starter", s.handleAddStarter)
	s.mux.HandleFunc("POST /api/activities.csv", s.handleImportActivities)
	s.mux.HandleFunc("PUT /api/settings", s.handlePutSettings)
	s.mux.HandleFunc("PUT /api/tick", s.handlePutTick)

	// The two append-only routes. Both are POST and there is deliberately no
	// PUT and no DELETE for either: the register only grows.
	s.mux.HandleFunc("POST /api/incident", s.handleAppendIncident)
	s.mux.HandleFunc("POST /api/event", s.handleAppendEvent)
}

// ---------- reads ----------

type stateResponse struct {
	Now         privacy.Stamp        `json:"now"`
	DataFile    string               `json:"dataFile"`
	Org         privacy.Org          `json:"org"`
	DPO         privacy.DPO          `json:"dpo"`
	Settings    privacy.Settings     `json:"settings"`
	Activities  []privacy.Activity   `json:"activities"`
	Bases       []privacy.BasisInfo  `json:"bases"`
	Suggestions []privacy.Suggestion `json:"suggestions"`
	Starters    []privacy.Starter    `json:"starters"`
	Checklists  privacy.Checklists   `json:"checklists"`
	Triage      privacy.Triage       `json:"triage"`
	Findings    []privacy.Finding    `json:"findings"`
	Counts      map[string]int       `json:"counts"`
	Open        []privacy.Display    `json:"open"`
	Incidents   int                  `json:"incidents"`
	Drills      int                  `json:"drills"`
	Limits      limitsInfo           `json:"limits"`
	Roles       []roleInfo           `json:"roles"`
	EventKinds  []eventKindInfo      `json:"eventKinds"`
}

type limitsInfo struct {
	NotifyHours        int `json:"notifyHours"`
	FullReportDays     int `json:"fullReportDays"`
	NoDelaySubjects    int `json:"noDelaySubjects"`
	NewSystemDays      int `json:"newSystemDays"`
	EmployeeThreshold  int `json:"employeeThreshold"`
	SensitiveThreshold int `json:"sensitiveThreshold"`
}

type roleInfo struct {
	Code  privacy.Role `json:"code"`
	Label string       `json:"label"`
}

type eventKindInfo struct {
	Code  privacy.EventKind `json:"code"`
	Label string            `json:"label"`
}

func (s *Server) handleState(w http.ResponseWriter, r *http.Request) {
	now := privacy.Now()
	out := stateResponse{
		Now:         now,
		DataFile:    s.store.Path(),
		Activities:  []privacy.Activity{},
		Bases:       privacy.AllBases(),
		Suggestions: privacy.AllSuggestions(),
		Starters:    privacy.AllStarters(),
		Limits: limitsInfo{
			NotifyHours:        privacy.BreachNotifyHours,
			FullReportDays:     privacy.BreachFullReportDays,
			NoDelaySubjects:    privacy.BreachNoDelaySubjects,
			NewSystemDays:      privacy.NewSystemRegistrationDays,
			EmployeeThreshold:  privacy.DefaultEmployeeThreshold,
			SensitiveThreshold: privacy.DefaultSensitiveSubjectThreshold,
		},
		Roles: []roleInfo{
			{Code: privacy.RoleController, Label: privacy.RoleLabel(privacy.RoleController)},
			{Code: privacy.RoleProcessor, Label: privacy.RoleLabel(privacy.RoleProcessor)},
			{Code: privacy.RoleBoth, Label: privacy.RoleLabel(privacy.RoleBoth)},
		},
	}
	for _, kind := range []privacy.EventKind{
		privacy.EventContained, privacy.EventAssessed, privacy.EventNotifiedNPC,
		privacy.EventNotifiedSubject, privacy.EventFullReport, privacy.EventNote,
	} {
		out.EventKinds = append(out.EventKinds, eventKindInfo{Code: kind, Label: privacy.EventLabel(kind)})
	}

	s.store.Read(func(register *privacy.Register) {
		out.Org = register.Org
		out.DPO = register.DPO
		out.Settings = register.Settings
		out.Activities = append(out.Activities, register.Activities...)
		out.Checklists = register.Checklists()
		out.Triage = register.Triage(now)
		out.Findings = register.Review()
		out.Counts = privacy.CountFindings(out.Findings)
		out.Open = register.Open(now)
		for _, incident := range register.Incidents {
			if incident.Drill {
				out.Drills++
			} else {
				out.Incidents++
			}
		}
	})
	privacy.SortActivities(out.Activities)
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleTriage(w http.ResponseWriter, r *http.Request) {
	asOf, err := asOfParam(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	var out privacy.Triage
	s.store.Read(func(register *privacy.Register) { out = register.Triage(asOf) })
	writeJSON(w, http.StatusOK, out)
}

type reviewResponse struct {
	Findings []privacy.Finding `json:"findings"`
	Counts   map[string]int    `json:"counts"`
}

func (s *Server) handleReview(w http.ResponseWriter, r *http.Request) {
	out := reviewResponse{Findings: []privacy.Finding{}}
	s.store.Read(func(register *privacy.Register) {
		out.Findings = append(out.Findings, register.Review()...)
	})
	out.Counts = privacy.CountFindings(out.Findings)
	writeJSON(w, http.StatusOK, out)
}

type ledgerResponse struct {
	AsOf    privacy.Stamp     `json:"asOf"`
	Entries []privacy.Display `json:"entries"`
}

func (s *Server) handleLedger(w http.ResponseWriter, r *http.Request) {
	asOf, err := asOfParam(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	drills := r.URL.Query().Get("drills") != "no"
	out := ledgerResponse{AsOf: asOf, Entries: []privacy.Display{}}
	s.store.Read(func(register *privacy.Register) {
		out.Entries = append(out.Entries, register.Ledger(asOf, drills)...)
	})
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleIncident(w http.ResponseWriter, r *http.Request) {
	ref := strings.TrimSpace(r.URL.Query().Get("ref"))
	asOf, err := asOfParam(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	var out privacy.Display
	found := false
	s.store.Read(func(register *privacy.Register) {
		incident, ok := register.Incident(ref)
		if !ok {
			return
		}
		found = true
		out = privacy.Display{Incident: incident, Assessment: register.Assess(incident, asOf)}
	})
	if !found {
		writeError(w, http.StatusNotFound, fmt.Errorf("there is no entry %q in this register", ref))
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleAnnual(w http.ResponseWriter, r *http.Request) {
	asOf, err := asOfParam(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	year := asOf.Year()
	if raw := strings.TrimSpace(r.URL.Query().Get("year")); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 1900 || parsed > 2200 {
			writeError(w, http.StatusBadRequest, fmt.Errorf("%q is not a year this tool will report on", raw))
			return
		}
		year = parsed
	}
	var out privacy.AnnualReport
	s.store.Read(func(register *privacy.Register) { out = register.Annual(year, asOf) })
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleManual(w http.ResponseWriter, r *http.Request) {
	asOf, err := asOfParam(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	var text string
	s.store.Read(func(register *privacy.Register) { text = register.Manual(asOf) })
	writeMarkdown(w, "privacy-manual.md", text)
}

func (s *Server) handleNotification(w http.ResponseWriter, r *http.Request) {
	ref := strings.TrimSpace(r.URL.Query().Get("ref"))
	asOf, err := asOfParam(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	var text, name string
	s.store.Read(func(register *privacy.Register) {
		incident, ok := register.Incident(ref)
		if !ok {
			return
		}
		text = register.Notification(incident, asOf)
		name = strings.ToLower(incident.Ref) + "-notification-draft.md"
	})
	if text == "" {
		writeError(w, http.StatusNotFound, fmt.Errorf("there is no entry %q in this register", ref))
		return
	}
	writeMarkdown(w, name, text)
}

func (s *Server) handleExportActivities(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="processing-activities.csv"`)
	// The status line goes out with the first byte, so a write that fails
	// part-way can only stop. Nothing is lost: an export does not touch the
	// data file and the owner simply downloads it again.
	s.store.Read(func(register *privacy.Register) {
		_ = privacy.WriteActivitiesCSV(w, register)
	})
}

func (s *Server) handleExportBreaches(w http.ResponseWriter, r *http.Request) {
	asOf, err := asOfParam(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="breach-register.csv"`)
	s.store.Read(func(register *privacy.Register) {
		_ = privacy.WriteBreachCSV(w, register, asOf)
	})
}

// ---------- writes ----------

func (s *Server) handlePutActivity(w http.ResponseWriter, r *http.Request) {
	var in privacy.Activity
	if err := decodeBody(r, &in); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	var saved privacy.Activity
	if err := s.store.Write(func(register *privacy.Register) error {
		var err error
		saved, err = register.PutActivity(in)
		return err
	}); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, saved)
}

func (s *Server) handleDeleteActivity(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.URL.Query().Get("id"))
	if err := s.store.Write(func(register *privacy.Register) error {
		if !register.RemoveActivity(id) {
			return fmt.Errorf("there is no processing activity %q in this pack", id)
		}
		return nil
	}); err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"removed": id})
}

func (s *Server) handleAddStarter(w http.ResponseWriter, r *http.Request) {
	label := strings.TrimSpace(r.URL.Query().Get("label"))
	var saved privacy.Activity
	if err := s.store.Write(func(register *privacy.Register) error {
		var err error
		saved, err = register.AddStarter(label)
		return err
	}); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, saved)
}

type settingsRequest struct {
	Org      *privacy.Org      `json:"org"`
	DPO      *privacy.DPO      `json:"dpo"`
	Settings *privacy.Settings `json:"settings"`
}

func (s *Server) handlePutSettings(w http.ResponseWriter, r *http.Request) {
	var in settingsRequest
	if err := decodeBody(r, &in); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := s.store.Write(func(register *privacy.Register) error {
		if in.Org != nil {
			register.Org = *in.Org
		}
		if in.DPO != nil {
			register.DPO = *in.DPO
		}
		if in.Settings != nil {
			status, err := privacy.ParseRegistrationStatus(in.Settings.RegistrationStatus)
			if err != nil {
				return err
			}
			// The ticks are not settable here: they have their own route,
			// which checks each key, and letting a settings save replace the
			// whole map would let a typo wipe the checklist.
			ticks := register.Settings.Ticks
			register.Settings = *in.Settings
			register.Settings.RegistrationStatus = status
			register.Settings.Ticks = ticks
		}
		register.Normalise()
		return nil
	}); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	s.handleState(w, r)
}

type tickRequest struct {
	Key  string `json:"key"`
	Done bool   `json:"done"`
}

func (s *Server) handlePutTick(w http.ResponseWriter, r *http.Request) {
	var in tickRequest
	if err := decodeBody(r, &in); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := s.store.Write(func(register *privacy.Register) error {
		return register.SetTick(in.Key, in.Done)
	}); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"key": in.Key, "done": in.Done})
}

func (s *Server) handleAppendIncident(w http.ResponseWriter, r *http.Request) {
	var in privacy.Incident
	if err := decodeBody(r, &in); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	var saved privacy.Incident
	if err := s.store.Write(func(register *privacy.Register) error {
		var err error
		saved, err = register.Append(in)
		return err
	}); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, saved)
}

type eventRequest struct {
	Ref   string        `json:"ref"`
	Event privacy.Event `json:"event"`
}

func (s *Server) handleAppendEvent(w http.ResponseWriter, r *http.Request) {
	var in eventRequest
	if err := decodeBody(r, &in); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	var saved privacy.Event
	if err := s.store.Write(func(register *privacy.Register) error {
		var err error
		saved, err = register.AppendEvent(strings.TrimSpace(in.Ref), in.Event)
		return err
	}); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, saved)
}

type importResponse struct {
	Mode       string   `json:"mode"`
	Activities int      `json:"activities"`
	Warnings   []string `json:"warnings"`
}

func (s *Server) handleImportActivities(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	if err != nil {
		writeError(w, http.StatusRequestEntityTooLarge, fmt.Errorf("that file is too large to import: %w", err))
		return
	}
	imported, warnings, err := privacy.ReadActivitiesCSV(strings.NewReader(string(body)))
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	mode := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("mode")))
	if mode == "" {
		mode = "merge"
	}
	out := importResponse{Mode: mode, Warnings: warnings}
	if out.Warnings == nil {
		out.Warnings = []string{}
	}

	switch mode {
	case "replace":
		if err := s.store.ReplaceActivities(imported); err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
	case "merge":
		if err := s.store.Write(func(register *privacy.Register) error {
			for _, activity := range imported {
				if _, err := register.PutActivity(activity); err != nil {
					out.Warnings = append(out.Warnings, err.Error())
				}
			}
			return nil
		}); err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
	default:
		writeError(w, http.StatusBadRequest, fmt.Errorf("mode %q is not \"merge\" or \"replace\"", mode))
		return
	}

	s.store.Read(func(register *privacy.Register) { out.Activities = len(register.Activities) })
	writeJSON(w, http.StatusOK, out)
}

// ---------- plumbing ----------

// asOfParam reads the moment being asked about. The interface normally leaves
// it off and gets now, but a drill wants to look at the clock from a chosen
// hour, and the annual report wants to look at a closed year.
func asOfParam(r *http.Request) (privacy.Stamp, error) {
	raw := r.URL.Query().Get("asOf")
	if strings.TrimSpace(raw) == "" {
		return privacy.Now(), nil
	}
	parsed, err := privacy.ParseStamp(raw)
	if err != nil {
		return privacy.Stamp{}, err
	}
	if parsed.Zero() {
		return privacy.Now(), nil
	}
	return parsed, nil
}

func decodeBody(r *http.Request, target any) error {
	decoder := json.NewDecoder(io.LimitReader(r.Body, maxBodyBytes))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return fmt.Errorf("could not read the request: %w", err)
	}
	return nil
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	encoder := json.NewEncoder(w)
	encoder.SetEscapeHTML(true)
	_ = encoder.Encode(payload)
}

func writeMarkdown(w http.ResponseWriter, filename, text string) {
	w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="`+filename+`"`)
	_, _ = io.WriteString(w, text)
}

func writeError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]string{"error": err.Error()})
}
