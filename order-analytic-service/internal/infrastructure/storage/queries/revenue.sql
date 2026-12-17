SELECT (completed_at AT TIME ZONE 'UTC')::date AS day, count(*) AS orders_count,
       sum(total_amount) AS revenue_kopecks, round(avg(total_amount), 2) AS avg_check_kopecks
FROM analytics.order_facts
WHERE status = 'COMPLETED' AND completed_at >= $1 AND completed_at < $2
GROUP BY 1
