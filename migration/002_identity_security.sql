-- identity-service security extensions
CREATE EXTENSION IF NOT EXISTS pgcrypto;

ALTER TABLE users
  ADD COLUMN IF NOT EXISTS status TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active','suspended','deleted')),
  ADD COLUMN IF NOT EXISTS last_login_at TIMESTAMPTZ,
  ADD COLUMN IF NOT EXISTS email_verified_at TIMESTAMPTZ,
  ADD COLUMN IF NOT EXISTS password_changed_at TIMESTAMPTZ,
  ADD COLUMN IF NOT EXISTS deleted_at TIMESTAMPTZ;

CREATE UNIQUE INDEX IF NOT EXISTS uq_users_email_ci
  ON users (LOWER(email))
  WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS identity_login_attempts (
  id BIGSERIAL PRIMARY KEY,
  email TEXT,
  user_id UUID,
  success BOOLEAN NOT NULL,
  reason TEXT,
  client_ip INET,
  user_agent TEXT,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_identity_login_attempts_email_created ON identity_login_attempts(email, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_identity_login_attempts_user_created ON identity_login_attempts(user_id, created_at DESC);

CREATE TABLE IF NOT EXISTS identity_security_events (
  id BIGSERIAL PRIMARY KEY,
  user_id UUID,
  event_type TEXT NOT NULL,
  severity TEXT NOT NULL DEFAULT 'info' CHECK (severity IN ('info','warning','critical')),
  metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_identity_security_events_user ON identity_security_events(user_id);
CREATE INDEX IF NOT EXISTS idx_identity_security_events_type_created ON identity_security_events(event_type, created_at DESC);
