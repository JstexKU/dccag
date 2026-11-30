# CI и воспроизведение

- Исходный main — `7395ca63ade2d67e8a02f7ab9117a129ba47654b`.
- Код проверяемого бинарника — `d02ee13e4a3f2125868998e11f2b05842f70e58f`. Следующий коммит добавляет отчёт, кадры и roadmap.
- Видеоадаптер и ОС не входят в матрицу View. Физические кадры получены в Kitty, отдельные переходы проверены скриптом PTY.
- Классификатор PR выбирает `full` при изменении файлов вне allowlist. Первое основание в выводе классификатора — `codex.go`. Результат race с прежнего main относится к другому дереву. Учитывается полный прогон GitHub Actions для head PR.
- [Запуски Go CI по ветке](https://github.com/JstexKU/dccag/actions/workflows/ci.yml?query=branch%3Afix%2Fdccag-ux-012-014-final-acceptance)

Локальное воспроизведение:

```bash
go mod verify
go vet ./...
go test ./...
go test -run '^TestFinal' -count=1 -v .
go build -trimpath -o /tmp/dccag-acceptance .
python3 scripts/terminal-smoke.py /tmp/dccag-acceptance /tmp/dccag-acceptance-frames
```
