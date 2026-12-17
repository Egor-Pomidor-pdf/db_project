WITH calendar AS (
    SELECT $1::date + i AS day
    FROM generate_series(-1, $2::date - $1::date - 1) AS i
), daily AS (
    SELECT c.day, coalesce(s.revenue_kopecks, 0) AS revenue_kopecks
    FROM calendar c LEFT JOIN analytics.daily_sales s USING (day)
), changes AS (
    SELECT day, revenue_kopecks, lag(revenue_kopecks) OVER (ORDER BY day) AS previous_kopecks
    FROM daily
)
SELECT day, revenue_kopecks, previous_kopecks,
       round(100 * (revenue_kopecks - previous_kopecks) / nullif(previous_kopecks, 0), 2) AS growth_pct,
       sum(revenue_kopecks) OVER (ORDER BY day) AS cumulative_kopecks, r.refreshed_at
FROM changes CROSS JOIN analytics.refresh_state r
WHERE day >= $1::date
