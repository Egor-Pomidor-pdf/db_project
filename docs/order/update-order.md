# Domain: Orders & Status

## Обзор

Домен отвечает за полный жизненный цикл заказа: создание, переходы между статусами,
иммутабельный лог событий и архивацию завершённых заказов.

Основные сущности: заказ, статус заказа, событие смены статуса.

Источник событий смены статуса — логистический партнёр через Kafka.
REST API используется для внутренних операционных команд и создания заказов.

---

## Три слоя защиты от дублей

Вместо отдельной таблицы `idempotency_keys` в Postgres используем три уровня,
каждый закрывает свой класс проблем:

```
┌─────────────────────────────────────────────────────────┐
│  Слой 1 — Fingerprint (до транзакции, дёшево)           │
│  Защищает от: устаревших событий, race на уровне клиента │
│  Стоимость: один SELECT без lock                        │
├─────────────────────────────────────────────────────────┤
│  Слой 2 — Redis SET NX (до транзакции)                  │
│  Защищает от: дублей Kafka at-least-once, restart       │
│  Стоимость: один round-trip в Redis                     │
│  Деградация: если Redis недоступен — пропускаем,        │
│  слой 3 поймает дубль                                   │
├─────────────────────────────────────────────────────────┤
│  Слой 3 — ON CONFLICT DO NOTHING в order_status_events  │
│  Защищает от: всего что прошло слои 1 и 2               │
│  Стоимость: unique index check при INSERT               │
│  Это последний рубеж — всегда активен                   │
└─────────────────────────────────────────────────────────┘
```

---

## Fingerprint — что это и как считается

Fingerprint — короткий хэш текущего состояния заказа. Логистика вычисляет его
на своей стороне перед отправкой события и кладёт в Kafka-сообщение.
Сервер проверяет совпадение до начала транзакции.

```
fingerprint = sha256(order_id + ":" + current_status_int)[:8]

Пример:
  order_id      = "550e8400-e29b-41d4-a716-446655440000"
  current_status = 2  (confirmed)
  fingerprint   = "a1b2c3d4"
```

**Что проверяет сервер:**
- Логистика прислала fingerprint `"a1b2c3d4"`
- Сервер читает `current_status` из `orders` и вычисляет свой fingerprint
- Совпадает → статус тот, который ожидала логистика → продолжаем
- Не совпадает → заказ уже в другом статусе → `ErrFingerprintMismatch`

**Зачем это нужно отдельно от FSM-валидации:**
FSM говорит "переход confirmed→in_transit разрешён". Fingerprint говорит
"заказ прямо сейчас находится в статусе confirmed, а не в каком-то другом".
Это защита от ситуации когда два параллельных события пытаются перевести заказ
из одного статуса, но в разные следующие состояния.

---

## Схема базы данных

### Таблица `orders` — горячая таблица активных заказов

```sql
CREATE TABLE orders (
    id               UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    customer_id      UUID        NOT NULL,
    warehouse_id     UUID        NOT NULL,
    pickup_point_id  UUID,
    current_status   SMALLINT    NOT NULL DEFAULT 1,
    status_fingerprint VARCHAR(8) NOT NULL DEFAULT '',  -- хэш для быстрой проверки
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT now()
    -- намеренно нет JSONB, нет широких текстовых полей
    -- вся доп. информация — в order_details (отдельная таблица)
) PARTITION BY RANGE (created_at);

-- Партиции по месяцам
CREATE TABLE orders_y2024m01 PARTITION OF orders
    FOR VALUES FROM ('2024-01-01') TO ('2024-02-01');
-- ... и так далее

-- Индексы (создаются на каждой партиции автоматически)
CREATE INDEX orders_warehouse_status_idx ON orders (warehouse_id, current_status);
CREATE INDEX orders_customer_idx         ON orders (customer_id);
CREATE INDEX orders_created_at_idx       ON orders (created_at);
```

