package main

import (
	"log"
	"os"
	"strings"

	"SpendPCTime/internal/appdata"
	"SpendPCTime/internal/assets"
	"SpendPCTime/internal/singleinstance"
	"SpendPCTime/internal/store"
	"SpendPCTime/internal/ui"

	"fyne.io/fyne/v2/app"
)

func main() {
	startHidden := hasFlag("/autostart") || hasFlag("--autostart")
	appdata.AppendStartupLog("main: start hidden=%v", startHidden)

	release, ok := singleinstance.Acquire("SpendPCTime")
	if !ok {
		if !singleinstance.ActivateExistingWindow("SpendPCTime") {
			if !startHidden {
				singleinstance.NotifyAlreadyRunning()
			}
		}
		os.Exit(0)
	}
	defer release()

	dbPath, err := appdata.DBPath()
	if err != nil {
		appdata.AppendStartupLog("main: DBPath error: %v", err)
		log.Fatal(err)
	}
	st, err := store.OpenSQLite(dbPath)
	if err != nil {
		appdata.AppendStartupLog("main: OpenSQLite error: %v", err)
		log.Fatal(err)
	}

	exe, _ := os.Executable()
	a := app.NewWithID("com.spendpctime.app")
	a.SetIcon(assets.AppIcon)
	ui.Run(a, st, exe, startHidden)
}

func hasFlag(name string) bool {
	for _, a := range os.Args[1:] {
		if strings.EqualFold(a, name) {
			return true
		}
	}
	return false
}
