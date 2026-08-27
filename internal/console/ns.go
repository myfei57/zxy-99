package console

import (
	"encoding/json"
	"net/http"
)

func (s *Server) plantRegister(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		Code   string `json:"code"`
		Name   string `json:"name"`
		Area   string `json:"area"`
		Region string `json:"region"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeErr(w, err)
		return
	}
	plant, err := s.registry.RegisterPlant(payload.Code, payload.Name, payload.Area, payload.Region)
	if err != nil {
		writeErr(w, err)
		return
	}
	_ = s.registry.RecordOp("console", "plant.register", payload.Code)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "plant": plant})
}

func (s *Server) plants(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"plants": s.registry.Plants()})
}

func (s *Server) trainRegister(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		PlantCode string `json:"plantCode"`
		Code      string `json:"code"`
		Name      string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeErr(w, err)
		return
	}
	train, err := s.registry.RegisterTrain(payload.PlantCode, payload.Code, payload.Name)
	if err != nil {
		writeErr(w, err)
		return
	}
	_ = s.registry.RecordOp("console", "train.register", payload.Code)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "train": train})
}

func (s *Server) trainMode(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		Code string `json:"code"`
		Mode string `json:"mode"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeErr(w, err)
		return
	}
	if err := s.registry.SetTrainMode(payload.Code, payload.Mode); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) trains(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"trains": s.registry.Trains()})
}

func (s *Server) eventRecord(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		Level string `json:"level"`
		Code  string `json:"code"`
		Text  string `json:"text"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeErr(w, err)
		return
	}
	if err := s.registry.RecordEvent(payload.Level, payload.Code, payload.Text); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) events(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"events": s.registry.Events()})
}

func (s *Server) resolve(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		Code string `json:"code"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeErr(w, err)
		return
	}
	resolved, err := s.registry.Resolve(payload.Code)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "resolved": resolved})
}
