# Subscription Aggregator Service

REST-сервис для агрегации данных об онлайн-подписках пользователей. Тестовое задание на позицию Junior Golang Developer в Effective Mobile.

## Стек технологий
- **Язык:** Go 1.22 (Чистая архитектура, стандартный пакет `net/http` без тяжелых фреймворков)
- **СУБД:** PostgreSQL 15
- **Упаковка:** Docker / Docker Compose
- **Документация:** Swagger 3.0 (`swagger.yaml`)

## Требования
Для запуска необходим установленный [Docker](https://docker.com) и [Docker Compose](https://docker.com).

## Быстрый запуск

1. Склонируйте репозиторий и перейдите в папку проекта.
2. Запустите сервис одной командой:
   ```bash
   docker compose up --build -d
   ```
3. Сервис автоматически применит схемы базы данных, создаст необходимые индексы для оптимизации подсчета стоимости и начнет принимать запросы на порту `8080`.

## HTTP API Ручки (Endpoints)

- `POST /subscriptions` — Создание записи о подписке (CRUD**C**)
- `GET /subscriptions` — Получение списка всех подписок (CRUD**L**)
- `GET /subscriptions/{id}` — Получение подписки по ID (CRUD**R**)
- `PUT /subscriptions/{id}` — Обновление подписки по ID (CRUD**U**)
- `DELETE /subscriptions/{id}` — Удаление подписки по ID (CRUD**D**)
- `GET /subscriptions/total-cost` — Подсчет суммарной стоимости за период.

**Пример запроса для подсчета стоимости:**
```text
GET http://localhost:8080/subscriptions/total-cost?user_id=60601fee-2bf1-4721-ae6f-7636e79a0cba&service_name=Yandex Plus&from_date=01-2025&to_date=12-2025
```

Полная спецификация API находится в файле `swagger.yaml`.