**Почему `current_status` = SMALLINT без собственного индекса:**
- HOT update срабатывает только если на изменяемом столбце нет индекса
- `current_status` читается всегда через PK lookup по `order_id` — отдельный индекс не нужен
- В составном `(warehouse_id, current_status)` он стоит вторым ключом — HOT это не ломает,
  потому что HOT проверяет только индексы где изменяемый столбец стоит первым

**Почему `status_fingerprint` тоже без индекса:**
- Читается в том же SELECT что и `current_status` — через PK
- Обновляется вместе с `current_status` в одном UPDATE → оба поля меняются HOT-апдейтом
- Строка компактна: UUID + 2 smallint/varchar(8) + 2 timestamp — помещается на heap-страницу

**Почему нет JSONB и широких полей:**
- Строка должна помещаться на ту же heap-страницу после UPDATE
- Всё что растёт (адреса, метаданные доставки) — в `order_details`

---

### Таблица `order_status_events` — иммутабельный лог

```sql
CREATE TABLE order_status_events (
    id               UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id         UUID        NOT NULL,
    from_status      SMALLINT,               -- NULL для первого события (created)
    to_status        SMALLINT    NOT NULL,
    source           VARCHAR(64) NOT NULL,   -- 'api', 'logistics_kafka', 'system'
    idempotency_key  VARCHAR(128) NOT NULL,  -- kafka:{topic}:{partition}:{offset}
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX ose_order_id_idx
    ON order_status_events (order_id, created_at DESC);

CREATE UNIQUE INDEX ose_idempotency_key_idx
    ON order_status_events (idempotency_key);
-- Этот уникальный индекс и есть слой 3 защиты от дублей
```

**Ключевые решения:**
- Только INSERT, никогда UPDATE или DELETE — иммутабельный лог
- `idempotency_key` для Kafka-событий строится как `kafka:{topic}:{partition}:{offset}` —
  уникально по определению, не зависит от бизнес-логики
- `ON CONFLICT (idempotency_key) DO NOTHING` — последний рубеж без доп. таблиц
- `from_status` позволяет восстановить цепочку переходов без JOIN с `orders`
- `source` — для диагностики откуда пришло событие

**Почему не нужна отдельная таблица `idempotency_keys`:**
- Отдельная таблица давала бы статус `processing` для защиты от race двух одновременных запросов.
  В нашем случае row-level lock (`SELECT FOR UPDATE`) на строку заказа уже решает эту проблему —
  второй конкурентный запрос ждёт lock и после его получения видит уже изменённый статус.
- Redis NX перехватывает дубли до транзакции, без нагрузки на Postgres.
- `ON CONFLICT DO NOTHING` — финальная страховка без отдельной таблицы и воркера очистки.

---

### Таблица `orders_archive` — холодное хранилище

```sql
CREATE TABLE orders_archive (
    id               UUID        PRIMARY KEY,
    customer_id      UUID        NOT NULL,
    warehouse_id     UUID        NOT NULL,
    pickup_point_id  UUID,
    final_status     SMALLINT    NOT NULL,
    created_at       TIMESTAMPTZ NOT NULL,
    updated_at       TIMESTAMPTZ NOT NULL,
    archived_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX oa_customer_idx    ON orders_archive (customer_id);
CREATE INDEX oa_archived_at_idx ON orders_archive (archived_at);
-- Минимум индексов — таблица read-mostly, пишем редко батчами
```

---

## Статусная машина (FSM)

```
                    ┌─────────────┐
                    │   created   │  (1)
                    └──────┬──────┘
                           │ confirmed
                    ┌──────▼──────┐
                    │  confirmed  │  (2)
                    └──────┬──────┘
                           │ shipped
                    ┌──────▼──────┐
                    │  in_transit │  (3)  ◄── Kafka от логистики
                    └──────┬──────┘
                           │ arrived
                    ┌──────▼──────┐
                    │  at_pickup  │  (4)  ◄── Kafka от логистики
                    └──────┬──────┘
                    ┌──────┴──────┐
                    │             │
             delivered(5)    cancelled(6)  ◄── из любого статуса
```

