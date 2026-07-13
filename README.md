# Go sync.Pool Benchmark

Учебный проект для исследования работы `sync.Pool` и его влияния на Garbage Collector (GC).

## Запуск бенчмарка
Чтобы запустить замеры памяти и скорости, выполните:
```bash
go test -bench="WithoutPool|WithPool" -benchmem -run=^$ -v
