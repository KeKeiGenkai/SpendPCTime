# SpendPCTime

Windows-приложение (Go + Fyne): считает время в процессах, показывает таймлайн дня и помогает оставлять заметки перед следующим запуском.

## Скачать

Готовый `.exe` — в [Releases](https://github.com/KeKeiGenkai/SpendPCTime/releases).

## Сборка из исходников

```powershell
.\build.ps1
```

Результат: `build\bin\SpendPCTime.exe`.

Нужны Go и [`rsrc`](https://github.com/akavel/rsrc) (`go install github.com/akavel/rsrc@latest`).

## Данные

Всё локально: `%AppData%\SpendPCTime\`

Автозапуск ставит копию в `%LocalAppData%\SpendPCTime\SpendPCTime.exe` и чинит запись Windows при каждом старте.

Закрытие окна — в трей. Выход — из меню трея. Флаг `/autostart` стартует только в трей.
