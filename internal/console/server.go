package console

import (
	"encoding/json"
	"net/http"

	"wwaeration/internal/aero"
	"wwaeration/internal/basin"
	"wwaeration/internal/blower"
	"wwaeration/internal/chem"
	"wwaeration/internal/clarifier"
	"wwaeration/internal/do"
	"wwaeration/internal/ns"
	"wwaeration/internal/returnpump"
	"wwaeration/internal/sludge"
	"wwaeration/internal/store"
	"wwaeration/internal/valve"
)

type Server struct {
	st         *store.Store
	registry   *ns.Registry
	probes     *do.Manager
	fans       *blower.Blower
	valves     *valve.Manager
	tanks      *aero.Manager
	basins     *basin.Manager
	pumps      *returnpump.Manager
	clarifiers *clarifier.Manager
	dosers     *chem.Manager
	sludge     *sludge.Manager
}

func New(st *store.Store, registry *ns.Registry, probes *do.Manager, fans *blower.Blower, valves *valve.Manager, tanks *aero.Manager, basins *basin.Manager, pumps *returnpump.Manager, clarifiers *clarifier.Manager, dosers *chem.Manager, sludgeM *sludge.Manager) *Server {
	return &Server{
		st: st, registry: registry, probes: probes, fans: fans, valves: valves,
		tanks: tanks, basins: basins, pumps: pumps, clarifiers: clarifiers,
		dosers: dosers, sludge: sludgeM,
	}
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeErr(w http.ResponseWriter, err error) {
	writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
}
