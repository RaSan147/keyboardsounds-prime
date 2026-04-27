package main

import (
	"log/slog"
	"time"

	kbs "github.com/RaSan147/keyboardsounds-prime/backend"
	"github.com/RaSan147/keyboardsounds-prime/backend/audio"
	"github.com/RaSan147/keyboardsounds-prime/backend/manager"
)

func main() {
	mgr, err := manager.NewManager(kbs.GetHomeDirectory())
	if err != nil {
		panic(err)
	}

	slog.Info("Enabling manager")
	err = mgr.Enable()
	if err != nil {
		panic(err)
	}

	time.Sleep(5 * time.Second)

	slog.Info("Setting audio doppler", "quality", audio.DopplerQualityHigh, "distance", 10.0, "velocity", 0.0)
	mgr.SetKeyboardAudioDoppler(true, audio.DopplerConfig{
		Quality:  audio.DopplerQualityHigh,
		Distance: 2.0,
		Velocity: -1.0,
	})

	slog.Info("Waiting for terminate...")
	select {}
}
