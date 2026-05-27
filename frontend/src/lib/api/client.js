export const BASE_URL =
  import.meta.env.VITE_API_BASE_URL ?? "http://localhost:8080";

export function imageUrl(relativePath) {
  if (!relativePath) return null;
  if (relativePath.startsWith("blob:") || relativePath.startsWith("http")) {
    return relativePath;
  }
  return `${BASE_URL}${relativePath}`;
}
export async function apiFetch(path, options = {}) {
  const { token, headers: extraHeaders, ...rest } = options;

  const headers = {
    ...(token ? { Authorization: `Bearer ${token}` } : {}),
    ...extraHeaders,
  };

  if (rest.body && !(rest.body instanceof FormData)) {
    headers["Content-Type"] = "application/json";
  }

  try {
    const res = await fetch(`${BASE_URL}/api${path}`, { headers, ...rest });

    let data = null;
    const contentType = res.headers.get("content-type") ?? "";
    if (contentType.includes("application/json")) {
      data = await res.json();
    }

    if (!res.ok) {
      return {
        data: null,
        error: data?.error ?? `HTTP ${res.status}`,
        status: res.status,
      };
    }

    return { data, error: null, status: res.status };
  } catch {
    return {
      data: null,
      error: "Network error — is the backend running?",
      status: 0,
    };
  }
}

export const apiGet = (path, opts = {}) =>
  apiFetch(path, { method: "GET", ...opts });
export const apiPost = (path, body, opts = {}) =>
  apiFetch(path, { method: "POST", body: JSON.stringify(body), ...opts });
export const apiPostForm = (path, form, opts = {}) =>
  apiFetch(path, { method: "POST", body: form, ...opts });

export const getFeed = (token) => apiGet("/feed", { token });
export const getProfile = (username, token) =>
  apiGet(`/users/${username}`, { token });
export const getFollowers = (username) =>
  apiGet(`/users/${username}/followers`);
export const loginUser = (email, password) =>
  apiPost("/login", { email, password });
export const registerUser = (formData) => apiPostForm("/register", formData);
export const createPost = (formData, token) =>
  apiPostForm("/posts", formData, { token });
export const reactToPost = (postId, isLike, token) =>
  apiPost(`/posts/${postId}/react`, { is_like: isLike }, { token });
export const unfollowUser = (userId, token) =>
  apiFetch(`/users/${userId}/unfollow`, { method: "POST", token });
export const getPost = (postId, token) => apiGet(`/posts/${postId}`, { token });
