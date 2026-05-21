import { Routes, Route, Navigate } from 'react-router-dom';
import LoginPage from './pages/Login';
import RegisterPage from './pages/Register';
import HomePage from './pages/Home';
import BoardPage from './pages/Board';
import ThreadPage from './pages/Thread';
import UserPage from './pages/User';
import TagPage from './pages/Tag';
import MePage from './pages/Me';
import MyThreadsPage from './pages/MyThreads';
import NotificationsPage from './pages/Notifications';
import EditorPage from './pages/Editor';
import AdminBoardCreatePage from './pages/AdminBoardCreate';
import AdminUserManagePage from './pages/AdminUserManage';
import StatesPage from './pages/States';
import NotFoundPage from './pages/NotFound';

export default function App() {
  return (
    <Routes>
      <Route path="/" element={<HomePage />} />
      <Route path="/login" element={<LoginPage />} />
      <Route path="/register" element={<RegisterPage />} />

      <Route path="/b/:slug" element={<BoardPage />} />
      <Route path="/b/:slug/new" element={<EditorPage mode="new" />} />

      <Route path="/t/:id" element={<ThreadPage />} />
      <Route path="/t/:id/edit" element={<EditorPage mode="edit" />} />

      <Route path="/u/:username" element={<UserPage />} />
      <Route path="/tags/:slug" element={<TagPage />} />

      <Route path="/me" element={<MePage />} />
      <Route path="/me/threads" element={<MyThreadsPage />} />
      <Route path="/notifications" element={<NotificationsPage />} />

      <Route path="/admin/boards/new" element={<AdminBoardCreatePage />} />
      <Route path="/admin/users/:username" element={<AdminUserManagePage />} />

      <Route path="/states" element={<StatesPage />} />

      <Route path="*" element={<NotFoundPage />} />
      <Route path="/index" element={<Navigate to="/" replace />} />
    </Routes>
  );
}
