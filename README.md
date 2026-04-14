# Task Service

Сервис для управления задачами с HTTP API на Go.

## Требования

- Go `1.23+`
- Docker и Docker Compose

## Быстрый запуск через Docker Compose

```bash
docker compose up --build
```

После запуска сервис будет доступен по адресу `http://localhost:8080`.

Если `postgres` уже запускался ранее со старой схемой, пересоздай volume:

```bash
docker compose down -v
docker compose up --build
```

Причина в том, что SQL-файл из `migrations/0001_create_tasks.up.sql` монтируется в `docker-entrypoint-initdb.d` и применяется только при инициализации пустого data volume.

## Swagger

Swagger UI:

```text
http://localhost:8080/swagger/
```

OpenAPI JSON:

```text
http://localhost:8080/swagger/openapi.json
```

## API

Базовый префикс API:

```text
/api/v1
```

Основные маршруты:

- `POST /api/v1/tasks`
- `GET /api/v1/tasks`
- `GET /api/v1/tasks/{id}`
- `PUT /api/v1/tasks/{id}`
- `DELETE /api/v1/tasks/{id}`

## Что было добавлено

Добавлена поддержка правил периодичности задач (recurrence rules). Теперь при создании задачи можно указывать настройки периодичности, и в ответах на получение задач (`GET /api/v1/tasks` и `GET /api/v1/tasks/{id}`) возвращается не идентификатор правила, а само правило и связанные даты.

Изменённые файлы (основные):

- `migrations/0001_create_tasks.up.sql` — добавлены таблицы `recurrence_rules` и `recurrence_rule_dates`, поле `recurrence_id` в `tasks`.
- `internal/domain/rule/rule.go` — модель правила и функции валидации и помощь при расчёте (учёт високосного года для февраля).
- `internal/domain/task/task.go` — модель `Task` расширена полями `Recurrence` и `RecurrenceDates` для передачи полного правила в ответе.
- `internal/usecase/task/ports.go`, `internal/usecase/task/service.go` — входные DTO и валидация для приёма recurrence при создании/обновлении задач.
- `internal/repository/postgres/task_repository.go` — создание правила и дат в транзакции, при чтении задач подгружается полное правило и даты.
- `internal/transport/http/handlers/*.go` и `internal/transport/http/docs/openapi.json` — обновлён API, DTO и OpenAPI-спецификация.

## Схемы и поля

Task (response) содержит поля:

- `id`, `title`, `description`, `status`, `created_at`, `updated_at`, `due_at`
- `recurrence` — объект правила или `null` если не задано
- `recurrence_dates` — массив конкретных дат для `specific_dates` (может быть пустым)

Recurrence (поле `recurrence`) содержит:

- `id` (integer) — идентификатор правила в БД
- `task_id` (integer|null)` — id задачи, к которой привязано правило
- `type` (string) — один из: `daily`, `monthly`, `specific_dates`, `even_days`, `odd_days`
- `interval` (integer|null) — для `daily` (каждый n-й день)
- `day_of_month` (integer|null) — для `monthly` (1..31, см. поведение для февраля дальше)
- `start_at` (date-time) — дата/время начала правила
- `next_run_at` (date-time|null) — рассчитанное следующее исполнение (на момент сохранения)
- `is_active`, `created_at`, `updated_at`

RecurrenceDate (элемент массива `recurrence_dates`) содержит `run_at` (date-time).