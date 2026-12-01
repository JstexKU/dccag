# Воспроизведение аудита UX-011.17

Нужны Linux, Go 1.24.13, Python 3 с Pillow, pyte и python-xlib. Для нативных кадров нужны Xvfb, xterm, ImageMagick, шрифт DejaVu Sans Mono и свободный X-дисплей. `AUDIT_XVFB`, `AUDIT_XTERM` и `AUDIT_DISPLAY` позволяют указать пути и номер дисплея. Камера и маршруты рассчитаны на seed 42.

Выполнить из рабочей копии, где доступны контрольный SHA и инструменты аудита. Бинарник для обычного запуска собирается до копирования независимых тестов.

```bash
audit_tools="$PWD/docs/audits/UX-011.17/tools"
export AUDIT_WORK="$(mktemp -d)"
export AUDIT_OUT="$AUDIT_WORK/results"
audit_sha=ba0eb383406ba5911b6eb594317144e4317136b2
mkdir "$AUDIT_WORK/fixture"
git archive "$audit_sha" | tar -x -C "$AUDIT_WORK/fixture"
(
  cd "$AUDIT_WORK/fixture"
  go build -buildvcs=false -o "$AUDIT_WORK/current-bin" .
  cp "$audit_tools/audit_service_test.go.txt" audit_service_test.go
  go test -c -o "$AUDIT_WORK/fixture-bin"
)
python "$audit_tools/native.py"
AUDIT_OUT="$AUDIT_WORK/fallback" python "$audit_tools/native.py" --fallback
python "$audit_tools/matrix.py" | tee "$AUDIT_WORK/matrix.txt"
python "$audit_tools/live.py"
python "$audit_tools/cases.py"
"$AUDIT_WORK/fixture-bin" -test.run '^Test(Audit|Alchemist|ManaRecovery|HayloftMana|TownGate|TownService|TownTransaction|AutoService|AutopilotVisits)' -test.v
bash "$audit_tools/scope.sh" "$PWD"
```

При задержках терминального вывода скрипт указывает несовпавшую комбинацию. `matrix.py --retry /путь/к/matrix.txt` запускает комбинации, отсутствующие среди строк `PASS`. Сохраните результаты повторного запуска в отдельную директорию, чтобы сохранить исходные доказательства.

Сессии штатного бинарника используют `-no-save`. Независимые Go-проверки и подготовленные терминальные случаи используют копию исходников и исходные `Model`, `View`, `Update`. Архив включает терминальные байты, смещения ввода, размеры и текстовые снимки. Native PNG сняты с окна xterm.
