SELECT id,name,date_start,available FROM v_event_occupancy
WHERE location_id=:location AND registration_open AND date_start>now()
 AND date_start>=:start AND date_start<:finish AND available>0
ORDER BY date_start,id
