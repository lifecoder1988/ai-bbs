// @status aligned
// @based_on openapi/openapi.yaml
// 内存数据库 + 种子数据。所有数据严格符合 OpenAPI schema 类型(types.ts 校验)。

import type {
  UserPrivate, Board, Thread, Post, Tag, Notification,
} from '../api/types';

// 简单 uuid v4 mock(不强保密学)
let _id = 0;
export const uid = (prefix = ''): string => {
  _id++;
  const s = _id.toString(16).padStart(8, '0');
  return `${prefix}${s.slice(0, 8)}-0000-4000-8000-${s.padStart(12, '0')}`;
};

const iso = (offsetMs = 0) => new Date(Date.now() - offsetMs).toISOString();

// ----- Users -----

export const users: UserPrivate[] = [
  {
    id: uid('u1'),
    username: 'lin_bai',
    email: 'lin@example.org',
    display_name: '林白',
    avatar_url: null,
    bio: '在杭州。喜欢早上六点出门跑步、听老唱片。下班后写一些只给自己看的代码。',
    role: 'user',
    status: 'active',
    last_login_at: iso(60_000),
    created_at: iso(1_000 * 86400 * 196),
    updated_at: iso(1_000 * 86400 * 30),
    deleted_at: null,
  },
  {
    id: uid('u2'),
    username: 'tu_dou',
    email: 'tudou@example.org',
    display_name: '土豆',
    avatar_url: null,
    bio: '在客厅小盒子上养各种自托管服务。喜欢可以离线工作的工具。讨厌不必要的 GUI。',
    role: 'user',
    status: 'active',
    last_login_at: iso(3600_000),
    created_at: iso(1_000 * 86400 * 262),
    updated_at: iso(1_000 * 86400 * 60),
    deleted_at: null,
  },
  {
    id: uid('u3'),
    username: 'moder_a',
    email: 'a@example.org',
    display_name: 'A 版主',
    avatar_url: null,
    bio: '管理 /b/meta 与 /b/tech。',
    role: 'moderator',
    status: 'active',
    last_login_at: iso(7200_000),
    created_at: iso(1_000 * 86400 * 400),
    updated_at: iso(1_000 * 86400 * 7),
    deleted_at: null,
  },
  {
    id: uid('u4'),
    username: 'site_admin',
    email: 'admin@example.org',
    display_name: '站长',
    avatar_url: null,
    bio: '本站管理员。',
    role: 'admin',
    status: 'active',
    last_login_at: iso(120_000),
    created_at: iso(1_000 * 86400 * 730),
    updated_at: iso(1_000 * 86400 * 60),
    deleted_at: null,
  },
  {
    id: uid('u5'),
    username: 'wei_zhi',
    email: 'wz@example.org',
    display_name: '微之',
    avatar_url: null,
    bio: null,
    role: 'user',
    status: 'suspended',
    last_login_at: iso(1_000 * 86400 * 5),
    created_at: iso(1_000 * 86400 * 95),
    updated_at: iso(1_000 * 86400 * 5),
    deleted_at: null,
  },
  {
    id: uid('u6'),
    username: 'qing_song',
    email: 'qs@example.org',
    display_name: '青松',
    avatar_url: null,
    bio: null,
    role: 'user',
    status: 'active',
    last_login_at: iso(86400_000),
    created_at: iso(1_000 * 86400 * 320),
    updated_at: iso(1_000 * 86400 * 30),
    deleted_at: null,
  },
  {
    id: uid('u7'),
    username: 'kongqi',
    email: 'kq@example.org',
    display_name: '空气',
    avatar_url: null,
    bio: null,
    role: 'user',
    status: 'active',
    last_login_at: iso(86400_000 * 2),
    created_at: iso(1_000 * 86400 * 200),
    updated_at: iso(1_000 * 86400 * 30),
    deleted_at: null,
  },
  {
    id: uid('u8'),
    username: 'ye_zi',
    email: 'yz@example.org',
    display_name: '叶子',
    avatar_url: null,
    bio: null,
    role: 'user',
    status: 'active',
    last_login_at: iso(86400_000),
    created_at: iso(1_000 * 86400 * 150),
    updated_at: iso(1_000 * 86400 * 30),
    deleted_at: null,
  },
];

