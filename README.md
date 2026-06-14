# Банковский сервис на Go

REST API для банка. Регистрация и логин через JWT, счета, виртуальные карты с
шифрованием данных, переводы, кредиты с графиком платежей и автосписанием,
аналитика. Плюс интеграции с ЦБ РФ (ключевая ставка по SOAP) и SMTP.

## Структура

```
cmd/server/main.go    запуск: конфиг, пул БД, сборка зависимостей, shutdown
migrations/           схема + go:embed, накатывается на старте
internal/
  config/             настройки из переменных окружения
  models/             структуры, JSON-теги, валидация
  repository/         SQL и транзакции
  service/            бизнес-логика, интеграции (ЦБ, SMTP), шедулер
  handler/            HTTP: разбор запроса, ответы, статусы
  middleware/         JWT и логирование запросов
  router/             публичные и защищённые маршруты
```

## Запуск

### Docker

```bash
docker compose up --build
```

Поднимется Postgres 17 и приложение (оно ждёт healthcheck базы), накатится
схема, API будет на порту 8080. go mod tidy выполняется внутри сборки.

```bash
curl localhost:8080/health
docker compose down -v 
```

### Локально

Нужен Go 1.23 и запущенный Postgres 17.

```bash
createdb bank && psql -c "CREATE USER bank PASSWORD 'bank'; GRANT ALL ON DATABASE bank TO bank;"
cp .env.example .env            # как минимум задать JWT_SECRET
export $(grep -v '^#' .env | xargs)
go mod tidy
go run ./cmd/server
```

## Переменные окружения

| Переменная | По умолчанию | Назначение |
|---|---|---|
| `APP_PORT` | `8080` | порт HTTP |
| `DB_HOST/PORT/USER/PASSWORD/NAME` | `localhost/5432/bank/bank/bank` | подключение к БД |
| `DB_SSLMODE` | `disable` | SSL для БД |
| `JWT_SECRET` | нет (обязательна) | подпись токенов |
| `PGP_PASSPHRASE` | `change-me-...` | фраза PGP для шифрования карт |
| `HMAC_SECRET` | `change-me-...` | ключ HMAC для номера карты |
| `BANK_MARGIN` | `5` | надбавка к ставке ЦБ, проценты |
| `SCHEDULER_INTERVAL` | `12h` | период шедулера (`1m`, `12h`) |
| `SMTP_ENABLED` | `false` | слать письма или только писать в лог |
| `SMTP_HOST/PORT/USER/PASSWORD/FROM` | нет | SMTP при `SMTP_ENABLED=true` |
| `LOG_LEVEL` | `info` | `debug`, `info`, `warn`, `error` |

Без JWT_SECRET приложение не стартует, чтобы токены не подписывались пустым
ключом.

## Эндпоинты

Публичные: `GET /health`, `POST /register`, `POST /login`.

Защищённые, нужен заголовок `Authorization: Bearer <token>`:

| Метод | Путь | |
|---|---|---|
| POST | `/accounts` | создать счёт |
| GET | `/accounts` | свои счета |
| POST | `/accounts/{id}/deposit` | пополнить |
| POST | `/accounts/{id}/withdraw` | списать |
| GET | `/accounts/{id}/predict?days=N` | прогноз баланса |
| POST | `/transfer` | перевод |
| POST | `/cards` | выпустить карту |
| GET | `/cards` | свои карты (расшифрованные) |
| POST | `/cards/{id}/pay` | оплата картой |
| POST | `/credits` | оформить кредит |
| GET | `/credits` | свои кредиты |
| GET | `/credits/{id}/schedule` | график платежей |
| GET | `/analytics` | доходы, расходы, кредитная нагрузка |
| GET | `/cbr/key-rate` | ключевая ставка ЦБ |

Тела запросов:

```jsonc
POST /register   { "username": "ivan", "email": "ivan@example.com", "password": "secret123" }
POST /login      { "email": "ivan@example.com", "password": "secret123" }
POST /accounts/1/deposit   { "amount": 5000 }     // так же withdraw и cards/1/pay
POST /transfer   { "from_account_id": 1, "to_account_id": 2, "amount": 1500 }
POST /cards      { "account_id": 1 }
POST /credits    { "account_id": 1, "amount": 100000, "term_months": 12 }
```

## Безопасность

- Пароли и CVV хранятся как bcrypt-хеш. В JSON пароль не отдаётся (`json:"-"`).
- Номер и срок карты шифруются PGP по парольной фразе, в базе лежит armored-блок.
- Рядом с номером хранится HMAC-SHA256. При выдаче карт он пересчитывается и
  сверяется. Если не сошёлся, карта в ответ не попадает.
- JWT на HS256, живёт 24 часа. В middleware проверяется тип алгоритма, чтобы
  нельзя было подсунуть токен с alg none.
- Перед операцией со счётом, картой или кредитом проверяется владелец из токена.
  Доступ к чужому счёту даёт 403.
- Списания идут одним UPDATE с условием balance >= amount внутри транзакции,
  так что в минус уйти нельзя и гонок нет.

## Интеграции и шедулер

- ЦБ РФ: SOAP-запрос к DailyInfoWebServ, разбор через etree, ответ кешируется на
  час, к ставке добавляется BANK_MARGIN. Если ЦБ недоступен, берётся запасная
  ставка, чтобы кредит всё равно оформился.
- SMTP: go-mail/mail/v2. При SMTP_ENABLED=false письма пишутся в лог.
- Шедулер: раз в SCHEDULER_INTERVAL (по ТЗ 12 часов) проходит по просроченным
  платежам. Хватает денег на счёте, списывает. Не хватает, начисляет штраф 10% к
  платежу. Один прогон делается сразу на старте, чтобы не ждать первого тика.

## Тестирование

Прогон через curl, сервис на порту 8080

```bash
# регистрация сразу возвращает токен
TOKEN=$(curl -s -X POST localhost:8080/register -H 'Content-Type: application/json' \
  -d '{"username":"ivan","email":"ivan@example.com","password":"secret123"}' | jq -r .token)

# два счёта
curl -s -X POST localhost:8080/accounts -H "Authorization: Bearer $TOKEN"
curl -s -X POST localhost:8080/accounts -H "Authorization: Bearer $TOKEN"

# деньги: пополнение и перевод
curl -s -X POST localhost:8080/accounts/1/deposit -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' -d '{"amount":10000}'
curl -s -X POST localhost:8080/transfer -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' -d '{"from_account_id":1,"to_account_id":2,"amount":1500}'

# карта: выпуск и просмотр
curl -s -X POST localhost:8080/cards -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' -d '{"account_id":1}'
curl -s localhost:8080/cards -H "Authorization: Bearer $TOKEN"

# кредит, график, аналитика, прогноз
curl -s -X POST localhost:8080/credits -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' -d '{"account_id":1,"amount":100000,"term_months":12}'
curl -s localhost:8080/credits/1/schedule -H "Authorization: Bearer $TOKEN"
curl -s localhost:8080/analytics -H "Authorization: Bearer $TOKEN"
curl -s "localhost:8080/accounts/1/predict?days=120" -H "Authorization: Bearer $TOKEN"
```

### Юнит-тесты

```bash
go test ./...     # Луна, PGP, HMAC, bcrypt, аннуитет
```

## Ограничения

Только рубли. Прогноз баланса максимум на 365 дней. PGP используется в
симметричном режиме, пары ключей для хранения данных карты не нужны.
