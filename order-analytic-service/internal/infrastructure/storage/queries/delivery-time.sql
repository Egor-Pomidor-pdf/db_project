WITH deliveries AS (
    SELECT o.pickup_point_id, extract(epoch FROM o.completed_at - p.paid_at) AS seconds
    FROM analytics.order_facts o LEFT JOIN analytics.payments p ON p.order_id = o.id
    WHERE o.status = 'COMPLETED' AND o.completed_at >= $1 AND o.completed_at < $2
), valid AS (
    SELECT pickup_point_id, CASE WHEN seconds >= 0 THEN seconds END AS duration
    FROM deliveries
)
SELECT pickup_point_id, count(duration) AS delivered, count(*) - count(duration) AS invalid_intervals,
       round(avg(duration), 2) AS avg_seconds,
       percentile_disc(0.5) WITHIN GROUP (ORDER BY duration) AS median_seconds,
       percentile_disc(0.95) WITHIN GROUP (ORDER BY duration) AS p95_seconds
FROM valid GROUP BY pickup_point_id
