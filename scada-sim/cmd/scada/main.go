package main

import (
	"time"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"github.com/scada-sim/internal/config"
	"github.com/scada-sim/internal/engine"
	"github.com/scada-sim/internal/publisher"
	"github.com/scada-sim/internal/webui"

	"os"
)

func main() {
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr, TimeFormat: "15:04:05"})

	cfg := config.Load()

	log.Info().
		Str("der_api", cfg.DERApi.BaseURL).
		Str("tick", cfg.Simulator.TickInterval.String()).
		Msg("SCADA Simulator starting")

	// ── Devices ──────────────────────────────────────────────────────────────
	initialDevices := engine.DefaultDevices

	// ── Publisher ─────────────────────────────────────────────────────────────
	pub := publisher.New(cfg.DERApi.BaseURL, cfg.DERApi.APIKey, cfg.DERApi.BearerToken)

	// ── Shared state ──────────────────────────────────────────────────────────
	state := webui.NewState(initialDevices, cfg.DERApi.BaseURL, cfg.DERApi.APIKey, cfg.DERApi.BearerToken)

	// ── WebUI (non-blocking) ──────────────────────────────────────────────────
	srv := webui.NewServer(state)
	go srv.Run(cfg.Server.Port)

	// ── Health check loop ─────────────────────────────────────────────────────
	go func() {
		for {
			alive := pub.CheckHealth()
			state.APIOnline = alive
			if !alive {
				log.Warn().Str("url", cfg.DERApi.BaseURL).Msg("DER API unreachable — retrying...")
			}
			time.Sleep(5 * time.Second)
		}
	}()

	// ── Main simulation loop ──────────────────────────────────────────────────
	sim := cfg.Simulator
	ticker := time.NewTicker(sim.TickInterval)
	defer ticker.Stop()

	tick := 0

	for range ticker.C {
		tick++
		now := time.Now()

		// Snapshot current device list (supports runtime add/remove)
		state.Mu.RLock()
		devices := make([]*engine.PQMDevice, len(state.Devices))
		copy(devices, state.Devices)
		state.Mu.RUnlock()

		if tick == 1 {
			log.Info().Int("devices", len(devices)).Msg("simulation loop started")
		}

		// Worker semaphore: limit concurrent HTTP calls
		sem := make(chan struct{}, sim.MaxWorkers)

		for _, dev := range devices {
			dev := dev // capture

			sem <- struct{}{}
			go func() {
				defer func() { <-sem }()

				snap := dev.Tick(now)
				state.UpdateSnapshot(dev.IEDName, snap)

				// MMXU – every tick
				r := pub.PublishMMXU(dev, snap)
				state.AddEvent(r)
				srv.Broadcast(buildTickMsg(state, r))

				// MSQI – every N ticks
				if tick%sim.MSQIEvery == 0 {
					r := pub.PublishMSQI(dev, snap)
					state.AddEvent(r)
				}

				// MHAN – every N ticks (3-phase batch)
				if tick%sim.MHANEvery == 0 {
					r := pub.PublishMHAN(dev, snap)
					state.AddEvent(r)
				}

				// Energy – every N ticks
				if tick%sim.EnergyEvery == 0 {
					r := pub.PublishEnergy(dev, snap)
					state.AddEvent(r)
				}

				// MMET – every tick, Solar only
				if dev.Type == engine.TypeSolar {
					r := pub.PublishMMET(dev, snap)
					state.AddEvent(r)
				}

				// DPST – every tick (plant status)
				{
					r := pub.PublishDPST(dev, snap)
					state.AddEvent(r)
				}

				// XCBR – only on CB state change
				if snap.CBTripOccurred || (snap.CBPos == "closed" && dev.GetSnapshot() != nil && dev.GetSnapshot().CBPos == "open") {
					r := pub.PublishXCBR(dev, snap)
					state.AddEvent(r)
				}
			}()
		}

		// Drain semaphore
		for i := 0; i < sim.MaxWorkers; i++ {
			sem <- struct{}{}
		}
	}
}

func buildTickMsg(state *webui.SimState, lastResult publisher.Result) map[string]interface{} {
	state.Mu.RLock()
	defer state.Mu.RUnlock()

	type devOut struct {
		IEDName     string           `json:"ied_name"`
		Description string           `json:"description"`
		Location    string           `json:"location"`
		Type        string           `json:"type"`
		Snapshot    *engine.Snapshot `json:"snapshot"`
	}
	devs := make([]devOut, len(state.Devices))
	for i, d := range state.Devices {
		devs[i] = devOut{
			IEDName: d.IEDName, Description: d.Description,
			Location: d.Location, Type: string(d.Type),
			Snapshot: state.Snapshots[d.IEDName],
		}
	}

	var lastEvent *webui.EventEntry
	if len(state.EventLog) > 0 {
		e := state.EventLog[len(state.EventLog)-1]
		lastEvent = &e
	}

	return map[string]interface{}{
		"type":    "tick",
		"stats":   map[string]interface{}{"stats": state.Stats, "api_online": state.APIOnline},
		"devices": devs,
		"event":   lastEvent,
	}
}
