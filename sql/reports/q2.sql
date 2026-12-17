SELECT d::date AS missing_date FROM generate_series(CAST(:start AS date),
 CAST(:finish AS date)-1,interval '1 day') d
WHERE NOT EXISTS(SELECT FROM workdays w WHERE w.location_id=:location AND w.work_date=d::date)
ORDER BY d
