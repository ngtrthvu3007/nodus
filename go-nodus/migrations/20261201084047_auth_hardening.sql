-- Create index "idx_sessions_expires_at" to table: "sessions"
CREATE INDEX "idx_sessions_expires_at" ON "public"."sessions" ("expires_at");
-- Modify "users" table
ALTER TABLE "public"."users" ADD CONSTRAINT "users_email_lowercase" CHECK (email = lower(email));