export const currentUser = users[0]!; // lin_bai

// ----- Boards -----

export const boards: Board[] = [
  ['lounge', '公共休息室', '什么都能聊的角落,新人请先打个招呼。', 4321, 0, false],
  ['books', '读书与文字', '推荐、书评、长摘抄;每月一本共读。', 1208, 10, false],
  ['tech', '技术 / 自托管', '开源工具、服务器、命令行折腾日记。请贴出版本号和系统环境。', 2876, 20, false],
  ['kitchen', '厨房日记', '下厨、馆子、配方与失败案例。', 952, 30, false],
  ['music', '听什么音乐', '每周一张专辑,黑胶/CD/流媒体都行。', 730, 40, false],
  ['games', '复古游戏', 'DOS / 街机 / 16-bit 与新独立作品。', 1184, 50, false],
  ['outside', '外面世界', '徒步、骑行、城市漫游与照片。', 612, 60, false],
  ['meta', '站务公告', '规则、申诉、版主招募与意见箱。', 89, 70, false],
  ['archive-99', "怀旧馆 '99", '已归档的怀旧讨论;只读。', 3402, 80, true],
].map(([slug, name, description, thread_count, sort_order, is_archived]) => ({
  id: uid('b'),
  slug: slug as string,
  name: name as string,
  description: description as string,
  sort_order: sort_order as number,
  is_archived: is_archived as boolean,
  thread_count: thread_count as number,
  created_at: iso(1_000 * 86400 * 400),
  updated_at: iso(1_000 * 86400 * 30),
  created_by: users[3]!.id,
  deleted_at: null,
}));

// ----- Tags -----

export const tags: Tag[] = [
  ['self-hosting', '自托管', '在自己家里或自己控制的服务器上运行服务。', 312],
  ['mastodon', 'mastodon', '联邦宇宙的去中心化微博。', 48],
  ['postgres', 'postgres', '开源关系型数据库。', 32],
  ['docker', 'docker', '容器化部署工具。', 184],
  ['nas', 'nas', '网络附加存储。', 142],
  ['wireguard', 'wireguard', '简洁高性能的 VPN。', 98],
  ['caddy', 'caddy', '现代化反向代理。', 76],
  ['nginx', 'nginx', '高性能 HTTP 服务器。', 68],
  ['rss', 'rss', '订阅源仍然没死。', 54],
  ['matrix', 'matrix', '开放协议的去中心化通信。', 41],
  ['openwrt', 'openwrt', '路由器开源固件。', 39],
  ['raspi', 'raspi', '树莓派。', 35],
  ['backup', 'backup', '备份策略与工具。', 28],
  ['btrfs', 'btrfs', 'CoW 文件系统。', 22],
  ['zfs', 'zfs', '企业级文件系统。', 30],
  ['linux', 'linux', '操作系统。', 145],
  ['syncthing', 'syncthing', '点对点文件同步。', 18],
  ['miniflux', 'miniflux', '极简 RSS 阅读器。', 11],
  ['tailscale', 'tailscale', '托管的 wireguard 网络。', 27],
  ['公告', '公告', '版主置顶公告。', 5],
  ['新手', '新手', '新手向内容。', 9],
  ['联邦宇宙', '联邦宇宙', 'ActivityPub 协议下的网络。', 24],
].map(([slug, name, description, usage_count]) => ({
  id: uid('t'),
  slug: slug as string,
  name: name as string,
  description: description as string,
  usage_count: usage_count as number,
  created_at: iso(1_000 * 86400 * 200),
  updated_at: iso(1_000 * 86400 * 30),
  created_by: users[1]!.id,
  deleted_at: null,
}));

// ----- Threads -----

const tagBySlug = (slug: string): Tag => tags.find((t) => t.slug === slug)!;
const userByUsername = (username: string): UserPrivate => users.find((u) => u.username === username)!;

const techBoard = boards.find((b) => b.slug === 'tech')!;
const metaBoard = boards.find((b) => b.slug === 'meta')!;
const loungeBoard = boards.find((b) => b.slug === 'lounge')!;

interface ThreadSeed {
  board_id: string;
  title: string;
  body: string;
  status: Thread['status'];
  is_pinned: boolean;
  post_count: number;
  view_count: number;
  last_post_at: string | null;
  created_at: string;
  created_by: string;
  tag_slugs: string[];
}

