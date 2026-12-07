# REST API Scheduler Task

[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

Сервис для управления задачами с повторяющимися событиями.

Основное:

- Логирование - отдельный middleware для событий, подключений и сигналов.
- PostgreSQL - хранение задач.
- JWT-аутентификация - один пароль из env, обменивается на токен.
- Graceful Shutdown - корректная остановка сервера по сигналам.

# Быстрый старт

```bash
  cp .env_example .env
```

Вариант 1 -> Всё в Docker(рекомендуется)

```bash
docker compose up -d --build
docker compose logs -f app
```

Важно: для запуска всего сервиса в Docker нужно в .env указать DB_HOST=db / DB_PORT=5432

Вариант 2 -> Локально + БД в Docker

```bash
docker compose up -d db
go run main.go
```

Важно: для локального запуска в .env указать DB_HOST=localhost / DB_PORT=5433

Проверка -> curl http://localhost:7540/api/health # {"status":"ok"}

Проверка API без фронта

```bash
#-> Получение токена
curl -X POST http://localhost:7540/api/signin \
  -H "Content-Type: application/json" \
  -d '{"password":"secret"}'

#-> Добавить задачу
TOKEN="..."
curl -X POST http://localhost:7540/api/task \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"title":"Купить хлеб","repeat":"d 1"}'

#-> Посмотреть список задач
curl -H "Authorization: Bearer $TOKEN" http://localhost:7540/api/tasks
```

В директории `tests` находятся тесты для проверки API.
Запуск
-> go test ./tests/ -count=1 -v
Тесты хоядт в бд через sqlx

Директория `web` содержит файлы фронтенда.

Пакет `db`отвечает за взаимодействие с PostgreSQL: подключение, инициализацию схемы и CRUD-операциями над задачами. Просто слой доступа к данным.

Пакет `service` содержит чистую функцию "NextDate", которая вычисляет следующую дату по правилу повторения.

Модуль `router.go` - точка сборки HTTP слоя. Создает `chi.Router`, регистрирует маршруты, подключает миддлвари и раздает статику.

Пакет `middleware` содержит 2 прослойки - одна для логгирования событий(запросы, коннекты, сигналы), другая для аутентификации - проверка JWT-токена и проброс `user_id` в контексте.

Пакет `handlers` является HTTP слоем. Принимает JSON, валидирует и вызывает `db.Store` или `auth.Manager` -> возвроащает JSON.

Пакет `auth` отвечает за JWT-аутентификацию с ОДНИМ паролем и ничего более. Только пароль из env, который обменивается на JWT-token.

Пакет `config` загружает настройки приложения из переменных окружения, только парсит env.

## Разработка

```bash
# Зависимости
go mod tidy

# Тесты
go test ./tests/ -count=1

# Линтеры
golangci-lint run

# Сборка
go build ./...
```

## Лицензия

Этот проект распространяется под лицензией MIT. Подробности в файле [LICENSE](LICENSE).
