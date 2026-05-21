// TanStack Query hooks,每个 operation_id 一个,严格基于 OpenAPI 类型。
// @status aligned @covers <see operations below>
import { useQuery, useMutation, useQueryClient, type UseQueryOptions } from '@tanstack/react-query';
import { api } from './client';
import type {
  AuthResponse, RegisterRequest, LoginRequest, TokenPair,
  UserPrivate, UserPublic, UpdateMeRequest,
  Board, CreateBoardRequest, UpdateBoardRequest,
  Thread, ThreadSummary, CreateThreadRequest, UpdateThreadRequest,
  Post, CreatePostRequest,
  Tag, CreateTagRequest, UpdateTagRequest,
  Notification,
  PaginatedResponse,
} from './types';

// =============== auth ===============

export const useRegister = () =>
  useMutation({
    mutationFn: (body: RegisterRequest) => api<AuthResponse>('/auth/register', { method: 'POST', body }),
  });

export const useLogin = () =>
  useMutation({
    mutationFn: (body: LoginRequest) => api<AuthResponse>('/auth/login', { method: 'POST', body }),
  });

export const useRefreshToken = () =>
  useMutation({
    mutationFn: (body: { refresh_token: string }) =>
      api<TokenPair>('/auth/refresh', { method: 'POST', body }),
  });

export const useLogout = () =>
  useMutation({
    mutationFn: (body: { refresh_token: string }) =>
      api<void>('/auth/logout', { method: 'POST', body }),
  });

// =============== users ===============

export const useMe = (opts: { enabled?: boolean } = {}) =>
  useQuery({
    queryKey: ['me'],
    queryFn: () => api<UserPrivate>('/users/me'),
    ...opts,
  });

export const useUpdateMe = () => {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (body: UpdateMeRequest) => api<UserPrivate>('/users/me', { method: 'PATCH', body }),
    onSuccess: (data) => qc.setQueryData(['me'], data),
  });
};

export const useDeleteMe = () =>
  useMutation({
    mutationFn: (body: { password: string }) => api<UserPrivate>('/users/me', { method: 'DELETE', body }),
  });

export const useUserByUsername = (username: string | undefined) =>
  useQuery({
    queryKey: ['user', username],
    queryFn: () => api<UserPublic>(`/users/${username}`),
    enabled: !!username,
  });

export const useUserThreads = (
  username: string | undefined,
  params: { cursor?: string; limit?: number } = {}
) =>
  useQuery({
    queryKey: ['user-threads', username, params],
    queryFn: () =>
      api<PaginatedResponse<ThreadSummary>>(`/users/${username}/threads`, { query: params }),
    enabled: !!username,
  });

export const useUserMentionLookup = (q: string, limit = 10) =>
  useQuery({
    queryKey: ['user-mention', q, limit],
    queryFn: () => api<UserPublic[]>('/users', { query: { q, limit } }),
    enabled: q.length > 0,
  });

export const useSetUserStatus = () =>
  useMutation({
    mutationFn: ({ id, status, reason }: { id: string; status: 'active' | 'suspended' | 'banned'; reason?: string }) =>
      api<UserPublic>(`/admin/users/${id}/status`, { method: 'PUT', body: { status, reason } }),
  });

export const useSetUserRole = () =>
  useMutation({
    mutationFn: ({ id, role }: { id: string; role: 'user' | 'moderator' | 'admin' }) =>
      api<UserPublic>(`/admin/users/${id}/role`, { method: 'PUT', body: { role } }),
  });

// =============== boards ===============

export const useBoards = (includeArchived = false) =>
  useQuery({
    queryKey: ['boards', includeArchived],
    queryFn: () => api<Board[]>('/boards', { query: { include_archived: includeArchived } }),
  });

export const useBoard = (slug: string | undefined) =>
  useQuery({
    queryKey: ['board', slug],
    queryFn: () => api<Board>(`/boards/${slug}`),
    enabled: !!slug,
  });

export const useCreateBoard = () =>
  useMutation({
    mutationFn: (body: CreateBoardRequest) => api<Board>('/boards', { method: 'POST', body }),
  });

