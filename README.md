# Info Service — микросервисное приложение на gRPC в Docker

GIT: https://github.com/Mover-R/grpcSimpleMonorepo.git

Приложение демонстрирует микросервисную архитектуру: три независимых gRPC-сервиса, каждый запущенный в собственном Docker-контейнере, взаимодействуют друг с другом через общую Docker-сеть. По имени человека приложение возвращает его полную информацию (имя, фамилию, возраст), агрегируя данные из двух независимых сервисов.

---

## Архитектура

```mermaid
graph LR
    Client([gRPC Client]) -->|GetInfo name| S1[s1: InfoService<br/>:50051]
    S1 -->|GetSurnme name| S2[s2: SurnameService<br/>:50052]
    S1 -->|GetAge name| S3[s3: AgeService<br/>:50053]
    S2 -->|lookup| DB2[(Mock DB<br/>name → surname)]
    S3 -->|lookup| DB3[(Mock DB<br/>name → age)]
```

Приложение построено по принципам **микросервисной архитектуры**:

- **Каждый сервис** — это отдельный Go-модуль со своим `go.mod`, `Dockerfile` и конфигурацией
- **Единственный канал связи** между сервисами — gRPC (Protocol Buffers)
- **Сервисы изолированы** друг от друга: s2 и s3 ничего не знают о существовании s1
- **s1 выступает API-шлюзом** (API Gateway) — агрегирует данные из нескольких источников в один ответ
- **Слоистая архитектура** внутри каждого сервиса: `handler → service → repository/client`

---

## Сервисы

### s1 — InfoService (порт 50051)

API-шлюз. Принимает имя, обращается к s2 и s3 по gRPC, агрегирует ответ.

```protobuf
service InfoService {
    rpc GetInfo(GetInfoRequest) returns (GetInfoResponse);
}
```

**Ответ:** `{ name, surname, age }`

Внутренняя структура s1:
- `handler/` — gRPC-хендлер, конвертирует proto-структуры в доменные модели
- `service/` — бизнес-логика, работает через интерфейсы `SurnameService` и `AgeService`
- `clients/` — gRPC-клиенты к s2 и s3, реализуют интерфейсы сервисного слоя
- `models/` — доменные модели (`Info`)

### s2 — SurnameService (порт 50052)

Возвращает фамилию по имени из in-memory хранилища.

```protobuf
service SurnameService {
    rpc GetSurnme(GetSurnmeRequest) returns (GetSurnmeResponse);
}
```

**Данные:**

| Имя    | Фамилия   |
|--------|-----------|
| Denis  | Tugov     |
| Roman  | Buzhor    |
| Kirill | Stepovoy  |

### s3 — AgeService (порт 50053)

Возвращает возраст по имени из in-memory хранилища.

```protobuf
service AgeService {
    rpc GetAge(GetAgeRequest) returns (GetAgeResponse);
}
```

**Данные:**

| Имя    | Возраст |
|--------|---------|
| Denis  | 20      |
| Roman  | 19      |
| Kirill | 19      |

---

## Взаимодействие сервисов

```mermaid
sequenceDiagram
    participant C as Client
    participant S1 as s1 (InfoService)
    participant S2 as s2 (SurnameService)
    participant S3 as s3 (AgeService)

    C->>S1: GetInfo(name: "Denis")
    S1->>S2: GetSurnme(name: "Denis")
    S2-->>S1: surname: "Tugov"
    S1->>S3: GetAge(name: "Denis")
    S3-->>S1: age: 20
    S1-->>C: {name: "Denis", surname: "Tugov", age: 20}
```

---

## Docker

### Контейнеризация

Каждый сервис упакован в собственный Docker-образ с использованием **multi-stage build**:

```mermaid
graph TD
    subgraph "Multi-stage Dockerfile"
        A[Stage 1: golang:alpine<br/>Builder] -->|go build| B[Бинарник /main]
        B --> C[Stage 2: alpine:latest<br/>Runtime]
        C --> D[Минимальный образ<br/>~15 MB]
    end
```

