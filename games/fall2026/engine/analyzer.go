package engine

import "github.com/mrsombre/codingame-arena/internal/arena"

const (
	metricCaptures      = "CAPTURES"
	metricSpawns        = "SPAWNS"
	metricAttacks       = "ATTACKS"
	metricAttackKills   = "ATTACK_KILLS"
	metricSurroundKills = "SURROUND_KILLS"
	metricPathsAdded    = "PATHS_ADDED"
	metricPathsRemoved  = "PATHS_REMOVED"
	metricFailedActions = "FAILED_ACTIONS"
)

func (f *factory) TraceMetricSpecs() []arena.TraceMetricSpec {
	spec := func(key, description string, higherIsBetter bool) arena.TraceMetricSpec {
		return arena.TraceMetricSpec{
			Key:            key,
			Label:          key,
			Kind:           arena.TraceMetricPerMatchCount,
			Description:    description,
			HigherIsBetter: higherIsBetter,
		}
	}
	return []arena.TraceMetricSpec{
		spec(metricCaptures, "Triangles captured per match (count of CAPTURE events)", true),
		spec(metricSpawns, "Units spawned per match (count of SPAWN events)", true),
		spec(metricAttacks, "Attacks per match (count of ATTACK events)", true),
		spec(metricAttackKills, "Opponent units killed by attacks per match (sum of ATTACK.killed)", true),
		spec(metricSurroundKills, "Opponent units killed by surrounding per match (sum of SURROUND.killed)", true),
		spec(metricPathsAdded, "Paths added per match (count of ADD_PATH events)", true),
		spec(metricPathsRemoved, "Paths removed per match (count of REMOVE_PATH events)", true),
		spec(metricFailedActions, "Rejected commands per match (count of FAILED events; lower is better)", false),
	}
}

func (f *factory) AnalyzeTraceMetrics(trace arena.TraceMatch) (arena.TraceMetricStats, error) {
	stats := arena.TraceMetricStats{}
	for _, spec := range f.TraceMetricSpecs() {
		stats[spec.Key] = [2]int{}
	}
	add := func(key string, side, delta int) {
		values := stats[key]
		values[side] += delta
		stats[key] = values
	}
	for _, turn := range trace.Turns {
		for side, events := range turn.Traces {
			for _, event := range events {
				switch event.Type {
				case TraceCapture:
					add(metricCaptures, side, 1)
				case TraceSpawn:
					add(metricSpawns, side, 1)
				case TraceAttack:
					data, err := arena.DecodeData[AttackData](event)
					if err != nil {
						return nil, err
					}
					add(metricAttacks, side, 1)
					add(metricAttackKills, side, data.Killed)
				case TraceSurround:
					data, err := arena.DecodeData[SurroundData](event)
					if err != nil {
						return nil, err
					}
					add(metricSurroundKills, side, data.Killed)
				case TraceAddPath:
					add(metricPathsAdded, side, 1)
				case TraceRemovePath:
					add(metricPathsRemoved, side, 1)
				case TraceFailed:
					add(metricFailedActions, side, 1)
				}
			}
		}
	}
	return stats, nil
}

var _ arena.TraceMetricAnalyzer = (*factory)(nil)
