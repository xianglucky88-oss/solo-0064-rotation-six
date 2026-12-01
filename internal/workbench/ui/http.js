export async function request(path, init) {
  const response = await fetch(path, init);
  const data = await response.json().catch(() => ({}));
  if (!response.ok) {
    const error = new Error(data.error || `HTTP ${response.status}`);
    error.code = data.code || '';
    error.status = response.status;
    throw error;
  }
  return data;
}
export function get(path, init) {
  return request(path, init);
}
export function post(path, input) {
  return request(path, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json'
    },
    body: JSON.stringify(input)
  });
}
export function run(input) {
  return post('/api/run', input);
}
