BEGIN;

DELETE FROM idempotency_keys WHERE operation = 'dlq_replay';

ALTER TABLE idempotency_keys
    DROP CONSTRAINT idempotency_keys_operation_check,
    DROP CONSTRAINT idempotency_keys_response_fields,
    ADD CONSTRAINT idempotency_keys_operation_check CHECK (operation IN ('single', 'batch')),
    ADD CONSTRAINT idempotency_keys_response_fields CHECK (
        (response_body IS NULL AND notification_id IS NULL AND batch_id IS NULL)
        OR (response_body IS NOT NULL AND (
            (operation = 'single' AND notification_id IS NOT NULL AND batch_id IS NULL)
            OR (operation = 'batch' AND notification_id IS NULL AND batch_id IS NOT NULL)
        ))
    );

ALTER TABLE notifications DROP COLUMN replay_of;

COMMIT;
