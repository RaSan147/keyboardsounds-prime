package main

import (
	"log/slog"

	kbs "github.com/RaSan147/keyboardsounds-prime/backend"
	"github.com/RaSan147/keyboardsounds-prime/backend/app"
)

func main() {
	kbsApp, err := app.NewApp(kbs.GetHomeDirectory())
	if err != nil {
		panic(err)
	}

	slog.Info("Enabling application")
	err = kbsApp.Enable()
	if err != nil {
		panic(err)
	}

	slog.Info("Setting pitch shift to -2,2")
	kbsApp.SetKeyboardAudioPitchShift(true, -2, 2, false, 0)

	slog.Info("Waiting for terminate...")
	select {}
}
