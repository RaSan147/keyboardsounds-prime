# Development — Keyboard Sounds Prime

Keyboard Sounds Prime can be built from source on Windows, Linux, and macOS.

## Prerequisites

- [Go Programming Language](https://go.dev/doc/install)
- [NodeJS](https://nodejs.org/en/download/)
- [Wails CLI](https://wails.io/docs/gettingstarted/installation/)

## Desktop development

For the frontend app (under `desktop`), see [Wails development documentation](https://wails.io/docs/gettingstarted/development).

```sh
cd desktop
wails dev
```

## Backend development

[![Go Reference](https://pkg.go.dev/badge/github.com/RaSan147/keyboardsounds-prime/backend.svg)](https://pkg.go.dev/github.com/RaSan147/keyboardsounds-prime/backend)

### Using the local backend from `desktop`

Add this `replace` directive to `./desktop/go.mod` (already present in this fork):

```
replace github.com/RaSan147/keyboardsounds-prime/backend => ../backend
```

See [Backend Docs](https://pkg.go.dev/github.com/RaSan147/keyboardsounds-prime/backend).

```sh
cd backend
go doc
```

## Building the desktop application

See [Wails build documentation](https://wails.io/docs/gettingstarted/building).

The profile catalog under `desktop/bundled-profiles` is **not embedded inside the `.exe` / app bundle** for a plain `wails build`. At runtime the app looks for that folder next to the executable (Windows/Linux) or under `Contents/Resources` (macOS). If it is missing, profile seeding fails (you’ll see a log warning in production builds; the UI may misbehave or exit depending on mode). **Always ship `bundled-profiles` alongside the binary** when copying the build output manually.

Product name and binary name come from `desktop/wails.json` (**Keyboard Sounds Prime**).

### Windows

Build:

```sh
cd desktop
wails build
```

Output is under `./desktop/build/bin/` (for example `Keyboard Sounds Prime.exe`).

Manual install layout (NSIS/installer builds follow their own rules; this is for raw binaries):

1. Create a folder such as `C:\Program Files\Keyboard Sounds Prime\`.
2. Copy **`Keyboard Sounds Prime.exe`** into that folder.
3. Copy the entire **`bundled-profiles`** directory from `desktop/bundled-profiles` into **the same folder** as the `.exe` (not inside it).

```
C:\Program Files\Keyboard Sounds Prime\
  Keyboard Sounds Prime.exe
  bundled-profiles\
    … profile folders …
```

Without `bundled-profiles` next to the exe, first-run seeding cannot copy factory profiles into your app data directory.

### Linux

```sh
cd desktop
./build-deb.sh 0.0.0
# or ./build-rpm.sh
```

Artifacts usually land under `./desktop/build/bin`. For a manual unpack of a raw binary build (without a `.deb` doing layout for you), keep **`bundled-profiles`** next to the executable the same way as on Windows.

### macOS

Build the universal binary:

```sh
cd desktop
wails build -platform darwin/universal -clean
```

The `.app` bundle appears under `./desktop/build/bin/` as **`Keyboard Sounds Prime.app`** (see `wails.json`).

Wails does **not** automatically copy `bundled-profiles` or `iconfile.icns` into the bundle for every workflow. After `wails build`, copy them into the app’s **`Contents/Resources`** (paths relative to `desktop/`):

```sh
cp -r ./bundled-profiles "./build/bin/Keyboard Sounds Prime.app/Contents/Resources/"
cp ./iconfile.icns "./build/bin/Keyboard Sounds Prime.app/Contents/Resources/"
```

Alternatively use **`build-macos-direct.sh`** / **`build-macos-appstore.sh`**, which encode the same layout for distribution.

At runtime, Darwin resolves bundled profiles via `…/Contents/Resources/bundled-profiles` (see `seedProfiles` in `desktop/app/app.go`).

## Using the backend in another Go project

```sh
go get github.com/RaSan147/keyboardsounds-prime/backend
```

Documentation and examples: [pkg.go.dev](https://pkg.go.dev/github.com/RaSan147/keyboardsounds-prime/backend), [examples tree](https://github.com/RaSan147/keyboardsounds-prime/tree/main/backend/internal/cmd/example).

```go
package main

import (
	"log"

	kbs "github.com/RaSan147/keyboardsounds-prime/backend"
	"github.com/RaSan147/keyboardsounds-prime/backend/app"
)

func main() {
	kbsApp, err := app.NewApp(kbs.GetHomeDirectory())
	if err != nil {
		log.Fatalf("failed to create application: %v", err)
	}

	if err := kbsApp.Enable(); err != nil {
		log.Fatalf("failed to enable application: %v", err)
	}

	select {}
}
```
