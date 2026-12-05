-- Modify "workspaces" table
ALTER TABLE "public"."workspaces" ADD COLUMN "personal_for_user_id" uuid NULL, ADD CONSTRAINT "fk_workspaces_personal_for_user" FOREIGN KEY ("personal_for_user_id") REFERENCES "public"."users" ("id") ON UPDATE NO ACTION ON DELETE CASCADE;
-- Create index "idx_workspaces_personal_for_user_id" to table: "workspaces"
CREATE UNIQUE INDEX "idx_workspaces_personal_for_user_id" ON "public"."workspaces" ("personal_for_user_id");
