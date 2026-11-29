BEGIN;

ALTER TABLE notifications
    ADD COLUMN replay_of uuid REFERENCES notifications(id) ON DELETE RESTRICT;
CREATE INDEX notifications_replay_of_idx ON notifications (replay_of) WHERE replay_of IS NOT NULL;

ALTER TABLE idempotency_keys
    DROP CONSTRAINT idempotency_keys_operation_check,
    DROP CONSTRAINT idempotency_keys_response_fields,
    ADD CONSTRAINT idempotency_keys_operation_check CHECK (operation IN ('single', 'batch', 'dlq_replay')),
    ADD CONSTRAINT idempotency_keys_response_fields CHECK (
        (response_body IS NULL AND notification_id IS NULL AND batch_id IS NULL)
        OR (response_body IS NOT NULL AND (
            (operation IN ('single', 'dlq_replay') AND notification_id IS NOT NULL AND batch_id IS NULL)
            OR (operation = 'batch' AND notification_id IS NULL AND batch_id IS NOT NULL)
        ))
    );

COMMIT;
