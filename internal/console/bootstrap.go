package console

import "wwaeration/internal/blower"

func (s *Server) BootstrapDemo() error {
	if _, err := s.registry.Plant("PLT-A"); err != nil {
		if _, err := s.registry.RegisterPlant("PLT-A", "城南污水厂", "华东", "一区"); err != nil {
			return err
		}
	}
	trains := []struct {
		code string
		name string
	}{
		{"TRAIN-1", "一期生化线"},
		{"TRAIN-2", "二期生化线"},
	}
	for _, item := range trains {
		if _, err := s.registry.Train(item.code); err != nil {
			if _, err := s.registry.RegisterTrain("PLT-A", item.code, item.name); err != nil {
				return err
			}
			_, _ = s.basins.Register("BASIN-1", item.code)
			_, _ = s.basins.Register("BASIN-2", item.code)
			_, _ = s.valves.Register("VALVE-1", "TANK-1")
			_, _ = s.valves.Register("VALVE-2", "TANK-2")
			_, _ = s.fans.Register("BLOWER-1", 10, 50, 12)
			_, _ = s.fans.Register("BLOWER-2", 10, 50, 12)
			_ = s.fans.SetCurve("BLOWER-1", []blower.Point{{DO: 1.0, Freq: 20}, {DO: 2.0, Freq: 35}, {DO: 4.0, Freq: 50}})
			_ = s.fans.SetCurve("BLOWER-2", []blower.Point{{DO: 1.0, Freq: 20}, {DO: 2.0, Freq: 35}, {DO: 4.0, Freq: 50}})
			_, _ = s.tanks.Register("TANK-1", item.code, "VALVE-1", "BLOWER-1")
			_, _ = s.tanks.Register("TANK-2", item.code, "VALVE-2", "BLOWER-2")
			_, _ = s.probes.RegisterProbe("TANK-1", "BLOWER-1")
			_, _ = s.probes.RegisterProbe("TANK-2", "BLOWER-2")
			_, _ = s.pumps.Register("PUMP-1", "BASIN-1")
			_, _ = s.pumps.Register("PUMP-2", "BASIN-2")
			_, _ = s.clarifiers.Register("CLAR-1", item.code)
			_, _ = s.clarifiers.Register("CLAR-2", item.code)
			_, _ = s.dosers.Register("DOSE-C", "BASIN-1", "carbon")
			_, _ = s.dosers.Register("DOSE-P", "BASIN-2", "phosphorus")
			_, _ = s.sludge.Register("SLUDGE-1", "BASIN-1", "PUMP-1")
			_, _ = s.sludge.Register("SLUDGE-2", "BASIN-2", "PUMP-2")
			_, _ = s.probes.Sample("TANK-1", 2.1)
			_, _ = s.probes.Sample("TANK-2", 2.0)
			_ = s.registry.RecordEvent("info", item.code, "train bootstrap complete")
		}
	}
	return nil
}
