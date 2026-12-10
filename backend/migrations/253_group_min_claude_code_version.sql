-- Per-group Claude Code CLI minimum version. Empty means no group-specific minimum.
ALTER TABLE groups
    ADD COLUMN IF NOT EXISTS min_claude_code_version TEXT NOT NULL DEFAULT '';

COMMENT ON COLUMN groups.min_claude_code_version IS
    'Minimum Claude Code CLI version allowed for this group; empty disables the group-specific check';

-- Apply the requested minimum to the existing customer group only; leave every other group unchanged.
UPDATE groups
SET min_claude_code_version = '2.1.199'
WHERE name = '微注入特殊'
  AND deleted_at IS NULL;
