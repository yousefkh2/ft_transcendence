-- Authenticator app (TOTP) secret. NULL means two-factor login is off.
ALTER TABLE users ADD COLUMN IF NOT EXISTS totp_secret TEXT;