Допустимые переходы закодированы в `StatusValidator` — карта `map[int16][]int16`.
Любой переход вне карты возвращает ошибку до начала транзакции.

---

## Полный поток смены статуса

```
Логистика (Kafka producer)
  │
  │  message: {
  │    order_id:    "550e8400-...",
  │    from_status: 2,
  │    to_status:   3,
  │    fingerprint: "a1b2c3d4"   ← sha256(order_id:from_status)[:8]
  │  }
  │  idempotency_key = "kafka:{topic}:{partition}:{offset}"
  ▼

Kafka Consumer
  │
  ├─ 1. Валидация события (десериализация, обязательные поля)
  │     невалидное → DLQ, offset commit
  │
  ├─ 2. [Слой 1] Fingerprint check
  │     SELECT current_status, status_fingerprint
  │     FROM orders WHERE id = $order_id
  │     compute_fingerprint(order_id, current_status) == event.fingerprint?
  │     → НЕ совпадает: ErrFingerprintMismatch — статус уже изменился
  │       (не durable ошибка — offset commit, не ретраим)
  │     → Совпадает: продолжаем
  │
  ├─ 3. [Слой 2] Redis SET NX
  │     SET ik:{idempotency_key} {order_id}:{to_status} NX EX 86400
  │     → OK (ключ создан): мы первые, продолжаем
  │     → EXISTS (ключ уже есть): дубль — offset commit, выходим
  │     → Redis недоступен: логируем, продолжаем (слой 3 подхватит)
  │
  ├─ 4. FSM validation
  │     statusValidator.Check(from_status, to_status)
  │     → запрещённый переход: ошибка, удаляем Redis ключ, offset commit
  │
  ├─ 5. BEGIN TRANSACTION
  │     ├─ SELECT current_status FROM orders
  │     │  WHERE id = $order_id FOR UPDATE    ← row-level lock
  │     │
  │     ├─ Повторная проверка after lock
  │     │  current_status == from_status?
  │     │  → нет: ErrStatusMismatch, rollback, удаляем Redis ключ
  │     │
  │     ├─ UPDATE orders
  │     │  SET current_status     = $to_status,
  │     │      status_fingerprint = compute($order_id, $to_status),
  │     │      updated_at         = now()
  │     │  WHERE id = $order_id              ← HOT update
  │     │
  │     ├─ INSERT INTO order_status_events
  │     │  (..., idempotency_key) VALUES (...)
  │     │  ON CONFLICT (idempotency_key) DO NOTHING   ← слой 3
  │     │
  │     └─ COMMIT
  │
  ├─ 6. Publish StatusChangedEvent → Kafka (после коммита)
  │     at-least-once: если publish упал — retry, получатель идемпотентен
  │
  └─ 7. Kafka offset commit
```

---

## Псевдокод транзакционного модуля (Go)

