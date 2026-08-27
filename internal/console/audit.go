package console

import "net/http"

func (s *Server) auditList(w http.ResponseWriter, r *http.Request) {
	records, err := s.st.ReadAudit()
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"records": records})
}

func (s *Server) auditOps(w http.ResponseWriter, r *http.Request) {
	ops, err := s.registry.Ops()
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ops": ops})
}

func (s *Server) diagnostics(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"diagnostics": s.registry.Diagnostics()})
}
