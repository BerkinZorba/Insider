CREATE TYPE notification_channel AS ENUM ('sms', 'email', 'push');
CREATE TYPE notification_priority AS ENUM ('low', 'normal', 'high');
CREATE TYPE notification_status AS ENUM (
    'pending', 'scheduled', 'queued', 'processing',
    'delivered', 'retrying', 'failed', 'cancelled'
);
CREATE TYPE attempt_outcome AS ENUM ('accepted', 'transient', 'permanent', 'unknown');

CREATE TABLE notification_batches (
    id uuid PRIMARY KEY,
    item_count smallint NOT NULL CHECK (item_count BETWEEN 1 AND 1000),
    correlation_id varchar(128) NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE notifications (
    id uuid PRIMARY KEY,
    batch_id uuid REFERENCES notification_batches(id) ON DELETE RESTRICT,
    batch_position smallint CHECK (batch_position BETWEEN 1 AND 1000),
    recipient varchar(512) NOT NULL,
    channel notification_channel NOT NULL,
    content text NOT NULL,
    priority notification_priority NOT NULL,
    status notification_status NOT NULL DEFAULT 'pending',
    correlation_id varchar(128) NOT NULL,
    attempt_count smallint NOT NULL DEFAULT 0 CHECK (attempt_count BETWEEN 0 AND 5),
    available_at timestamptz NOT NULL DEFAULT now(),
    scheduled_at timestamptz,
    lease_token uuid,
    lease_expires_at timestamptz,
    provider_message_id text,
    failure_reason varchar(64),
    dead_lettered_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT notifications_recipient_nonblank CHECK (recipient ~ '[^[:space:]]'),
    CONSTRAINT notifications_content_nonblank CHECK (content ~ '[^[:space:]]'),
    CONSTRAINT notifications_content_length CHECK (char_length(content) <= CASE channel
        WHEN 'sms' THEN 160
        WHEN 'email' THEN 10000
        WHEN 'push' THEN 200
    END),
    CONSTRAINT notifications_batch_fields CHECK ((batch_id IS NULL) = (batch_position IS NULL)),
    CONSTRAINT notifications_batch_position_unique UNIQUE (batch_id, batch_position),
    CONSTRAINT notifications_lease_token_status CHECK ((lease_token IS NOT NULL) = (status = 'processing')),
    CONSTRAINT notifications_lease_expiry_status CHECK ((lease_expires_at IS NOT NULL) = (status = 'processing')),
    CONSTRAINT notifications_provider_id_status CHECK ((provider_message_id IS NOT NULL) = (status = 'delivered')),
    CONSTRAINT notifications_failure_reason_status CHECK ((failure_reason IS NOT NULL) = (status = 'failed')),
    CONSTRAINT notifications_dead_letter_status CHECK ((dead_lettered_at IS NOT NULL) = (status = 'failed')),
    CONSTRAINT notifications_scheduled_time CHECK (status <> 'scheduled' OR scheduled_at IS NOT NULL)
);

CREATE TABLE delivery_attempts (
    notification_id uuid NOT NULL REFERENCES notifications(id) ON DELETE RESTRICT,
    attempt_no smallint NOT NULL CHECK (attempt_no BETWEEN 1 AND 5),
    lease_token uuid NOT NULL UNIQUE,
    started_at timestamptz NOT NULL DEFAULT now(),
    finished_at timestamptz,
    outcome attempt_outcome,
    http_status smallint CHECK (http_status BETWEEN 100 AND 599),
    error_code varchar(64),
    PRIMARY KEY (notification_id, attempt_no),
    CONSTRAINT delivery_attempts_finish_fields CHECK ((finished_at IS NULL) = (outcome IS NULL))
);

CREATE TABLE idempotency_keys (
    operation varchar(16) NOT NULL CHECK (operation IN ('single', 'batch')),
    key varchar(128) NOT NULL,
    request_hash bytea NOT NULL CHECK (octet_length(request_hash) = 32),
    response_body jsonb,
    notification_id uuid REFERENCES notifications(id) ON DELETE RESTRICT,
    batch_id uuid REFERENCES notification_batches(id) ON DELETE RESTRICT,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (operation, key),
    CONSTRAINT idempotency_keys_response_fields CHECK (
        (response_body IS NULL AND notification_id IS NULL AND batch_id IS NULL)
        OR (response_body IS NOT NULL AND (
            (operation = 'single' AND notification_id IS NOT NULL AND batch_id IS NULL)
            OR (operation = 'batch' AND notification_id IS NULL AND batch_id IS NOT NULL)
        ))
    )
);

CREATE TABLE channel_rate_limits (
    channel notification_channel PRIMARY KEY,
    next_at timestamptz NOT NULL DEFAULT '-infinity'
);

INSERT INTO channel_rate_limits (channel) VALUES ('sms'), ('email'), ('push');

CREATE UNIQUE INDEX delivery_attempts_open_idx ON delivery_attempts (notification_id)
    WHERE finished_at IS NULL;

CREATE INDEX notifications_claim_idx ON notifications (channel, priority DESC, available_at, id)
    WHERE status IN ('pending', 'queued', 'retrying', 'scheduled');
CREATE INDEX notifications_depth_idx ON notifications (channel, available_at, id)
    WHERE status IN ('pending', 'queued', 'retrying', 'scheduled');
CREATE INDEX notifications_lease_expiry_idx ON notifications (lease_expires_at, id)
    WHERE status = 'processing';
CREATE INDEX notifications_list_idx ON notifications (created_at DESC, id DESC);
CREATE INDEX notifications_list_status_idx ON notifications (status, created_at DESC, id DESC);
CREATE INDEX notifications_list_channel_idx ON notifications (channel, created_at DESC, id DESC);
CREATE INDEX notifications_list_status_channel_idx ON notifications (status, channel, created_at DESC, id DESC);
CREATE INDEX notifications_dlq_idx ON notifications (dead_lettered_at DESC, id DESC)
    WHERE status = 'failed';
