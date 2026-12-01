# Воспроизведение UX-011.11

Нужны Linux, Go 1.24.13, Python 3 с Pillow, pyte и python-xlib, а также Xvfb, xterm, ImageMagick и шрифт DejaVu Sans Mono. Захват PTY работает без Xvfb. Укажите каталог для временных файлов с правом записи.

```bash
export AUDIT_WORK="$(mktemp -d)"
export AUDIT_OUT="$AUDIT_WORK/results"
export AUDIT_SOURCE=ff7253d3ebe66b416380471b3558db19263adf4b
# Выполнить из корня клона, содержащего проверенный коммит
mkdir "$AUDIT_WORK/fixture"
git archive "$AUDIT_SOURCE" | tar -x -C "$AUDIT_WORK/fixture"
audit_tools="$PWD/docs/audits/UX-011.11/tools"
(
  cd "$AUDIT_WORK/fixture"
  go build -buildvcs=false -trimpath -o "$AUDIT_WORK/current-bin" .
  cp "$audit_tools/audit_service_test.go.txt" audit_service_test.go
  go test -c -o "$AUDIT_WORK/fixture-bin"
)
python "$audit_tools/live.py"
python "$audit_tools/scenarios.py"
python "$audit_tools/native.py"
python "$audit_tools/latency.py"
"$AUDIT_WORK/fixture-bin" -test.run '^TestAudit(Choices|Alchemy|AutopilotAndMana|PrimaryReceipts|Retention|Hayloft)$' -test.v
"$AUDIT_WORK/fixture-bin" -test.run '^$' -test.bench '^BenchmarkAuditServices$' -test.benchmem -test.benchtime=110ms -test.count=3
```

Если текущий клон находится на другой ветке, извлеките отчёт и инструменты из аудиторской ветки и укажите их каталог в `audit_tools`. Для точного повтора бенчмарков в аудите закреплялся один логический процессор через `taskset`.

`live.py` проходит город от нового запуска с seed 42 с помощью клавиш из `routes.txt`. `native.py` снимает окна xterm для обычного маршрута и двух подготовленных сценариев. `cap.py` записывает байты PTY, смещения ввода, текстовые кадры и некоторые реконструкции PNG. Нативные снимки лежат в `screenshots/xterm`. PNG в `screenshots/pty` и `screenshots/fixtures` реконструированы из терминальных байтов. Полный набор кадров и сессий находится в `terminal-capture.zip`. Пути в `frames.csv` относительны к корню архива, а выбранные доказательства продублированы рядом с отчётом.

Временный Go-файл использует реальные `Model`, `Update` и `View`. Он задаёт начальное состояние для граничных сценариев и выключает сохранение. Обычный бинарник запускается с `-no-save`. Тесты повторного Enter и устаревшего предложения фиксируют воспроизводимый дефект, поэтому после его исправления соответствующие проверки потребуется инвертировать. Не добавляйте этот файл в дерево исходников для обычной сборки.