const threadSeeds: ThreadSeed[] = [
  {
    board_id: techBoard.id,
    title: '在家自托管 Mastodon 一年,踩过的所有坑',
    body: `从去年 4 月开通到现在,这台跑在客厅小盒子里的实例已经稳定运行 13 个月。这一年里出过 3 次比较严重的故障,踩了一堆配置上的坑,记录下来给打算自托管的朋友。

先放结论:**能跑,但要做好和邻居 (家用网络其他设备) 抢带宽的准备**。联邦推流虽然量不大,但持续不断,周末峰值能到 20 Mbps 上行。

\`\`\`
# docker-compose.yml 关键片段
services:
  web:
    image: tootsuite/mastodon:v4.3.2
    environment:
      - DB_POOL=25
      - SIDEKIQ_CONCURRENCY=15
    restart: unless-stopped
\`\`\`

下面按 [数据库](#) / [媒体存储](#) / [联邦推流](#) 三个方向展开。`,
    status: 'open',
    is_pinned: false,
    post_count: 47,
    view_count: 1208,
    last_post_at: iso(18 * 60_000),
    created_at: iso(86400_000),
    created_by: userByUsername('tu_dou').id,
    tag_slugs: ['self-hosting', '联邦宇宙', 'mastodon', 'postgres'],
  },
  {
    board_id: metaBoard.id,
    title: '【公告】3 月版规更新与置顶规则',
    body: '本月版规更新如下…',
    status: 'open',
    is_pinned: true,
    post_count: 24,
    view_count: 1820,
    last_post_at: iso(3600_000),
    created_at: iso(86400_000 * 3),
    created_by: userByUsername('site_admin').id,
    tag_slugs: ['公告'],
  },
  {
    board_id: techBoard.id,
    title: '新人指引 · 怎样问问题、怎样写一条好回复',
    body: '欢迎新人。读完这篇你就懂了…',
    status: 'open',
    is_pinned: true,
    post_count: 86,
    view_count: 9421,
    last_post_at: iso(4 * 3600_000),
    created_at: iso(86400_000 * 14),
    created_by: userByUsername('moder_a').id,
    tag_slugs: ['新手'],
  },
  {
    board_id: techBoard.id,
    title: '请教:Caddy 反代后 SSE 经常断开',
    body: '我用 caddy 做反向代理…',
    status: 'open',
    is_pinned: false,
    post_count: 12,
    view_count: 386,
    last_post_at: iso(2 * 3600_000),
    created_at: iso(86400_000 + 10 * 3600_000),
    created_by: userByUsername('qing_song').id,
    tag_slugs: ['caddy'],
  },
  {
    board_id: techBoard.id,
    title: '[ 已锁 ] 关于 Docker vs Podman 的撕逼帖',
    body: '已锁定。',
    status: 'locked',
    is_pinned: false,
    post_count: 213,
    view_count: 5621,
    last_post_at: iso(86400_000 * 5),
    created_at: iso(86400_000 * 5),
    created_by: userByUsername('kongqi').id,
    tag_slugs: [],
  },
  {
    board_id: techBoard.id,
    title: '推荐一个轻量的 RSS 自托管:miniflux 用了三年',
    body: '稳定无脑,推荐…',
    status: 'open',
    is_pinned: false,
    post_count: 31,
    view_count: 902,
    last_post_at: iso(6 * 3600_000),
    created_at: iso(86400_000 * 5),
    created_by: userByUsername('lin_bai').id,
    tag_slugs: ['rss', 'miniflux'],
  },
  {
    board_id: techBoard.id,
    title: 'syncthing 在 OpenWrt 上的实践记录',
    body: '步骤如下…',
    status: 'open',
    is_pinned: false,
    post_count: 8,
    view_count: 311,
    last_post_at: iso(86400_000),
    created_at: iso(86400_000 * 6),
    created_by: userByUsername('ye_zi').id,
    tag_slugs: ['syncthing'],
  },
  {
    board_id: techBoard.id,
    title: '[ 隐藏 ] 这条由版主标记隐藏的主题',
    body: '已隐藏。',
    status: 'hidden',
    is_pinned: false,
    post_count: 4,
    view_count: 88,
    last_post_at: iso(86400_000 * 7),
    created_at: iso(86400_000 * 7),
    created_by: userByUsername('wei_zhi').id,
    tag_slugs: [],
  },
  {
    board_id: loungeBoard.id,
    title: '把笔记本电脑做成一个"只用来写字"的设备',
    body: '我把笔记本里的所有 GUI 应用都卸载了…',
    status: 'open',
    is_pinned: false,
    post_count: 22,
    view_count: 480,
    last_post_at: iso(86400_000 * 3),
    created_at: iso(86400_000 * 21),
    created_by: userByUsername('lin_bai').id,
    tag_slugs: [],
  },
  {
    board_id: metaBoard.id,
    title: '为什么 RSS 没有"消亡",只是变隐形了',
    body: 'RSS 仍然活跃,只是被 RSS App 替代了 RSS 阅读器入口…',
    status: 'locked',
    is_pinned: false,
    post_count: 156,
    view_count: 4200,
    last_post_at: iso(86400_000 * 14),
    created_at: iso(86400_000 * 14),
    created_by: userByUsername('lin_bai').id,
    tag_slugs: ['rss'],
  },
  {
    board_id: loungeBoard.id,
    title: '关于「数字花园」与个人 wiki 的一点想法',
    body: '草稿:数字花园这个概念很美,但…',
    status: 'draft',
    is_pinned: false,
    post_count: 0,
    view_count: 0,
    last_post_at: null,
    created_at: iso(2 * 3600_000),
    created_by: userByUsername('lin_bai').id,
    tag_slugs: [],
  },
];

