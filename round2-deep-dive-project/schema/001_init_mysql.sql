-- Schema chuẩn Amazon Aurora MySQL (InnoDB, utf8mb4)
-- Chú trọng Multi-tenant Isolation (organizer_id dẫn đầu composite index) và Seek Pagination.

CREATE TABLE IF NOT EXISTS inspection_sessions (
    id              VARCHAR(36)  NOT NULL,
    organizer_id    VARCHAR(36)  NOT NULL,
    project_id      VARCHAR(36)  NOT NULL,
    title           VARCHAR(255) NOT NULL,
    state           TINYINT UNSIGNED NOT NULL DEFAULT 1 COMMENT '1:SCHEDULED, 2:LIVE, 3:COMPLETED, 4:CANCELLED',
    version         BIGINT       NOT NULL DEFAULT 1,
    scheduled_at    DATETIME(3)  NOT NULL,
    created_at      DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at      DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (organizer_id, id),
    -- Composite index phục vụ Cursor/Seek Pagination: WHERE organizer_id = ? AND project_id = ? AND (scheduled_at, id) < (?, ?)
    INDEX idx_org_project_sched (organizer_id, project_id, scheduled_at DESC, id DESC)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS idempotency_records (
    organizer_id     VARCHAR(36)  NOT NULL,
    idempotency_key  VARCHAR(128) NOT NULL,
    rpc_method       VARCHAR(64)  NOT NULL,
    response_payload BLOB         NOT NULL,
    created_at       DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    PRIMARY KEY (organizer_id, idempotency_key)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS outbox_events (
    id             BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    aggregate_type VARCHAR(64)     NOT NULL,
    aggregate_id   VARCHAR(36)     NOT NULL,
    event_type     VARCHAR(64)     NOT NULL,
    payload        JSON            NOT NULL,
    published_at   DATETIME(3)     NULL,
    created_at     DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    -- Tối ưu cho worker polling bằng SELECT ... WHERE published_at IS NULL ORDER BY id LIMIT 100 FOR UPDATE SKIP LOCKED
    INDEX idx_unpublished (published_at, id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
