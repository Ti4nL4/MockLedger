// All browser calls go through the Next.js /api rewrite to the Go API so the
// HttpOnly session cookie is same-origin.
export const API_BASE = "/api";

export async function apiFetch<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(`${API_BASE}${path}`, { credentials: "include", ...init });
  if (!res.ok) {
    throw new Error(`${init?.method ?? "GET"} ${path}: ${res.status}`);
  }
  return res.json() as Promise<T>;
}