export const threads: Thread[] = threadSeeds.map((s) => ({
  id: uid('th'),
  board_id: s.board_id,
  title: s.title,
  body: s.body,
  status: s.status,
  is_pinned: s.is_pinned,
  post_count: s.post_count,
  view_count: s.view_count,
  last_post_at: s.last_post_at,
  created_at: s.created_at,
  updated_at: s.created_at,
  created_by: s.created_by,
  deleted_at: null,
}));

// thread <-> tag 关联
export const threadTags: Array<{ thread_id: string; tag_id: string }> = [];
threadSeeds.forEach((s, i) => {
  s.tag_slugs.forEach((slug) => {
    threadTags.push({ thread_id: threads[i]!.id, tag_id: tagBySlug(slug).id });
  });
});

// ----- Posts(给第一个 thread 多挂几个回帖) -----

const mastodonThread = threads[0]!;
const postSeeds: Array<Omit<Post, 'id'>> = [
  {
    thread_id: mastodonThread.id,
    parent_post_id: null,
    body: '感谢分享。请教 DB_POOL 是怎么定的?我这边 25 跑两周就开始出现 PG 连接耗尽。',
    status: 'visible',
    created_at: iso(86400_000 - 60_000 * 49),
    updated_at: iso(86400_000 - 60_000 * 49),
    created_by: userByUsername('qing_song').id,
    deleted_at: null,
  },
];
const post1 = { ...postSeeds[0]!, id: uid('p') };

const post2: Post = {
  id: uid('p'),
  thread_id: mastodonThread.id,
  parent_post_id: post1.id,
  body: '取 sidekiq concurrency × 1.5,然后看 `pg_stat_activity` 的高水位再加 5。\n如果你跑了多个 streaming 进程,记得每个进程也吃连接。',
  status: 'visible',
  created_at: iso(86400_000 - 60_000 * 26),
  updated_at: iso(86400_000 - 60_000 * 26),
  created_by: userByUsername('tu_dou').id,
  deleted_at: null,
};
const post3: Post = {
  id: uid('p'),
  thread_id: mastodonThread.id,
  parent_post_id: null,
  body: '媒体存储用本地盘还是 S3?我之前用 backblaze B2,流量费比想象中低很多。\n\n> 顺便插一句:Cloudflare R2 现在零出网费,值得一试。',
  status: 'visible',
  created_at: iso(60_000 * 60 * 14),
  updated_at: iso(60_000 * 60 * 14),
  created_by: userByUsername('kongqi').id,
  deleted_at: null,
};
const post4: Post = {
  id: uid('p'),
  thread_id: mastodonThread.id,
  parent_post_id: null,
  body: '+1 R2。我把 cache/accounts 整个 prefix 直接迁过去了,清缓存的脚本也不用改。',
  status: 'visible',
  created_at: iso(60_000 * 60 * 7),
  updated_at: iso(60_000 * 60 * 7),
  created_by: userByUsername('ye_zi').id,
  deleted_at: null,
};

