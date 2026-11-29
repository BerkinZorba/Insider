CREATE TABLE templates (
    id uuid PRIMARY KEY,
    name varchar(120) NOT NULL UNIQUE CHECK (name ~ '[^[:space:]]'),
    channel notification_channel NOT NULL,
    body text NOT NULL CHECK (body ~ '[^[:space:]]'),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);