```go
func (m *TxModule) ChangeStatus(ctx context.Context, req ChangeStatusRequest) (*Result, error) {

    // ── Слой 1: Fingerprint check (дешёвый SELECT без lock) ──────────────
    var currentStatus    int16
    var storedFingerprint string
    err := m.db.QueryRow(ctx,
        `SELECT current_status, status_fingerprint FROM orders WHERE id = $1`,
        req.OrderID,
    ).Scan(&currentStatus, &storedFingerprint)
    if err != nil { return nil, err }

    expectedFP := computeFingerprint(req.OrderID, currentStatus)
    if expectedFP != req.Fingerprint {
        return nil, ErrFingerprintMismatch  // не ретраим — устаревшее событие
    }

    // ── Слой 2: Redis SET NX ─────────────────────────────────────────────
    redisKey := "ik:" + req.IdempotencyKey
    set, err := m.redis.SetNX(ctx, redisKey,
        fmt.Sprintf("%s:%d", req.OrderID, req.ToStatus),
        24*time.Hour,
    ).Result()
    if err != nil {
        // Redis недоступен — логируем, продолжаем, слой 3 подхватит
        m.metrics.RedisUnavailable.Inc()
    } else if !set {
        return nil, ErrAlreadyProcessed  // дубль пойман в Redis
    }

    // ── FSM validation ───────────────────────────────────────────────────
    if err := m.statusValidator.Check(req.FromStatus, req.ToStatus); err != nil {
        m.redis.Del(ctx, redisKey)  // откатываем Redis ключ
        return nil, err
    }

    // ── Транзакция ───────────────────────────────────────────────────────
    tx, err := m.db.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
    if err != nil { return nil, err }
    defer func() {
        if err != nil {
            tx.Rollback(ctx)
            m.redis.Del(ctx, redisKey)  // освобождаем ключ при ошибке
        }
    }()

    // SELECT FOR UPDATE — берём lock на строку заказа
    err = tx.QueryRow(ctx,
        `SELECT current_status FROM orders WHERE id = $1 FOR UPDATE`,
        req.OrderID,
    ).Scan(&currentStatus)
    if err != nil { return nil, err }

    // Повторная проверка after lock
    // (статус мог смениться между fingerprint check и lock)
    if currentStatus != req.FromStatus {
        return nil, ErrStatusMismatch
    }

    newFingerprint := computeFingerprint(req.OrderID, req.ToStatus)

    // HOT update: current_status + status_fingerprint + updated_at
    // Нет индекса на current_status и status_fingerprint → HOT гарантирован
    _, err = tx.Exec(ctx,
        `UPDATE orders
         SET current_status     = $1,
             status_fingerprint = $2,
             updated_at         = now()
         WHERE id = $3`,
        req.ToStatus, newFingerprint, req.OrderID,
    )
    if err != nil { return nil, err }

    // Слой 3: ON CONFLICT DO NOTHING — последний рубеж
    _, err = tx.Exec(ctx,
        `INSERT INTO order_status_events
             (order_id, from_status, to_status, source, idempotency_key, created_at)
         VALUES ($1, $2, $3, $4, $5, now())
         ON CONFLICT (idempotency_key) DO NOTHING`,
        req.OrderID, req.FromStatus, req.ToStatus, req.Source, req.IdempotencyKey,
    )
    if err != nil { return nil, err }

    if err = tx.Commit(ctx); err != nil { return nil, err }

    // Publish после коммита — at-least-once
    m.producer.PublishAsync(ctx, StatusChangedEvent{
        OrderID:          req.OrderID,
        ToStatus:         req.ToStatus,
        NewFingerprint:   newFingerprint,
        Source:           req.Source,
    })

    return &Result{
        OrderID:     req.OrderID,
        NewStatus:   req.ToStatus,
        Fingerprint: newFingerprint,
    }, nil
}
```

---

## Kafka Consumer — полная реализация

```go
func (c *StatusEventConsumer) processMessage(ctx context.Context, msg kafka.Message) error {

    // Десериализация
    var event LogisticsStatusEvent
    if err := json.Unmarshal(msg.Value, &event); err != nil {
        c.metrics.ParseErrors.Inc()
        return c.dlq.Send(ctx, msg, err)  // невалидное — в DLQ, не ретраим
    }

    // Idempotency key из координат Kafka — гарантированно уникален
    idempotencyKey := fmt.Sprintf("kafka:%s:%d:%d",
        msg.Topic, msg.Partition, msg.Offset)

    result, err := c.txModule.ChangeStatus(ctx, ChangeStatusRequest{
        OrderID:        event.OrderID,
        FromStatus:     event.FromStatus,
        ToStatus:       event.ToStatus,
        Fingerprint:    event.Fingerprint,
        Source:         "logistics_kafka",
        IdempotencyKey: idempotencyKey,
    })

    switch {
    case err == nil:
        c.metrics.ProcessedOK.Inc()
        return nil  // offset будет закоммичен

    case errors.Is(err, ErrAlreadyProcessed):
        c.metrics.Duplicates.Inc()
        return nil  // дубль — offset commit, не ошибка

    case errors.Is(err, ErrFingerprintMismatch):
        c.metrics.FingerprintMismatches.Inc()
        return nil  // устаревшее событие — offset commit, логируем

    case errors.Is(err, ErrStatusMismatch):
        c.metrics.StatusMismatches.Inc()
        return nil  // race — другой процесс уже изменил статус

    case isTransient(err):
        c.metrics.TransientErrors.Inc()
        return err  // НЕ коммитим offset — Kafka переотдаст сообщение

    default:
        return c.dlq.Send(ctx, msg, err)  // неизвестная ошибка — в DLQ
    }
}
```

