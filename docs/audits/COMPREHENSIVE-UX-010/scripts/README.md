# Воспроизведение аудита

Создать временные рабочие деревья SHA 9a1e8b8, a6eec6d и a1fa3b5. Собрать main package как current-bin, before-bin и old-bin соответственно в отдельном каталоге. Переменные AUDIT_WORK и AUDIT_OUT задают каталог бинарников и каталог выводов. Скрипты требуют Python, pyte и Pillow. Нативная запись использует python-xlib, Xvfb, xterm, ImageMagick import и DejaVu Sans Mono. Пути к Xvfb и xterm можно задать в AUDIT_XVFB и AUDIT_XTERM.

- run.py запускает основные прогоны с клавишами, resize, профилями и городским маршрутом.
- wide.py проверяет 320×75 и три seed. timer.py показывает автозапуск в 66×24.
- Для fixture-bin скопировать audit_fixture_test.go.txt во временное дерево 9a1e8b8 как audit_fixture_test.go, выполнить go test -c -o PATH/fixture-bin. Запустить fixture_run.py и edge.py. Они маркируют подготовленные состояния. Нативное поражение использует этот же fixture-bin.
- native.py снимает кадры из xterm. Сначала запуск без AUDIT_NATIVE_EXTRA, затем с AUDIT_NATIVE_EXTRA=1 для серии боя и широкого города, затем с AUDIT_NATIVE_EXTRA=ascii для сопоставимой серии боя. AUDIT_NATIVE_EXTRA=fonts добавляет 120×40 с доступными JetBrains Mono, Fira Code и Cascadia Mono.
- Для бенчмарка скопировать audit_benchmark_test.go.txt в каждое временное дерево как audit_benchmark_test.go. Дописать константу supportsMapScale со значением true для 9a1e8b8 и false для a1fa3b5. Собрать go test -c, затем запустить оба бинарника на одном CPU с GOMAXPROCS=1, -test.run '^$' -test.bench '^BenchmarkAudit$' -test.benchmem -test.benchtime 100ms -test.count 3.

Визуальные скрипты работают с отдельным XDG_CONFIG_HOME. Обычные прогоны используют -no-save, а fixture явно отключает сохранение. Содержимое исходной рабочей ветки не требуется менять.
