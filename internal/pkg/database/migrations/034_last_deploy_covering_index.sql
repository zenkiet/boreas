-- Covering index for LastDeploys LATERAL lookup so Postgres can serve it via Index-Only Scan.
CREATE INDEX IF NOT EXISTS notifications_last_deploy_covering_idx
    ON notifications (project_id, task_name, created_at DESC) INCLUDE (status)
    WHERE type IN ('deployed', 'deploy_failed');

DROP INDEX IF EXISTS notifications_last_deploy_idx;
