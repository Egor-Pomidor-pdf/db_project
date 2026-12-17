# Запуск проекта в Kubernetes

Стенд запускается в namespace `friend-net`. Пароли, ключи подписи JWT, ключи сканеров и доступа к отчётам хранятся в Kubernetes Secret. Параметры сервисов и маршруты хранятся в ConfigMap. Внешний менеджер секретов, инжекторы, Helm и дополнительные CRD не нужны. Для запуска в кластере файлы Compose `.env` не используются.

## Быстрый старт

Нужны Node.js 20+, Docker с Linux-контейнерами и `kubectl` с выбранным контекстом кластера. В кластере требуется стандартный StorageClass для четырёх томов ReadWriteOnce общим объёмом 21 GiB. Проверьте текущий контекст до запуска. Скрипт создаёт namespace, секреты, хранилища и приложения в этом контексте.

Для существующего тома PostgreSQL сначала прочитайте раздел о переносе ниже. Для нового локального кластера выполните из корня проекта

```sh
kubectl config current-context
kubectl get storageclass
node k8s/deploy.mjs
kubectl -n friend-net port-forward svc/traefik 8080:80
```

Откройте [http://localhost:8080](http://localhost:8080). Запуск через Makefile — `make k8s-up`. Для нового кластера kind можно предварительно выполнить `kind create cluster --name db-project`. В контексте `kind-<имя>` скрипт вызывает `kind load docker-image`, для стандартного профиля `minikube` выполняет `minikube image load`. Для Docker Desktop образы должны быть доступны Kubernetes в локальном хранилище. В остальных кластерах заранее загрузите образы на узлы или используйте собственный registry с соответствующими именами в Deployment и Job.

### Что делает [deploy.mjs](deploy.mjs)

1. Собирает семь образов с тегом `:local`. Для фронтенда и Order Analytics контекстом служит их каталог, для остальных — корень репозитория.
2. Создаёт недостающие Secret. Для каждого нового ключа генерируется независимое случайное значение. Пароли передаются в kubectl через stdin. При повторном запуске существующие секреты сохраняются и проверяются на наличие обязательных ключей.
3. Собирает ConfigMap `database-scripts` непосредственно из [bootstrap.sql](infra/postgres/bootstrap.sql), SQL Order и Logistics. Загружает ConfigMap сервисов и поднимает PostgreSQL 17, Redis 7, Kafka KRaft и ClickHouse с постоянными томами. Дожидается готовности инфраструктуры.
4. Запускает [Job инициализации PostgreSQL](jobs/databases.yaml), [создание топиков](jobs/topics.yaml) и [миграцию Identity](identity-service/migration-job.yaml). Для каждого запуска используются новые имена Job, завершённые ресурсы удаляются через час.
5. Применяет приложения, [расписание обновления витрины](order-analytic-service/reports.yaml) каждые пять минут и [Traefik](traefik/routes.yaml). Перезапускает Deployment, чтобы взять обновлённые конфиги и локальные образы. Проверяет rollout и выводит состояние ресурсов.

Команда `node k8s/deploy.mjs --build-only` только собирает образы. Флаг `--skip-build` разворачивает уже доступные кластеру образы. Флаг `--secrets-only` создаёт namespace и недостающие Secret. Выберите один флаг или запустите без флагов.

Не используйте рекурсивный apply всего каталога. Для миграций нужен ConfigMap с SQL, Job используют generateName, а проверка заказа запускается отдельно и создаёт тестовые данные.

## Компоненты и маршруты

| Компонент | Доступ через Traefik | Назначение |
|---|---|---|
| identity-service-frontend | `/` | Форма регистрации и входа. В сборке Vite API вызывается с того же адреса |
| identity-service | `/auth/*`, `/users/*`, `/healthz` | Пользователи, JWT, Redis и БД identity_service |
| order-service | `/orders`, `/orders/*` | Жизненный цикл заказа в orders |
| payment-mock | Только Kafka | Автоматическая имитация оплаты |
| logistic-gateway | `/logistics/*` | ПВЗ, сканирование и выдача в logistics |
| analytic-service | `/analytics/*` | Статистика ClickHouse с проверкой JWT |
| order-analytic-service | `/order-analytics/*` | Отчёты PostgreSQL с JWT и заголовком X-Analytics-Key |

Внутренние gRPC-порты Identity 9080, Order 9083 и Logistics 9084 доступны через ClusterIP. Traefik использует файловую конфигурацию из ConfigMap. Единственный внешний Service — `traefik` на порту 80. Для локального кластера с EXTERNAL-IP pending используется port-forward. В стенде HTTP, однорепличные БД и один брокер. Перед публикацией наружу понадобятся TLS, ограничение доступа и резервное копирование.

## Секреты и перенос данных

| Kubernetes Secret | Обязательные ключи |
|---|---|
| postgres-admin | PGPASSWORD для postgres и Job подготовки БД |
| identity-service-secrets | POSTGRES_PASSWORD, JWT_SECRET, JWT_REFRESH_SECRET |
| order-service-secrets | PGPASSWORD |
| logistic-gateway-secrets | PGPASSWORD, SCANNER_KEYS |
| logistics-internal | LOGISTICS_INTERNAL_KEY |
| analytic-service-secrets | CLICKHOUSE_USERNAME, CLICKHOUSE_PASSWORD |
| order-analytics-reader | PGPASSWORD, ORDER_ANALYTICS_KEY |
| order-analytics-refresh | PGPASSWORD |

Можно заранее создать Secret с такими именами, чтобы использовать собственные значения. Для паролей ролей отчётов нужно не менее 24 символов, для ключа отчётов — не менее 32. SCANNER_KEYS — JSON-словарь из секретного ключа в UUID места. По умолчанию создаются три ключа для склада и двух ПВЗ из схемы Logistics. Не сохраняйте реальные значения в Git.

**При переносе старого стенда** сделайте резервную копию. Существующий postgres-pvc должен использовать PostgreSQL 17 и администратора postgres. Если Secret postgres-admin ещё нет, укажите действующий пароль через переменную окружения `K8S_POSTGRES_PASSWORD` для первого запуска или создайте этот Secret заранее. Генерация нового пароля не меняет пароль в существующем томе. Для сохранения JWT и сканеров перенесите старые значения в указанные Secret. Если в старых Secret Order или Logistics был только DATABASE_URL, добавьте PGPASSWORD для новых локальных ролей. Внешние базы orders и logistics не копируются автоматически. Проверьте совместимость схем и владельцев перед импортом. Старые ресурсы уже работающего кластера скрипт не удаляет.

PostgreSQL один, базы `identity_service`, `orders`, `logistics` отдельные. Роли `identity_app`, `orders_app` и `logistics_app` получают права создавать таблицы в своей схеме. Аналитическое API использует роль чтения, CronJob — отдельную роль обновления. Административный пароль не передаётся приложениям. При редактировании Secret учитывайте, что переменные окружения меняются после перезапуска Pod. Пароли прикладных ролей PostgreSQL синхронизируются при запуске Job подготовки БД.

## Проверка заказа от оформления до выдачи

[Payment Mock](../payment-mock/README.md) читает `order.created` из `orders.events` и отправляет результат в `payments.events`. По умолчанию успешны около 90% заказов. При отказе заказ остаётся CREATED. Для воспроизводимой демонстрации установите 100% и дождитесь завершения rollout. Команды для PowerShell

```powershell
kubectl -n friend-net set env deployment/payment-mock PAYMENT_SUCCESS_PERCENT=100
kubectl -n friend-net rollout status deployment/payment-mock
$job = kubectl -n friend-net create -f k8s/jobs/smoke.yaml -o name
kubectl -n friend-net wait --for=condition=complete $job --timeout=250s
kubectl -n friend-net logs $job
kubectl -n friend-net set env deployment/payment-mock PAYMENT_SUCCESS_PERCENT-
```

[Проверочный Job](jobs/smoke.yaml) создаёт пользователя и заказ в тестовом стенде. Проверяет загрузку фронтенда, регистрацию, вход, сохранение ПВЗ, автоматическую оплату, создание отправления, четыре сканирования, код выдачи, переход в COMPLETED и доступ к обоим отчётным API. Ожидается строка `COMPLETED, PostgreSQL and ClickHouse reports available`. Для постоянного изменения процента правьте [ConfigMap](payment-mock/worker.yaml) и перезапустите Deployment. Значение 0 удобно для проверки отказа и ручной отмены. Новый consumer group читает доступную историю заказов с начала, используйте выделенный тестовый брокер.

## Диагностика

```sh
kubectl -n friend-net get pods,svc,pvc,jobs,cronjobs
kubectl -n friend-net get events --sort-by=.metadata.creationTimestamp
kubectl -n friend-net logs deployment/payment-mock
kubectl -n friend-net logs deployment/order-service
kubectl -n friend-net logs deployment/logistic-gateway
kubectl -n friend-net logs deployment/order-analytic-service
kubectl -n friend-net logs deployment/traefik
```

Если миграция завершилась ошибкой, смотрите `kubectl -n friend-net logs job/<имя>`. После устранения причины повторите `node k8s/deploy.mjs --skip-build`. Если изменялся код сервисов, пересоберите образы обычным запуском.
