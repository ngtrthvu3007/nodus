-- Create "user_identities" table
CREATE TABLE "public"."user_identities" (
  "id" uuid NOT NULL DEFAULT gen_random_uuid(),
  "user_id" uuid NOT NULL,
  "provider" text NOT NULL,
  "provider_user_id" text NOT NULL,
  "email" text NOT NULL,
  "created_at" timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY ("id"),
  CONSTRAINT "fk_user_identities_user" FOREIGN KEY ("user_id") REFERENCES "public"."users" ("id") ON UPDATE NO ACTION ON DELETE CASCADE,
  CONSTRAINT "user_identities_provider" CHECK (provider = ANY (ARRAY['github'::text, 'google'::text, 'gitlab'::text]))
);
-- Create index "idx_user_identities_provider_user" to table: "user_identities"
CREATE UNIQUE INDEX "idx_user_identities_provider_user" ON "public"."user_identities" ("provider", "provider_user_id");
-- Create index "idx_user_identities_user_provider" to table: "user_identities"
CREATE UNIQUE INDEX "idx_user_identities_user_provider" ON "public"."user_identities" ("user_id", "provider");
