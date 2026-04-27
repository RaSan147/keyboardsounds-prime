package main

import (
	"log/slog"
	"time"

	kbs "github.com/RaSan147/keyboardsounds-prime/backend"
	"github.com/RaSan147/keyboardsounds-prime/backend/manager"
	"github.com/RaSan147/keyboardsounds-prime/backend/oskhelpers"
)

func main() {
	mgr, err := manager.NewManager(kbs.GetHomeDirectory())
	if err != nil {
		panic(err)
	}

	mgr.SetOSKHelperEnabled(true)
	mgr.SetOSKHelperConfig(oskhelpers.OSKHelperConfig{
		FontSize:          72,
		FontColor:         "#FFFFFF",
		BackgroundColor:   "#000000",
		BackgroundOpacity: 128,
		CornerRadius:      10,
		Position:          oskhelpers.OSKPositionBottom,
		Offset:            48,
		DismissAfter:      1 * time.Second,
	})

	slog.Info("Enabling manager")
	err = mgr.Enable()
	if err != nil {
		panic(err)
	}

	slog.Info("Waiting for terminate...")
	select {}
}
