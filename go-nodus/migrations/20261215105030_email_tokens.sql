-- Create "email_tokens" table
CREATE TABLE "public"."email_tokens" (
  "id" uuid NOT NULL DEFAULT gen_random_uuid(),
  "user_id" uuid NOT NULL,
  "kind" text NOT NULL,
  "token_hash" text NOT NULL,
  "expires_at" timestamptz NOT NULL,
  "used_at" timestamptz NULL,
  "created_at" timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY ("id"),
  CONSTRAINT "fk_email_tokens_user" FOREIGN KEY ("user_id") REFERENCES "public"."users" ("id") ON UPDATE NO ACTION ON DELETE CASCADE,
  CONSTRAINT "email_tokens_kind" CHECK (kind = ANY (ARRAY['verify'::text, 'reset'::text]))
);
-- Create index "idx_email_tokens_expires_at" to table: "email_tokens"
CREATE INDEX "idx_email_tokens_expires_at" ON "public"."email_tokens" ("expires_at");
-- Create index "idx_email_tokens_token_hash" to table: "email_tokens"
CREATE UNIQUE INDEX "idx_email_tokens_token_hash" ON "public"."email_tokens" ("token_hash");
-- Create index "idx_email_tokens_user_id" to table: "email_tokens"
CREATE INDEX "idx_email_tokens_user_id" ON "public"."email_tokens" ("user_id");
