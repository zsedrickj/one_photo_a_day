import { writable, derived } from "svelte/store";

const TOKEN_KEY = "opad_token";
const USER_KEY = "opad_user";

function readStorage(key) {
  try {
    const raw = localStorage.getItem(key);
    return raw ? JSON.parse(raw) : null;
  } catch {
    return null;
  }
}

export const token = writable(
  typeof localStorage !== "undefined" ? localStorage.getItem(TOKEN_KEY) : null,
);

export const currentUser = writable(
  typeof localStorage !== "undefined" ? readStorage(USER_KEY) : null,
);

token.subscribe((val) => {
  if (typeof localStorage === "undefined") return;
  if (val) localStorage.setItem(TOKEN_KEY, val);
  else localStorage.removeItem(TOKEN_KEY);
});

currentUser.subscribe((val) => {
  if (typeof localStorage === "undefined") return;
  if (val) localStorage.setItem(USER_KEY, JSON.stringify(val));
  else localStorage.removeItem(USER_KEY);
});

export const isLoggedIn = derived(token, ($t) => Boolean($t));

export function login(tokenStr, userObj) {
  token.set(tokenStr);
  currentUser.set(userObj);
}

export function logout() {
  token.set(null);
  currentUser.set(null);
}

export function updateUser(partial) {
  currentUser.update((prev) => (prev ? { ...prev, ...partial } : prev));
}

export function getAuthHeaders() {
  let t;
  token.subscribe((v) => (t = v))();
  return t ? { Authorization: `Bearer ${t}` } : {};
}
