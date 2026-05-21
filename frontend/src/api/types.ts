// ============================================================
// 类型来源:openapi/openapi.yaml(commit 时同步)
// 本文件目前手写以便项目即时可用;CI 用 `pnpm gen:types` 经
// openapi-typescript 重新生成。@status aligned @based_on openapi/openapi.yaml
// ============================================================

// ----- 通用 -----

export interface ErrorEnvelope {
  error: {
    code: string;
    message: string;
    details?: Record<string, unknown>;
    trace_id?: string;
  };
}

export interface Pagination {
  next_cursor: string | null;
  has_more: boolean;
}

export interface PaginatedResponse<T> {
  items: T[];
  pagination: Pagination;
}

// ----- Auth -----

export interface TokenPair {
  access_token: string;
  refresh_token: string;
  expires_in: number;
  token_type: 'Bearer';
}

export interface AuthResponse {
  user: UserPrivate;
  tokens: TokenPair;
}

export interface RegisterRequest {
  username: string;
  email: string;
  password: string;
  display_name?: string;
}

export interface LoginRequest {
  identifier: string;
  password: string;
}

// ----- User -----

export type UserRole = 'user' | 'moderator' | 'admin';
export type UserStatus = 'active' | 'suspended' | 'banned';

export interface UserPublic {
  id: string;
  username: string;
  display_name: string;
  avatar_url: string | null;
  bio: string | null;
  role: UserRole;
  created_at: string;
}

export interface UserPrivate extends UserPublic {
  email: string;
  status: UserStatus;
  last_login_at: string | null;
  updated_at: string;
  deleted_at: string | null;
}

export interface UpdateMeRequest {
  display_name?: string;
  avatar_url?: string | null;
  bio?: string | null;
}

// ----- Board -----

export interface Board {
  id: string;
  slug: string;
  name: string;
  description: string | null;
  sort_order: number;
  is_archived: boolean;
  thread_count: number;
  created_at: string;
  updated_at: string;
  created_by: string;
  deleted_at: string | null;
}

export interface CreateBoardRequest {
  slug: string;
  name: string;
  description?: string;
  sort_order?: number;
}

export interface UpdateBoardRequest {
  name?: string;
  description?: string | null;
  sort_order?: number;
}

// ----- Thread -----

export type ThreadStatus = 'draft' | 'open' | 'locked' | 'hidden';

export interface ThreadSummary {
  id: string;
  board_id: string;
  title: string;
  status: ThreadStatus;
  is_pinned: boolean;
  post_count: number;
  view_count: number;
  last_post_at: string | null;
  created_at: string;
  created_by: string;
  author?: UserPublic;
  tags?: Tag[];
}

export interface Thread extends ThreadSummary {
  body: string;
  updated_at: string;
  deleted_at: string | null;
}

export interface CreateThreadRequest {
  title: string;
  body: string;
  status?: 'draft' | 'open';
  tag_ids?: string[];
}

export interface UpdateThreadRequest {
  title?: string;
  body?: string;
}

// ----- Post -----

export type PostStatus = 'visible' | 'hidden';

export interface PostParentPreview {
  id: string;
  body: string;
  created_by: string;
  // ⚠ Mock-align 发现的缺口:Post 引用预览需要 author username 展示,API 目前只返 created_by(uuid)
  //   见 README-mock-alignment 末尾 UI/API 不匹配 #4
  author?: UserPublic;
}

export interface Post {
  id: string;
  thread_id: string;
  parent_post_id: string | null;
  body: string;
  status: PostStatus;
  created_at: string;
  updated_at: string;
  created_by: string;
  deleted_at: string | null;
  author?: UserPublic;
  parent_preview?: PostParentPreview | null;
}

export interface CreatePostRequest {
  body: string;
  parent_post_id?: string | null;
}

// ----- Tag -----

export interface Tag {
  id: string;
  slug: string;
  name: string;
  description: string | null;
  usage_count: number;
  created_at: string;
  updated_at: string;
  created_by: string;
  deleted_at: string | null;
}

export interface CreateTagRequest {
  slug: string;
  name: string;
  description?: string;
}

export interface UpdateTagRequest {
  name?: string;
  description?: string | null;
}

// ----- Notification -----

export type NotificationType =
  | 'thread_reply'
  | 'post_reply'
  | 'mention'
  | 'thread_locked'
  | 'thread_hidden'
  | 'board_archived'
  | 'system';

export type NotificationTargetType = 'thread' | 'post' | 'board' | 'user' | 'system';

export interface Notification {
  id: string;
  recipient_id: string;
  actor_id: string | null;
  type: NotificationType;
  target_type: NotificationTargetType;
  target_id: string | null;
  payload: Record<string, unknown>;
  read_at: string | null;
  created_at: string;
  actor?: UserPublic;
}

// ----- Health -----

export interface HealthResponse {
  status: 'ok';
  version: string;
  time?: string;
}
