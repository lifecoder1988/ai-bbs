-- BBS 初始 schema(MySQL 8.0+)
-- 所有 uuid 字段都用 CHAR(36)(应用层生成,避免 BINARY(16) 调试不便)
-- 时间字段统一 DATETIME(6),应用层统一以 UTC 写入读出
-- jsonb 用 MySQL 的 JSON 类型
-- 永久冻结 vs partial UNIQUE 的差异在每个 UNIQUE 注释中说明

SET NAMES utf8mb4;
SET sql_mode = 'STRICT_ALL_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION';

-- =========================
-- users
-- =========================
CREATE TABLE users (
  id              CHAR(36) NOT NULL PRIMARY KEY,
  username        VARCHAR(32) NOT NULL,
  email           VARCHAR(254) NOT NULL,
  password_hash   VARCHAR(255) NOT NULL,
  display_name    VARCHAR(50) NOT NULL,
  avatar_url      VARCHAR(500) NULL,
  bio             VARCHAR(500) NULL,
  role            ENUM('user','moderator','admin') NOT NULL DEFAULT 'user',
  status          ENUM('active','suspended','banned') NOT NULL DEFAULT 'active',
  last_login_at   DATETIME(6) NULL,
  created_at      DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
  updated_at      DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
  created_by      CHAR(36) NULL,
  deleted_at      DATETIME(6) NULL,

  -- 永久冻结(D3):username / email 全局唯一(含已软删)
  UNIQUE KEY uk_users_username (username),
  UNIQUE KEY uk_users_email (email),

  KEY idx_users_role_status (role, status),
  KEY idx_users_last_login (last_login_at)
) ENGINE=InnoDB CHARSET=utf8mb4;

-- =========================
-- refresh_tokens
-- =========================
CREATE TABLE refresh_tokens (
  jti           CHAR(36) NOT NULL PRIMARY KEY,
  user_id       CHAR(36) NOT NULL,
  token_hash    VARCHAR(255) NOT NULL,
  issued_at     DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
  expires_at    DATETIME(6) NOT NULL,
  revoked_at    DATETIME(6) NULL,
  ip            VARCHAR(45) NULL,
  user_agent    VARCHAR(255) NULL,

  KEY idx_refresh_user_revoked (user_id, revoked_at),
  CONSTRAINT fk_refresh_user FOREIGN KEY (user_id) REFERENCES users(id)
) ENGINE=InnoDB CHARSET=utf8mb4;

-- =========================
-- boards
-- =========================
CREATE TABLE boards (
  id             CHAR(36) NOT NULL PRIMARY KEY,
  slug           VARCHAR(32) NOT NULL,
  name           VARCHAR(50) NOT NULL,
  description    VARCHAR(500) NULL,
  sort_order     INT NOT NULL DEFAULT 0,
  is_archived    TINYINT(1) NOT NULL DEFAULT 0,
  thread_count   BIGINT NOT NULL DEFAULT 0,
  created_at     DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
  updated_at     DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
  created_by     CHAR(36) NOT NULL,
  deleted_at     DATETIME(6) NULL,

  -- 永久冻结(D3):slug 全局唯一(含已软删)
  UNIQUE KEY uk_boards_slug (slug),

  KEY idx_boards_sort (sort_order, created_at),
  KEY idx_boards_archived_sort (is_archived, sort_order),
  CONSTRAINT fk_boards_creator FOREIGN KEY (created_by) REFERENCES users(id)
) ENGINE=InnoDB CHARSET=utf8mb4;

-- =========================
-- tags
-- =========================
CREATE TABLE tags (
  id              CHAR(36) NOT NULL PRIMARY KEY,
  slug            VARCHAR(32) NOT NULL,
  name            VARCHAR(50) NOT NULL,
  description     VARCHAR(200) NULL,
  usage_count     BIGINT NOT NULL DEFAULT 0,
  created_at      DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
  updated_at      DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
  created_by      CHAR(36) NOT NULL,
  deleted_at      DATETIME(6) NULL,
  -- partial UNIQUE WHERE deleted_at IS NULL 的 MySQL 模拟:
  -- 生成列 slug_active = CASE WHEN deleted_at IS NULL THEN slug ELSE NULL END
  -- NULL 不参与 UNIQUE,所以软删后释放该 slug 给新 tag 复用(领域 tag.md I1 + _index "tag 软删后允许复用")
  slug_active VARCHAR(32) GENERATED ALWAYS AS (CASE WHEN deleted_at IS NULL THEN slug END) VIRTUAL,
  UNIQUE KEY uk_tags_slug_active (slug_active),
  KEY idx_tags_usage (usage_count),
  KEY idx_tags_created (created_at),
  CONSTRAINT fk_tags_creator FOREIGN KEY (created_by) REFERENCES users(id)
) ENGINE=InnoDB CHARSET=utf8mb4;

-- =========================
-- threads
-- =========================
CREATE TABLE threads (
  id              CHAR(36) NOT NULL PRIMARY KEY,
  board_id        CHAR(36) NOT NULL,
  title           VARCHAR(200) NOT NULL,
  body            MEDIUMTEXT NOT NULL,
  status          ENUM('draft','open','locked','hidden') NOT NULL DEFAULT 'open',
  is_pinned       TINYINT(1) NOT NULL DEFAULT 0,
  post_count      BIGINT NOT NULL DEFAULT 0,
  view_count      BIGINT NOT NULL DEFAULT 0,
  last_post_at    DATETIME(6) NULL,
  created_at      DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
  updated_at      DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
  created_by      CHAR(36) NOT NULL,
  deleted_at      DATETIME(6) NULL,

  KEY idx_threads_board_pinned_last (board_id, is_pinned, last_post_at),
  KEY idx_threads_creator_created (created_by, created_at),
  KEY idx_threads_status (status),
  CONSTRAINT fk_threads_board FOREIGN KEY (board_id) REFERENCES boards(id),
  CONSTRAINT fk_threads_creator FOREIGN KEY (created_by) REFERENCES users(id)
) ENGINE=InnoDB CHARSET=utf8mb4;

