package console

import (
	"encoding/json"
	"net/http"

	"wwaeration/internal/chem"
)

func (s *Server) chemRegister(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		Code      string `json:"code"`
		BasinCode string `json:"basinCode"`
		Kind      string `json:"kind"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeErr(w, err)
		return
	}
	doser, err := s.dosers.Register(payload.Code, payload.BasinCode, payload.Kind)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "doser": doser})
}

func (s *Server) chemFeed(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		Code string `json:"code"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeErr(w, err)
		return
	}
	if err := s.dosers.Feed(payload.Code); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) chemPumpStart(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		Code string `json:"code"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeErr(w, err)
		return
	}
	if err := s.dosers.PumpStart(payload.Code); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) chemPumpStop(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		Code string `json:"code"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeErr(w, err)
		return
	}
	if err := s.dosers.PumpStop(payload.Code); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) chemDose(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		Code string  `json:"code"`
		Dose float64 `json:"dose"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeErr(w, err)
		return
	}
	if err := s.dosers.SetDose(payload.Code, payload.Dose); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) chemSequence(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		Code string `json:"code"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeErr(w, err)
		return
	}
	sequence, err := s.dosers.Sequence(payload.Code)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "sequence": sequence})
}

func (s *Server) chemCalc(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		Volume     float64 `json:"volume"`
		CurrentCOD float64 `json:"currentCod"`
		TargetCOD  float64 `json:"targetCod"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeErr(w, err)
		return
	}
	dose := chem.CalcDose(payload.Volume, payload.CurrentCOD, payload.TargetCOD)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "dose": dose})
}

func (s *Server) chemStatus(w http.ResponseWriter, r *http.Request) {
	code := r.URL.Query().Get("code")
	status, err := s.dosers.Status(code)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": status})
}

func (s *Server) chemList(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"dosers": s.dosers.Dosers()})
}
