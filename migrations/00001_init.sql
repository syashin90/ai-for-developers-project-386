-- +goose Up
CREATE TABLE event_types (
    id uuid PRIMARY KEY,
    title text NOT NULL CHECK (char_length(title) BETWEEN 1 AND 120),
    description text NOT NULL DEFAULT '' CHECK (char_length(description) <= 2000),
    duration_min integer NOT NULL CHECK (duration_min BETWEEN 5 AND 480),
    archived_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE bookings (
    id uuid PRIMARY KEY,
    event_type_id uuid NOT NULL REFERENCES event_types (id),
    guest_name text NOT NULL CHECK (char_length(guest_name) BETWEEN 1 AND 100),
    guest_email text NOT NULL CHECK (char_length(guest_email) BETWEEN 3 AND 254),
    comment text CHECK (comment IS NULL OR char_length(comment) <= 1000),
    start_at timestamptz NOT NULL,
    end_at timestamptz NOT NULL,
    status text NOT NULL DEFAULT 'confirmed' CHECK (status IN ('confirmed', 'cancelled')),
    created_at timestamptz NOT NULL DEFAULT now(),
    CHECK (end_at > start_at)
);

CREATE INDEX bookings_status_start_at_idx ON bookings (status, start_at);
CREATE INDEX event_types_archived_at_idx ON event_types (archived_at);

-- +goose Down
DROP TABLE bookings;
DROP TABLE event_types;
