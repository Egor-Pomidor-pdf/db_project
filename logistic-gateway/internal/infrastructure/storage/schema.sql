CREATE TABLE IF NOT EXISTS warehouses (
 id UUID PRIMARY KEY, name TEXT NOT NULL, city TEXT NOT NULL, address TEXT NOT NULL, is_active BOOLEAN NOT NULL DEFAULT true
);
CREATE TABLE IF NOT EXISTS pickup_points (
 id UUID PRIMARY KEY, city TEXT NOT NULL, address TEXT NOT NULL, work_hours TEXT NOT NULL, is_active BOOLEAN NOT NULL DEFAULT true
);
INSERT INTO warehouses(id,name,city,address) VALUES
 ('10000000-0000-4000-8000-000000000001','Склад 1','Москва','Складская, 1') ON CONFLICT DO NOTHING;
INSERT INTO pickup_points(id,city,address,work_hours) VALUES
 ('20000000-0000-4000-8000-000000000001','Москва','Тестовая, 1','09:00–21:00'),
 ('20000000-0000-4000-8000-000000000002','Москва','Тестовая, 2','10:00–22:00') ON CONFLICT DO NOTHING;

CREATE TABLE IF NOT EXISTS shipment_statuses (code TEXT PRIMARY KEY);
INSERT INTO shipment_statuses VALUES ('CREATED'),('PROCESSING'),('PACKED'),('IN_TRANSIT'),('READY_FOR_PICKUP'),('DELIVERED') ON CONFLICT DO NOTHING;
CREATE TABLE IF NOT EXISTS shipments (
 id UUID PRIMARY KEY, order_id UUID UNIQUE NOT NULL, user_id UUID NOT NULL,
 warehouse_id UUID NOT NULL REFERENCES warehouses, pickup_point_id UUID NOT NULL REFERENCES pickup_points,
 barcode TEXT UNIQUE NOT NULL, status TEXT NOT NULL REFERENCES shipment_statuses, version BIGINT NOT NULL,
 created_at TIMESTAMPTZ NOT NULL DEFAULT now(),updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 delivered_at TIMESTAMPTZ,order_synced_at TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS unconfirmed_handovers ON shipments(delivered_at)
 WHERE delivered_at IS NOT NULL AND order_synced_at IS NULL;
CREATE TABLE IF NOT EXISTS shipment_items (
 shipment_id UUID NOT NULL REFERENCES shipments, order_item_id UUID NOT NULL, article UUID NOT NULL,
 variant_id BIGINT NOT NULL,quantity BIGINT NOT NULL CHECK(quantity>0),PRIMARY KEY(shipment_id,order_item_id)
);
CREATE TABLE IF NOT EXISTS shipment_tracking (
 id UUID PRIMARY KEY,shipment_id UUID NOT NULL REFERENCES shipments,from_status TEXT REFERENCES shipment_statuses,
 to_status TEXT NOT NULL REFERENCES shipment_statuses,operation TEXT NOT NULL,location_id UUID NOT NULL,
 scan_id UUID UNIQUE,version BIGINT NOT NULL,occurred_at TIMESTAMPTZ NOT NULL, UNIQUE(shipment_id,version)
);
CREATE TABLE IF NOT EXISTS pickup_codes (
 shipment_id UUID PRIMARY KEY REFERENCES shipments, digest BYTEA NOT NULL, expires_at TIMESTAMPTZ NOT NULL,
 attempts INT NOT NULL DEFAULT 0,issued_at TIMESTAMPTZ NOT NULL DEFAULT now(), used_at TIMESTAMPTZ
);
CREATE TABLE IF NOT EXISTS processed_messages (
 event_id UUID PRIMARY KEY, order_id UUID UNIQUE NOT NULL, payload JSONB NOT NULL
);
CREATE TABLE IF NOT EXISTS outbox (
 id BIGSERIAL PRIMARY KEY,aggregate_id UUID NOT NULL REFERENCES shipments,partition_key UUID NOT NULL,
 event_type TEXT NOT NULL,payload JSONB NOT NULL,created_at TIMESTAMPTZ NOT NULL DEFAULT now(),published_at TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS outbox_pending ON outbox(id) WHERE published_at IS NULL;
