// @status aligned
// @covers all 51 operationIds from openapi/openapi.yaml
// @based_on openapi/openapi.yaml
// @aligned_at 2026-05-21
//
// 每个 handler 严格按对应业务契约的 R 规则 + ErrorEnvelope 行为返回。
// 数据来自 seeds.ts 的内存数据库;mutation 直接修改这些数组以保持 query 一致性。

import { http, HttpResponse, delay } from 'msw';
import type {
  AuthResponse, TokenPair, ErrorEnvelope,
  UserPrivate, UserPublic, Board, Thread, ThreadSummary, Post, Tag,
  Notification, PaginatedResponse, ThreadStatus,
} from '../api/types';
import {
  users, boards, threads, posts, tags, threadTags, notifications,
  refreshTokens, currentUser, mockState, toPublic, tagsOfThread, userById, uid,
} from './seeds';

// ----- 工具 -----

const API = '/api/v1';

function err(status: number, code: string, message: string): HttpResponse {
  return HttpResponse.json<ErrorEnvelope>(
    { error: { code, message, trace_id: uid('tr').slice(0, 16) } },
    { status }
  );
}

function getAuthedUser(req: Request): UserPrivate | null {
  const auth = req.headers.get('Authorization');
  if (!auth?.startsWith('Bearer ')) return null;
  const token = auth.slice('Bearer '.length);
  if (token === mockState.accessToken) return userById(mockState.authedUserId!) ?? null;
  return null;
}

function requireAuth(req: Request): UserPrivate | HttpResponse {
  const u = getAuthedUser(req);
  if (!u) return err(401, 'UNAUTHENTICATED', 'Missing or invalid token');
  if (u.deleted_at) return err(401, 'UNAUTHENTICATED', 'Account deleted');
  return u;
}

function requireRole(req: Request, allowed: Array<UserPrivate['role']>) {
  const u = requireAuth(req);
  if (u instanceof HttpResponse) return u;
  if (!allowed.includes(u.role)) return err(403, 'FORBIDDEN', 'Insufficient role');
  return u;
}

const slug = (s: string) => s.toLowerCase().replace(/[^a-z0-9-]/g, '-');
const okThread = (t: Thread): Thread => ({
  ...t,
  author: t.created_by ? (() => { const u = userById(t.created_by); return u ? toPublic(u) : undefined; })() : undefined,
  tags: tagsOfThread(t.id),
});
const okThreadSummary = (t: Thread): ThreadSummary => {
  const { body: _body, updated_at: _u, deleted_at: _d, ...rest } = t;
  return {
    ...rest,
    author: rest.created_by ? (() => { const u = userById(rest.created_by); return u ? toPublic(u) : undefined; })() : undefined,
    tags: tagsOfThread(t.id),
  };
};
const okPost = (p: Post, requester: UserPrivate | null): Post => {
  const isOwner = requester && p.created_by === requester.id;
  const isMod = requester && (requester.role === 'moderator' || requester.role === 'admin');
  const masked = (p.status === 'hidden' || p.deleted_at) && !isOwner && !isMod;
  const parent = p.parent_post_id ? posts.find((x) => x.id === p.parent_post_id) : null;
  return {
    ...p,
    body: masked ? (p.deleted_at ? '[已删除]' : '[已隐藏]') : p.body,
    author: (() => { const u = userById(p.created_by); return u ? toPublic(u) : undefined; })(),
    parent_preview: parent
      ? {
          id: parent.id,
          body: parent.status === 'hidden' || parent.deleted_at ? '[已隐藏]' : parent.body.slice(0, 80),
          created_by: parent.created_by,
          author: (() => { const u = userById(parent.created_by); return u ? toPublic(u) : undefined; })(),
        }
      : null,
  };
};

// ============================================================
// auth
// ============================================================

const authHandlers = [
  // registerUser
  http.post(`${API}/auth/register`, async ({ request }) => {
    await delay(120);
    const body = (await request.json()) as { username: string; email: string; password: string; display_name?: string };
    if (!body.username || !/^[a-zA-Z0-9_]+$/.test(body.username) || body.username.length < 3 || body.username.length > 32)
      return err(400, 'INVALID_INPUT', 'Invalid username');
    if (!body.email || !body.email.includes('@')) return err(400, 'INVALID_INPUT', 'Invalid email');
    if (!body.password || body.password.length < 8) return err(400, 'INVALID_INPUT', 'Password too short');
    // R3: username 全局唯一(含软删)
    if (users.some((u) => u.username === body.username)) return err(409, 'USERNAME_TAKEN', 'Username already in use');
    if (users.some((u) => u.email === body.email)) return err(409, 'EMAIL_TAKEN', 'Email already in use');

    const u: UserPrivate = {
      id: uid('u'),
      username: body.username,
      email: body.email,
      display_name: body.display_name || body.username,
      avatar_url: null,
      bio: null,
      role: 'user',
      status: 'active',
      last_login_at: new Date().toISOString(),
      created_at: new Date().toISOString(),
      updated_at: new Date().toISOString(),
      deleted_at: null,
    };
    users.push(u);
    const tokens: TokenPair = {
      access_token: 'mock-access-' + u.id,
      refresh_token: 'mock-refresh-' + u.id,
      expires_in: 900,
      token_type: 'Bearer',
    };
    refreshTokens.set(tokens.refresh_token, { user_id: u.id, revoked: false });
    return HttpResponse.json<AuthResponse>({ user: u, tokens }, { status: 201 });
  }),

  // loginUser
  http.post(`${API}/auth/login`, async ({ request }) => {
    await delay(120);
    const body = (await request.json()) as { identifier: string; password: string };
    const u = users.find((x) => (x.username === body.identifier || x.email === body.identifier) && !x.deleted_at);
    if (!u) return err(401, 'INVALID_CREDENTIALS', 'Invalid username or password');
    if (u.status === 'suspended' || u.status === 'banned')
      return err(403, 'ACCOUNT_DISABLED', 'Account suspended or banned');
    // mock 不校验 password,任何非空即可
    if (!body.password) return err(401, 'INVALID_CREDENTIALS', 'Invalid');
    u.last_login_at = new Date().toISOString();
    const tokens: TokenPair = {
      access_token: 'mock-access-' + u.id,
      refresh_token: 'mock-refresh-' + u.id + '-' + Date.now(),
      expires_in: 900,
      token_type: 'Bearer',
    };
    refreshTokens.set(tokens.refresh_token, { user_id: u.id, revoked: false });
    mockState.authedUserId = u.id;
    mockState.accessToken = tokens.access_token;
    mockState.refreshToken = tokens.refresh_token;
    return HttpResponse.json<AuthResponse>({ user: u, tokens });
  }),

  // refreshToken
  http.post(`${API}/auth/refresh`, async ({ request }) => {
    const body = (await request.json()) as { refresh_token: string };
    const rec = refreshTokens.get(body.refresh_token);
    if (!rec || rec.revoked) return err(401, 'INVALID_REFRESH_TOKEN', 'Refresh token invalid');
    const u = userById(rec.user_id);
    if (!u || u.deleted_at || u.status === 'banned')
      return err(401, 'INVALID_REFRESH_TOKEN', 'Account not active');
    rec.revoked = true;
    const tokens: TokenPair = {
      access_token: 'mock-access-' + u.id + '-' + Date.now(),
      refresh_token: 'mock-refresh-' + u.id + '-' + Date.now(),
      expires_in: 900,
      token_type: 'Bearer',
    };
    refreshTokens.set(tokens.refresh_token, { user_id: u.id, revoked: false });
    mockState.accessToken = tokens.access_token;
    mockState.refreshToken = tokens.refresh_token;
    return HttpResponse.json<TokenPair>(tokens);
  }),

  // logoutUser
  http.post(`${API}/auth/logout`, async ({ request }) => {
    const u = requireAuth(request);
    if (u instanceof HttpResponse) return u;
    const body = (await request.json()) as { refresh_token: string };
    const rec = refreshTokens.get(body.refresh_token);
    if (rec && rec.user_id !== u.id) return err(401, 'UNAUTHENTICATED', 'Token mismatch');
    if (rec) rec.revoked = true;
    return new HttpResponse(null, { status: 204 });
  }),
];