-- =========================
-- thread_tags (M:N 关联表)
-- =========================
CREATE TABLE thread_tags (
  thread_id   CHAR(36) NOT NULL,
  tag_id      CHAR(36) NOT NULL,
  created_at  DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
  PRIMARY KEY (thread_id, tag_id),
  KEY idx_thread_tags_tag (tag_id, thread_id),
  CONSTRAINT fk_tt_thread FOREIGN KEY (thread_id) REFERENCES threads(id),
  CONSTRAINT fk_tt_tag FOREIGN KEY (tag_id) REFERENCES tags(id)
) ENGINE=InnoDB CHARSET=utf8mb4;

-- =========================
-- posts
-- =========================
CREATE TABLE posts (
  id              CHAR(36) NOT NULL PRIMARY KEY,
  thread_id       CHAR(36) NOT NULL,
  parent_post_id  CHAR(36) NULL,
  body            MEDIUMTEXT NOT NULL,
  status          ENUM('visible','hidden') NOT NULL DEFAULT 'visible',
  created_at      DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
  updated_at      DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
  created_by      CHAR(36) NOT NULL,
  deleted_at      DATETIME(6) NULL,

  KEY idx_posts_thread_created (thread_id, created_at),
  KEY idx_posts_creator_created (created_by, created_at),
  KEY idx_posts_parent (parent_post_id),
  CONSTRAINT fk_posts_thread FOREIGN KEY (thread_id) REFERENCES threads(id),
  CONSTRAINT fk_posts_parent FOREIGN KEY (parent_post_id) REFERENCES posts(id),
  CONSTRAINT fk_posts_creator FOREIGN KEY (created_by) REFERENCES users(id)
) ENGINE=InnoDB CHARSET=utf8mb4;

-- =========================
-- notifications
-- =========================
CREATE TABLE notifications (
  id              CHAR(36) NOT NULL PRIMARY KEY,
  recipient_id    CHAR(36) NOT NULL,
  actor_id        CHAR(36) NULL,
  type            ENUM('thread_reply','post_reply','mention','thread_locked','thread_hidden','board_archived','system') NOT NULL,
  target_type     ENUM('thread','post','board','user','system') NOT NULL,
  target_id       CHAR(36) NULL,
  payload         JSON NOT NULL,
  read_at         DATETIME(6) NULL,
  created_at      DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
  updated_at      DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),

  -- I6 去重:同 (recipient, type, target_id, actor_id, hour) 1h 窗口最多 1 条
  -- MySQL 禁止 UNIX_TIMESTAMP() 在 generated column(非确定性、依赖 session timezone)。
  -- 改用 DATE_FORMAT 派生 YYYYMMDDHH(deterministic over DATETIME 值)。STORED 持久化以便用于 UNIQUE 索引。
  hour_bucket BIGINT UNSIGNED GENERATED ALWAYS AS (CAST(DATE_FORMAT(created_at, '%Y%m%d%H') AS UNSIGNED)) STORED,
  UNIQUE KEY uk_notif_dedupe (recipient_id, type, target_id, actor_id, hour_bucket),

  KEY idx_notif_recipient_read (recipient_id, read_at, created_at),
  KEY idx_notif_actor_created (actor_id, created_at),
  KEY idx_notif_read_at (read_at),
  CONSTRAINT fk_notif_recipient FOREIGN KEY (recipient_id) REFERENCES users(id),
  CONSTRAINT fk_notif_actor FOREIGN KEY (actor_id) REFERENCES users(id)
) ENGINE=InnoDB CHARSET=utf8mb4;

-- =========================
-- audit_logs
-- =========================
CREATE TABLE audit_logs (
  id               BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
  actor_id         CHAR(36) NULL,
  target_id        CHAR(36) NULL,
  target_type      VARCHAR(32) NOT NULL,
  action           VARCHAR(64) NOT NULL,
  changed_fields   JSON NOT NULL,
  details          JSON NOT NULL,
  ip               VARCHAR(45) NULL,
  user_agent       VARCHAR(255) NULL,
  trace_id         VARCHAR(64) NULL,
  request_id       VARCHAR(64) NULL,
  created_at       DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),

  KEY idx_audit_actor_action_time (actor_id, action, created_at),
  KEY idx_audit_target_time (target_type, target_id, created_at),
  KEY idx_audit_trace (trace_id)
) ENGINE=InnoDB CHARSET=utf8mb4;

-- =========================
-- idempotency_keys(POST 创建类幂等键)
-- =========================
CREATE TABLE idempotency_keys (
  id_key          VARCHAR(200) NOT NULL,
  user_id         CHAR(36) NULL,
  operation_id    VARCHAR(64) NOT NULL,
  response_body   JSON NULL,
  status_code     INT NULL,
  created_at      DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
  expires_at      DATETIME(6) NOT NULL,
  PRIMARY KEY (id_key, operation_id),
  KEY idx_idem_expires (expires_at)
) ENGINE=InnoDB CHARSET=utf8mb4;
