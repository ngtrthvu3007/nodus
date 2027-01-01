-- Schema that GORM tags cannot express. `make schema` appends this file to the exported models so Atlas
-- does not try to drop these objects. Keep it in sync with the hand-written part of the migrations.

-- Unique folder name per parent, case-insensitive. A root folder (parent_folder_id NULL) maps to the zero uuid.
CREATE UNIQUE INDEX "folders_unique_name" ON "public"."folders" ("workspace_id", coalesce("parent_folder_id", '00000000-0000-0000-0000-000000000000'::uuid), lower("name"));

-- A doc sits in a folder or in another doc, never both.
ALTER TABLE "public"."docs" ADD CONSTRAINT "docs_one_parent" CHECK ("folder_id" IS NULL OR "parent_doc_id" IS NULL);

-- Unique doc title per parent among live docs, case-insensitive.
CREATE UNIQUE INDEX "docs_unique_title" ON "public"."docs" ("workspace_id", coalesce("folder_id", '00000000-0000-0000-0000-000000000000'::uuid), coalesce("parent_doc_id", '00000000-0000-0000-0000-000000000000'::uuid), lower("title")) WHERE "deleted_at" IS NULL;

-- One link per source doc and target ref, case-insensitive.
CREATE UNIQUE INDEX "doc_links_unique_ref" ON "public"."doc_links" ("source_doc_id", lower("target_ref"));

-- Trigram indexes for substring search on live docs. The extension itself is created by the migration
-- (20261115140000) and, for Atlas, by atlas-dev-init.sql: free Atlas rejects CREATE EXTENSION in a schema file.
CREATE INDEX "docs_title_trgm" ON "public"."docs" USING gin ("title" gin_trgm_ops) WHERE "deleted_at" IS NULL;
CREATE INDEX "docs_content_trgm" ON "public"."docs" USING gin ("content" gin_trgm_ops) WHERE "deleted_at" IS NULL;

-- A workspace member is an owner or a member.
ALTER TABLE "public"."workspace_members" ADD CONSTRAINT "workspace_members_role" CHECK ("role" IN ('owner', 'member'));

-- A token reads docs, or reads and writes them.
ALTER TABLE "public"."personal_access_tokens" ADD CONSTRAINT "personal_access_tokens_scope" CHECK ("scope" IN ('docs:read', 'docs:write'));

-- An email link verifies the email or resets the password.
ALTER TABLE "public"."email_tokens" ADD CONSTRAINT "email_tokens_kind" CHECK ("kind" IN ('verify', 'reset'));

-- The app stores emails trimmed and lowercased (auth.NormalizeEmail); the unique index relies on it.
ALTER TABLE "public"."users" ADD CONSTRAINT "users_email_lowercase" CHECK ("email" = lower("email"));

-- The OAuth providers a user can sign in with.
ALTER TABLE "public"."user_identities" ADD CONSTRAINT "user_identities_provider" CHECK ("provider" IN ('github', 'google', 'gitlab'));
