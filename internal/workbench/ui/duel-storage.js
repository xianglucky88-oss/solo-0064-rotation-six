const KEY = 'rotation-six-duel';

export function remember(duel) {
  try {
    localStorage.setItem(KEY, JSON.stringify(duel));
  } catch { /* private mode */ }
}

export function recall() {
  try {
    const saved = JSON.parse(localStorage.getItem(KEY) || 'null');
    if (saved && saved.id && saved.token) return saved;
  } catch { /* corrupt entry */ }
  return null;
}

export function forget() {
  try {
    localStorage.removeItem(KEY);
  } catch { /* private mode */ }
}

export function shareLink(id) {
  const url = new URL(location.href);
  url.search = '';
  url.hash = '';
  url.searchParams.set('duel', id);
  return url.toString();
}
