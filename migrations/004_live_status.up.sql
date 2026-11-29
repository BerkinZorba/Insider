BEGIN;

ALTER TABLE notifications ADD COLUMN status_revision bigint NOT NULL DEFAULT 0;

CREATE FUNCTION notification_bump_status_revision() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    NEW.status_revision := OLD.status_revision + 1;
    RETURN NEW;
END;
$$;

CREATE TRIGGER notifications_status_revision
BEFORE UPDATE OF status ON notifications
FOR EACH ROW WHEN (OLD.status IS DISTINCT FROM NEW.status)
EXECUTE FUNCTION notification_bump_status_revision();

-- At commit, publish only the final status for each changed notification.
-- For example, a claim can promote and lease a notification in one transaction.
CREATE FUNCTION notification_publish_status() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF EXISTS (SELECT 1 FROM notifications WHERE id = NEW.id AND status_revision = NEW.status_revision) THEN
        PERFORM pg_notify(
            'insider_status_' || replace(NEW.id::text, '-', ''),
            json_build_object('status', NEW.status, 'revision', NEW.status_revision)::text
        );
    END IF;
    RETURN NULL;
END;
$$;

CREATE CONSTRAINT TRIGGER notifications_publish_status
AFTER UPDATE OF status ON notifications
DEFERRABLE INITIALLY DEFERRED
FOR EACH ROW WHEN (OLD.status IS DISTINCT FROM NEW.status)
EXECUTE FUNCTION notification_publish_status();

COMMIT;
