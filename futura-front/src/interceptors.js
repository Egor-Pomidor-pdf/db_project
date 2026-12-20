import axios from 'axios';
import { API_URL } from './utils/utils';
import { tokenStorage } from './tokenStorage';

const publicPaths = ['token', 'refresh', 'request-password-reset', 'verify-reset-token', 'reset-password']
  .map(path => `${API_URL}auth/${path}`);
const isPrivate = url => url.startsWith(API_URL) && !publicPaths.includes(url.split('?')[0]);

axios.interceptors.request.use(config => {
  const token = tokenStorage.get();
  if (token && isPrivate(config.url)) config.headers.Authorization = `Bearer ${token}`;
  return config;
});

// A refresh cookie can be used once. Concurrent 401 responses share one request.
let refreshing;
axios.interceptors.response.use(undefined, async error => {
  const request = error.config;
  if (error.response?.status !== 401 || !request || !isPrivate(request.url)) throw error;
  const token = tokenStorage.get();
  if (!token || request._retry) {
    tokenStorage.remove();
    window.location.replace('/login');
    throw error;
  }
  request._retry = true;
  if (request.headers.Authorization === `Bearer ${token}`) {
    refreshing ??= axios.post(`${API_URL}auth/refresh`)
      .then(({ data }) => {
        if (tokenStorage.get() === token) tokenStorage.set(data.access_token);
      })
      .catch(refreshError => {
        if (refreshError.response?.status === 401 && tokenStorage.get() === token) {
          tokenStorage.remove();
          window.location.replace('/login');
        }
        throw refreshError;
      })
      .finally(() => { refreshing = undefined; });
    await refreshing;
  }
  if (!tokenStorage.get()) throw error;
  return axios(request);
});
