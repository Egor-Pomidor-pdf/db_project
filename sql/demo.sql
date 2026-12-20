-- Показываем одну транзакцию в демобазе. Все команды нужны в одном соединении.
BEGIN;
SET LOCAL futura.actor = '-1';

-- 1. Одно место на завтрашнюю встречу. currval запоминает ID в этой сессии.
INSERT INTO events(name,description,location_id,capacity,registration_open,date_start)
VALUES ('Квиз','Проверка бронирования',-1,1,true,now()+interval '1 day')
RETURNING id, name, capacity;

-- 2. Одна функция создаёт регистрацию и пропуск.
SELECT register_resident(currval('events_id_seq')::int,-1,-1) AS pass_code;
SELECT r.id, r.resident_id, p.code, v.booked, v.available
FROM event_registrations r
JOIN event_passes p ON p.registration_id=r.id
JOIN v_event_occupancy v ON v.id=r.event_id
WHERE r.event_id=currval('events_id_seq');

-- 3. Второй гость. Перехватываем только ожидаемую ошибку о нехватке мест.
DO $$
BEGIN
    PERFORM register_resident(currval('events_id_seq')::int,-2,-1);
    RAISE EXCEPTION 'Unexpected second registration';
EXCEPTION WHEN SQLSTATE 'P1002' THEN
    RAISE NOTICE 'Ожидаемый конфликт %: %', SQLSTATE, SQLERRM;
END $$;

-- 4. Отмена закрывает событие и снимает единственную действующую запись.
SELECT cancel_event(currval('events_id_seq')::int) AS cancelled;
SELECT e.registration_open, e.cancelled_at, r.cancelled_at AS registration_cancelled
FROM events e JOIN event_registrations r ON r.event_id=e.id
WHERE e.id=currval('events_id_seq');

-- 5. INSERT и UPDATE уже видны в аудите внутри транзакции.
SELECT operation, actor_id, before_data->>'registration_open' AS was_open,
       after_data->>'registration_open' AS now_open
FROM audit_log WHERE entity='events' AND entity_id=currval('events_id_seq')
ORDER BY id;

ROLLBACK;
-- 6. Номер из последовательности остался в сессии, строки исчезли.
SELECT (SELECT count(*) FROM events WHERE id=currval('events_id_seq')) AS events_left,
       (SELECT count(*) FROM event_registrations WHERE event_id=currval('events_id_seq')) AS registrations_left,
       (SELECT count(*) FROM audit_log WHERE entity='events' AND entity_id=currval('events_id_seq')) AS audit_left;
