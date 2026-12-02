export async function call(path, token, body, method = 'POST') {
  const init = {
    method,
    headers: {}
  };
  if (token) init.headers.Authorization = `Bearer ${token}`;
  if (body !== undefined) {
    init.headers['Content-Type'] = 'application/json';
    init.body = JSON.stringify(body);
  }
  const response = await fetch(path, init);
  const data = await response.json().catch(() => ({}));
  if (!response.ok) throw new Error(data.error || `HTTP ${response.status}`);
  return data;
}

export function createDuel(role) {
  return call('/api/duels', null, { role });
}
export function joinDuel(id, role) {
  return call(`/api/duels/${encodeURIComponent(id)}/join`, null, { role });
}
export function fetchDuel(id, token) {
  return call(`/api/duels/${encodeURIComponent(id)}`, token, undefined, 'GET');
}
export function pickDuel(id, token, ball, version, tactics) {
  return call(`/api/duels/${encodeURIComponent(id)}/pick`, token, { ball, version, ...tactics });
}
export function confirmDuel(id, token, ball, version) {
  return call(`/api/duels/${encodeURIComponent(id)}/confirm`, token, { ball, version });
}
export function withdrawDuel(id, token, ball) {
  return call(`/api/duels/${encodeURIComponent(id)}/withdraw`, token, { ball });
}
