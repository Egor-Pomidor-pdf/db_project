CREATE TABLE IF NOT EXISTS order_statuses (
 id INT PRIMARY KEY, code TEXT UNIQUE NOT NULL, description TEXT NOT NULL
);
INSERT INTO order_statuses VALUES
 (1,'CREATED','Создан'),(2,'PAID','Оплачен'),(3,'IN_DELIVERY','В доставке'),
 (4,'COMPLETED','Завершён'),(5,'CANCELLED','Отменён') ON CONFLICT DO NOTHING;
CREATE TABLE IF NOT EXISTS orders (
 id UUID PRIMARY KEY, user_id UUID NOT NULL, address_id UUID NOT NULL,
 status_id INT NOT NULL REFERENCES order_statuses, total_amount NUMERIC(19,0) NOT NULL CHECK(total_amount>=0),
 created_at TIMESTAMPTZ NOT NULL
);
CREATE TABLE IF NOT EXISTS order_items (
 id UUID PRIMARY KEY, order_id UUID NOT NULL REFERENCES orders,
 variant_id BIGINT NOT NULL, article UUID NOT NULL, quantity INT NOT NULL CHECK(quantity>0),
 price NUMERIC(19,0) NOT NULL CHECK(price>=0), position INT NOT NULL,
 UNIQUE(order_id,position), UNIQUE(order_id,variant_id)
);
CREATE TABLE IF NOT EXISTS order_status_history (
 id BIGSERIAL PRIMARY KEY, order_id UUID NOT NULL REFERENCES orders,
 status_id INT NOT NULL REFERENCES order_statuses, changed_at TIMESTAMPTZ NOT NULL
);
CREATE INDEX IF NOT EXISTS order_history_lookup ON order_status_history(order_id,changed_at,id);
CREATE TABLE IF NOT EXISTS outbox (
 id BIGSERIAL PRIMARY KEY, aggregate_id UUID NOT NULL REFERENCES orders,
 event_type TEXT NOT NULL, payload JSONB NOT NULL, created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 published_at TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS outbox_pending ON outbox(id) WHERE published_at IS NULL;
CREATE TABLE IF NOT EXISTS processed_messages (
 consumer_group TEXT NOT NULL, topic TEXT NOT NULL, partition_id INT NOT NULL,
 message_offset BIGINT NOT NULL, PRIMARY KEY(consumer_group,topic,partition_id,message_offset)
);
