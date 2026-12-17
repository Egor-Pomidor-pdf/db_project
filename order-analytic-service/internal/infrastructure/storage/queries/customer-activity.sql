SELECT user_id, count(*) AS orders_count,
       count(*) FILTER (WHERE status = 'COMPLETED') AS completed,
       coalesce(sum(total_amount) FILTER (WHERE status = 'COMPLETED'), 0) AS spent_kopecks,
       max(created_at) AS last_order_at
FROM analytics.order_facts
WHERE created_at >= $1 AND created_at < $2
GROUP BY user_id
