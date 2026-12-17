WITH counts AS (
 SELECT date_trunc('month',work_date)::date AS month,employer_id,count(*) AS shifts
 FROM workdays WHERE location_id=:location GROUP BY 1,2
), ranks AS (
 SELECT *,rank() OVER(PARTITION BY month ORDER BY shifts DESC) AS position,
 round(100.0*shifts/sum(shifts) OVER(PARTITION BY month),2) AS share,
 CASE WHEN lag(month) OVER w=month-interval '1 month' THEN shifts-lag(shifts) OVER w END AS delta
 FROM counts WINDOW w AS (PARTITION BY employer_id ORDER BY month)
)
SELECT ranks.*,e.fio FROM ranks JOIN employer e ON e.id=employer_id
WHERE month>=:start AND month<:finish ORDER BY month,position,employer_id
