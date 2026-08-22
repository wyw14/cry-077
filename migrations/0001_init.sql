CREATE TABLE IF NOT EXISTS research_projects (
    id text PRIMARY KEY,
    owner_id text NOT NULL,
    name text NOT NULL,
    visibility text NOT NULL,
    version bigint NOT NULL CHECK (version > 0),
    updated_at timestamptz NOT NULL,
    data jsonb NOT NULL,
    UNIQUE (owner_id, name)
);
-- statement
CREATE TABLE IF NOT EXISTS glyphs (
    id text PRIMARY KEY,
    project_id text NOT NULL REFERENCES research_projects(id),
    canonical text NOT NULL,
    script text NOT NULL,
    era text NOT NULL DEFAULT '',
    version bigint NOT NULL CHECK (version > 0),
    updated_at timestamptz NOT NULL,
    data jsonb NOT NULL,
    UNIQUE (project_id, canonical, script, era)
);
CREATE INDEX IF NOT EXISTS glyphs_project_updated_idx ON glyphs(project_id, updated_at DESC);
CREATE INDEX IF NOT EXISTS glyphs_filter_idx ON glyphs(project_id, script, era);
-- statement
CREATE TABLE IF NOT EXISTS annotations (
    id text PRIMARY KEY,
    project_id text NOT NULL REFERENCES research_projects(id),
    glyph_id text NOT NULL REFERENCES glyphs(id),
    author_id text NOT NULL,
    status text NOT NULL,
    annotation_type text NOT NULL,
    version bigint NOT NULL CHECK (version > 0),
    updated_at timestamptz NOT NULL,
    data jsonb NOT NULL
);
CREATE INDEX IF NOT EXISTS annotations_queue_idx ON annotations(project_id, status, updated_at);
-- statement
CREATE TABLE IF NOT EXISTS review_opinions (
    id text PRIMARY KEY,
    annotation_id text NOT NULL REFERENCES annotations(id),
    reviewer_id text NOT NULL,
    recommendation text NOT NULL,
    created_at timestamptz NOT NULL,
    data jsonb NOT NULL,
    UNIQUE (annotation_id, reviewer_id, created_at)
);
CREATE TABLE IF NOT EXISTS adjudications (
    id text PRIMARY KEY,
    annotation_id text NOT NULL REFERENCES annotations(id),
    status text NOT NULL,
    version bigint NOT NULL CHECK (version > 0),
    created_at timestamptz NOT NULL,
    data jsonb NOT NULL
);
-- statement
CREATE TABLE IF NOT EXISTS research_tasks (
    id text PRIMARY KEY,
    project_id text NOT NULL REFERENCES research_projects(id),
    assignee_id text NOT NULL,
    status text NOT NULL,
    due_at timestamptz NOT NULL,
    reminder_at timestamptz NOT NULL,
    reminder_sent boolean NOT NULL DEFAULT false,
    version bigint NOT NULL CHECK (version > 0),
    updated_at timestamptz NOT NULL,
    data jsonb NOT NULL
);
CREATE INDEX IF NOT EXISTS research_tasks_reminder_idx ON research_tasks(reminder_sent, reminder_at) WHERE status NOT IN ('done','cancelled');
-- statement
CREATE TABLE IF NOT EXISTS favorite_folders (
    id text PRIMARY KEY,
    owner_id text NOT NULL,
    name text NOT NULL,
    version bigint NOT NULL CHECK (version > 0),
    data jsonb NOT NULL,
    UNIQUE (owner_id, name)
);
CREATE TABLE IF NOT EXISTS annotation_snapshots (
    id text PRIMARY KEY,
    annotation_id text NOT NULL REFERENCES annotations(id),
    annotation_version bigint NOT NULL,
    created_at timestamptz NOT NULL,
    data jsonb NOT NULL,
    UNIQUE (annotation_id, annotation_version)
);
-- statement
CREATE TABLE IF NOT EXISTS exports (
    id text PRIMARY KEY,
    project_id text NOT NULL REFERENCES research_projects(id),
    requested_by text NOT NULL,
    status text NOT NULL,
    created_at timestamptz NOT NULL,
    data jsonb NOT NULL
);
CREATE TABLE IF NOT EXISTS audit_events (
    id text PRIMARY KEY,
    project_id text NOT NULL,
    actor_id text NOT NULL,
    action text NOT NULL,
    resource text NOT NULL,
    resource_id text NOT NULL,
    request_id text NOT NULL,
    occurred_at timestamptz NOT NULL,
    data jsonb NOT NULL
);
CREATE INDEX IF NOT EXISTS audit_events_resource_idx ON audit_events(project_id, resource, resource_id, occurred_at DESC);
-- statement
CREATE TABLE IF NOT EXISTS idempotency_keys (
    scope text NOT NULL,
    key text NOT NULL,
    request_hash text NOT NULL,
    status_code integer,
    response_body bytea,
    created_at timestamptz NOT NULL DEFAULT now(),
    expires_at timestamptz NOT NULL,
    PRIMARY KEY (scope, key)
);
CREATE INDEX IF NOT EXISTS idempotency_keys_expiry_idx ON idempotency_keys(expires_at);

