WITH visits AS (
 SELECT r.resident_id,p.checked_in_at FROM event_registrations r JOIN events e ON e.id=r.event_id
 JOIN event_passes p ON p.registration_id=r.id WHERE e.location_id=:location AND p.checked_in_at IS NOT NULL
)
SELECT g.id,g.fio,max(v.checked_in_at) AS latest,count(*) AS visits
FROM residents g JOIN visits v ON g.id=v.resident_id
WHERE v.checked_in_at>=:start AND v.checked_in_at<:finish
 AND EXISTS(SELECT FROM visits prev WHERE prev.resident_id=g.id AND prev.checked_in_at<:start)
GROUP BY g.id ORDER BY latest DESC,g.id
