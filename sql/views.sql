CREATE VIEW v_shift_details AS
 SELECT w.*,e.fio,e.work_type,l.name AS location_name
 FROM workdays w JOIN employer e ON e.id=w.employer_id JOIN location l ON l.id=w.location_id;

CREATE VIEW v_event_occupancy AS
 SELECT e.id,e.name,e.location_id,e.date_start,e.capacity,e.registration_open,e.cancelled_at,
 count(r.id) AS booked,e.capacity-count(r.id) AS available,count(p.checked_in_at) AS visits
 FROM events e LEFT JOIN event_registrations r ON e.id=r.event_id AND r.cancelled_at IS NULL
 LEFT JOIN event_passes p ON p.registration_id=r.id
 WHERE e.capacity IS NOT NULL GROUP BY e.id;

CREATE MATERIALIZED VIEW mv_location_attendance_monthly AS
 SELECT location_id,date_trunc('month',date_start AT TIME ZONE 'Europe/Moscow')::date AS month,
 sum(capacity) AS capacity,sum(booked) AS booked,sum(visits) AS visits
 FROM v_event_occupancy WHERE cancelled_at IS NULL
 AND (date_start AT TIME ZONE 'Europe/Moscow')::date < (now() AT TIME ZONE 'Europe/Moscow')::date
 GROUP BY 1,2;
CREATE UNIQUE INDEX monthly_key ON mv_location_attendance_monthly(location_id,month);
CREATE TABLE report_refresh(refreshed_at timestamptz NOT NULL);
INSERT INTO report_refresh VALUES(clock_timestamp());
CREATE FUNCTION refresh_attendance() RETURNS void LANGUAGE plpgsql SECURITY DEFINER
SET search_path=pg_catalog,public,pg_temp AS $$
BEGIN
 REFRESH MATERIALIZED VIEW mv_location_attendance_monthly;
 UPDATE report_refresh SET refreshed_at=clock_timestamp();
END $$;
REVOKE EXECUTE ON FUNCTION refresh_attendance() FROM PUBLIC;
