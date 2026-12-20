import { BrowserRouter, Routes, Route, Navigate } from 'react-router-dom';
import './interceptors';
import AdminLayout from '../src/components/layouts/AdminLayout';
import MainLayout from '../src/components/layouts/MainLayout';
import HomePage from '../src/pages/Home';
import Employers from './pages/admin/Employers';
import Schedule from './pages/admin/Schedule';
import Events from './pages/admin/Events';
import Residents from './pages/admin/Residents';
import Manuals from './pages/admin/Manuals';
import Reports from './pages/admin/Reports';
import LogsPage from './pages/admin/Logs';
import LoginPage from './pages/login/LoginPage';
import AccessDeniedPage from './pages/AccessDeniedPage';
import ProfilePage from './pages/profile/Profile';
import ScheduleAdminPage from './pages/admin/ScheduleAdmin';
import ForgotPasswordPage from './pages/login/ForgotPasswordPage';
import ResetPasswordPage from './pages/login/ResetPasswordPage';
import PrivateRoute from './components/PrivateRoute';
import StartManual from './pages/StartManual';

export default function App() {
  return (
    <BrowserRouter>
      <Routes>
        {/* ПУБЛИЧНЫЕ auth-страницы */}
        <Route path="/login" element={<LoginPage />} />
        <Route path="/access-denied" element={<AccessDeniedPage />} />
        <Route path="/forgot-password" element={<ForgotPasswordPage />} />
        <Route path="/reset-password" element={<ResetPasswordPage />} />

        {/* ВСЁ ОСТАЛЬНОЕ — ТОЛЬКО С ACCESS_TOKEN */}
        <Route
          path="/*"
          element={
            <PrivateRoute>
              <Routes>
                {/* Основной сайт */}
                <Route path="/" element={<MainLayout mode="basic" />}>
                  <Route index element={<HomePage />} />
                  <Route path="home" element={<HomePage />} />
                  <Route path="employers" element={<Employers />} />
                  <Route path="schedule" element={<Schedule />} />
                  <Route path="events" element={<Events />} />
                  <Route path="residents" element={<Residents />} />
                  <Route path="manuals" element={<Manuals />} />
                  <Route path="profile" element={<ProfilePage />} />
                  <Route path="profile/:id" element={<ProfilePage mode="other" />} />
                  <Route path="manuals/start" element={<StartManual />} />
                </Route>

                {/* Админ-панель */}
                <Route path="/admin" element={<AdminLayout mode="admin" />}>
                  <Route path="employers" element={<Employers />} />
                  <Route path="schedule" element={<ScheduleAdminPage />} />
                  <Route path="events" element={<Events />} />
                  <Route path="residents" element={<Residents />} />
                  <Route path="manuals" element={<Manuals />} />
                  <Route path="reports" element={<Reports />} />
                  <Route path="logs" element={<LogsPage />} />
                  <Route index element={<Navigate to="employers" />} />
                </Route>
              </Routes>
            </PrivateRoute>
          }
        />
      </Routes>
    </BrowserRouter>
  );
}
