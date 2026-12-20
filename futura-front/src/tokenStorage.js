const ACCESS_TOKEN_KEY = 'access_token';

export const tokenStorage = {
  get() {
    return localStorage.getItem(ACCESS_TOKEN_KEY);
  },
  set(token) {
    localStorage.setItem(ACCESS_TOKEN_KEY, token);
  },
  remove() {
    localStorage.removeItem(ACCESS_TOKEN_KEY);
  },
};
