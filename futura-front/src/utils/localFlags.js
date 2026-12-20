const PREFIX = 'futura_flags_';

export const getFlag = (key, defaultValue = false) => {
  if (typeof window === 'undefined') return defaultValue;
  try {
    const raw = localStorage.getItem(PREFIX + key);
    if (raw === null) return defaultValue;
    return raw === 'true';
  } catch {
    return defaultValue;
  }
};

export const setFlag = (key, value) => {
  if (typeof window === 'undefined') return;
  try {
    localStorage.setItem(PREFIX + key, value ? 'true' : 'false');
  } catch {
    // ignore
  }
};
