import type { Notification } from '../api/types';
import { relativeTime } from '../lib/time';
import { Mono } from './Primitives';

const ICON: Record<Notification['type'], string> = {
  thread_reply: '▸',
  post_reply: '↪',
  mention: '@',
  thread_locked: '⏻',
  thread_hidden: '⊘',
  board_archived: '▢',
  system: '✦',
};

export default function NotifRow({ n }: { n: Notification }) {
  const unread = !n.read_at;
  const who = (n.payload?.actor_username as string) ?? n.actor?.username;
  const thRef = (n.payload?.thread_title as string) ?? (n.payload?.board_name as string) ?? '';
  const snippet = (n.payload?.snippet as string) ?? '';
  const deleted = !!n.payload?.deleted;

  const body =
    n.type === 'thread_reply' ? (
      <>
        <span className="who">{who}</span> 回复了你的主题 <span className="ref">"{thRef}"</span>
      </>
    ) : n.type === 'post_reply' ? (
      <>
        <span className="who">{who}</span> 引用了你的回复(在 <span className="ref">"{thRef}"</span>)
      </>
    ) : n.type === 'mention' ? (
      <>
        <span className="who">{who}</span> 在 <span className="ref">"{thRef}"</span> 中提到了你
      </>
    ) : n.type === 'thread_locked' ? (
      <>
        你的主题 <span className="ref">"{thRef}"</span> 已被锁定
      </>
    ) : n.type === 'thread_hidden' ? (
      <>
        你的主题 <span className="ref">"{thRef}"</span> 已被隐藏
      </>
    ) : n.type === 'board_archived' ? (
      <>
        版块 <span className="ref">"{thRef}"</span> 已归档
      </>
    ) : (
      <>{snippet}</>
    );

  return (
    <div className={'notif-row' + (unread ? ' unread' : '')}>
      <div className="icon">{ICON[n.type]}</div>
      <div>
        <div className="text">
          {body}
          {deleted && (
            <Mono className="dim2" style={{ marginLeft: 6 }}>
              [已删除]
            </Mono>
          )}
        </div>
      </div>
      <div className="when">{relativeTime(n.created_at)}</div>
      <div className="dot"></div>
    </div>
  );
}
