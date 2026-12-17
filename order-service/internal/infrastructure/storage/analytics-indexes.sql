-- Run outside a transaction so that imports and order creation can continue.
CREATE INDEX CONCURRENTLY IF NOT EXISTS orders_completed_reports
    ON public.orders (completed_at) INCLUDE (status_id, total_amount, id)
    WHERE completed_at IS NOT NULL;
CREATE INDEX CONCURRENTLY IF NOT EXISTS orders_created_reports
    ON public.orders (created_at) INCLUDE (status_id, pickup_point_id);
