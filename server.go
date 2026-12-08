package main

import (
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"strings"

	"github.com/sreenivas-sadhu-prabhakara/fda-ph-product-registration-dossier/internal/dossier"
)

// maxBodyBytes caps every request body; the interface never sends much.
const maxBodyBytes = 1 << 20

// Server wires the local web interface and the JSON API over one Store. Every
// rule lives in internal/dossier; the handlers only decode, call and encode.
type Server struct {
	store *Store
	ui    fs.FS
	mux   *http.ServeMux
}

// NewServer builds the router.
func NewServer(store *Store, ui fs.FS) *Server {
	s := &Server{store: store, ui: ui, mux: http.NewServeMux()}
	s.mux.Handle("GET /", http.FileServerFS(ui))
	s.mux.HandleFunc("GET /api/state", s.handleState)
	s.mux.HandleFunc("POST /api/classify", s.handleClassify)
	s.mux.HandleFunc("PUT /api/business", s.handleBusiness)
	s.mux.HandleFunc("PUT /api/product", s.handlePutProduct)
	s.mux.HandleFunc("DELETE /api/product", s.handleDeleteProduct)
	s.mux.HandleFunc("PUT /api/item", s.handleItem)
	s.mux.HandleFunc("PUT /api/lto", s.handleLTO)
	s.mux.HandleFunc("PUT /api/cpr", s.handleCPR)
	s.mux.HandleFunc("PUT /api/params", s.handleParams)
	return s
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("Cache-Control", "no-store")
	s.mux.ServeHTTP(w, r)
}

type productView struct {
	dossier.Product
	Classification dossier.Classification `json:"classification"`
	Checklist      []dossier.Row          `json:"checklist"`
	Outstanding    []string               `json:"outstanding"`
}

type stateResponse struct {
	Today        dossier.Date        `json:"today"`
	AsOf         dossier.Date        `json:"asOf"`
	DataFile     string              `json:"dataFile"`
	Business     dossier.Business    `json:"business"`
	LTO          dossier.Application `json:"lto"`
	LTOChecklist []dossier.Row       `json:"ltoChecklist"`
	LTOPending   []string            `json:"ltoOutstanding"`
	Products     []productView       `json:"products"`
	Params       dossier.Params      `json:"params"`
	Defaults     dossier.Params      `json:"defaults"`
	Reminders    []dossier.Reminder  `json:"reminders"`
	Timeline     []dossier.Milestone `json:"timeline"`
	Estimate     dossier.FeeEstimate `json:"estimate"`
	TotalText    string              `json:"totalText"`
}

func (s *Server) handleState(w http.ResponseWriter, r *http.Request) {
	asOf := dossier.Today()
	if raw := r.URL.Query().Get("asOf"); strings.TrimSpace(raw) != "" {
		parsed, err := dossier.ParseDate(raw)
		if err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		asOf = parsed
	}
	out := stateResponse{Today: dossier.Today(), AsOf: asOf, DataFile: s.store.Path(), Defaults: dossier.DefaultParams(), Products: []productView{}}
	s.store.Read(func(d *dossier.Dossier) {
		out.Business, out.LTO, out.Params = d.Business, d.LTO, d.Params
		out.LTOChecklist = d.LTOChecklist()
		out.LTOPending = dossier.Outstanding(out.LTOChecklist)
		for _, p := range d.Products {
			rows := d.CPRChecklist(p)
			out.Products = append(out.Products, productView{Product: p, Classification: dossier.Classify(p.Answers), Checklist: rows, Outstanding: dossier.Outstanding(rows)})
		}
		out.Reminders = d.Reminders(asOf)
		out.Timeline = d.Timeline(asOf)
		out.Estimate = d.Estimate()
	})
	out.TotalText = out.Estimate.Total.String()
	writeJSON(w, http.StatusOK, out)
}

type classifyResponse struct {
	Classification dossier.Classification `json:"classification"`
	Items          []dossier.Item         `json:"items"`
}

// handleClassify previews a product's screening and pack without saving.
func (s *Server) handleClassify(w http.ResponseWriter, r *http.Request) {
	var in dossier.Answers
	if err := decodeBody(r, &in); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := in.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	out := classifyResponse{Classification: dossier.Classify(in)}
	s.store.Read(func(d *dossier.Dossier) { out.Items = dossier.CPRItems(d.Business, out.Classification) })
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleBusiness(w http.ResponseWriter, r *http.Request) {
	var in dossier.Business
	s.write(w, r, &in, func(d *dossier.Dossier) error {
		if err := in.Validate(); err != nil {
			return err
		}
		in.Name, in.Address = strings.TrimSpace(in.Name), strings.TrimSpace(in.Address)
		d.Business = in
		return nil
	})
}

func (s *Server) handlePutProduct(w http.ResponseWriter, r *http.Request) {
	var in dossier.Product
	s.write(w, r, &in, func(d *dossier.Dossier) error {
		_, err := d.PutProduct(in)
		return err
	})
}

func (s *Server) handleDeleteProduct(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	s.write(w, r, nil, func(d *dossier.Dossier) error {
		if !d.RemoveProduct(id) {
			return fmt.Errorf("no product %q", id)
		}
		return nil
	})
}

type itemRequest struct {
	Scope  string             `json:"scope"`
	ID     string             `json:"id"`
	Status dossier.ItemStatus `json:"status"`
	Note   string             `json:"note"`
}

func (s *Server) handleItem(w http.ResponseWriter, r *http.Request) {
	var in itemRequest
	s.write(w, r, &in, func(d *dossier.Dossier) error {
		return d.SetItem(in.Scope, in.ID, dossier.ItemState{Status: in.Status, Note: strings.TrimSpace(in.Note)})
	})
}

func (s *Server) handleLTO(w http.ResponseWriter, r *http.Request) {
	var in dossier.Application
	s.write(w, r, &in, func(d *dossier.Dossier) error { return d.SetLTO(in) })
}

func (s *Server) handleCPR(w http.ResponseWriter, r *http.Request) {
	var in dossier.Application
	id := r.URL.Query().Get("id")
	s.write(w, r, &in, func(d *dossier.Dossier) error { return d.SetCPR(id, in) })
}

func (s *Server) handleParams(w http.ResponseWriter, r *http.Request) {
	var in dossier.Params
	s.write(w, r, &in, func(d *dossier.Dossier) error {
		if err := in.Validate(); err != nil {
			return err
		}
		d.Params = in
		d.Normalise()
		return nil
	})
}

// write decodes the body into target (if any), applies fn under the store's
// write lock, saves, and answers with the fresh state. A rejected edit is a
// 400 and leaves both memory and file untouched.
func (s *Server) write(w http.ResponseWriter, r *http.Request, target any, fn func(*dossier.Dossier) error) {
	if target != nil {
		if err := decodeBody(r, target); err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
	}
	if err := s.store.Write(fn); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	s.handleState(w, r)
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
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]string{"error": err.Error()})
}
