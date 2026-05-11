//go:build windows

package maloutput

import (
	"context"
	"log/slog"
	"time"

	devicenotification "github.com/arduino/go-win32-utils/devicenotification"
)

var winNotifyCancel context.CancelFunc

func startWindowsDeviceNotifications() {
	ctx, cancel := context.WithCancel(context.Background())
	winNotifyCancel = cancel

	go func() {
		defer func() {
			if r := recover(); r != nil {
				slog.Warn("maloutput: windows device notification goroutine exited", "recover", r)
			}
		}()
		err := devicenotification.Start(ctx, func() {
			now := time.Now().UnixNano()
			prev := lastWinNotifyNano.Load()
			if prev != 0 && time.Duration(now-prev) < WinDeviceNotifyDebounce {
				return
			}
			lastWinNotifyNano.Store(now)
			RequestPipelineRecover("windows_device_notification")
		}, func(msg string) {
			slog.Debug("maloutput: device notification worker", "msg", msg)
		})
		if err != nil && ctx.Err() == nil {
			slog.Warn("maloutput: windows device notifications stopped", "error", err)
		}
	}()
}

func stopWindowsDeviceNotifications() {
	if winNotifyCancel != nil {
		winNotifyCancel()
		winNotifyCancel = nil
	}
}
