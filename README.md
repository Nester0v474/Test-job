Task Service

Сервис для управления задачами с HTTP API на Go.

Требования

- Go 1.23+
- Docker и Docker Compose

Быстрый запуск через Docker Compose

bash
docker compose up --build


После запуска сервис будет доступен по адресу http://localhost:8080.

Если postgres уже запускался ранее со старой схемой, пересоздай volume:

bash
docker compose down -v
docker compose up --build


Причина в том, что SQL-файл из migrations/0001_create_tasks.up.sql монтируется в docker-entrypoint-initdb.d и применяется только при инициализации пустого data volume.

Swagger

Swagger UI:

text
http://localhost:8080/swagger/


OpenAPI JSON:

text
http://localhost:8080/swagger/openapi.json


API

Базовый префикс API:

text
/api/v1


Основные маршруты:

- POST /api/v1/tasks
- GET /api/v1/tasks
- GET /api/v1/tasks/{id}
- PUT /api/v1/tasks/{id}
- DELETE /api/v1/tasks/{id}

Периодические задачи

В сервис добавлены настройки периодичности:

- daily — каждые n дней (recurrence.interval);
- monthly — каждый месяц в указанное число (recurrence.day_of_month, 1..30);
- specific_dates — задачи только на перечисленные даты (recurrence.dates);
- even_days — только на четные дни месяца;
- odd_days — только на нечетные дни месяца;
- none — разовая задача.

 Формат запроса на создание/обновление

json
{
  "title": "Обход пациентов",
  "description": "Утренний обход",
  "status": "new",
  "scheduled_at": "2026-04-26T08:00:00Z",
  "recurrence": {
    "type": "daily",
    "interval": 1
  }
}


Для периодических задач POST /api/v1/tasks создает набор задач и возвращает массив созданных сущностей.

Принятые допущения

- Для daily задачи генерируются на 30 дней вперед.
- Для even_days и odd_days задачи генерируются на 60 дней вперед.
- Для monthly генерируются 12 ближайших вхождений.
- Для specific_dates используются переданные даты (дубликаты удаляются, даты сортируются).
- Все даты сохраняются в UTC.
