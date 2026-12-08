# Сервис каршеринга

## Запуск через Docker Compose

Из корня проекта создайте локальный файл `.env` для Compose. Следующая команда для macOS и Linux создаёт случайные значения и завершится ошибкой, если файл уже существует.

```sh
(set -C; umask 077; printf 'POSTGRES_PASSWORD=%s\nJWT_SECRET=%s\n' "$(openssl rand -hex 24)" "$(openssl rand -hex 32)" > .env)
docker compose up --build -d --wait
```

Сервис доступен по адресу [http://localhost:8080](http://localhost:8080). На странице [Swagger UI](http://localhost:8080/swagger/) можно выполнить запросы к этому же серверу. Получите поле `token` через `POST /api/auth/login` и вставьте его в **Authorize**. Спецификация и файлы Swagger UI поставляются с приложением. Для другого порта задайте `APP_PORT` в корневом `.env`.

Compose запускает PostgreSQL 16, применяет SQL-миграции и затем запускает Go-сервер с шаблонами и статическими файлами. При первом запуске база пуста. Именованный том сохраняет записи между запусками.

```sh
docker compose ps -a
docker compose logs migrate
docker compose logs -f app
docker compose down
```

HTTP-журнал содержит метод, шаблон маршрута, статус ответа и длительность в миллисекундах. Секреты подключения для Compose берутся из корневого `.env`. При обычном запуске Go-сервер читает `DATABASE_URL` и `JWT_SECRET` из окружения процесса.

## Демонстрационные данные

Выполните команду **только для пустой или одноразовой демонстрационной базы**. Скрипт очищает все пять прикладных таблиц и загружает пример автопарка, пользователей и поездок. Обычный запуск Compose этот скрипт не выполняет.

```sh
docker compose exec -T db psql -X -v ON_ERROR_STOP=1 -U carsharing -d carsharing < db/seed.sql
```

Для показа доступны клиент `ivan.petrov@example.com` с паролем `Client123!` и менеджер `manager1@carsharing.local` с паролем `Manager123!`. Остальные учебные учётные записи перечислены в [seed.sql](db/seed.sql).

## Миграции

Версии схемы хранятся в [db/migrations](db/migrations). Версия 1 соответствует исходной схеме проекта. Путь [db/schema.sql](db/schema.sql) сохранён как ссылка на первую миграцию. Изменения схемы добавляются новой парой файлов, например `000002_description.up.sql` и `000002_description.down.sql`.

```sh
docker compose run --rm migrate version
docker compose run --rm migrate up
```

При повторном применении актуальной версии команда сообщает `no change`. Откат первой версии удаляет прикладные таблицы с данными.

## Перенос данных из существующей базы

Для базы со схемой проекта версии 1 переносите данные в **новый пустой том**. Сохраните резервную копию исходной базы. На время окончательного переноса остановите запись в исходное приложение и его фоновую обработку бронирований. Команды ниже рассчитаны на утилиту `pg_dump` PostgreSQL 16 и исходную базу версии 16 или более ранней. Задайте `SOURCE_DATABASE_URL` для исходной базы и укажите новый путь для файла архива.

```sh
docker compose up -d --wait db
docker compose run --rm migrate up
pg_dump --format=custom --data-only --schema=public --exclude-table=public.schema_migrations \
  --file=../carsharing-data.dump "$SOURCE_DATABASE_URL"
docker compose exec -T db pg_restore --single-transaction --no-owner --no-acl \
  -U carsharing -d carsharing < ../carsharing-data.dump
```

Сверьте число записей в пяти таблицах исходной и целевой базы. Выполните запрос в обеих базах до запуска сервера. После сверки запустите `docker compose up --build -d --wait`. Сервер проверит сроки бронирований при старте.

```sql
SELECT (SELECT count(*) FROM users) AS users,
       (SELECT count(*) FROM cars) AS cars,
       (SELECT count(*) FROM tariffs) AS tariffs,
       (SELECT count(*) FROM rentals) AS rentals,
       (SELECT count(*) FROM maintenance_logs) AS maintenance_logs;
```
