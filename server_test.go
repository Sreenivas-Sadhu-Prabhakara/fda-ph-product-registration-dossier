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
)

func newTestServer(t *testing.T) (*Server, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "dossier-data.json")
	store, err := OpenStore(path)
	if err != nil {
		t.Fatal(err)
	}
	ui := fstest.MapFS{"index.html": {Data: []byte("<title>ui</title>")}}
	return NewServer(store, ui), path
}

func call(t *testing.T, s *Server, method, url, body string) (int, map[string]any) {
	t.Helper()
	req := httptest.NewRequest(method, url, strings.NewReader(body))
	rec := httptest.NewRecorder()
	s.ServeHTTP(rec, req)
	var out map[string]any
	if strings.HasPrefix(rec.Header().Get("Content-Type"), "application/json") {
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatalf("%s %s: bad JSON %q", method, url, rec.Body.String())
		}
	}
	return rec.Code, out
}

func mustOK(t *testing.T, s *Server, method, url, body string) map[string]any {
	t.Helper()
	code, out := call(t, s, method, url, body)
	if code != http.StatusOK {
		t.Fatalf("%s %s -> %d %v", method, url, code, out)
	}
	return out
}

func TestServerFlow(t *testing.T) {
	s, path := newTestServer(t)

	state := mustOK(t, s, "GET", "/api/state?asOf=2027-03-01", "")
	if state["asOf"] != "2027-03-01" || len(state["products"].([]any)) != 0 {
		t.Fatalf("empty state: %v", state)
	}
	if _, err := os.Stat(path); err == nil {
		t.Error("reading created the data file")
	}

	mustOK(t, s, "PUT", "/api/business", `{"name":"Lola's Kitchen","address":"Iloilo City","entity":"corporation","activity":"manufacturer","byRepresentative":false}`)
	if code, out := call(t, s, "PUT", "/api/business", `{"entity":"llc","activity":"manufacturer"}`); code != 400 || out["error"] == nil {
		t.Errorf("bad entity -> %d", code)
	}

	prev := mustOK(t, s, "POST", "/api/classify", `{"kind":"processed","storage":"shelf_stable","hermetic":true,"ph":6.1,"aw":0.97}`)
	if prev["classification"].(map[string]any)["tier"] != "high" {
		t.Errorf("classify preview: %v", prev)
	}
	if code, _ := call(t, s, "POST", "/api/classify", `{"kind":"processed","storage":"shelf_stable","ph":20}`); code != 400 {
		t.Error("bad pH previewed")
	}

	state = mustOK(t, s, "PUT", "/api/product", `{"name":"Chicken adobo","variants":2,"answers":{"kind":"processed","storage":"shelf_stable","hermetic":true,"ph":6.1,"aw":0.97}}`)
	prods := state["products"].([]any)
	if len(prods) != 1 || prods[0].(map[string]any)["classification"].(map[string]any)["tier"] != "high" {
		t.Fatalf("product: %v", prods)
	}
	if code, _ := call(t, s, "PUT", "/api/product", `{"name":"x","sneaky":1}`); code != 400 {
		t.Error("unknown field accepted")
	}

	// The LTO cannot be filed with its pack pending.
	if code, out := call(t, s, "PUT", "/api/lto", `{"stage":"filed","filedOn":"2027-01-10"}`); code != 400 || !strings.Contains(out["error"].(string), "pending") {
		t.Errorf("LTO filed with pack pending: %d %v", code, out)
	}
	for _, row := range state["ltoChecklist"].([]any) {
		id := row.(map[string]any)["id"].(string)
		mustOK(t, s, "PUT", "/api/item", `{"scope":"lto","id":"`+id+`","status":"ready","note":"binder"}`)
	}
	mustOK(t, s, "PUT", "/api/lto", `{"stage":"approved","number":"LTO-1","filedOn":"2027-01-10","approvedOn":"2027-02-01","expiresOn":"2029-02-01"}`)
	if code, _ := call(t, s, "PUT", "/api/item", `{"scope":"lto","id":"nope","status":"ready"}`); code != 400 {
		t.Error("unknown item accepted")
	}
	if code, _ := call(t, s, "PUT", "/api/lto", `{"stage":"approved","filedOn":"2027-13-01"}`); code != 400 {
		t.Error("bad date accepted")
	}

	// CPR now gated only by its own pack.
	if code, out := call(t, s, "PUT", "/api/cpr?id=p1", `{"stage":"filed","filedOn":"2027-02-05"}`); code != 400 || !strings.Contains(out["error"].(string), "thermal") {
		t.Errorf("CPR filed with pack pending: %d %v", code, out)
	}

	// Fees at an illustrative schedule.
	params := mustOK(t, s, "GET", "/api/state", "")["defaults"].(map[string]any)
	fees := params["fees"].(map[string]any)
	fees["cpr"] = map[string]any{"low": 0, "medium": 0, "high": 200000}
	raw, _ := json.Marshal(params)
	state = mustOK(t, s, "PUT", "/api/params", string(raw))
	if state["totalText"] != "₱4,040.00" {
		t.Errorf("estimate total %v", state["totalText"])
	}
	if code, _ := call(t, s, "PUT", "/api/params", `{"followUpDays":0}`); code != 400 {
		t.Error("bad params accepted")
	}

	// Everything survives a restart.
	store, err := OpenStore(path)
	if err != nil {
		t.Fatal(err)
	}
	reopened := mustOK(t, NewServer(store, fstest.MapFS{}), "GET", "/api/state", "")
	if reopened["business"].(map[string]any)["name"] != "Lola's Kitchen" || reopened["lto"].(map[string]any)["number"] != "LTO-1" || reopened["totalText"] != "₱4,040.00" {
		t.Errorf("not persisted: %v", reopened["business"])
	}
	if info, _ := os.Stat(path); info.Mode().Perm() != 0o600 {
		t.Errorf("data file mode %v", info.Mode().Perm())
	}

	mustOK(t, s, "DELETE", "/api/product?id=p1", "")
	if code, _ := call(t, s, "DELETE", "/api/product?id=p1", ""); code != 400 {
		t.Error("deleted twice")
	}
}

func TestServesUIAndHeaders(t *testing.T) {
	s, _ := newTestServer(t)
	rec := httptest.NewRecorder()
	s.ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "<title>ui</title>") || rec.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Errorf("index: %d %q", rec.Code, rec.Body.String())
	}
}

func TestOpenStoreRejectsCorruptFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bad.json")
	os.WriteFile(path, []byte("{not json"), 0o600)
	if _, err := OpenStore(path); err == nil {
		t.Error("opened a corrupt file")
	}
}
