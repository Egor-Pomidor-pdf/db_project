SELECT l.article, l.variant_id, sum(l.quantity) AS units,
       count(DISTINCT o.id) AS orders_count, sum(l.amount) AS revenue_kopecks
FROM analytics.order_facts o JOIN analytics.order_lines l ON l.order_id = o.id
WHERE o.status = 'COMPLETED' AND o.completed_at >= $1 AND o.completed_at < $2
GROUP BY l.article, l.variant_id
HAVING sum(l.quantity) >= $5