**Стадия 1 — Builder** (`golang:alpine`):
- Копирует исходный код сервиса, общие пакеты (`pkg/`) и сгенерированный proto-код (`gen/`)
- Скачивает зависимости (`go mod download`)
- Компилирует статический бинарник (`CGO_ENABLED=0 GOOS=linux`)

**Стадия 2 — Runtime** (`alpine:latest`):
- Копирует только скомпилированный бинарник и конфигурационные файлы
- Не содержит Go-тулчейн, исходный код или зависимости
- Итоговый образ минимального размера

Пример Dockerfile (s1):
```dockerfile
FROM golang:1.26.3-alpine AS builder
WORKDIR /app
COPY pkg/ ./pkg/
COPY gen/ ./gen/
COPY services/s1/ ./services/s1/
WORKDIR /app/services/s1
RUN GOWORK=off go mod download
RUN CGO_ENABLED=0 GOOS=linux GOWORK=off go build -o /main ./cmd/main.go

FROM alpine:latest
WORKDIR /app
COPY --from=builder /main .
COPY services/s1/config/ ./config/
EXPOSE 50051
CMD ["sh", "-c", "./main -config ./config/${APP_ENV}.yaml"]
```

### Docker Compose

Все три сервиса описаны в `infra/docker-compose.yaml` и разворачиваются одной командой.

**Ключевые особенности:**

- **Общая сеть `infosrv`** — все контейнеры подключены к одной bridge-сети Docker, что позволяет им обращаться друг к другу по имени сервиса (DNS-имена `s1`, `s2`, `s3`)
- **Проброс портов** — каждый сервис маппит свой gRPC-порт на хост для внешнего доступа:
  - `s1`: хост `50051` → контейнер `50051`
  - `s2`: хост `50052` → контейнер `50052`
  - `s3`: хост `50053` → контейнер `50053`
- **Переменные окружения** — `APP_ENV=local` определяет какой конфигурационный файл загружать (`config/local.yaml`)
- **Build context** — установлен в корень проекта (`context: ..`), чтобы Dockerfile мог копировать общие пакеты `pkg/` и `gen/`

```mermaid
graph TB
    subgraph "Docker Compose Network: infosrv"
        S1[Container: s1<br/>InfoService<br/>:50051]
        S2[Container: s2<br/>SurnameService<br/>:50052]
        S3[Container: s3<br/>AgeService<br/>:50053]
        S1 -->|gRPC s2:50052| S2
        S1 -->|gRPC s3:50053| S3
    end
    Host([Host Machine]) -->|:50051| S1
    Host -->|:50052| S2
    Host -->|:50053| S3
```

**Сетевое взаимодействие внутри Docker:**

Сервис s1 подключается к s2 и s3 по DNS-именам Docker Compose:
```go
grpc.NewClient("s2:50052", ...)  // Docker DNS → контейнер s2
grpc.NewClient("s3:50053", ...)  // Docker DNS → контейнер s3
```

Docker Compose автоматически создаёт DNS-записи для каждого сервиса в общей сети, поэтому контейнеры находят друг друга по имени без указания IP-адресов.

---

## Логирование

В приложении реализовано структурированное логирование на базе **zap** (Uber) с адаптером **logr**.

### Архитектура логгера

```mermaid
graph LR
    A[pkg/logger] -->|zapr adapter| B[logr.Logger]
    A -->|native| C[zap.Logger]
    D[gRPC Interceptor] -->|использует| B
    E[gRPC Server] -->|использует| C
```

- **zap** — высокопроизводительный структурированный логгер от Uber, выводит логи в JSON-формате
- **logr** — универсальный интерфейс логирования в Go-экосистеме, используется в gRPC interceptor'ах
- **zapr** — адаптер, позволяющий использовать zap через интерфейс logr

### gRPC Interceptors

Логирование встроено в gRPC-сервер через **interceptor'ы** (middleware-паттерн):

