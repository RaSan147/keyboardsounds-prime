# Keyboard Sounds Prime

[![Discord](https://img.shields.io/badge/-Join%20the%20Community-gray?logo=discord&logoColor=%23ffffff&labelColor=%235865f2)](https://discord.gg/gysskqts6z)

Keyboard Sounds Prime is a **free** desktop application that will play customizable keyboard and mouse sounds while you work.

![Keyboard Sounds Prime](./images/preview.png)

## Download

Download the latest release from the [releases page](https://github.com/RaSan147/keyboardsounds-prime/releases/latest).

Website: [keyboardsounds.pro](https://keyboardsounds.pro/)

> [!IMPORTANT]
> On Linux, in order for the application to detect your input devices your user must be added to the `input` group through `usermod`.
> 
> ```
> sudo usermod -aG input $USER
> ```
> 
> After adding your user to the `input` group, you may need to reboot your system for the changes to take effect.

## Building from source

**Requirements**

- **Go** `1.25.4` or newer (see `desktop/go.mod`)
- **Node.js** `20` and npm (for the Vite/React frontend)
- **[Wails](https://wails.io/) v2** CLI, e.g. `go install github.com/wailsapp/wails/v2/cmd/wails@latest`
- **Linux only:** WebKitGTK and related dev packages for your distro (for example `libwebkit2gtk-4.1-dev`, `libasound2-dev`—see CI and [Wails prerequisites](https://wails.io/docs/gettingstarted/installation))

From the repository root, a production build runs `npm ci` / `npm install` and `vite build` in `desktop/frontend`, then `wails build` in `desktop`:

```sh
# Windows (PowerShell) — or double-click build.bat
.\build.ps1

# Unix
chmod +x ./build.sh ./scripts/build.sh  # once, if needed
./build.sh
```

Equivalent entrypoints live under `scripts/` (`scripts/build.ps1`, `scripts/build.sh`). Extra `wails build` flags pass through, e.g. `./build.sh -clean -platform linux/amd64`.

**Development** (hot reload): install frontend deps once, then from `desktop/` run `wails dev`.

**App icon** (optional): after editing `images/app-icon.png`, regenerate embedded assets with ImageMagick’s `magick` on your `PATH`:

```sh
./scripts/generate-icons.sh    # Unix
```

```powershell
.\scripts\generate-icons.ps1   # Windows
```

On **Windows**, `wails build --nsis` needs [NSIS](https://nsis.sourceforge.io/) installed if you want the installer.

## Features

- Play customizable keyboard and mouse sounds while you work.
- Application rules to apply specific sound profiles to specific applications.
- Per-device volume and audio effects.
- Import and export sound profiles to share with others.
- Customize and build your own sound profiles and share them with others.
- Customizable hotkeys to control the application.
- On-screen keyboard shortcut display.

## Custom Profiles

<img src="./images/library-rounded-shadow.png" width="450" align="right">

<br>

- Support for both **Mouse** and **Keyboard** audio profiles
- Comes bundled with **twenty** built in profiles (13 keyboard, 7 mouse)
- Supports Custom profiles through the editors (`.wav` and `.mp3` supported)
- Supports importing and exporting profiles to share with others.

<br><br><br>

## Application Rules

<img src="./images/app-rules-rounded-shadow.png" width="450" align="right">

<br>

- Keyboard Sounds supports application rules in which you can control the behavior of the sound daemon based on the currently focused application.

- This allows you to do things like only enabling in your text editor or terminal, disabling it for specific games, or localizing the sound effects to a particular application.

> Note: Application rules are currently only available for the **Windows** platform.

<br><br><br><br>

## Audio Effects

<img src="./images/audio-effects-rounded-shadow.png" width="450" align="right">

<br>

Keyboard Sounds Prime supports several audio effects to customize the sound of your keyboard and mouse.

- **Pitch Shift** - Change the pitch of the sound based on a range of values.
- **Pan** - Pan the sound to the left or right audio channel.
- **Equalizer** - Adjust the frequency response of the sound to your liking.

<br><br><br><br>

## Profile Builder

<img src="./images/profile-builder-rounded-shadow.png" width="450" align="right">

<br>

Keyboard Sounds Prime supports building your own profiles using audio files you provide. These profiles can then be shared with others and imported into the application.

- Build your own profiles using the profile builders.
- Supports building both keyboard and mouse profiles.
- Supports .wav and .mp3 audio files.

<br>

## Use the Keyboard Sounds Backend

Keyboard Sounds Prime uses the Keyboard Sounds backend to manage profiles, audio, keyboard and mouse events, and application rules. This backend is made entirely public and is free to use to develop your own applications.

For detailed documentation, see the [API documentation](https://pkg.go.dev/github.com/RaSan147/keyboardsounds-prime/backend) and [examples](https://github.com/RaSan147/keyboardsounds-prime/tree/main/backend/internal/cmd/example).

```sh
$ go get github.com/RaSan147/keyboardsounds-prime/backend
```

```go
package main

import (
	"os"
	"log"

	kbs "github.com/RaSan147/keyboardsounds-prime/backend"
	"github.com/RaSan147/keyboardsounds-prime/backend/manager"
)

func main() {
	mgr, err := manager.NewManager(kbs.GetHomeDirectory())
	if err != nil{
		log.Fatalf("Failed to create manager: %v", err)
	}

	err = mgr.Enable()
	if err != nil{
		log.Fatalf("Failed to enable manager: %v", err)
	}

	// Wait indefinitely.
	select {}
}
```

## Acknowledgments

Keyboard Sounds Prime is based on **[Keyboard Sounds Pro](https://github.com/keyboard-sounds/keyboardsounds-pro)**—the upstream app and shared backend created by **[Nathan Fiscaletti](https://github.com/nathan-fiscaletti)**. Bugs and improvements in this fork are separate, but the core idea and much of the heavy lifting came from that project. If you want to support the original author’s work:

[![Sponsor Me](https://img.shields.io/badge/%F0%9F%92%B8-Sponsor%20Me!-blue)](https://github.com/sponsors/nathan-fiscaletti)

## Stargazers over time

[![Stargazers over time](https://starchart.cc/RaSan147/keyboardsounds-prime.svg?variant=adaptive)](https://starchart.cc/RaSan147/keyboardsounds-prime)

## Feel Free to Support Me:

<a href="https://www.buymeacoffee.com/RaSan147" target="_blank"><img src="https://cdn.buymeacoffee.com/buttons/v2/default-yellow.png" alt="Buy Me A Coffee" style="height: 60px !important;width: 217px !important;" ></a>
