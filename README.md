# TODO 

Минималистичный прикольненький ту-ду лист :О

## Возможности

Добавление, редактирование и удаление задач
Поддержка правил повторения
Хранение задач в SQLite
REST API для взаимодействия с фронтендом

## Запуск локально

### Требования

- Go 1.21+

### Установка зависимостей


go mod download


### Запуск


go run main.go

По умолчанию сервер запускается на порту `7540`. Откройте в браузере:

http://localhost:7540

### Настройка порта

Через переменную окружения:


TODO_PORT=8080 go run main.go

## Запуск тестов

Перед запуском тестов убедитесь, что сервер запущен.

В файле `tests/settings.go` можно настроить:
- `Port` — порт сервера (по умолчанию `7540`), можно переопределить через `TODO_PORT`
- `DBFile` — путь к файлу базы данных (по умолчанию `scheduler.db`)
- `FullNextDate` — установите `true`, чтобы включить тесты расширенных правил повторения (`w` и `m`)

Запуск всех тестов:

go test ./tests

Запуск конкретного теста:
go test -run ^TestNextDate$ ./tests
go test -run ^TestAddTask$ ./tests
go test -run ^TestTasks$ ./tests
go test -run ^TestTask$ ./tests
go test -run ^TestDone$ ./tests
go test -run ^TestDelTask$ ./tests
