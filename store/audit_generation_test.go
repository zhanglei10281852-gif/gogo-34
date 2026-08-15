//go:build linux

package store_test

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"hash"
	"os"
	"syscall"
	"testing"
	"time"

	"gridflex/model"
	"gridflex/store"
)

func TestCreateAuditDoesNotMixArtifactGenerations(t *testing.T) {
	s, err := store.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	a := auditGeneration("generation", 100)
	b := auditGeneration("generation", 200)
	if err := s.SaveInput(a); err != nil {
		t.Fatal(err)
	}
	if err := s.SavePlan(model.Plan{ScenarioID: a.ScenarioID}); err != nil {
		t.Fatal(err)
	}
	if err := s.SaveSettlement(model.Settlement{ScenarioID: a.ScenarioID}); err != nil {
		t.Fatal(err)
	}
	baselinePath, _ := s.ArtifactPath(store.BaselineFile)
	if err := syscall.Mkfifo(baselinePath, 0o600); err != nil {
		t.Fatal(err)
	}

	auditDone := make(chan auditResult, 1)
	go func() { snapshot, err := s.CreateAudit(); auditDone <- auditResult{snapshot, err} }()
	fifo := openFIFO(t, baselinePath, model.Baseline{ScenarioID: a.ScenarioID})

	writerDone := make(chan error, 1)
	go func() {
		if err := s.SaveInput(b); err != nil {
			writerDone <- err
			return
		}
		if err := s.SavePlan(model.Plan{ScenarioID: b.ScenarioID, Feasible: true}); err != nil {
			writerDone <- err
			return
		}
		writerDone <- s.SaveSettlement(model.Settlement{ScenarioID: b.ScenarioID, TotalImportWh: 1})
	}()
	writerFinished := false
	select {
	case err := <-writerDone:
		if err != nil {
			t.Fatal(err)
		}
		writerFinished = true
	case <-time.After(100 * time.Millisecond):
	}
	replaceFIFO(t, baselinePath, model.Baseline{ScenarioID: a.ScenarioID})
	if err := fifo.Close(); err != nil {
		t.Fatal(err)
	}

	result := <-auditDone
	if !writerFinished {
		if err := <-writerDone; err != nil {
			t.Fatal(err)
		}
	}
	if result.err != nil {
		t.Fatal(result.err)
	}
	if result.snapshot.Config.Site.ImportLimitW != a.Site.ImportLimitW {
		t.Fatalf("audit config came from wrong generation: %#v", result.snapshot.Config.Site)
	}
	if result.snapshot.ResultSHA256 != resultHashForA(t, a.ScenarioID) {
		t.Fatal("audit combined result artifacts from different generations")
	}
}

type auditResult struct {
	snapshot model.AuditSnapshot
	err      error
}

func auditGeneration(id string, limit int64) model.Scenario {
	return model.Scenario{
		ScenarioID: id, Start: time.Unix(0, 0).UTC(), IntervalMinutes: 60, IntervalCount: 1,
		Site:         model.Site{ImportLimitW: limit},
		Tariffs:      []model.TariffPeriod{{StartIndex: 0, EndIndex: 1, ImportPriceMicroPerKWh: 1}},
		SiteForecast: []model.ForecastPoint{{Index: 0}},
		Vehicles: []model.Vehicle{{
			ID: "ev", CapacityWh: 1000, InitialSOCWh: 500, MinDepartureSOCWh: 500,
			MinSOCWh: 0, MaxSOCWh: 1000, MaxChargeW: 100,
			ChargeEfficiencyPPM: model.PartsPerMillion, DischargeEfficiencyPPM: model.PartsPerMillion,
			ArrivalIndex: 0, DepartureIndex: 1, FairnessWeight: 1,
		}},
	}
}

func openFIFO(t *testing.T, path string, value any) *os.File {
	t.Helper()
	file, err := os.OpenFile(path, os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	data = append(data, '\n')
	if _, err := file.Write(data); err != nil {
		t.Fatal(err)
	}
	return file
}

func replaceFIFO(t *testing.T, path string, value any) {
	t.Helper()
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	data = append(data, '\n')
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
}

func resultHashForA(t *testing.T, id string) string {
	t.Helper()
	h := sha256.New()
	writeNamed(t, h, store.BaselineFile, model.Baseline{ScenarioID: id})
	writeNamed(t, h, store.PlanFile, model.Plan{ScenarioID: id})
	writeNamed(t, h, store.SettlementFile, model.Settlement{ScenarioID: id})
	return hex.EncodeToString(h.Sum(nil))
}

func writeNamed(t *testing.T, h hash.Hash, name string, value any) {
	t.Helper()
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	for _, frame := range [][]byte{[]byte(name), data} {
		var size [8]byte
		binary.BigEndian.PutUint64(size[:], uint64(len(frame)))
		_, _ = h.Write(size[:])
		_, _ = h.Write(frame)
	}
}
