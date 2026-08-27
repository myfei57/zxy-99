package console

import (
	"encoding/json"
	"net/http"

	"wwaeration/internal/blower"
)

func (s *Server) blowerRegister(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		Code     string  `json:"code"`
		MinFreq  float64 `json:"minFreq"`
		MaxFreq  float64 `json:"maxFreq"`
		AirPerHz float64 `json:"airPerHz"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeErr(w, err)
		return
	}
	fan, err := s.fans.Register(payload.Code, payload.MinFreq, payload.MaxFreq, payload.AirPerHz)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "fan": fan})
}

func (s *Server) blowerRamp(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		Code   string  `json:"code"`
		Target float64 `json:"target"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeErr(w, err)
		return
	}
	if err := s.fans.Ramp(payload.Code, payload.Target); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) blowerProtect(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		Code    string  `json:"code"`
		DoValue float64 `json:"doValue"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeErr(w, err)
		return
	}
	if err := s.fans.Protect(payload.Code, payload.DoValue); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) blowerReleaseProtect(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		Code string `json:"code"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeErr(w, err)
		return
	}
	if err := s.fans.ReleaseProtect(payload.Code); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) blowerFreq(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		Code string  `json:"code"`
		Freq float64 `json:"freq"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeErr(w, err)
		return
	}
	if err := s.fans.SetFrequency(payload.Code, payload.Freq); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) blowerCurve(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		Code   string         `json:"code"`
		Points []blower.Point `json:"points"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeErr(w, err)
		return
	}
	if err := s.fans.SetCurve(payload.Code, payload.Points); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) blowerRecalibrate(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		Code   string         `json:"code"`
		Points []blower.Point `json:"points"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeErr(w, err)
		return
	}
	if err := s.fans.Recalibrate(payload.Code, payload.Points); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) blowerCurveGet(w http.ResponseWriter, r *http.Request) {
	code := r.URL.Query().Get("code")
	points, err := s.fans.Curve(code)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"points": points})
}

func (s *Server) blowerStatus(w http.ResponseWriter, r *http.Request) {
	code := r.URL.Query().Get("code")
	status, err := s.fans.Status(code)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": status})
}

func (s *Server) blowerFans(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"fans": s.fans.Fans()})
}
