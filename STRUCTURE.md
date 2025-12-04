# Project Structure

Проект реорганизован в модульную архитектуру с разделением ответственности.

## Структура директорий

```
practice-back-main/
├── pkg/
│   └── models/          # Общие модели данных
│       └── replica.go   # ReplicaInfo struct
├── agent/
│   ├── main.go          # Точка входа агента
│   ├── handlers/        # HTTP обработчики
│   │   └── handlers.go  # List, Start, Stop handlers
│   └── storage/         # Хранилище данных
│       └── storage.go   # ReplicaStorage
├── controller/
│   ├── main.go          # Точка входа контроллера
│   ├── handlers/        # HTTP обработчики
│   │   └── handlers.go  # Status, Scale handlers
│   └── service/         # Бизнес-логика
│       └── controller.go # Controller service
└── workload/
    └── main.go          # Рабочая нагрузка

```

## Архитектура

### Agent
- **main.go** - инициализация и запуск HTTP сервера
- **handlers/** - обработка HTTP запросов (/list, /start, /stop)
- **storage/** - управление состоянием реплик (thread-safe)

### Controller
- **main.go** - инициализация, запуск polling loop и HTTP сервера
- **handlers/** - обработка HTTP запросов (/status, /scale)
- **service/** - бизнес-логика контроллера (polling, reconciliation, load balancing)

### Shared
- **pkg/models/** - общие структуры данных, используемые агентом и контроллером

## Преимущества новой структуры

1. **Разделение ответственности** - каждый пакет отвечает за свою область
2. **Переиспользование** - общие модели в pkg/models
3. **Тестируемость** - изолированные компоненты легко тестировать
4. **Масштабируемость** - легко добавлять новые handlers и services
5. **Читаемость** - четкая структура и небольшие файлы

## Сборка

```bash
go build -o bin/agent.exe ./agent/main.go
go build -o bin/controller.exe ./controller/main.go
go build -o bin/workload.exe ./workload/main.go
```
