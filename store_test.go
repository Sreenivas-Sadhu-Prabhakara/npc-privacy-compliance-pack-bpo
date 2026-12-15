package main

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/sreenivas-sadhu-prabhakara/npc-privacy-compliance-pack-bpo/internal/privacy"
)

func TestOpenStoreOnAMissingFileLeavesNothingBehind(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pack.json")
	store, err := OpenStore(path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	if _, err := os.Stat(store.Path()); !os.IsNotExist(err) {
		t.Fatal("opening the store created the data file before anything was saved")
	}
	store.Read(func(register *privacy.Register) {
		if register.Settings.EmployeeThreshold != privacy.DefaultEmployeeThreshold {
			t.Fatalf("a fresh pack has threshold %d", register.Settings.EmployeeThreshold)
		}
	})
}

func TestSaveIsAtomicAndOwnerOnly(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "pack.json")
	store, err := OpenStore(path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	if err := store.Write(func(register *privacy.Register) error {
		register.Org.Name = "Example BPO"
		return nil
	}); err != nil {
		t.Fatalf("write: %v", err)
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat: %v", err)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Fatalf("the pack is saved with permissions %v, want 0600 — it holds personal data", info.Mode().Perm())
	}

	// No temporary file is left beside it.
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read dir: %v", err)
	}
	for _, entry := range entries {
		if strings.Contains(entry.Name(), ".tmp-") {
			t.Fatalf("a temporary file was left behind: %s", entry.Name())
		}
	}

	again, err := OpenStore(path)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	again.Read(func(register *privacy.Register) {
		if register.Org.Name != "Example BPO" {
			t.Fatalf("the name came back as %q", register.Org.Name)
		}
	})
}

// A failed edit must not reach the file.
func TestAFailedWriteSavesNothing(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pack.json")
	store, _ := OpenStore(path)
	if err := store.Write(func(register *privacy.Register) error {
		register.Org.Name = "Saved"
		return nil
	}); err != nil {
		t.Fatalf("write: %v", err)
	}

	wantErr := store.Write(func(register *privacy.Register) error {
		_, err := register.PutActivity(privacy.Activity{Name: "", Purpose: ""})
		return err
	})
	if wantErr == nil {
		t.Fatal("an invalid activity was saved")
	}
	raw, _ := os.ReadFile(path)
	if strings.Contains(string(raw), `"activities": [\n`) {
		t.Fatal("the failed activity reached the file")
	}
	store.Read(func(register *privacy.Register) {
		if len(register.Activities) != 0 {
			t.Fatalf("the failed activity is in memory: %+v", register.Activities)
		}
	})
}

func TestBrokenDataFileIsReportedNotSwallowed(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pack.json")
	if err := os.WriteFile(path, []byte("{not json"), 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}
	if _, err := OpenStore(path); err == nil {
		t.Fatal("a broken data file opened without complaint")
	}

	// An empty file is not broken: it is a pack nothing has been saved to.
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}
	if _, err := OpenStore(path); err != nil {
		t.Fatalf("an empty data file was refused: %v", err)
	}
}

// Replacing the processing activities must leave the register, the DPO and the
// settings untouched. An append-only register a spreadsheet can overwrite is
// not append-only.
func TestReplaceActivitiesKeepsEverythingElse(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pack.json")
	store, _ := OpenStore(path)

	if err := store.Write(func(register *privacy.Register) error {
		register.Org.Name = "Example BPO"
		register.DPO.Name = "A. Reyes"
		register.Settings.AnnualReportDue = "31 March — check"
		if err := register.SetTick("dpo-designate", true); err != nil {
			return err
		}
		_, err := register.Append(privacy.Incident{
			Title: "Laptop taken", Sensitive: privacy.Yes, Acquired: privacy.Yes, SeriousHarm: privacy.Yes,
		})
		return err
	}); err != nil {
		t.Fatalf("write: %v", err)
	}

	replacement := []privacy.Activity{{
		Name: "Imported", Purpose: "A purpose", Role: privacy.RoleProcessor, Basis: privacy.Sec12Contract,
	}}
	if err := store.ReplaceActivities(replacement); err != nil {
		t.Fatalf("replace: %v", err)
	}

	store.Read(func(register *privacy.Register) {
		if register.Org.Name != "Example BPO" || register.DPO.Name != "A. Reyes" {
			t.Fatal("replacing the activities lost the organisation or the DPO")
		}
		if register.Settings.AnnualReportDue != "31 March — check" {
			t.Fatal("replacing the activities lost the settings")
		}
		if !register.Settings.Ticks["dpo-designate"] {
			t.Fatal("replacing the activities lost the checklist ticks")
		}
		if len(register.Incidents) != 1 {
			t.Fatalf("replacing the activities left %d register entries, want 1", len(register.Incidents))
		}
		if len(register.Activities) != 1 || register.Activities[0].Name != "Imported" {
			t.Fatalf("the replacement did not land: %+v", register.Activities)
		}
	})
}

// The register survives a save and a reload with its references and its
// timestamps intact, which is the only reason it is worth anything.
func TestRegisterSurvivesAReload(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pack.json")
	store, _ := OpenStore(path)

	var ref string
	var recorded privacy.Stamp
	if err := store.Write(func(register *privacy.Register) error {
		saved, err := register.Append(privacy.Incident{
			Title: "Laptop taken", Discovered: privacy.MustParseStamp("2026-03-02T08:00:00+08:00"),
			Sensitive: privacy.Yes, Acquired: privacy.Yes, SeriousHarm: privacy.Yes,
		})
		if err != nil {
			return err
		}
		ref, recorded = saved.Ref, saved.RecordedAt
		_, err = register.AppendEvent(ref, privacy.Event{Kind: privacy.EventNotifiedNPC, Note: "filed"})
		return err
	}); err != nil {
		t.Fatalf("write: %v", err)
	}

	again, err := OpenStore(path)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	again.Read(func(register *privacy.Register) {
		incident, ok := register.Incident(ref)
		if !ok {
			t.Fatalf("entry %s did not survive the reload", ref)
		}
		if !incident.RecordedAt.Equal(recorded) {
			t.Fatalf("RecordedAt came back as %s, was %s", incident.RecordedAt, recorded)
		}
		if incident.Discovered.String() != "2026-03-02T08:00:00+08:00" {
			t.Fatalf("the time of discovery came back as %s", incident.Discovered)
		}
		if len(incident.Events) != 1 || incident.Events[0].Kind != privacy.EventNotifiedNPC {
			t.Fatalf("the events did not survive: %+v", incident.Events)
		}
	})
}
