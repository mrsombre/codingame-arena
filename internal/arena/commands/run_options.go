package commands

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/spf13/pflag"

	"github.com/mrsombre/codingame-arena/internal/arena"
)

// AddRunFlags registers flags used by the "run" subcommand on fs.
func AddRunFlags(fs *pflag.FlagSet) {
	fs.StringP("blue", "b", "", "Our bot executable (required); speaks the CodinGame stdin/stdout protocol")
	fs.StringP("red", "r", filepath.Clean("./bin/opponent"), "Opponent bot executable")
	fs.IntP("simulations", "n", 100, "Number of matches to play in the batch")
	fs.IntP("parallel", "p", defaultParallel(), "Concurrent match workers (default: floor((NumCPU-2)/2), min 1; reserves 2 cores for arena and 2 cores per match for blue+red bots)")
	// Override the resolved integer (e.g. 10) with a zero so pflag suppresses
	// the auto-rendered "(default N)" suffix; the description explains it.
	fs.Lookup("parallel").DefValue = "0"
	fs.StringP("seed", "s", "", "Base RNG seed as int64 (default: current Unix nanoseconds)")
	fs.Int("seedx", 1, "Per-match seed stride: seed_i = seed + i*seedx (i = 0..simulations-1)")
	fs.Int("max-turns", 0, "Hard cap on turns per match before the engine ends the game (0 = the cap of the game)")
	fs.IntP("league", "l", 0, "League level (0 = game default; game-specific, check the game's docs for valid values)")
	fs.Bool("no-swap", false, "Disable automatic side swapping (blue is locked to the engine's left slot)")
	fs.Bool("trace", false, "Write one JSON trace file per match to --trace-dir")
	fs.String("trace-dir", "./traces", "Output directory for trace files (used with --trace; created if missing)")
	fs.Bool("verbose", false, "Print the full JSON summary on stdout instead of the one-line summary")
	fs.Bool("output-matches", false, "Include each match's result inline in the verbose JSON summary")
	fs.Bool("debug", false, "Single-match debug: forces -n=1 -p=1, locks sides, prints the match's full trace JSON to stdout (no file written, even with --trace), and prints each turn's bot stderr under a per-turn header")
}

// RunOptions holds the parsed configuration for the "run" subcommand.
type RunOptions struct {
	arena.BatchOptions
	BlueBotBin string
	RedBotBin  string
	MaxTurns   int
	League     int
	TraceDir   string
	Trace      bool
	Debug      bool
	NoSwap     bool
	Verbose    bool
}

func parseRunOptions(args []string, fs *pflag.FlagSet) (RunOptions, error) {
	if err := fs.Parse(args); err != nil {
		return RunOptions{}, err
	}

	opts := runOptionsFromFlags(fs)

	if raw, _ := fs.GetString("seed"); raw != "" {
		n, err := arena.ParseSeed(raw)
		if err != nil {
			return RunOptions{}, fmt.Errorf("invalid integer for --seed: %s", raw)
		}
		opts.Seed = n
	} else {
		opts.Seed = time.Now().UnixNano()
	}

	if err := validateRunOptions(opts); err != nil {
		return RunOptions{}, err
	}
	if opts.Debug {
		opts.Simulations = 1
		opts.Parallel = 1
	}

	return opts, nil
}

func runOptionsFromFlags(fs *pflag.FlagSet) RunOptions {
	var opts RunOptions
	opts.Simulations, _ = fs.GetInt("simulations")
	opts.Parallel, _ = fs.GetInt("parallel")
	seedx, _ := fs.GetInt("seedx")
	opts.SeedIncrement = int64(seedx)
	opts.OutputMatches, _ = fs.GetBool("output-matches")
	opts.BlueBotBin, _ = fs.GetString("blue")
	opts.RedBotBin, _ = fs.GetString("red")
	opts.MaxTurns, _ = fs.GetInt("max-turns")
	opts.League, _ = fs.GetInt("league")
	opts.TraceDir, _ = fs.GetString("trace-dir")
	opts.Trace, _ = fs.GetBool("trace")
	opts.Debug, _ = fs.GetBool("debug")
	opts.NoSwap, _ = fs.GetBool("no-swap")
	opts.Verbose, _ = fs.GetBool("verbose")
	return opts
}

func validateRunOptions(opts RunOptions) error {
	if opts.Simulations < 1 {
		return fmt.Errorf("--simulations must be >= 1")
	}
	if opts.Parallel < 1 {
		return fmt.Errorf("--parallel must be >= 1")
	}
	if opts.League < 0 {
		return fmt.Errorf("--league must be >= 0")
	}
	if opts.MaxTurns < 0 {
		return fmt.Errorf("--max-turns must be >= 0")
	}
	if opts.SeedIncrement < 1 {
		return fmt.Errorf("--seedx must be >= 1")
	}
	if opts.BlueBotBin == "" {
		return fmt.Errorf("--blue is required")
	}
	if err := checkBotBinary("--blue", opts.BlueBotBin); err != nil {
		return err
	}
	if err := checkBotBinary("--red", opts.RedBotBin); err != nil {
		return err
	}
	return nil
}

// defaultParallel reserves 2 cores for arena (GOMAXPROCS=2 in main) and 2
// cores per match for the blue/red bot subprocesses, so
// 2 + parallel*2 ≈ NumCPU. Floors to 1 on hosts with fewer than 4 cores.
func defaultParallel() int {
	n := (runtime.NumCPU() - 2) / 2
	if n < 1 {
		return 1
	}
	return n
}

func checkBotBinary(flag, path string) error {
	info, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("%s: file does not exist: %s", flag, path)
		}
		return fmt.Errorf("%s: %w", flag, err)
	}
	if info.IsDir() {
		return fmt.Errorf("%s: not a file: %s", flag, path)
	}
	if info.Mode()&0o111 == 0 {
		return fmt.Errorf("%s: not executable: %s", flag, path)
	}
	return nil
}