```go
grpc.ChainUnaryInterceptor(
    recovery.UnaryServerInterceptor(),           // перехват паник
    interceptor.LoggerInterceptor(s.log.Logr()),  // логирование запросов
)
```

Каждый входящий gRPC-запрос автоматически логируется с метаданными:

```json
{
  "level": "info",
  "logger": "s1",
  "msg": "request completed",
  "method": "/info.InfoService/GetInfo",
  "code": "OK",
  "duration": 0.014716
}
```

Логируемые поля:
- `method` — полное имя вызванного gRPC-метода
- `code` — gRPC status code (OK, NotFound, Internal и т.д.)
- `duration` — время выполнения запроса
- `request_id` — идентификатор запроса для трассировки

---

## Структура проекта

```
hw3/
├── proto/                  # Protocol Buffers определения
│   ├── s1/s1.proto
│   ├── s2/s2.proto
│   └── s3/s3.proto
├── gen/                    # Сгенерированный Go-код из proto
│   ├── s1/
│   ├── s2/
│   └── s3/
├── pkg/                    # Общие пакеты (shared libraries)
│   ├── server/grpc/        # Обёртка над gRPC-сервером
│   ├── interceptors/       # gRPC interceptors (логирование)
│   ├── logger/             # Логгер (zap + logr)
│   └── config/             # Загрузка конфигов из YAML
├── services/
│   ├── s1/                 # InfoService (API-шлюз)
│   │   ├── Dockerfile
│   │   ├── go.mod
│   │   ├── cmd/main.go
│   │   ├── config/local.yaml
│   │   └── internal/
│   │       ├── handler/    # gRPC-хендлер
│   │       ├── service/    # Бизнес-логика
│   │       ├── clients/    # gRPC-клиенты к s2 и s3
│   │       └── models/     # Доменные модели
│   ├── s2/                 # SurnameService
│   │   ├── Dockerfile
│   │   ├── go.mod
│   │   ├── cmd/main.go
│   │   ├── config/local.yaml
│   │   └── internal/
│   │       ├── handler/
│   │       ├── service/
│   │       └── repository/ # In-memory хранилище фамилий
│   └── s3/                 # AgeService
│       ├── Dockerfile
│       ├── go.mod
│       ├── cmd/main.go
│       ├── config/local.yaml
│       └── internal/
│           ├── handler/
│           ├── service/
│           └── repository/ # In-memory хранилище возрастов
├── infra/
│   └── docker-compose.yaml # Оркестрация контейнеров
└── Makefile
```

---

## Запуск

### Предварительные требования

- **Docker** и **Docker Compose** — для сборки и запуска контейнеров

### Запуск всех сервисов

```bash
make start-services
```

Эта команда выполняет `docker-compose up --build`:
1. Собирает Docker-образы для s1, s2, s3 (multi-stage build)
2. Создаёт Docker-сеть `infosrv`
3. Запускает три контейнера в общей сети
4. Выводит логи всех сервисов в терминал

### Остановка

```bash
docker-compose -f ./infra/docker-compose.yaml down
```

### Генерация proto-файлов (при изменении .proto)

Требуется `protoc` + Go-плагины:
```bash
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
```

```bash
make proto-gen
```

### Пример запроса

С помощью [grpcurl](https://github.com/fullstorydev/grpcurl):

```bash
grpcurl -plaintext -d '{"name": "Denis"}' localhost:50051 info.InfoService/GetInfo
```

Ожидаемый ответ:

```json
{
  "name": "Denis",
  "surname": "Tugov",
  "age": 20
}
```

---

## Стек технологий

| Технология | Назначение |
|---|---|
| **Go** | Язык реализации всех сервисов |
| **gRPC + Protocol Buffers** | Межсервисное взаимодействие, определение API |
| **Docker** | Контейнеризация каждого сервиса (multi-stage build) |
| **Docker Compose** | Оркестрация контейнеров, создание общей сети |
| **zap + logr** | Структурированное логирование в JSON |
| **gRPC Interceptors** | Middleware для логирования и обработки паник |