// ============================================================
// users
// ============================================================

const userHandlers = [
  // getMe
  http.get(`${API}/users/me`, async ({ request }) => {
    const u = requireAuth(request);
    if (u instanceof HttpResponse) return u;
    return HttpResponse.json<UserPrivate>(u);
  }),

  // updateMe
  http.patch(`${API}/users/me`, async ({ request }) => {
    const u = requireAuth(request);
    if (u instanceof HttpResponse) return u;
    if (u.status !== 'active') return err(403, 'ACCOUNT_DISABLED', 'Account disabled');
    const body = (await request.json()) as Partial<Pick<UserPrivate, 'display_name' | 'avatar_url' | 'bio'>>;
    if (Object.keys(body).length === 0) return err(400, 'INVALID_INPUT', 'Empty body');
    const allowed = ['display_name', 'avatar_url', 'bio'];
    for (const k of Object.keys(body)) if (!allowed.includes(k)) return err(400, 'INVALID_INPUT', `Field not allowed: ${k}`);
    if (body.display_name !== undefined) {
      const trimmed = body.display_name.trim();
      if (!trimmed || trimmed.length > 50) return err(400, 'INVALID_INPUT', 'Invalid display_name');
      u.display_name = trimmed;
    }
    if (body.avatar_url !== undefined) u.avatar_url = body.avatar_url;
    if (body.bio !== undefined) u.bio = body.bio;
    u.updated_at = new Date().toISOString();
    return HttpResponse.json<UserPrivate>(u);
  }),

  // deleteMe
  http.delete(`${API}/users/me`, async ({ request }) => {
    const u = requireAuth(request);
    if (u instanceof HttpResponse) return u;
    const body = (await request.json()) as { password: string };
    if (!body.password) return err(400, 'INVALID_INPUT', 'Password required');
    // R2: 最后一个 active admin 保护
    if (u.role === 'admin') {
      const liveAdmins = users.filter((x) => x.role === 'admin' && !x.deleted_at);
      if (liveAdmins.length === 1) return err(403, 'LAST_ADMIN_PROTECTED', 'Cannot delete the last admin');
    }
    u.deleted_at = new Date().toISOString();
    mockState.authedUserId = null;
    return HttpResponse.json<UserPrivate>(u);
  }),

  // userMentionLookup — GET /users?q=
  http.get(`${API}/users`, async ({ request }) => {
    const url = new URL(request.url);
    const q = url.searchParams.get('q');
    if (!q || q.length < 1 || q.length > 32) return err(400, 'INVALID_INPUT', 'q required');
    const limit = Math.min(parseInt(url.searchParams.get('limit') ?? '10', 10) || 10, 10);
    const ql = q.toLowerCase();
    const hits = users
      .filter((u) => u.status === 'active' && !u.deleted_at && u.username.toLowerCase().startsWith(ql))
      .slice(0, limit)
      .map(toPublic);
    return HttpResponse.json<UserPublic[]>(hits);
  }),

  // getUserByUsername — GET /users/{username}
  http.get(`${API}/users/:username`, ({ params }) => {
    const u = users.find((x) => x.username === params.username);
    if (!u || u.deleted_at || u.status === 'banned') return err(404, 'USER_NOT_FOUND', 'User not found');
    return HttpResponse.json<UserPublic>(toPublic(u));
  }),

  // listUserThreads — GET /users/{username}/threads
  http.get(`${API}/users/:username/threads`, ({ request, params }) => {
    const u = users.find((x) => x.username === params.username);
    if (!u || u.deleted_at || u.status === 'banned') return err(404, 'USER_NOT_FOUND', 'User not found');
    const url = new URL(request.url);
    const limit = Math.min(parseInt(url.searchParams.get('limit') ?? '20', 10) || 20, 50);
    // R2/R3: 仅 open|locked,排除 draft/hidden/软删
    const list = threads
      .filter((t) => t.created_by === u.id && !t.deleted_at && (t.status === 'open' || t.status === 'locked'))
      .sort((a, b) => b.created_at.localeCompare(a.created_at))
      .slice(0, limit);
    return HttpResponse.json<PaginatedResponse<ThreadSummary>>({
      items: list.map(okThreadSummary),
      pagination: { next_cursor: null, has_more: false },
    });
  }),

  // setUserStatus — PUT /admin/users/{id}/status
  http.put(`${API}/admin/users/:id/status`, async ({ request, params }) => {
    const actor = requireRole(request, ['moderator', 'admin']);
    if (actor instanceof HttpResponse) return actor;
    const target = users.find((u) => u.id === params.id);
    if (!target || target.deleted_at) return err(404, 'USER_NOT_FOUND', 'User not found');
    if (target.id === actor.id) return err(403, 'SELF_TARGET_NOT_ALLOWED', 'Cannot target self');
    const body = (await request.json()) as { status: 'active' | 'suspended' | 'banned'; reason?: string };
    if (!['active', 'suspended', 'banned'].includes(body.status)) return err(400, 'INVALID_INPUT', 'Invalid status');
    if (actor.role === 'moderator' && (target.role === 'moderator' || target.role === 'admin'))
      return err(403, 'FORBIDDEN', 'Moderator cannot moderate mod/admin');
    if (actor.role === 'moderator' && body.status === 'banned')
      return err(422, 'ILLEGAL_STATE_TRANSITION', 'Moderator cannot ban');
    target.status = body.status;
    target.updated_at = new Date().toISOString();
    return HttpResponse.json<UserPublic>(toPublic(target));
  }),

  // setUserRole — PUT /admin/users/{id}/role
  http.put(`${API}/admin/users/:id/role`, async ({ request, params }) => {
    const actor = requireRole(request, ['admin']);
    if (actor instanceof HttpResponse) return actor;
    const target = users.find((u) => u.id === params.id);
    if (!target || target.deleted_at) return err(404, 'USER_NOT_FOUND', 'User not found');
    if (target.id === actor.id) return err(403, 'SELF_TARGET_NOT_ALLOWED', 'Cannot change own role');
    const body = (await request.json()) as { role: 'user' | 'moderator' | 'admin' };
    if (!['user', 'moderator', 'admin'].includes(body.role)) return err(400, 'INVALID_INPUT', 'Invalid role');
    // R4: 最后一个 admin 保护
    if (target.role === 'admin' && body.role !== 'admin') {
      const liveAdmins = users.filter((u) => u.role === 'admin' && !u.deleted_at);
      if (liveAdmins.length === 1) return err(422, 'LAST_ADMIN_PROTECTED', 'Cannot demote the last admin');
    }
    target.role = body.role;
    target.updated_at = new Date().toISOString();
    return HttpResponse.json<UserPublic>(toPublic(target));
  }),
];

