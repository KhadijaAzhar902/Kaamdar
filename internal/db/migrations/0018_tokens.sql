-- API tokens. Only a hash of each token is kept, so a copy of the database
-- does not give access. The role decides what a token may do.
CREATE TABLE api_tokens (
    name         text PRIMARY KEY,
    hash         bytea NOT NULL UNIQUE,
    role         text NOT NULL CHECK (role IN ('read', 'write', 'admin')),
    created_at   timestamptz NOT NULL DEFAULT now(),
    last_used_at timestamptz
);
