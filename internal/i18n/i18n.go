package i18n

type Lang string

const (
	RU Lang = "ru"
	EN Lang = "en"
)

var current = RU

func Set(lang string) {
	if lang == "en" {
		current = EN
		return
	}
	current = RU
}

func Get() Lang { return current }

func T(key string) string {
	if m, ok := dict[current]; ok {
		if v, ok := m[key]; ok {
			return v
		}
	}
	return dict[EN][key]
}

var dict = map[Lang]map[string]string{
	RU: {
		"brand": "SpendPCTime", "today": "Сегодня", "apps": "Приложения", "settings": "Настройки",
		"active": "Активно", "idle": "Без действий", "noData": "Пока нет данных за этот день.",
		"overlayOn": "Оверлей вкл.", "overlayOff": "Оверлей выкл.",
		"saveNote": "Заметка", "save": "Сохранить", "cancel": "Отмена", "comment": "Комментарий",
		"template": "Маркер", "lastNote": "Последняя заметка", "lastSession": "Последняя сессия",
		"openAnyway": "Открыть всё равно", "disableForApp": "Выключить для этого приложения",
		"idleMinutes": "Порог idle (минуты)", "askOnClose": "Спрашивать заметку после закрытия",
		"language": "Язык", "theme": "Тема", "themeSystem": "Как в Windows", "themeLight": "Светлая",
		"themeDark": "Тёмная", "autostart": "Автозапуск с Windows", "templates": "Шаблоны маркеров",
		"addTemplate": "Добавить", "delete": "Удалить", "next": "Далее", "finish": "Начать",
		"onboard1t": "Висит в трее", "onboard1": "Работает в фоне. Открой окно из трея, когда захочешь.",
		"onboard2t": "Скрытые", "onboard2": "Шум вроде Wallpaper Engine уходит в «Скрытые» — в статистике его нет.",
		"onboard3t": "Маркеры и оверлей", "onboard3": "Помечай сессии — при следующем запуске увидишь оценку.",
		"notePrompt": "Как прошла сессия?", "refresh": "Обновить", "open": "Открыть", "quit": "Выйти",
		"todayHint": "Активное время и то, что просто висело", "appsHint": "ПКМ: скрыть / переименовать",
		"settingsHint": "Поведение и внешний вид", "total": "Всего",
		"hide": "Скрыть", "unhide": "Показать", "rename": "Переименовать",
		"visibleApps": "Видимые", "hiddenApps": "Скрытые",
		"renameTitle": "Имя приложения", "hiddenHint": "Системный шум и скрытые вручную",
		"searchApps": "Поиск по имени или пути…",
	},
	EN: {
		"brand": "SpendPCTime", "today": "Today", "apps": "Apps", "settings": "Settings",
		"active": "Active", "idle": "Idle", "noData": "No data for this day yet.",
		"overlayOn": "Overlay on", "overlayOff": "Overlay off",
		"saveNote": "Note", "save": "Save", "cancel": "Cancel", "comment": "Comment",
		"template": "Marker", "lastNote": "Last note", "lastSession": "Last session",
		"openAnyway": "Open anyway", "disableForApp": "Disable for this app",
		"idleMinutes": "Idle threshold (minutes)", "askOnClose": "Ask for a note on close",
		"language": "Language", "theme": "Theme", "themeSystem": "System", "themeLight": "Light",
		"themeDark": "Dark", "autostart": "Start with Windows", "templates": "Marker templates",
		"addTemplate": "Add", "delete": "Delete", "next": "Next", "finish": "Get started",
		"onboard1t": "Lives in the tray", "onboard1": "Runs in the background. Open it from the tray when you want.",
		"onboard2t": "Hidden apps", "onboard2": "Noise like Wallpaper Engine goes under Hidden — out of stats.",
		"onboard3t": "Markers & overlay", "onboard3": "Tag sessions — next launch shows your last note.",
		"notePrompt": "How was that session?", "refresh": "Refresh", "open": "Open", "quit": "Quit",
		"todayHint": "Active time vs idle hanging processes", "appsHint": "Right-click: hide / rename",
		"settingsHint": "Behavior and appearance", "total": "Total",
		"hide": "Hide", "unhide": "Unhide", "rename": "Rename",
		"visibleApps": "Visible", "hiddenApps": "Hidden",
		"renameTitle": "App name", "hiddenHint": "System noise and manually hidden apps",
		"searchApps": "Search by name or path…",
	},
}