// ============================================================
// boards
// ============================================================

const boardHandlers = [
  // listBoards
  http.get(`${API}/boards`, ({ request }) => {
    const url = new URL(request.url);
    const includeArchived = url.searchParams.get('include_archived') === 'true';
    const actor = getAuthedUser(request);
    const canSeeArchived = includeArchived && actor && (actor.role === 'moderator' || actor.role === 'admin');
    const list = boards
      .filter((b) => !b.deleted_at && (canSeeArchived || !b.is_archived))
      .sort((a, b) => a.sort_order - b.sort_order || a.created_at.localeCompare(b.created_at));
    return HttpResponse.json<Board[]>(list);
  }),

  // createBoard
  http.post(`${API}/boards`, async ({ request }) => {
    const actor = requireRole(request, ['admin']);
    if (actor instanceof HttpResponse) return actor;
    const body = (await request.json()) as { slug: string; name: string; description?: string; sort_order?: number };
    if (!body.slug || !/^[a-z0-9-]+$/.test(body.slug) || body.slug.length < 3 || body.slug.length > 32)
      return err(400, 'INVALID_INPUT', 'Invalid slug');
    if (!body.name || body.name.length > 50) return err(400, 'INVALID_INPUT', 'Invalid name');
    if (boards.some((b) => b.slug === body.slug)) return err(409, 'BOARD_SLUG_TAKEN', 'Slug already in use');
    const b: Board = {
      id: uid('b'),
      slug: body.slug,
      name: body.name,
      description: body.description ?? null,
      sort_order: body.sort_order ?? 0,
      is_archived: false,
      thread_count: 0,
      created_at: new Date().toISOString(),
      updated_at: new Date().toISOString(),
      created_by: actor.id,
      deleted_at: null,
    };
    boards.push(b);
    return HttpResponse.json<Board>(b, { status: 201 });
  }),

  // getBoard
  http.get(`${API}/boards/:slug`, ({ params }) => {
    const b = boards.find((x) => x.slug === params.slug && !x.deleted_at);
    if (!b) return err(404, 'BOARD_NOT_FOUND', 'Board not found');
    return HttpResponse.json<Board>(b);
  }),

  // updateBoard
  http.patch(`${API}/boards/:id`, async ({ request, params }) => {
    const actor = requireRole(request, ['moderator', 'admin']);
    if (actor instanceof HttpResponse) return actor;
    const b = boards.find((x) => x.id === params.id && !x.deleted_at);
    if (!b) return err(404, 'BOARD_NOT_FOUND', 'Board not found');
    const body = (await request.json()) as { name?: string; description?: string | null; sort_order?: number };
    if (Object.keys(body).length === 0) return err(400, 'INVALID_INPUT', 'Empty body');
    const allowed = ['name', 'description', 'sort_order'];
    for (const k of Object.keys(body)) if (!allowed.includes(k)) return err(400, 'INVALID_INPUT', `Field not allowed: ${k}`);
    if (body.name !== undefined) b.name = body.name;
    if (body.description !== undefined) b.description = body.description;
    if (body.sort_order !== undefined) b.sort_order = body.sort_order;
    b.updated_at = new Date().toISOString();
    return HttpResponse.json<Board>(b);
  }),

  // deleteBoard
  http.delete(`${API}/boards/:id`, ({ request, params }) => {
    const actor = requireRole(request, ['admin']);
    if (actor instanceof HttpResponse) return actor;
    const b = boards.find((x) => x.id === params.id && !x.deleted_at);
    if (!b) return err(404, 'BOARD_NOT_FOUND', 'Board not found');
    b.deleted_at = new Date().toISOString();
    return HttpResponse.json<Board>(b);
  }),

  // archiveBoard
  http.post(`${API}/boards/:id/archive`, ({ request, params }) => {
    const actor = requireRole(request, ['moderator', 'admin']);
    if (actor instanceof HttpResponse) return actor;
    const b = boards.find((x) => x.id === params.id && !x.deleted_at);
    if (!b) return err(404, 'BOARD_NOT_FOUND', 'Board not found');
    b.is_archived = true;
    b.updated_at = new Date().toISOString();
    return HttpResponse.json<Board>(b);
  }),

  // unarchiveBoard
  http.post(`${API}/boards/:id/unarchive`, ({ request, params }) => {
    const actor = requireRole(request, ['moderator', 'admin']);
    if (actor instanceof HttpResponse) return actor;
    const b = boards.find((x) => x.id === params.id && !x.deleted_at);
    if (!b) return err(404, 'BOARD_NOT_FOUND', 'Board not found');
    b.is_archived = false;
    b.updated_at = new Date().toISOString();
    return HttpResponse.json<Board>(b);
  }),
];

