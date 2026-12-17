WITH cohort AS (
    SELECT (created_at AT TIME ZONE 'UTC')::date AS day, id
    FROM analytics.order_facts WHERE created_at >= $1 AND created_at < $2
), counts AS (
    SELECT c.day, count(*) AS created, count(p.order_id) AS paid
    FROM cohort c LEFT JOIN analytics.payments p ON p.order_id = c.id
    GROUP BY c.day
)
SELECT day, created, paid, round(100.0 * paid / created, 2) AS conversion_pct
FROM counts
