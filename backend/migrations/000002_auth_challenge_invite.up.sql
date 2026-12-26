ALTER TABLE auth_challenges
  ADD COLUMN invite_id uuid REFERENCES invites(id) ON DELETE SET NULL;