// ============================================================
// threads
// ============================================================

function sortThreadsForBoard(list: Thread[]): Thread[] {
  return [...list].sort((a, b) => {
    if (a.is_pinned !== b.is_pinned) return a.is_pinned ? -1 : 1;
    const al = a.last_post_at ?? a.created_at;
    const bl = b.last_post_at ?? b.created_at;
    return bl.localeCompare(al);
  });
}

const threadHandlers = [
  // createThread
  http.post(`${API}/boards/:slug/threads`, async ({ request, params }) => {
    const actor = requireAuth(request);
    if (actor instanceof HttpResponse) return actor;
    if (actor.status !== 'active') return err(403, 'ACCOUNT_DISABLED', 'Account disabled');
    const board = boards.find((b) => b.slug === params.slug && !b.deleted_at);
    if (!board) return err(404, 'BOARD_NOT_FOUND', 'Board not found');
    if (board.is_archived) return err(403, 'BOARD_ARCHIVED', 'Board is archived');
    const body = (await request.json()) as { title: string; body: string; status?: 'draft' | 'open'; tag_ids?: string[] };
    if (!body.title?.trim() || body.title.length > 200) return err(400, 'INVALID_INPUT', 'Invalid title');
    if (!body.body || body.body.length > 50000) return err(400, 'INVALID_INPUT', 'Invalid body');
    const status: ThreadStatus = body.status ?? 'open';
    if (body.tag_ids && body.tag_ids.length > 5) return err(422, 'TAG_LIMIT_EXCEEDED', 'Max 5 tags');
    for (const tid of body.tag_ids ?? []) {
      const t = tags.find((x) => x.id === tid && !x.deleted_at);
      if (!t) return err(422, 'INVALID_TAG', `Tag not found: ${tid}`);
    }
    const t: Thread = {
      id: uid('th'),
      board_id: board.id,
      title: body.title.trim(),
      body: body.body,
      status,
      is_pinned: false,
      post_count: 0,
      view_count: 0,
      last_post_at: null,
      created_at: new Date().toISOString(),
      updated_at: new Date().toISOString(),
      created_by: actor.id,
      deleted_at: null,
    };
    threads.push(t);
    for (const tid of body.tag_ids ?? []) threadTags.push({ thread_id: t.id, tag_id: tid });
    if (status === 'open') board.thread_count += 1;
    return HttpResponse.json<Thread>(okThread(t), { status: 201 });
  }),

  // listBoardThreads
  http.get(`${API}/boards/:slug/threads`, ({ request, params }) => {
    const url = new URL(request.url);
    const board = boards.find((b) => b.slug === params.slug && !b.deleted_at);
    if (!board) return err(404, 'BOARD_NOT_FOUND', 'Board not found');
    const tagSlug = url.searchParams.get('tag');
    const limit = Math.min(parseInt(url.searchParams.get('limit') ?? '20', 10) || 20, 50);
    let list = threads.filter((t) => t.board_id === board.id && !t.deleted_at && (t.status === 'open' || t.status === 'locked'));
    if (tagSlug) {
      const tag = tags.find((x) => x.slug === tagSlug && !x.deleted_at);
      if (tag) {
        const tagThreadIds = new Set(threadTags.filter((tt) => tt.tag_id === tag.id).map((tt) => tt.thread_id));
        list = list.filter((t) => tagThreadIds.has(t.id));
      } else {
        list = [];
      }
    }
    list = sortThreadsForBoard(list).slice(0, limit);
    return HttpResponse.json<PaginatedResponse<ThreadSummary>>({
      items: list.map(okThreadSummary),
      pagination: { next_cursor: null, has_more: false },
    });
  }),

  // listMyThreads — 注意:必须放在 /threads/:id 之前,但用 /users/me/threads 路径不会冲突
  http.get(`${API}/users/me/threads`, ({ request }) => {
    const actor = requireAuth(request);
    if (actor instanceof HttpResponse) return actor;
    const url = new URL(request.url);
    const statusFilter = url.searchParams.get('status') as ThreadStatus | null;
    const limit = Math.min(parseInt(url.searchParams.get('limit') ?? '20', 10) || 20, 50);
    let list = threads.filter((t) => t.created_by === actor.id && !t.deleted_at);
    if (statusFilter) list = list.filter((t) => t.status === statusFilter);
    list = list.sort((a, b) => b.created_at.localeCompare(a.created_at)).slice(0, limit);
    return HttpResponse.json<PaginatedResponse<ThreadSummary>>({
      items: list.map(okThreadSummary),
      pagination: { next_cursor: null, has_more: false },
    });
  }),

  // getThread
  http.get(`${API}/threads/:id`, ({ request, params }) => {
    const t = threads.find((x) => x.id === params.id && !x.deleted_at);
    if (!t) return err(404, 'THREAD_NOT_FOUND', 'Thread not found');
    const actor = getAuthedUser(request);
    const isAuthor = actor && t.created_by === actor.id;
    const isMod = actor && (actor.role === 'moderator' || actor.role === 'admin');
    if ((t.status === 'draft' || t.status === 'hidden') && !isAuthor && !isMod)
      return err(404, 'THREAD_NOT_FOUND', 'Thread not found');
    t.view_count += 1;
    return HttpResponse.json<Thread>(okThread(t));
  }),

  // updateThread
  http.patch(`${API}/threads/:id`, async ({ request, params }) => {
    const actor = requireAuth(request);
    if (actor instanceof HttpResponse) return actor;
    const t = threads.find((x) => x.id === params.id && !x.deleted_at);
    if (!t) return err(404, 'THREAD_NOT_FOUND', 'Thread not found');
    const isAuthor = t.created_by === actor.id;
    const isMod = actor.role === 'moderator' || actor.role === 'admin';
    if (!isAuthor && !isMod) return err(403, 'FORBIDDEN', 'Not allowed');
    const body = (await request.json()) as { title?: string; body?: string };
    if (Object.keys(body).length === 0) return err(400, 'INVALID_INPUT', 'Empty body');
    if (body.title !== undefined) {
      if (!body.title.trim() || body.title.length > 200) return err(400, 'INVALID_INPUT', 'Invalid title');
      t.title = body.title.trim();
    }
    if (body.body !== undefined) {
      if (!body.body || body.body.length > 50000) return err(400, 'INVALID_INPUT', 'Invalid body');
      t.body = body.body;
    }
    t.updated_at = new Date().toISOString();
    return HttpResponse.json<Thread>(okThread(t));
  }),

  // deleteThread
  http.delete(`${API}/threads/:id`, ({ request, params }) => {
    const actor = requireAuth(request);
    if (actor instanceof HttpResponse) return actor;
    const t = threads.find((x) => x.id === params.id && !x.deleted_at);
    if (!t) return err(404, 'THREAD_NOT_FOUND', 'Thread not found');
    const isAuthor = t.created_by === actor.id;
    const isMod = actor.role === 'moderator' || actor.role === 'admin';
    if (!isAuthor && !isMod) return err(403, 'FORBIDDEN', 'Not allowed');
    const prior = t.status;
    t.deleted_at = new Date().toISOString();
    if (prior !== 'draft') {
      const b = boards.find((x) => x.id === t.board_id);
      if (b) b.thread_count = Math.max(0, b.thread_count - 1);
    }
    return HttpResponse.json<Thread>(okThread(t));
  }),

  // publishThread
  http.post(`${API}/threads/:id/publish`, ({ request, params }) => {
    const actor = requireAuth(request);
    if (actor instanceof HttpResponse) return actor;
    const t = threads.find((x) => x.id === params.id && !x.deleted_at);
    if (!t) return err(404, 'THREAD_NOT_FOUND', 'Thread not found');
    if (t.created_by !== actor.id) return err(403, 'FORBIDDEN', 'Only author can publish');
    if (actor.status !== 'active') return err(403, 'ACCOUNT_DISABLED', 'Account disabled');
    if (t.status === 'open') return HttpResponse.json<Thread>(okThread(t));
    if (t.status !== 'draft') return err(422, 'ILLEGAL_STATE_TRANSITION', 'Cannot publish');
    t.status = 'open';
    t.updated_at = new Date().toISOString();
    const b = boards.find((x) => x.id === t.board_id);
    if (b) b.thread_count += 1;
    return HttpResponse.json<Thread>(okThread(t));
  }),

  // lockThread
  http.post(`${API}/threads/:id/lock`, ({ request, params }) => {
    const actor = requireRole(request, ['moderator', 'admin']);
    if (actor instanceof HttpResponse) return actor;
    const t = threads.find((x) => x.id === params.id && !x.deleted_at);
    if (!t) return err(404, 'THREAD_NOT_FOUND', 'Thread not found');
    if (t.status === 'locked') return HttpResponse.json<Thread>(okThread(t));
    if (t.status !== 'open') return err(422, 'ILLEGAL_STATE_TRANSITION', 'Cannot lock');
    t.status = 'locked';
    t.updated_at = new Date().toISOString();
    return HttpResponse.json<Thread>(okThread(t));
  }),

  // unlockThread
  http.post(`${API}/threads/:id/unlock`, ({ request, params }) => {
    const actor = requireRole(request, ['moderator', 'admin']);
    if (actor instanceof HttpResponse) return actor;
    const t = threads.find((x) => x.id === params.id && !x.deleted_at);
    if (!t) return err(404, 'THREAD_NOT_FOUND', 'Thread not found');
    if (t.status === 'open') return HttpResponse.json<Thread>(okThread(t));
    if (t.status !== 'locked') return err(422, 'ILLEGAL_STATE_TRANSITION', 'Cannot unlock');
    t.status = 'open';
    t.updated_at = new Date().toISOString();
    return HttpResponse.json<Thread>(okThread(t));
  }),

  // hideThread
  http.post(`${API}/threads/:id/hide`, ({ request, params }) => {
    const actor = requireAuth(request);
    if (actor instanceof HttpResponse) return actor;
    const t = threads.find((x) => x.id === params.id && !x.deleted_at);
    if (!t) return err(404, 'THREAD_NOT_FOUND', 'Thread not found');
    const isAuthor = t.created_by === actor.id;
    const isMod = actor.role === 'moderator' || actor.role === 'admin';
    if (!isAuthor && !isMod) return err(403, 'FORBIDDEN', 'Not allowed');
    if (t.status === 'hidden') return HttpResponse.json<Thread>(okThread(t));
    if (t.status === 'draft') return err(422, 'ILLEGAL_STATE_TRANSITION', 'Cannot hide draft');
    t.status = 'hidden';
    t.is_pinned = false;
    t.updated_at = new Date().toISOString();
    return HttpResponse.json<Thread>(okThread(t));
  }),

  // unhideThread
  http.post(`${API}/threads/:id/unhide`, ({ request, params }) => {
    const actor = requireRole(request, ['moderator', 'admin']);
    if (actor instanceof HttpResponse) return actor;
    const t = threads.find((x) => x.id === params.id && !x.deleted_at);
    if (!t) return err(404, 'THREAD_NOT_FOUND', 'Thread not found');
    if (t.status === 'open') return HttpResponse.json<Thread>(okThread(t));
    if (t.status !== 'hidden') return err(422, 'ILLEGAL_STATE_TRANSITION', 'Cannot unhide');
    t.status = 'open';
    t.updated_at = new Date().toISOString();
    return HttpResponse.json<Thread>(okThread(t));
  }),

  // pinThread
  http.post(`${API}/threads/:id/pin`, ({ request, params }) => {
    const actor = requireRole(request, ['moderator', 'admin']);
    if (actor instanceof HttpResponse) return actor;
    const t = threads.find((x) => x.id === params.id && !x.deleted_at);
    if (!t) return err(404, 'THREAD_NOT_FOUND', 'Thread not found');
    if (t.status !== 'open') return err(422, 'ILLEGAL_PIN_STATE', 'Only open threads can be pinned');
    t.is_pinned = true;
    t.updated_at = new Date().toISOString();
    return HttpResponse.json<Thread>(okThread(t));
  }),

  // unpinThread
  http.post(`${API}/threads/:id/unpin`, ({ request, params }) => {
    const actor = requireRole(request, ['moderator', 'admin']);
    if (actor instanceof HttpResponse) return actor;
    const t = threads.find((x) => x.id === params.id && !x.deleted_at);
    if (!t) return err(404, 'THREAD_NOT_FOUND', 'Thread not found');
    t.is_pinned = false;
    t.updated_at = new Date().toISOString();
    return HttpResponse.json<Thread>(okThread(t));
  }),

  // attachThreadTag
  http.post(`${API}/threads/:id/tags`, async ({ request, params }) => {
    const actor = requireAuth(request);
    if (actor instanceof HttpResponse) return actor;
    const t = threads.find((x) => x.id === params.id && !x.deleted_at);
    if (!t) return err(404, 'THREAD_NOT_FOUND', 'Thread not found');
    const isAuthor = t.created_by === actor.id;
    const isMod = actor.role === 'moderator' || actor.role === 'admin';
    if (!isAuthor && !isMod) return err(403, 'FORBIDDEN', 'Not allowed');
    if (t.status === 'draft') return err(422, 'DRAFT_CANNOT_TAG', 'Cannot tag a draft thread');
    const body = (await request.json()) as { tag_id: string };
    const tag = tags.find((x) => x.id === body.tag_id && !x.deleted_at);
    if (!tag) return err(422, 'INVALID_TAG', 'Tag not found or soft-deleted');
    const existing = threadTags.some((tt) => tt.thread_id === t.id && tt.tag_id === tag.id);
    if (!existing) {
      const count = threadTags.filter((tt) => tt.thread_id === t.id).length;
      if (count >= 5) return err(422, 'TAG_LIMIT_EXCEEDED', 'Max 5 tags per thread');
      threadTags.push({ thread_id: t.id, tag_id: tag.id });
      tag.usage_count += 1;
    }
    return HttpResponse.json<Thread>(okThread(t));
  }),

  // detachThreadTag
  http.delete(`${API}/threads/:id/tags/:tag_id`, ({ request, params }) => {
    const actor = requireAuth(request);
    if (actor instanceof HttpResponse) return actor;
    const t = threads.find((x) => x.id === params.id && !x.deleted_at);
    if (!t) return err(404, 'THREAD_NOT_FOUND', 'Thread not found');
    const isAuthor = t.created_by === actor.id;
    const isMod = actor.role === 'moderator' || actor.role === 'admin';
    if (!isAuthor && !isMod) return err(403, 'FORBIDDEN', 'Not allowed');
    const idx = threadTags.findIndex((tt) => tt.thread_id === t.id && tt.tag_id === params.tag_id);
    if (idx >= 0) {
      threadTags.splice(idx, 1);
      const tag = tags.find((x) => x.id === params.tag_id);
      if (tag) tag.usage_count = Math.max(0, tag.usage_count - 1);
    }
    return HttpResponse.json<Thread>(okThread(t));
  }),
];

