package main

import (
	"log/slog"

	kbs "github.com/RaSan147/keyboardsounds-prime/backend"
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

	slog.Info("Setting pitch shift to -2,2")
	mgr.SetKeyboardAudioPitchShift(true, -2, 2, false, 0)

	slog.Info("Waiting for terminate...")
	select {}
}
