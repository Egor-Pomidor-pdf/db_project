SELECT o.id, o.user_id, o.created_at, o.total_amount AS amount_kopecks
FROM analytics.order_facts o
WHERE o.status = 'CREATED' AND o.created_at >= $1 AND o.created_at < $2
  AND NOT EXISTS (SELECT FROM analytics.payments p WHERE p.order_id = o.id)
