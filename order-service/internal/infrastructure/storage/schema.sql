CREATE TABLE IF NOT EXISTS order_statuses (
 id INT PRIMARY KEY, code TEXT UNIQUE NOT NULL, description TEXT NOT NULL
);
INSERT INTO order_statuses VALUES
 (1,'CREATED','Создан'),(2,'PAID','Оплачен'),(3,'IN_DELIVERY','В доставке'),
 (4,'COMPLETED','Завершён'),(5,'CANCELLED','Отменён'),(6,'PROCESSING','Сборка'),(7,'PACKED','Упакован'),(8,'READY_FOR_PICKUP','Готов к выдаче') ON CONFLICT DO NOTHING;
CREATE TABLE IF NOT EXISTS orders (
 id UUID PRIMARY KEY, user_id UUID NOT NULL, pickup_point_id UUID NOT NULL,
 warehouse_id UUID NOT NULL, shipment_id UUID UNIQUE, shipment_version BIGINT NOT NULL DEFAULT 0,
 status_version BIGINT NOT NULL DEFAULT 1, updated_at TIMESTAMPTZ NOT NULL DEFAULT now(), completed_at TIMESTAMPTZ,
 status_id INT NOT NULL REFERENCES order_statuses, total_amount NUMERIC(19,0) NOT NULL CHECK(total_amount>=0),
 created_at TIMESTAMPTZ NOT NULL
);
CREATE TABLE IF NOT EXISTS order_items (
 id UUID PRIMARY KEY, order_id UUID NOT NULL REFERENCES orders,
 variant_id BIGINT NOT NULL, article UUID NOT NULL, quantity INT NOT NULL CHECK(quantity>0),
 price NUMERIC(19,0) NOT NULL CHECK(price>=0), position INT NOT NULL,
 UNIQUE(order_id,position), UNIQUE(order_id,variant_id)
);
CREATE INDEX IF NOT EXISTS customer_orders ON orders(user_id,created_at DESC);
CREATE TABLE IF NOT EXISTS order_status_events (
 id BIGSERIAL PRIMARY KEY, order_id UUID NOT NULL REFERENCES orders,
 from_status_id INT REFERENCES order_statuses, to_status_id INT NOT NULL REFERENCES order_statuses,
 source TEXT NOT NULL, event_id UUID UNIQUE NOT NULL, status_version BIGINT NOT NULL,
 occurred_at TIMESTAMPTZ NOT NULL, created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 UNIQUE(order_id,status_version)
);
-- Also buffers gaps until all prior shipment versions arrive.
CREATE TABLE IF NOT EXISTS shipment_inbox (
 order_id UUID REFERENCES orders, version BIGINT NOT NULL, event_id UUID NOT NULL UNIQUE,
 payload JSONB NOT NULL, PRIMARY KEY(order_id,version)
);
CREATE TABLE IF NOT EXISTS outbox (
 id BIGSERIAL PRIMARY KEY, aggregate_id UUID NOT NULL REFERENCES orders,
 partition_key UUID NOT NULL, event_type TEXT NOT NULL, payload JSONB NOT NULL, created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 published_at TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS outbox_pending ON outbox(id) WHERE published_at IS NULL;
CREATE TABLE IF NOT EXISTS processed_messages (
 consumer_group TEXT NOT NULL, topic TEXT NOT NULL, partition_id INT NOT NULL,
 message_offset BIGINT NOT NULL, PRIMARY KEY(consumer_group,topic,partition_id,message_offset)
);
