-- Global activity feed ordering and foreign-key cascade lookups.
CREATE INDEX IF NOT EXISTS notifications_created_id_idx
    ON notifications (created_at DESC, id DESC);
CREATE INDEX IF NOT EXISTS notifications_user_id_idx
    ON notifications (user_id) WHERE user_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS notifications_spec_id_idx
    ON notifications (spec_id) WHERE spec_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS notification_seen_user_id_idx
    ON notification_seen (user_id);
CREATE INDEX IF NOT EXISTS bora_conversations_project_id_idx
    ON bora_conversations (project_id) WHERE project_id IS NOT NULL;

-- Spec list ordering and project-slug filtering.
CREATE INDEX IF NOT EXISTS bora_specs_updated_id_idx
    ON bora_specs (updated_at DESC, id DESC);
CREATE INDEX IF NOT EXISTS bora_specs_slugs_gin_idx
    ON bora_specs USING GIN (slugs);