// ============================================================
// posts
// ============================================================

const postHandlers = [
  // createPost
  http.post(`${API}/threads/:id/posts`, async ({ request, params }) => {
    const actor = requireAuth(request);
    if (actor instanceof HttpResponse) return actor;
    if (actor.status !== 'active') return err(403, 'ACCOUNT_DISABLED', 'Account disabled');
    const t = threads.find((x) => x.id === params.id && !x.deleted_at);
    if (!t) return err(404, 'THREAD_NOT_FOUND', 'Thread not found');
    if (t.status !== 'open') return err(403, 'THREAD_NOT_OPEN', 'Thread not open');
    const body = (await request.json()) as { body: string; parent_post_id?: string | null };
    if (!body.body || body.body.length > 20000) return err(400, 'INVALID_INPUT', 'Invalid body');
    if (body.parent_post_id) {
      const parent = posts.find((p) => p.id === body.parent_post_id && !p.deleted_at);
      if (!parent || parent.thread_id !== t.id) return err(422, 'INVALID_PARENT', 'Parent post must be in same thread');
    }
    const p: Post = {
      id: uid('p'),
      thread_id: t.id,
      parent_post_id: body.parent_post_id ?? null,
      body: body.body,
      status: 'visible',
      created_at: new Date().toISOString(),
      updated_at: new Date().toISOString(),
      created_by: actor.id,
      deleted_at: null,
    };
    posts.push(p);
    t.post_count += 1;
    t.last_post_at = p.created_at;
    return HttpResponse.json<Post>(okPost(p, actor), { status: 201 });
  }),

  // listThreadPosts
  http.get(`${API}/threads/:id/posts`, ({ request, params }) => {
    const t = threads.find((x) => x.id === params.id && !x.deleted_at);
    if (!t) return err(404, 'THREAD_NOT_FOUND', 'Thread not found');
    const actor = getAuthedUser(request);
    const isAuthor = actor && t.created_by === actor.id;
    const isMod = actor && (actor.role === 'moderator' || actor.role === 'admin');
    if ((t.status === 'draft' || t.status === 'hidden') && !isAuthor && !isMod)
      return err(404, 'THREAD_NOT_FOUND', 'Thread not found');
    const list = posts
      .filter((p) => p.thread_id === t.id)
      .sort((a, b) => a.created_at.localeCompare(b.created_at))
      .map((p) => okPost(p, actor));
    return HttpResponse.json<PaginatedResponse<Post>>({
      items: list,
      pagination: { next_cursor: null, has_more: false },
    });
  }),

  // getPost
  http.get(`${API}/posts/:id`, ({ request, params }) => {
    const p = posts.find((x) => x.id === params.id);
    if (!p) return err(404, 'POST_NOT_FOUND', 'Post not found');
    const t = threads.find((x) => x.id === p.thread_id);
    if (!t || t.deleted_at) return err(404, 'POST_NOT_FOUND', 'Thread missing');
    const actor = getAuthedUser(request);
    const isAuthor = actor && t.created_by === actor.id;
    const isMod = actor && (actor.role === 'moderator' || actor.role === 'admin');
    if ((t.status === 'draft' || t.status === 'hidden') && !isAuthor && !isMod)
      return err(404, 'POST_NOT_FOUND', 'Post not found');
    return HttpResponse.json<Post>(okPost(p, actor));
  }),

  // updatePost
  http.patch(`${API}/posts/:id`, async ({ request, params }) => {
    const actor = requireAuth(request);
    if (actor instanceof HttpResponse) return actor;
    const p = posts.find((x) => x.id === params.id && !x.deleted_at);
    if (!p) return err(404, 'POST_NOT_FOUND', 'Post not found');
    if (p.created_by !== actor.id) return err(403, 'FORBIDDEN', 'Only author can edit');
    if (actor.status !== 'active') return err(403, 'ACCOUNT_DISABLED', 'Account disabled');
    const body = (await request.json()) as { body: string };
    if (!body.body || body.body.length > 20000) return err(400, 'INVALID_INPUT', 'Invalid body');
    p.body = body.body;
    p.updated_at = new Date().toISOString();
    return HttpResponse.json<Post>(okPost(p, actor));
  }),

  // hidePost
  http.post(`${API}/posts/:id/hide`, ({ request, params }) => {
    const actor = requireAuth(request);
    if (actor instanceof HttpResponse) return actor;
    const p = posts.find((x) => x.id === params.id && !x.deleted_at);
    if (!p) return err(404, 'POST_NOT_FOUND', 'Post not found');
    const isAuthor = p.created_by === actor.id;
    const isMod = actor.role === 'moderator' || actor.role === 'admin';
    if (!isAuthor && !isMod) return err(403, 'FORBIDDEN', 'Not allowed');
    p.status = 'hidden';
    p.updated_at = new Date().toISOString();
    return HttpResponse.json<Post>(okPost(p, actor));
  }),

  // unhidePost
  http.post(`${API}/posts/:id/unhide`, ({ request, params }) => {
    const actor = requireRole(request, ['moderator', 'admin']);
    if (actor instanceof HttpResponse) return actor;
    const p = posts.find((x) => x.id === params.id && !x.deleted_at);
    if (!p) return err(404, 'POST_NOT_FOUND', 'Post not found');
    p.status = 'visible';
    p.updated_at = new Date().toISOString();
    return HttpResponse.json<Post>(okPost(p, actor));
  }),

  // deletePost
  http.delete(`${API}/posts/:id`, ({ request, params }) => {
    const actor = requireAuth(request);
    if (actor instanceof HttpResponse) return actor;
    const p = posts.find((x) => x.id === params.id && !x.deleted_at);
    if (!p) return err(404, 'POST_NOT_FOUND', 'Post not found');
    const isAuthor = p.created_by === actor.id;
    const isMod = actor.role === 'moderator' || actor.role === 'admin';
    if (!isAuthor && !isMod) return err(403, 'FORBIDDEN', 'Not allowed');
    p.deleted_at = new Date().toISOString();
    const t = threads.find((x) => x.id === p.thread_id);
    if (t) t.post_count = Math.max(0, t.post_count - 1);
    return HttpResponse.json<Post>(okPost(p, actor));
  }),
];