export const useUpdateBoard = () =>
  useMutation({
    mutationFn: ({ id, body }: { id: string; body: UpdateBoardRequest }) =>
      api<Board>(`/boards/${id}`, { method: 'PATCH', body }),
  });

export const useArchiveBoard = () =>
  useMutation({
    mutationFn: (id: string) => api<Board>(`/boards/${id}/archive`, { method: 'POST' }),
  });

export const useUnarchiveBoard = () =>
  useMutation({
    mutationFn: (id: string) => api<Board>(`/boards/${id}/unarchive`, { method: 'POST' }),
  });

export const useDeleteBoard = () =>
  useMutation({
    mutationFn: (id: string) => api<Board>(`/boards/${id}`, { method: 'DELETE' }),
  });

// =============== threads ===============

export const useBoardThreads = (
  slug: string | undefined,
  params: { tag?: string; cursor?: string; limit?: number } = {}
) =>
  useQuery({
    queryKey: ['board-threads', slug, params],
    queryFn: () =>
      api<PaginatedResponse<ThreadSummary>>(`/boards/${slug}/threads`, {
        query: { tag: params.tag, cursor: params.cursor, limit: params.limit },
      }),
    enabled: !!slug,
  });

export const useThread = (id: string | undefined) =>
  useQuery({
    queryKey: ['thread', id],
    queryFn: () => api<Thread>(`/threads/${id}`),
    enabled: !!id,
  });

export const useCreateThread = () =>
  useMutation({
    mutationFn: ({ slug, body }: { slug: string; body: CreateThreadRequest }) =>
      api<Thread>(`/boards/${slug}/threads`, { method: 'POST', body }),
  });

export const useUpdateThread = () =>
  useMutation({
    mutationFn: ({ id, body }: { id: string; body: UpdateThreadRequest }) =>
      api<Thread>(`/threads/${id}`, { method: 'PATCH', body }),
  });

export const usePublishThread = () =>
  useMutation({
    mutationFn: (id: string) => api<Thread>(`/threads/${id}/publish`, { method: 'POST' }),
  });

export const useLockThread = () =>
  useMutation({
    mutationFn: ({ id, reason }: { id: string; reason?: string }) =>
      api<Thread>(`/threads/${id}/lock`, { method: 'POST', body: reason ? { reason } : undefined }),
  });

export const useUnlockThread = () =>
  useMutation({ mutationFn: (id: string) => api<Thread>(`/threads/${id}/unlock`, { method: 'POST' }) });

export const useHideThread = () =>
  useMutation({ mutationFn: (id: string) => api<Thread>(`/threads/${id}/hide`, { method: 'POST' }) });

export const useUnhideThread = () =>
  useMutation({ mutationFn: (id: string) => api<Thread>(`/threads/${id}/unhide`, { method: 'POST' }) });

export const usePinThread = () =>
  useMutation({ mutationFn: (id: string) => api<Thread>(`/threads/${id}/pin`, { method: 'POST' }) });

export const useUnpinThread = () =>
  useMutation({ mutationFn: (id: string) => api<Thread>(`/threads/${id}/unpin`, { method: 'POST' }) });

export const useDeleteThread = () =>
  useMutation({ mutationFn: (id: string) => api<Thread>(`/threads/${id}`, { method: 'DELETE' }) });

export const useMyThreads = (
  params: { status?: 'draft' | 'open' | 'locked' | 'hidden'; cursor?: string; limit?: number } = {},
  opts: Partial<UseQueryOptions<PaginatedResponse<ThreadSummary>>> = {}
) =>
  useQuery({
    queryKey: ['my-threads', params],
    queryFn: () => api<PaginatedResponse<ThreadSummary>>('/users/me/threads', { query: { ...params } }),
    ...opts,
  });

export const useAttachThreadTag = () =>
  useMutation({
    mutationFn: ({ id, tagId }: { id: string; tagId: string }) =>
      api<Thread>(`/threads/${id}/tags`, { method: 'POST', body: { tag_id: tagId } }),
  });

