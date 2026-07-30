package main

import (
	"log"
	"os"

	"SpendPCTime/internal/appdata"
	"SpendPCTime/internal/assets"
	"SpendPCTime/internal/singleinstance"
	"SpendPCTime/internal/store"
	"SpendPCTime/internal/ui"

	"fyne.io/fyne/v2/app"
)

func main() {
	release, ok := singleinstance.Acquire("SpendPCTime")
	if !ok {
		if !singleinstance.ActivateExistingWindow("SpendPCTime") {
			singleinstance.NotifyAlreadyRunning()
		}
		os.Exit(0)
	}
	defer release()

	dbPath, err := appdata.DBPath()
	if err != nil {
		log.Fatal(err)
	}
	st, err := store.OpenSQLite(dbPath)
	if err != nil {
		log.Fatal(err)
	}

	exe, _ := os.Executable()
	a := app.NewWithID("com.spendpctime.app")
	a.SetIcon(assets.AppIcon)
	ui.Run(a, st, exe)
}