// ============================================================
// tags
// ============================================================

const tagHandlers = [
  // listTags
  http.get(`${API}/tags`, ({ request }) => {
    const url = new URL(request.url);
    const sort = (url.searchParams.get('sort') ?? 'usage_count') as 'usage_count' | 'created_at' | 'name';
    const q = url.searchParams.get('q')?.toLowerCase();
    const limit = Math.min(parseInt(url.searchParams.get('limit') ?? '20', 10) || 20, 50);
    let list = tags.filter((t) => !t.deleted_at);
    if (q) list = list.filter((t) => t.name.toLowerCase().includes(q) || t.slug.toLowerCase().startsWith(q));
    list = list.sort((a, b) => {
      if (sort === 'usage_count') return b.usage_count - a.usage_count;
      if (sort === 'created_at') return b.created_at.localeCompare(a.created_at);
      return a.name.localeCompare(b.name);
    });
    return HttpResponse.json<PaginatedResponse<Tag>>({
      items: list.slice(0, limit),
      pagination: { next_cursor: null, has_more: false },
    });
  }),

  // createTag
  http.post(`${API}/tags`, async ({ request }) => {
    const actor = requireAuth(request);
    if (actor instanceof HttpResponse) return actor;
    if (actor.status !== 'active') return err(403, 'ACCOUNT_DISABLED', 'Account disabled');
    const body = (await request.json()) as { slug: string; name: string; description?: string };
    if (!body.slug || !/^[a-z0-9-]+$/.test(body.slug) || body.slug.length < 2 || body.slug.length > 32)
      return err(400, 'INVALID_INPUT', 'Invalid slug');
    if (!body.name?.trim() || body.name.length > 50) return err(400, 'INVALID_INPUT', 'Invalid name');
    if (tags.some((t) => t.slug === body.slug && !t.deleted_at)) return err(409, 'TAG_SLUG_TAKEN', 'Slug taken');
    const t: Tag = {
      id: uid('tg'),
      slug: body.slug,
      name: body.name.trim(),
      description: body.description ?? null,
      usage_count: 0,
      created_at: new Date().toISOString(),
      updated_at: new Date().toISOString(),
      created_by: actor.id,
      deleted_at: null,
    };
    tags.push(t);
    return HttpResponse.json<Tag>(t, { status: 201 });
  }),

  // getTag
  http.get(`${API}/tags/:slug`, ({ params }) => {
    const t = tags.find((x) => x.slug === params.slug && !x.deleted_at);
    if (!t) return err(404, 'TAG_NOT_FOUND', 'Tag not found');
    return HttpResponse.json<Tag>(t);
  }),

  // updateTag
  http.patch(`${API}/tags/:id`, async ({ request, params }) => {
    const actor = requireRole(request, ['moderator', 'admin']);
    if (actor instanceof HttpResponse) return actor;
    const t = tags.find((x) => x.id === params.id && !x.deleted_at);
    if (!t) return err(404, 'TAG_NOT_FOUND', 'Tag not found');
    const body = (await request.json()) as { name?: string; description?: string | null };
    if (Object.keys(body).length === 0) return err(400, 'INVALID_INPUT', 'Empty body');
    const allowed = ['name', 'description'];
    for (const k of Object.keys(body)) if (!allowed.includes(k)) return err(400, 'INVALID_INPUT', `Field not allowed: ${k}`);
    if (body.name !== undefined) t.name = body.name;
    if (body.description !== undefined) t.description = body.description;
    t.updated_at = new Date().toISOString();
    return HttpResponse.json<Tag>(t);
  }),

  // deleteTag
  http.delete(`${API}/tags/:id`, ({ request, params }) => {
    const actor = requireRole(request, ['moderator', 'admin']);
    if (actor instanceof HttpResponse) return actor;
    const t = tags.find((x) => x.id === params.id && !x.deleted_at);
    if (!t) return err(404, 'TAG_NOT_FOUND', 'Tag not found');
    t.deleted_at = new Date().toISOString();
    return HttpResponse.json<Tag>(t);
  }),

  // listTagThreads
  http.get(`${API}/tags/:slug/threads`, ({ params }) => {
    const t = tags.find((x) => x.slug === params.slug && !x.deleted_at);
    if (!t) return err(404, 'TAG_NOT_FOUND', 'Tag not found');
    const threadIds = new Set(threadTags.filter((tt) => tt.tag_id === t.id).map((tt) => tt.thread_id));
    const list = threads
      .filter((th) => threadIds.has(th.id) && !th.deleted_at && (th.status === 'open' || th.status === 'locked'))
      .sort((a, b) => {
        if (a.is_pinned !== b.is_pinned) return a.is_pinned ? -1 : 1;
        const al = a.last_post_at ?? a.created_at;
        const bl = b.last_post_at ?? b.created_at;
        return bl.localeCompare(al);
      });
    return HttpResponse.json<PaginatedResponse<ThreadSummary>>({
      items: list.map(okThreadSummary),
      pagination: { next_cursor: null, has_more: false },
    });
  }),
];

