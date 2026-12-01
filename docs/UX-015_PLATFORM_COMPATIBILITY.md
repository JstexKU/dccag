# UX-015.05 — платформенная совместимость

Кандидат после PR #124: 5c4ae509. Go CI 46624507128 PASS, включая race; формат сохранений 1. Новый отдельный workflow **UX-015 platform compatibility** проверяет нативную сборку с CGO_ENABLED=0, архитектуру хоста, запуск -version/-h, отказы неверных флагов, тесты профиля/backup/перезапуска/инвентаря и матрицу View. На Unix дополнительно две PTY-сессии с настоящим собранным бинарником (Classic Unicode, Dark Fantasy ASCII), смена языка/темы, ввод, 39×23/120×40, выход. Windows: native CLI и Go-тесты; интерактивный ConPTY не заявлен. Проверка не создаёт тегов и не публикует релиз.

| Цель | Runner | Сборка | Нативный запуск | Ручная приёмка |
|---|---|---|---|---|
| Linux amd64 | ubuntu-24.04 | PASS | CLI + PTY PASS | CachyOS pending |
| Linux arm64 | ubuntu-24.04-arm | PASS | CLI + PTY PASS | нет подтверждения |
| Windows amd64 | windows-2025 | PASS | CLI PASS, ConPTY отдельно | нет подтверждения |
| macOS amd64 | macos-15-intel | PASS | CLI + PTY PASS | нет подтверждения |
| macOS arm64 | macos-15 | PASS | CLI + PTY PASS | нет подтверждения |

Проверенный head PR #125: `182397b73c5dd3ba98c9b7d4210d913d73d053fd`. [Нативная матрица 46627329442](https://github.com/JstexKU/dccag/actions/runs/46627329442) — все пять jobs PASS, package PASS (оба набора SHA256). [Go CI 46627329099](https://github.com/JstexKU/dccag/actions/runs/46627329099) — PASS, включая фактически выполненный полный race. [Проверенный bundle](https://github.com/JstexKU/dccag/actions/runs/46627329442/artifacts/15478330554). Артефакты временные. Merge `c8beb5026cb677a4427dbb6191f4a4f4ecdaf88c` имеет то же дерево `fcf5fff4eb5d2eb6e70b8062e97612185e2abfe0`, что проверенный head. Проверяется соответствие хоста GOHOSTOS/GOHOSTARCH и цели GOOS/GOARCH, а не только имя файла. В отдельном package job проверяются исходные хеши всех пяти бинарников и формируется общий sha256sums.txt. Артефакты временные, версия v0.0.0-ci, не RC и не релиз.

## Ручная проверка

Запуск отдельной копии с -no-save -seed 42 -manual; оба -theme, -symbols, -background dark/light/auto. Проверить реальные Windows Terminal/PowerShell, macOS Terminal и доступный CachyOS, ширину 40×24, 120×40, 160×50, resize 39×23 и возврат, кириллицу RU/BE, масштаб 1×/2×, поведение боя/журнала/города, смену шрифта, светлый/прозрачный фон, ANSI16/256/RGB/no-color. Для сохранений использовать отдельный тестовый профиль, не удалять личный save.json. PTY не подтверждает ширину конкретных шрифтов, DPI и визуальную читабельность. Не считать Windows CLI доказательством работы интерактивной консоли. Реальные устройства и финальный аудит Codex остаются отдельными этапами.

Источники: [GitHub-hosted runner labels](https://docs.github.com/en/actions/reference/runners/github-hosted-runners), [формат сохранения](../save.go), [релизный workflow](../.github/workflows/release.yml).
