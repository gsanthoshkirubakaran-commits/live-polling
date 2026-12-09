export const API_URL = import.meta.env.VITE_API_URL || "http://localhost:8080";

export function getToken() {
  return localStorage.getItem("token");
}

// One place for every backend call: adds the token, parses JSON, throws readable errors.
export async function api(path, { method = "GET", body, auth = false, headers = {} } = {}) {
  const h = { ...headers };
  if (body) h["Content-Type"] = "application/json";
  if (auth && getToken()) h["Authorization"] = `Bearer ${getToken()}`;

  const res = await fetch(`${API_URL}/api${path}`, {
    method,
    headers: h,
    body: body ? JSON.stringify(body) : undefined,
  });

  const data = await res.json().catch(() => ({}));
  if (!res.ok) {
    const err = new Error(data.error || "Something went wrong");
    err.status = res.status;
    throw err;
  }
  return data;
}

// Anonymous voters get a random ID stored in the browser (used to block double votes).
export function getVoterId() {
  let id = localStorage.getItem("voterId");
  if (!id) {
    id = crypto.randomUUID();
    localStorage.setItem("voterId", id);
  }
  return id;
}