// ============================================================
// notifications
// ============================================================

const notificationHandlers = [
  // listNotifications
  http.get(`${API}/notifications`, ({ request }) => {
    const actor = requireAuth(request);
    if (actor instanceof HttpResponse) return actor;
    const url = new URL(request.url);
    const onlyUnread = url.searchParams.get('only_unread') === 'true';
    const limit = Math.min(parseInt(url.searchParams.get('limit') ?? '20', 10) || 20, 50);
    let list = notifications.filter((n) => n.recipient_id === actor.id);
    if (onlyUnread) list = list.filter((n) => !n.read_at);
    list = list.sort((a, b) => {
      if (!a.read_at && b.read_at) return -1;
      if (a.read_at && !b.read_at) return 1;
      return b.created_at.localeCompare(a.created_at);
    });
    const items = list.slice(0, limit).map((n) => ({
      ...n,
      actor: n.actor_id ? (() => { const u = userById(n.actor_id!); return u ? toPublic(u) : undefined; })() : undefined,
    }));
    return HttpResponse.json<PaginatedResponse<Notification>>({
      items,
      pagination: { next_cursor: null, has_more: false },
    });
  }),

  // getUnreadNotificationCount
  http.get(`${API}/notifications/unread-count`, ({ request }) => {
    const actor = requireAuth(request);
    if (actor instanceof HttpResponse) return actor;
    const unread_count = notifications.filter((n) => n.recipient_id === actor.id && !n.read_at).length;
    return HttpResponse.json({ unread_count });
  }),

  // markNotificationRead
  http.post(`${API}/notifications/:id/read`, ({ request, params }) => {
    const actor = requireAuth(request);
    if (actor instanceof HttpResponse) return actor;
    const n = notifications.find((x) => x.id === params.id);
    if (!n) return err(404, 'NOTIFICATION_NOT_FOUND', 'Notification not found');
    if (n.recipient_id !== actor.id) return err(403, 'FORBIDDEN', 'Not your notification');
    if (!n.read_at) n.read_at = new Date().toISOString();
    return HttpResponse.json<Notification>(n);
  }),

  // markAllNotificationsRead
  http.post(`${API}/notifications/read-all`, ({ request }) => {
    const actor = requireAuth(request);
    if (actor instanceof HttpResponse) return actor;
    const now = new Date().toISOString();
    let marked = 0;
    for (const n of notifications) {
      if (n.recipient_id === actor.id && !n.read_at) {
        n.read_at = now;
        marked++;
      }
    }
    return HttpResponse.json({ marked_count: marked });
  }),
];

// ============================================================
// system
// ============================================================

const systemHandlers = [
  http.get(`${API}/healthz`, () => HttpResponse.json({ status: 'ok', version: '1.0.0-mock', time: new Date().toISOString() })),
];

// ============================================================
// export
// ============================================================

export const handlers = [
  ...authHandlers,
  ...userHandlers,
  ...boardHandlers,
  ...threadHandlers,
  ...postHandlers,
  ...tagHandlers,
  ...notificationHandlers,
  ...systemHandlers,
];
