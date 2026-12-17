SELECT pickup_point_id, count(*) AS orders_count,
       count(*) FILTER (WHERE status = 'CANCELLED') AS cancelled,
       round(100.0 * count(*) FILTER (WHERE status = 'CANCELLED') / count(*), 2) AS cancelled_pct
FROM analytics.order_facts
WHERE created_at >= $1 AND created_at < $2
GROUP BY pickup_point_id
