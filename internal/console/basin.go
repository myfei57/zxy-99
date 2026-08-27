package console

import (
	"encoding/json"
	"net/http"
)

func (s *Server) basinRegister(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		Code      string `json:"code"`
		TrainCode string `json:"trainCode"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeErr(w, err)
		return
	}
	basin, err := s.basins.Register(payload.Code, payload.TrainCode)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "basin": basin})
}

func (s *Server) basinLevel(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		Code  string  `json:"code"`
		Level float64 `json:"level"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeErr(w, err)
		return
	}
	if err := s.basins.SetLevel(payload.Code, payload.Level); err != nil {
		writeErr(w, err)
		return
	}
	low, _ := s.basins.LowLevel(payload.Code)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "lowLevel": low})
}

func (s *Server) basinMixerStart(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		Code string `json:"code"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeErr(w, err)
		return
	}
	if err := s.basins.MixerStart(payload.Code); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) basinMixerStop(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		Code string `json:"code"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeErr(w, err)
		return
	}
	if err := s.basins.MixerStop(payload.Code); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) basinInfluent(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		Code string `json:"code"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeErr(w, err)
		return
	}
	if err := s.basins.ConfirmInfluent(payload.Code); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) basinState(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		Code  string `json:"code"`
		State string `json:"state"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeErr(w, err)
		return
	}
	if err := s.basins.SetState(payload.Code, payload.State); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) basinTemperature(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		Code  string  `json:"code"`
		Value float64 `json:"value"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeErr(w, err)
		return
	}
	if err := s.basins.SetTemperature(payload.Code, payload.Value); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) basinVolume(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		Code   string  `json:"code"`
		Volume float64 `json:"volume"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeErr(w, err)
		return
	}
	if err := s.basins.SetVolume(payload.Code, payload.Volume); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) basinStatus(w http.ResponseWriter, r *http.Request) {
	code := r.URL.Query().Get("code")
	status, err := s.basins.Status(code)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": status})
}

func (s *Server) basinList(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"basins": s.basins.Basins()})
}
