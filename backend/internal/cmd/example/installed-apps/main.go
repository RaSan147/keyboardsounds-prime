package main

import (
	"fmt"

	"github.com/RaSan147/keyboardsounds-prime/backend/rules"
)

func main() {
	apps := rules.GetInstalledApplications()
	for _, app := range apps {
		fmt.Println(app.Name, app.ExecutablePath)
	}
}
