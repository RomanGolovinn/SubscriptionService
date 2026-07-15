# Subscription Service API

[![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat&logo=go)](https://go.dev/)
[![Docker](https://img.shields.io/badge/Docker-Enabled-2496ED?style=flat&logo=docker)](https://www.docker.com/)
[![PostgreSQL](https://img.shields.io/badge/PostgreSQL-15-4169E1?style=flat&logo=postgresql)](https://www.postgresql.org/)
[![Swagger](https://img.shields.io/badge/Swagger-Docs-85EA2D?style=flat&logo=swagger)](https://swagger.io/)

Микросервис для управления подписками пользователей и динамического расчета их стоимости за выбранный период. Проект построен по принципам чистой архитектуры (Clean Architecture) с соблюдением принципа единственной ответственности (SOLID).

## Стек технологий

*   **Язык:** Go (Golang)
*   **База данных:** PostgreSQL
*   **Маршрутизация (Router):** go-chi/chi
*   **Работа с БД:** jackc/pgx/v5 (драйвер и пул соединений)
*   **Построитель SQL-запросов:** Masterminds/squirrel
*   **Миграции:** pressly/goose
*   **Конфигурация:** ilyakaznacheev/cleanenv
*   **Инфраструктура:** Docker и Docker Compose
*   **Документация API:** swaggo/swag (Swagger UI)

## Быстрый старт

Проект полностью контейнеризирован. Для запуска вам потребуется только установленный Docker.

### 1. Клонирование репозитория

```bash
git clone https://github.com/RomanGolovinn/SubscriptionService.git
cd SubscriptionService
```

### 2. Настройка окружения

В корне проекта создайте файл .env и добавьте в него доступы к базе данных:

```env
POSTGRES_USER=sub_user
POSTGRES_PASSWORD=sub_password
POSTGRES_DB=subscriptions_db
```

### 3. Запуск инфраструктуры

Выполните команду для сборки и запуска приложения вместе с базой данных:

```bash
docker-compose up --build -d
```

Приложение автоматически применит миграции и будет доступно на порту 8080.

## Архитектура проекта

Код строго разделен на слои для обеспечения масштабируемости и удобства тестирования:

*   **cmd/app/** — точка входа в приложение (main.go). Инициализация всех компонентов.
*   **internal/config/** — парсинг конфигурации из файлов и переменных окружения.
*   **internal/database/** — инфраструктурный слой. Отвечает исключительно за установку пула соединений с PostgreSQL и выполнение миграций. Изолирован от бизнес-логики.
*   **internal/repository/** — слой доступа к данным. Отвечает за генерацию SQL-запросов и маппинг строк базы данных в структуры Go.
*   **internal/service/** — слой бизнес-логики. Валидация данных, парсинг дат и расчет стоимости.
*   **internal/handler/** — транспортный слой. Обработка входящих HTTP-запросов, роутинг и форматирование JSON-ответов.
*   **internal/domain/** — основные сущности (модели) системы, используемые всеми слоями.


## Документация API (Swagger)

Интерактивная документация всех доступных методов доступна в браузере по адресу:

http://localhost:8080/swagger/index.html

## Примеры запросов (cURL)

Для быстрой проверки работоспособности сервиса вы можете выполнить следующие запросы в терминале.

**1. Создать новую подписку:**
```bash
curl -X POST http://localhost:8080/subscriptions/ \
-H "Content-Type: application/json" \
-d '{
  "service_name": "Yandex Plus",
  "price": 299,
  "user_id": "550e8400-e29b-41d4-a716-446655440000",
  "start_date": "01-2026",
  "end_date": "12-2026"
}'
```

**2. Получить список всех подписок:**
```bash
curl -X GET http://localhost:8080/subscriptions/
```

**3. Рассчитать стоимость за период (с фильтром по датам):**
```bash
curl -X GET "http://localhost:8080/subscriptions/cost?start_date=01-2026&end_date=12-2026"
```