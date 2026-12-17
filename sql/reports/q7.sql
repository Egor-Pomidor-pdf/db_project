WITH rates AS (
 SELECT month,capacity,booked,visits,round(100.0*visits/nullif(booked,0),2) AS rate
 FROM mv_location_attendance_monthly WHERE location_id=:location
), changes AS (
 SELECT *, CASE WHEN lag(month) OVER w=month-interval '1 month'
 THEN rate-lag(rate) OVER w END AS change_pp FROM rates WINDOW w AS (ORDER BY month)
)
SELECT changes.*,refreshed_at FROM changes CROSS JOIN report_refresh
WHERE month>=:start AND month<:finish ORDER BY month
