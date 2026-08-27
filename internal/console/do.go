package console

import (
	"encoding/json"
	"net/http"
)

func (s *Server) probeRegister(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		TankCode   string `json:"tankCode"`
		BlowerCode string `json:"blowerCode"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeErr(w, err)
		return
	}
	probe, err := s.probes.RegisterProbe(payload.TankCode, payload.BlowerCode)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "probe": probe})
}

func (s *Server) probeSample(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		TankCode string  `json:"tankCode"`
		Reading  float64 `json:"reading"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeErr(w, err)
		return
	}
	probe, err := s.probes.Sample(payload.TankCode, payload.Reading)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "probe": probe})
}

func (s *Server) probeHistory(w http.ResponseWriter, r *http.Request) {
	tankCode := r.URL.Query().Get("tankCode")
	history, err := s.probes.History(tankCode)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"history": history})
}

func (s *Server) probeLatest(w http.ResponseWriter, r *http.Request) {
	tankCode := r.URL.Query().Get("tankCode")
	value, ok := s.probes.Latest(tankCode)
	writeJSON(w, http.StatusOK, map[string]any{"ok": ok, "value": value})
}

func (s *Server) probeSetpoint(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		TankCode string  `json:"tankCode"`
		Value    float64 `json:"value"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeErr(w, err)
		return
	}
	if err := s.probes.SetSetpoint(payload.TankCode, payload.Value); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) probeTarget(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		TankCode string  `json:"tankCode"`
		Value    float64 `json:"value"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeErr(w, err)
		return
	}
	if err := s.probes.SetTarget(payload.TankCode, payload.Value, s.fans); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) probeProtect(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		TankCode string  `json:"tankCode"`
		Value    float64 `json:"value"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeErr(w, err)
		return
	}
	if err := s.probes.SetProtect(payload.TankCode, payload.Value); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) probeReleaseProtect(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		TankCode string `json:"tankCode"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeErr(w, err)
		return
	}
	if err := s.probes.ReleaseProtect(payload.TankCode); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) probeLatch(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		TankCode string `json:"tankCode"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeErr(w, err)
		return
	}
	if err := s.probes.Latch(payload.TankCode, s.fans); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) probeRecover(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		TankCode string `json:"tankCode"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeErr(w, err)
		return
	}
	if err := s.probes.Recover(payload.TankCode, s.fans); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) probeApply(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		TankCode string  `json:"tankCode"`
		Freq     float64 `json:"freq"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeErr(w, err)
		return
	}
	if err := s.probes.ApplyFrequency(payload.TankCode, payload.Freq, s.fans); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) probeControl(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		TankCode string `json:"tankCode"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeErr(w, err)
		return
	}
	freq, err := s.probes.ControlStep(payload.TankCode, s.fans)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "freq": freq})
}

func (s *Server) probeCalibrate(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		TankCode string  `json:"tankCode"`
		Zero     float64 `json:"zero"`
		Span     float64 `json:"span"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeErr(w, err)
		return
	}
	if err := s.probes.Calibrate(payload.TankCode, payload.Zero, payload.Span); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) probeStatus(w http.ResponseWriter, r *http.Request) {
	tankCode := r.URL.Query().Get("tankCode")
	status, err := s.probes.Status(tankCode)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": status})
}

func (s *Server) probesList(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"probes": s.probes.Probes()})
}
