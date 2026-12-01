# UX-015.05 — платформенная совместимость

Кандидат после PR #124: 5c4ae509. Go CI 46624507128 PASS, включая race; формат сохранений 1. Новый отдельный workflow **UX-015 platform compatibility** проверяет нативную сборку с CGO_ENABLED=0, архитектуру хоста, запуск -version/-h, отказы неверных флагов, тесты профиля/backup/перезапуска/инвентаря и матрицу View. На Unix дополнительно две PTY-сессии с настоящим собранным бинарником (Classic Unicode, Dark Fantasy ASCII), смена языка/темы, ввод, 39×23/120×40, выход. Windows: native CLI и Go-тесты; интерактивный ConPTY не заявлен. Проверка не создаёт тегов и не публикует релиз.

| Цель | Runner | Сборка | Нативный запуск | Ручная приёмка |
|---|---|---|---|---|
| Linux amd64 | ubuntu-24.04 | pending | CLI + PTY pending | CachyOS pending |
| Linux arm64 | ubuntu-24.04-arm | pending | CLI + PTY pending | нет подтверждения |
| Windows amd64 | windows-2025 | pending | CLI pending, ConPTY отдельно | нет подтверждения |
| macOS amd64 | macos-15-intel | pending | CLI + PTY pending | нет подтверждения |
| macOS arm64 | macos-15 | pending | CLI + PTY pending | нет подтверждения |

Ссылки на workflow runs, точный SHA, исходы пяти jobs, SHA256 и статус bundle заполняются после CI. Проверяется соответствие хоста GOHOSTOS/GOHOSTARCH и цели GOOS/GOARCH, а не только имя файла. В отдельном package job проверяются исходные хеши всех пяти бинарников и формируется общий sha256sums.txt. Артефакты временные, версия v0.0.0-ci, не RC и не релиз.

## Ручная проверка

Запуск отдельной копии с -no-save -seed 42 -manual; оба -theme, -symbols, -background dark/light/auto. Проверить реальные Windows Terminal/PowerShell, macOS Terminal и доступный CachyOS, ширину 40×24, 120×40, 160×50, resize 39×23 и возврат, кириллицу RU/BE, масштаб 1×/2×, поведение боя/журнала/города, смену шрифта, светлый/прозрачный фон, ANSI16/256/RGB/no-color. Для сохранений использовать отдельный тестовый профиль, не удалять личный save.json. PTY не подтверждает ширину конкретных шрифтов, DPI и визуальную читабельность. Не считать Windows CLI доказательством работы интерактивной консоли. Реальные устройства и финальный аудит Codex остаются отдельными этапами.

Источники: [GitHub-hosted runner labels](https://docs.github.com/en/actions/reference/runners/github-hosted-runners), [формат сохранения](../save.go), [релизный workflow](../.github/workflows/release.yml).