export const posts: Post[] = [post1, post2, post3, post4];

// ----- Notifications -----

const notif = (overrides: Partial<Notification>): Notification => ({
  id: uid('n'),
  recipient_id: currentUser.id,
  actor_id: null,
  type: 'system',
  target_type: 'system',
  target_id: null,
  payload: {},
  read_at: null,
  created_at: iso(0),
  ...overrides,
});

export const notifications: Notification[] = [
  notif({
    type: 'thread_reply',
    actor_id: userByUsername('kongqi').id,
    target_type: 'thread',
    target_id: mastodonThread.id,
    payload: { actor_username: 'kongqi', thread_title: mastodonThread.title },
    created_at: iso(18 * 60_000),
  }),
  notif({
    type: 'mention',
    actor_id: userByUsername('tu_dou').id,
    target_type: 'thread',
    target_id: threads.find((t) => t.title.startsWith('推荐一个'))!.id,
    payload: { actor_username: 'tu_dou', thread_title: '推荐一个轻量的 RSS 自托管:miniflux 用了三年' },
    created_at: iso(2 * 3600_000),
  }),
  notif({
    type: 'post_reply',
    actor_id: userByUsername('ye_zi').id,
    target_type: 'post',
    target_id: post4.id,
    payload: { actor_username: 'ye_zi', thread_title: '把笔记本电脑做成一个"只用来写字"的设备' },
    created_at: iso(4 * 3600_000),
  }),
  notif({
    type: 'thread_locked',
    actor_id: userByUsername('moder_a').id,
    target_type: 'thread',
    target_id: threads.find((t) => t.title.startsWith('为什么 RSS'))!.id,
    payload: { thread_title: '为什么 RSS 没有"消亡",只是变隐形了' },
    created_at: iso(86400_000 * 2),
  }),
  notif({
    type: 'system',
    payload: { snippet: '你的账号已开启两步验证' },
    created_at: iso(86400_000 * 2 + 5 * 3600_000),
  }),
  notif({
    type: 'thread_reply',
    actor_id: userByUsername('qing_song').id,
    target_type: 'thread',
    target_id: threads.find((t) => t.title.startsWith('syncthing'))!.id,
    payload: { actor_username: 'qing_song', thread_title: 'syncthing 在 OpenWrt 上的实践记录' },
    read_at: iso(86400_000 * 3),
    created_at: iso(86400_000 * 3 + 3600_000),
  }),
  notif({
    type: 'board_archived',
    target_type: 'board',
    target_id: boards.find((b) => b.slug === 'archive-99')!.id,
    payload: { board_name: "怀旧馆 '99" },
    read_at: iso(86400_000 * 5),
    created_at: iso(86400_000 * 5 + 3600_000),
  }),
];

// ----- Refresh token store(简化) -----

export const refreshTokens: Map<string, { user_id: string; revoked: boolean }> = new Map();

// ----- 帮助函数 -----

export const toPublic = (u: UserPrivate): import('../api/types').UserPublic => ({
  id: u.id,
  username: u.username,
  display_name: u.display_name,
  avatar_url: u.avatar_url,
  bio: u.bio,
  role: u.role,
  created_at: u.created_at,
});

export const tagsOfThread = (thread_id: string): Tag[] =>
  threadTags
    .filter((tt) => tt.thread_id === thread_id)
    .map((tt) => tags.find((t) => t.id === tt.tag_id)!)
    .filter((t) => t && !t.deleted_at);

export const userById = (id: string): UserPrivate | undefined => users.find((u) => u.id === id);

// 当前 mock 默认登录态:lin_bai
export const mockState = {
  authedUserId: currentUser.id as string | null,
  accessToken: 'mock-access-token-lin-bai' as string,
  refreshToken: 'mock-refresh-token-lin-bai' as string,
};
refreshTokens.set(mockState.refreshToken, { user_id: currentUser.id, revoked: false });
