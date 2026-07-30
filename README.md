# SpendPCTime

Windows desktop app (Go + Fyne): tracks running processes, shows a day timeline, and lets you mark sessions.

## Build

```powershell
.\build.ps1
```

Output: `build\bin\SpendPCTime.exe` (GUI, no console).

Requires Go and [`rsrc`](https://github.com/akavel/rsrc) on `PATH` (or `%USERPROFILE%\go\bin`).

## Data

SQLite DB: `%AppData%\SpendPCTime\spendpctime.db`

Close the window to hide to tray. Quit from the tray menu.
