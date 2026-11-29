BEGIN;

DROP TRIGGER notifications_publish_status ON notifications;
DROP TRIGGER notifications_status_revision ON notifications;
DROP FUNCTION notification_publish_status();
DROP FUNCTION notification_bump_status_revision();
ALTER TABLE notifications DROP COLUMN status_revision;

COMMIT;