export const useDetachThreadTag = () =>
  useMutation({
    mutationFn: ({ id, tagId }: { id: string; tagId: string }) =>
      api<Thread>(`/threads/${id}/tags/${tagId}`, { method: 'DELETE' }),
  });

// =============== posts ===============

export const useThreadPosts = (
  threadId: string | undefined,
  params: { cursor?: string; limit?: number } = {}
) =>
  useQuery({
    queryKey: ['thread-posts', threadId, params],
    queryFn: () =>
      api<PaginatedResponse<Post>>(`/threads/${threadId}/posts`, {
        query: { cursor: params.cursor, limit: params.limit },
      }),
    enabled: !!threadId,
  });

export const usePost = (id: string | undefined) =>
  useQuery({
    queryKey: ['post', id],
    queryFn: () => api<Post>(`/posts/${id}`),
    enabled: !!id,
  });

export const useCreatePost = () =>
  useMutation({
    mutationFn: ({ threadId, body }: { threadId: string; body: CreatePostRequest }) =>
      api<Post>(`/threads/${threadId}/posts`, { method: 'POST', body }),
  });

export const useUpdatePost = () =>
  useMutation({
    mutationFn: ({ id, body }: { id: string; body: string }) =>
      api<Post>(`/posts/${id}`, { method: 'PATCH', body: { body } }),
  });

export const useHidePost = () =>
  useMutation({ mutationFn: (id: string) => api<Post>(`/posts/${id}/hide`, { method: 'POST' }) });

export const useUnhidePost = () =>
  useMutation({ mutationFn: (id: string) => api<Post>(`/posts/${id}/unhide`, { method: 'POST' }) });

export const useDeletePost = () =>
  useMutation({ mutationFn: (id: string) => api<Post>(`/posts/${id}`, { method: 'DELETE' }) });

// =============== tags ===============

export const useTags = (
  params: { sort?: 'usage_count' | 'created_at' | 'name'; q?: string; cursor?: string; limit?: number } = {}
) =>
  useQuery({
    queryKey: ['tags', params],
    queryFn: () => api<PaginatedResponse<Tag>>('/tags', { query: params }),
  });

export const useCreateTag = () =>
  useMutation({
    mutationFn: (body: CreateTagRequest) => api<Tag>('/tags', { method: 'POST', body }),
  });

export const useTag = (slug: string | undefined) =>
  useQuery({
    queryKey: ['tag', slug],
    queryFn: () => api<Tag>(`/tags/${slug}`),
    enabled: !!slug,
  });

export const useUpdateTag = () =>
  useMutation({
    mutationFn: ({ id, body }: { id: string; body: UpdateTagRequest }) =>
      api<Tag>(`/tags/${id}`, { method: 'PATCH', body }),
  });

export const useDeleteTag = () =>
  useMutation({ mutationFn: (id: string) => api<Tag>(`/tags/${id}`, { method: 'DELETE' }) });

export const useTagThreads = (
  slug: string | undefined,
  params: { cursor?: string; limit?: number } = {}
) =>
  useQuery({
    queryKey: ['tag-threads', slug, params],
    queryFn: () =>
      api<PaginatedResponse<ThreadSummary>>(`/tags/${slug}/threads`, { query: params }),
    enabled: !!slug,
  });

// =============== notifications ===============

export const useNotifications = (
  params: { only_unread?: boolean; cursor?: string; limit?: number } = {}
) =>
  useQuery({
    queryKey: ['notifications', params],
    queryFn: () => api<PaginatedResponse<Notification>>('/notifications', { query: params }),
  });

export const useUnreadNotificationCount = (opts: { enabled?: boolean } = {}) =>
  useQuery({
    queryKey: ['unread-count'],
    queryFn: () => api<{ unread_count: number }>('/notifications/unread-count'),
    refetchInterval: 30_000,
    ...opts,
  });

export const useMarkNotificationRead = () =>
  useMutation({
    mutationFn: (id: string) => api<Notification>(`/notifications/${id}/read`, { method: 'POST' }),
  });

export const useMarkAllNotificationsRead = () =>
  useMutation({
    mutationFn: () => api<{ marked_count: number }>('/notifications/read-all', { method: 'POST' }),
  });
