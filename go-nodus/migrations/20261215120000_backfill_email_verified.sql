-- Accounts made before email verification existed count as verified; otherwise every one of them would be blocked
-- (403 email_not_verified) until it opens a new link.
UPDATE "public"."users" SET "email_verified_at" = now() WHERE "email_verified_at" IS NULL;
