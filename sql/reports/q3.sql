SELECT e.id,e.fio,count(*) AS shifts FROM employer e JOIN workdays w ON w.employer_id=e.id
WHERE w.location_id=:location AND w.work_date>=:start AND w.work_date<:finish
GROUP BY e.id HAVING count(*)>:threshold ORDER BY shifts DESC,e.id
