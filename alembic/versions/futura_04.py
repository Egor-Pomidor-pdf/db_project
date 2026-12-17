"""Index selected by Q4 benchmark and protect archived locations."""

from alembic import op

revision = "futura_04"
down_revision = "futura_03"


def upgrade():
    op.create_index("event_location_start", "events", ["location_id", "date_start"])
    op.execute("""CREATE FUNCTION guard_archive() RETURNS trigger LANGUAGE plpgsql AS $$
    BEGIN
        IF NEW.archived AND EXISTS(SELECT FROM events WHERE location_id=NEW.id AND cancelled_at IS NULL AND date_start>now()) THEN
            RAISE EXCEPTION 'active_events' USING ERRCODE='P1004';
        END IF;
        RETURN NEW;
    END $$;
    CREATE TRIGGER protect_location BEFORE UPDATE OF archived ON location FOR EACH ROW EXECUTE FUNCTION guard_archive();
    CREATE FUNCTION check_active_location() RETURNS trigger LANGUAGE plpgsql AS $$
    BEGIN
        IF NEW.location_id IS NOT NULL AND (SELECT archived FROM location WHERE id=NEW.location_id FOR SHARE) THEN
            RAISE EXCEPTION 'location_archived' USING ERRCODE='P1005';
        END IF;
        IF TG_TABLE_NAME='workdays' THEN
            IF (SELECT archived FROM employer WHERE id=NEW.employer_id FOR SHARE) THEN
                RAISE EXCEPTION 'employee_archived' USING ERRCODE='P1005';
            END IF;
        END IF;
        RETURN NEW;
    END $$;
    CREATE TRIGGER active_shift BEFORE INSERT OR UPDATE ON workdays FOR EACH ROW EXECUTE FUNCTION check_active_location();
    CREATE TRIGGER active_event BEFORE INSERT OR UPDATE OF location_id,date_start ON events FOR EACH ROW EXECUTE FUNCTION check_active_location();
    CREATE TRIGGER active_employee BEFORE INSERT OR UPDATE OF location_id ON employer FOR EACH ROW EXECUTE FUNCTION check_active_location();""")


def downgrade():
    op.execute(
        "DROP FUNCTION check_active_location() CASCADE; DROP FUNCTION guard_archive() CASCADE"
    )
    op.drop_index("event_location_start")
