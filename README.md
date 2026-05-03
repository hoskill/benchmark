# Go Benchmark Suite

Коллекция изолированных микробенчмарков для измерения влияния распространённых оптимизационных техник на производительность Go-программ. Каждый пакет сравнивает **неоптимизированный** и **оптимизированный** подходы на трёх масштабах данных: `Small`, `Medium`, `Large`.

---

## Требования

Go **≥ 1.24** (требуется `b.Loop()`)

---

## Быстрый старт

```bash
# Запустить все бенчмарки одной категории
go test -bench=. -benchmem ./memory/...

# Запустить конкретный пакет
go test -bench=. -benchmem ./memory/01_slice_preallocation/

# Запустить все пакеты
go test -bench=. -benchmem ./...

# Сравнение результатов с benchstat
go install golang.org/x/perf/cmd/benchstat@latest
go test -bench=. -count=6 ./memory/01_slice_preallocation/ > before.txt
# ... внести изменения ...
go test -bench=. -count=6 ./memory/01_slice_preallocation/ > after.txt
benchstat before.txt after.txt
```

---

## Бенчмарки

### `memory/` — Управление памятью

| Пакет | Что измеряется |
|---|---|
| `01_slice_preallocation` | `append` без ёмкости vs `make([]int, 0, n)` |
| `02_strings_builder` | Конкатенация `+` vs `strings.Builder` |
| `03_map_preallocation` | Map без подсказки vs `make(map[K]V, n)` |
| `04_sync_pool` | Аллокация на каждый вызов vs `sync.Pool` |
| `05_escape_analysis` | Эскейп в кучу vs размещение на стеке |
| `06_struct_alignment` | Поля структуры с паддингом vs без |

### `concurrency/` — Конкурентность

| Пакет | Что измеряется |
|---|---|
| `01_context_cancellation` | Fan-out без контекста vs с `context.WithCancel` |
| `02_mutex_vs_rwmutex` | `sync.Mutex` vs `sync.RWMutex` при разной доле чтений |
| `03_false_sharing` | Счётчики в одной кэш-линии vs с выравниванием на 64 байта |

### `data_access/` — Доступ к данным

| Пакет | Что измеряется |
|---|---|
| `01_interface_overhead` | Прямой вызов метода vs через интерфейс |

### `io/` — Ввод/вывод

| Пакет | Что измеряется |
|---|---|
| `01_buffered_io` | Прямая запись/чтение `os.File` vs `bufio` |
| `02_filesystem_ops` | Последовательное vs параллельное создание файлов, `Stat`, `Rename` |

### `language_mechanics/` — Механизмы языка

| Пакет | Что измеряется |
|---|---|
| `01_defer_usage` | `defer` в цикле vs явный вызов vs один `defer` на входе |
| `02_loop_optimization` | Индексный цикл vs `range` vs развёртка vs strength reduction |
| `03_string_conversion` | Безопасное преобразование `string`↔`[]byte` vs unsafe zero-copy |

---

## Соглашения проекта

### Итерационный API

Все бенчмарки используют `b.Loop()` (Go ≥ 1.24) вместо `for i := 0; i < b.N; i++`:

```go
for b.Loop() {
    // тело бенчмарка
}
```

`b.Loop()` корректно управляет таймером и устраняет проблему первой итерации без ручного `b.ResetTimer()`.

### Три масштаба данных

Каждый пакет объявляет локальную переменную `scales`:

```go
var scales = []struct {
    name string
    n    int
}{
    {"Small",  ...},   // помещается в L1/L2
    {"Medium", ...},   // нагружает L3 / RAM
    {"Large",  ...},   // давит на аллокатор и GC
}
```

Sub-бенчмарки запускаются через `b.Run(s.name, ...)`, что даёт читаемые имена в выводе:

```
BenchmarkSliceAppend_Prealloc/Small-16     ...
BenchmarkSliceAppend_Prealloc/Medium-16    ...
BenchmarkSliceAppend_Prealloc/Large-16     ...
```

### Предотвращение мёртвого кода

Там, где компилятор может исключить вычисление как неиспользуемое, применяется пакетный `sink`:

```go
var sink any   // package-level, в escape_analysis
```

Присвоение результата в `sink` гарантирует, что компилятор не выбросит аллокацию.

---

## Полезные команды

```bash
# Запуск с выводом аллокаций
go test -bench=. -benchmem ./memory/...

# Увеличить точность (6 прогонов для benchstat)
go test -bench=. -benchmem -count=6 ./memory/01_slice_preallocation/

# Посмотреть решения компилятора по эскейпингу
go test -bench=. -gcflags='-m' ./memory/05_escape_analysis/

# Профиль CPU конкретного бенчмарка
go test -bench=BenchmarkSliceAppend_NoPrealloc/Large \
        -cpuprofile cpu.prof \
        ./memory/01_slice_preallocation/
go tool pprof cpu.prof

# Профиль памяти
go test -bench=BenchmarkSliceAppend_NoPrealloc/Large \
        -memprofile mem.prof \
        ./memory/01_slice_preallocation/
go tool pprof mem.prof

# Статистическое сравнение двух версий
go test -bench=. -count=6 ./memory/01_slice_preallocation/ > before.txt
# ... реализовать логику ...
go test -bench=. -count=6 ./memory/01_slice_preallocation/ > after.txt
benchstat before.txt after.txt
```
