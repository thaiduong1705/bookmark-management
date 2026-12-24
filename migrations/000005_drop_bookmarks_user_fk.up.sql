-- Users now live in user_service, so user_id is no longer a foreign key.
ALTER TABLE IF EXISTS bookmarks DROP CONSTRAINT IF EXISTS fk_bookmarks_user;
