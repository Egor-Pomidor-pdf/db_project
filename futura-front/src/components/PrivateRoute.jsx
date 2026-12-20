import { useEffect, useState } from 'react';
import { Navigate, useLocation } from 'react-router-dom';
import axios from 'axios';
import { tokenStorage } from '../tokenStorage';
import { SessionContext } from '../session';
import { API_URL } from '../utils/utils';

async function loadLocations(signal) {
  const rows = [];
  for (let page = 1; ; page++) {
    const { data } = await axios.get(API_URL + 'locations/get_locations', {
      params: { limit: 200, page }, signal,
    });
    rows.push(...data);
    if (data.length < 200) return rows;
  }
}

export default function PrivateRoute({ children }) {
  const { pathname } = useLocation();
  const [session, setSession] = useState(null);
  const [error, setError] = useState('');
  const [selectedId, setSelectedId] = useState(() => Number(localStorage.getItem('locationId')));
  const loggedIn = Boolean(tokenStorage.get());

  useEffect(() => {
    if (!loggedIn) return;
    const controller = new AbortController();
    const { signal } = controller;
    Promise.all([axios.get(API_URL + 'auth/profile', { signal }), loadLocations(signal)])
      .then(([profile, locations]) => {
        if (!locations.length) setError('Нет доступных площадок');
        else setSession({ user: profile.data.user, locations });
      })
      .catch(err => {
        if (!axios.isCancel(err)) setError('Не удалось загрузить профиль и площадки');
      });
    return () => controller.abort();
  }, [loggedIn]);

  if (!loggedIn) return <Navigate to="/login" replace />;
  if (error) return <main>{error}. <a href="/">Повторить</a> · <a href="/login">Войти</a></main>;
  if (!session) return <main>Загрузка профиля…</main>;
  const { locations, user } = session;
  const isAdmin = user.is_admin;
  if (!isAdmin && /^\/(admin|profile\/[^/]+)(\/|$)/.test(pathname)) {
    return <Navigate to="/access-denied" replace />;
  }

  const current = locations.find(row => row.id === selectedId)
    ?? locations.find(row => row.id === -1)
    ?? locations.find(row => row.name === user.location_name)
    ?? locations[0];

  function setCurrentLocation(name) {
    const { id } = locations.find(row => row.name === name);
    localStorage.setItem('locationId', id);
    setSelectedId(id);
  }

  return (
    <SessionContext.Provider value={{
      user, isAdmin, currentLocation: current.name, currentLocationId: current.id,
      setCurrentLocation, locations: locations.map(row => row.name),
      locationOptions: locations.map(row => ({ value: row.id, label: row.name })),
    }}>
      {children}
    </SessionContext.Provider>
  );
}
