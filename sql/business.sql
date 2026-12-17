CREATE FUNCTION audit_change() RETURNS trigger LANGUAGE plpgsql SECURITY DEFINER
SET search_path=pg_catalog,public,pg_temp AS $$
BEGIN
 INSERT INTO audit_log(entity,entity_id,operation,actor_id,before_data,after_data)
 VALUES(TG_TABLE_NAME,coalesce(NEW.id,OLD.id),TG_OP,
 nullif(current_setting('futura.actor',true),'')::int,to_jsonb(OLD),to_jsonb(NEW));
 RETURN NULL;
END $$;
CREATE TRIGGER audit_events AFTER INSERT OR UPDATE OR DELETE ON events
 FOR EACH ROW EXECUTE FUNCTION audit_change();
CREATE TRIGGER audit_shifts AFTER INSERT OR UPDATE OR DELETE ON workdays
 FOR EACH ROW EXECUTE FUNCTION audit_change();

CREATE FUNCTION guard_registration() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE ev events%ROWTYPE;
BEGIN
 SELECT * INTO STRICT ev FROM events WHERE id=NEW.event_id FOR UPDATE;
 IF NEW.cancelled_at IS NULL THEN
   IF NOT ev.registration_open OR ev.date_start<=clock_timestamp() THEN
     RAISE EXCEPTION 'registration_closed' USING ERRCODE='P1001';
   END IF;
   IF (SELECT count(*) FROM event_registrations WHERE event_id=ev.id
       AND cancelled_at IS NULL AND id<>NEW.id)>=ev.capacity THEN
     RAISE EXCEPTION 'event_full' USING ERRCODE='P1002';
   END IF;
 ELSIF EXISTS(SELECT FROM event_passes WHERE registration_id=NEW.id AND checked_in_at IS NOT NULL) THEN
   RAISE EXCEPTION 'already_admitted' USING ERRCODE='P1003';
 END IF;
 RETURN NEW;
END $$;
CREATE TRIGGER enforce_registration BEFORE INSERT OR UPDATE ON event_registrations
 FOR EACH ROW EXECUTE FUNCTION guard_registration();

CREATE FUNCTION guard_event() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 IF EXISTS(SELECT FROM event_registrations WHERE event_id=OLD.id AND cancelled_at IS NULL)
 AND (NEW.capacity IS NULL OR NEW.capacity < (SELECT count(*) FROM event_registrations
 WHERE event_id=OLD.id AND cancelled_at IS NULL) OR NEW.cancelled_at IS NOT NULL
 OR OLD.location_id IS DISTINCT FROM NEW.location_id OR OLD.date_start<>NEW.date_start) THEN
   RAISE EXCEPTION 'active_registrations' USING ERRCODE='P1004';
 END IF;
 RETURN NEW;
END $$;
CREATE TRIGGER protect_event BEFORE UPDATE ON events FOR EACH ROW EXECUTE FUNCTION guard_event();

CREATE FUNCTION guard_admission() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 IF OLD.checked_in_at IS NOT NULL OR NEW.checked_in_at IS NULL OR NOT EXISTS(
 SELECT FROM event_registrations r JOIN events e ON e.id=r.event_id
 WHERE r.id=NEW.registration_id AND r.cancelled_at IS NULL AND e.cancelled_at IS NULL
 AND (e.date_start AT TIME ZONE 'Europe/Moscow')::date =
     (NEW.checked_in_at AT TIME ZONE 'Europe/Moscow')::date) THEN
   RAISE EXCEPTION 'invalid_pass' USING ERRCODE='P1003';
 END IF;
 RETURN NEW;
END $$;
CREATE TRIGGER enforce_admission BEFORE UPDATE ON event_passes
 FOR EACH ROW EXECUTE FUNCTION guard_admission();

CREATE FUNCTION register_resident(ev int, guest int, employee int) RETURNS uuid
LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,public,pg_temp AS $$
DECLARE rid bigint; pass_code uuid;
BEGIN
 PERFORM 1 FROM events WHERE id=ev FOR UPDATE;
 IF NOT FOUND THEN RAISE NO_DATA_FOUND; END IF;
 INSERT INTO event_registrations(event_id,resident_id,registered_by)
 VALUES(ev,guest,employee) RETURNING id INTO rid;
 INSERT INTO event_passes(registration_id) VALUES(rid) RETURNING code INTO pass_code;
 RETURN pass_code;
END $$;

CREATE FUNCTION cancel_event(ev int) RETURNS int LANGUAGE plpgsql SECURITY DEFINER
SET search_path=pg_catalog,public,pg_temp AS $$
DECLARE target events%ROWTYPE; affected int;
BEGIN
 SELECT * INTO STRICT target FROM events WHERE id=ev FOR UPDATE;
 IF target.cancelled_at IS NOT NULL THEN RETURN 0; END IF;
 IF target.date_start<=clock_timestamp() THEN
   RAISE EXCEPTION 'event_started' USING ERRCODE='P1001';
 END IF;
 UPDATE event_registrations SET cancelled_at=clock_timestamp()
 WHERE event_id=ev AND cancelled_at IS NULL;
 GET DIAGNOSTICS affected=ROW_COUNT;
 UPDATE events SET registration_open=false,cancelled_at=clock_timestamp() WHERE id=ev;
 RETURN affected;
END $$;

CREATE FUNCTION process_pass(ticket uuid,employee int,admit boolean) RETURNS bigint LANGUAGE plpgsql
SECURITY DEFINER SET search_path=pg_catalog,public,pg_temp AS $$
DECLARE rid bigint; starts timestamptz;
BEGIN
 SELECT r.id,e.date_start INTO STRICT rid,starts FROM event_passes p
 JOIN event_registrations r ON r.id=p.registration_id JOIN events e ON e.id=r.event_id
 WHERE p.code=ticket FOR UPDATE OF e;
 IF admit THEN
   UPDATE event_passes SET checked_in_at=clock_timestamp(), checked_by=employee WHERE registration_id=rid;
 ELSE
   IF starts<=clock_timestamp() THEN RAISE EXCEPTION 'event_started' USING ERRCODE='P1001'; END IF;
   UPDATE event_registrations SET cancelled_at=clock_timestamp() WHERE id=rid AND cancelled_at IS NULL;
 END IF;
 RETURN rid;
END $$;
REVOKE EXECUTE ON FUNCTION register_resident(int,int,int),cancel_event(int),process_pass(uuid,int,boolean) FROM PUBLIC;
