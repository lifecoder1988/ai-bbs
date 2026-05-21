import { Link } from 'react-router-dom';
import TopBar from '../components/TopBar';

export default function NotFoundPage() {
  return (
    <div className="bbs scan">
      <TopBar />
      <div className="page">
        <div className="col">
          <div className="empty">
            <div className="glyph">{'┌──┐\n│ ? │\n└──┘'}</div>
            页面不存在 · <Link to="/" className="amber">回到首页</Link>
          </div>
        </div>
      </div>
    </div>
  );
}
