SELECT e.id AS event_id,e.name,g.id AS resident_id,g.fio
FROM events e JOIN event_registrations r ON r.event_id=e.id JOIN residents g ON g.id=r.resident_id
WHERE e.location_id=:location AND e.date_start>=:start AND e.date_start<:finish
 AND e.date_start<date_trunc('day',now(),'Europe/Moscow') AND e.cancelled_at IS NULL AND r.cancelled_at IS NULL
 AND NOT EXISTS(SELECT FROM event_passes p WHERE p.registration_id=r.id AND p.checked_in_at IS NOT NULL)
ORDER BY e.id,g.id