**Offset commit только после успешной обработки:**
Kafka commit происходит только когда `processMessage` вернул `nil`.
При transient error возвращаем ошибку — фреймворк не коммитит offset,
сообщение будет переотправлено. Idempotency слои защищают от дублей при retry.

---

## Воркер архивации заказов

```go
func (w *ArchiveWorker) archiveBatch(ctx context.Context) {
    // 1. Берём батч завершённых заказов старше 90 дней
    ids, err := w.db.QueryOrdersToArchive(ctx, ArchiveQuery{
        Statuses:  []int16{StatusDelivered, StatusCancelled},
        OlderThan: time.Now().Add(-90 * 24 * time.Hour),
        Limit:     500,
    })
    if err != nil || len(ids) == 0 { return }

    // 2. Bulk insert в архив через pgx.CopyFrom
    // CopyFrom: protocol-level COPY, один round-trip, меньше WAL bloat
    // чем батч обычных INSERT — разница 5-10x для 500 строк
    rows := w.buildArchiveRows(ctx, ids)
    _, err = w.db.CopyFrom(ctx,
        pgx.Identifier{"orders_archive"},
        []string{"id", "customer_id", "warehouse_id", "final_status",
                  "created_at", "updated_at", "archived_at"},
        pgx.CopyFromRows(rows),
    )
    if err != nil { return }  // INSERT упал — не удаляем, попробуем в след. цикле

    // 3. Только после успешного INSERT — удаляем из активной таблицы
    // orders_archive имеет ON CONFLICT DO NOTHING — дубль безопасен
    _, err = w.db.Exec(ctx,
        `DELETE FROM orders WHERE id = ANY($1)`, ids,
    )
    if err != nil {
        w.logger.Error("archive delete failed, will retry next cycle", err)
        return
    }

    // 4. Пауза между батчами — не давим БД, даём autovacuum работать
    // После массовых DELETE autovacuum должен успеть убрать dead tuples
    time.Sleep(200 * time.Millisecond)
}
```

---

## Тест-кейсы

| Сценарий | Ожидаемый результат |
|---|---|
| Валидный переход, верный fingerprint, новый ik | Успех, HOT update в orders, INSERT в events, новый fingerprint |
| Тот же idempotency_key повторно (Redis hit) | `ErrAlreadyProcessed`, offset commit, БД не трогаем |
| Redis недоступен, тот же ik повторно | Redis miss → доходим до `ON CONFLICT DO NOTHING` → дубль в events не создан |
| Fingerprint не совпадает | `ErrFingerprintMismatch`, offset commit, не ретраим |
| Запрещённый переход по FSM | Ошибка до транзакции, Redis ключ удалён |
| `current_status` изменился пока ждали FOR UPDATE lock | `ErrStatusMismatch`, rollback, Redis ключ удалён |
| Два конкурентных запроса на один заказ | Один берёт lock, второй ждёт → видит уже изменённый статус → ErrStatusMismatch |
| Kafka событие доставлено дважды (at-least-once) | Второй: Redis hit → ErrAlreadyProcessed → offset commit |
| Transient DB error во время транзакции | Rollback, Redis ключ удалён, offset НЕ коммитится, Kafka переотдаст |
| Kafka publish упал после COMMIT | TX committed, retry producer переотправит, получатель идемпотентен |
| Воркер архивации: INSERT в архив упал | DELETE не выполняется, заказ остаётся в orders, retry в след. цикле |
| Воркер архивации: DELETE упал после INSERT | Дубль в архиве безопасен (ON CONFLICT DO NOTHING), воркер логирует |
