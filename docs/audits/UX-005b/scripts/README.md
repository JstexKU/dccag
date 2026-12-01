# Воспроизведение

Создать временные деревья 4ce4457, 2b0c9f7 и 8186da8. Собрать обычный Linux-бинарник текущего SHA как current-bin. Скопировать audit_fixture_test.go.txt в каждое временное дерево под именем audit_fixture_test.go, собрать go test -c как SHORT_SHA-fixture-bin. Все бинарники складываются в AUDIT_WORK. AUDIT_OUT задаёт место кадров.

- native.py использует Xvfb, xterm, python-xlib и ImageMagick import. При необходимости задать AUDIT_XVFB и AUDIT_XTERM. AUDIT_EXTRA=1 добавляет шрифты, если fc-match их находит. compare.py только композитирует исходные скриншоты, сохраняя PNG xterm отдельно.
- pty_scenarios.py требует pyte и Pillow. Он использует Go fixture для матрицы терминальных размеров, боевой сценарий live запускает обычный бинарник. В fixture F5 меняет этаж, F6 уровень тумана, остальной ввод проходит через настоящую Model.Update. Частичный туман получен через revealFog по детерминированной очереди проходимых клеток с восстановлением позиции и камеры.
- Для бенчмарка также скопировать audit_benchmark_test.go.txt в каждое временное дерево под именем audit_benchmark_test.go. go test -c, затем запуск с GOMAXPROCS=1, -test.run '^$', -test.bench '^BenchmarkAudit$', -test.benchmem -test.benchtime 45ms -test.count 1. Сравнивать медианы трёх прогонов. Для целевого сравнения применить regex '^BenchmarkAudit$/^(rgb|16|mono)$/^320x75$/^2$/^(map-2x|view-2x)$', 160 мс и пять повторов в чередующемся порядке.
- TestAuditTopology работает во всех трёх версиях. TestAuditProjection из audit_projection_test.go.txt применяется только в текущей, проверяет реальные координаты и отсутствие удвоения. Суффикс .txt у Go-файлов нужен, чтобы не добавлять исходники в пакет приложения аудиторской ветки.

Все обычные прогоны используют -no-save, fixture также отключает сохранение. Конфигурация терминала изолирована.
