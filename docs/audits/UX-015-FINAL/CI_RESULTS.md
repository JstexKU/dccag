# CI и локальные проверки

| Проверка | SHA | Фактический результат |
|---|---|---|
| [Go CI 46627329099](https://github.com/JstexKU/dccag/actions/runs/46627329099) | `182397b73c5dd3ba98c9b7d4210d913d73d053fd` | Success. Jobs Go tests and vet и Go race detector успешны. Выполнены verify dependencies, static analysis, tests with coverage, build and smoke, navigation benchmarks. В race выполнен шаг Race tests, варианты Scoped town и Visual-only пропущены. |
| [Native 46627329442](https://github.com/JstexKU/dccag/actions/runs/46627329442) | тот же | Success, Linux amd64/arm64, macOS amd64/arm64, Windows amd64. Каждая архитектура прошла build, CLI и регрессии, четыре Linux/macOS jobs дали по две PTY-сессии. Package проверил SHA256 пяти бинарников. Windows — CLI и Go-тесты. |
| [BIO-005 baseline 46609965931](https://github.com/JstexKU/dccag/actions/runs/46609965931) | `e439b2acf0717abf5eb7b53a64ddd03495fff721` | Success, сравнительный стенд и профилирование. |
| [BIO-005 optimized 46615723785](https://github.com/JstexKU/dccag/actions/runs/46615723785) | `71e61c2430b6ff9580231d4150b623048150e6d1` | Success, 1 632 измерения и 128 идентичных кадров по SHA256. Dark Fantasy 320×75 2× full: карта RGB −30,8%, View −15,5%, карта ANSI16 −62,7%, View −10,1% относительно before-opt. |
| [v3.5.0 release build 46189836340](https://github.com/JstexKU/dccag/actions/runs/46189836340) | `9173d58ba5cffff5ce002e363e6481209677774e` | Success, Linux amd64-артефакт 15281004124 запущен для миграции. |
| Локальная сборка | кандидат и v3.5.0 | Pass. `go mod verify`, `go vet ./...`, `go build -trimpath` завершились успешно. Оба бинарника содержат ожидаемые SHA и `vcs.modified=false`. [Лог](evidence/local-build.txt) |
| Локальный smoke | бинарник CI #125 | Pass, 4 CLI и 2 PTY по штатному `scripts/platform-smoke.py`. [Результат](evidence/smoke/native-report.json) |
| Реальное сохранение v3.5.0 | старый и текущий бинарники | Девять проверок True. [Лог](evidence/save-results.json) |

Git API для main `c8beb5026cb677a4427dbb6191f4a4f4ecdaf88c` и проверенного head #125 подтверждает одинаковое дерево `fcf5fff4eb5d2eb6e70b8062e97612185e2abfe0`. Классификатор `scripts/race-scope.sh` просмотрен в исходном дереве. Повтор полного race, платформенной матрицы и бенчмарка не запускался. [Git main](https://api.github.com/repos/JstexKU/dccag/git/commits/c8beb5026cb677a4427dbb6191f4a4f4ecdaf88c) · [Git head #125](https://api.github.com/repos/JstexKU/dccag/git/commits/182397b73c5dd3ba98c9b7d4210d913d73d053fd)

В native CI `TestFinalReferenceFrameMatrix` проверяет 10 сцен × 14 размеров × 3 языка × 2 темы × 2 символьных × 4 принудительно установленных профиля, 6720 кадров подготовленного View. Это автоматическое доказательство геометрии, отсутствия изменений игрового состояния от View и ошибок форматирования. Меню, разведка, боевой кадр и большинство городских услуг требуют собственных тестов и нативных наблюдений. [Тест на кандидате](https://github.com/JstexKU/dccag/blob/c8beb5026cb677a4427dbb6191f4a4f4ecdaf88c/ui_acceptance_test.go)
