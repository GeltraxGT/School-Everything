-- 0009 down: remove the RLS policies, disable RLS, drop the
-- communication tables. Compensating rollback only; the migrator
-- itself is up-only (see docs/database/
-- MIGRATION_CONVENTIONS.md). Run by hand against a database that
-- applied 0009.
DROP POLICY IF EXISTS conversations_tenant_isolation ON conversations;
DROP POLICY IF EXISTS conversation_members_tenant_isolation ON conversation_members;
DROP POLICY IF EXISTS messages_tenant_isolation ON messages;
DROP POLICY IF EXISTS message_reactions_tenant_isolation ON message_reactions;
DROP POLICY IF EXISTS message_reads_tenant_isolation ON message_reads;
DROP POLICY IF EXISTS message_attachments_tenant_isolation ON message_attachments;
DROP POLICY IF EXISTS blocks_tenant_isolation ON blocks;
DROP POLICY IF EXISTS moderation_reports_tenant_isolation ON moderation_reports;
DROP POLICY IF EXISTS message_edits_tenant_isolation ON message_edits;

ALTER TABLE conversations DISABLE ROW LEVEL SECURITY;
ALTER TABLE conversation_members DISABLE ROW LEVEL SECURITY;
ALTER TABLE messages DISABLE ROW LEVEL SECURITY;
ALTER TABLE message_reactions DISABLE ROW LEVEL SECURITY;
ALTER TABLE message_reads DISABLE ROW LEVEL SECURITY;
ALTER TABLE message_attachments DISABLE ROW LEVEL SECURITY;
ALTER TABLE blocks DISABLE ROW LEVEL SECURITY;
ALTER TABLE moderation_reports DISABLE ROW LEVEL SECURITY;
ALTER TABLE message_edits DISABLE ROW LEVEL SECURITY;

DROP TABLE IF EXISTS message_edits;
DROP TABLE IF EXISTS moderation_reports;
DROP TABLE IF EXISTS blocks;
DROP TABLE IF EXISTS message_attachments;
DROP TABLE IF EXISTS message_reads;
DROP TABLE IF EXISTS message_reactions;
DROP TABLE IF EXISTS messages;
DROP TABLE IF EXISTS conversation_members;
DROP TABLE IF EXISTS conversations;
