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




## Assumptions

- Задача может не иметь периодичности — в этом случае она считается одноразовой.
- Поле `recurrence` является необязательным.
- Если `status` не передан при создании — используется значение `new`.
- Для `monthly` допустимы только дни от `1` до `30` (согласно условию).
- Для `specific_dates` даты передаются в формате `YYYY-MM-DD`.
- `even_days` и `odd_days` относятся к дням месяца.
- Настройки периодичности хранятся в таблице `tasks` в виде nullable-полей:
  - `recurrence_type`
  - `every_n_days`
  - `day_of_month`
  - `dates_json`
- Валидация правил периодичности выполняется в слое `usecase/domain`.
- Текущая реализация хранит настройки периодичности, но не генерирует автоматически будущие задачи.# go-test-task-medods
