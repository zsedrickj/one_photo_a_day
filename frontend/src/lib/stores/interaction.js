import { writable, get } from "svelte/store";
import { getAuthHeaders } from "./auth.js";
import { BASE_URL } from "../api/client.js";

export const followMap = writable(new Map());
export const reactionMap = writable(new Map());

export function seedFollow(userId, isFollowing) {
  followMap.update((m) => {
    m.set(userId, isFollowing);
    return m;
  });
}

export function seedReaction(postId, reaction) {
  reactionMap.update((m) => {
    m.set(postId, reaction);
    return m;
  });
}

export async function unfollow(userId) {
  followMap.update((m) => {
    m.set(userId, false);
    return m;
  });

  try {
    const res = await fetch(`${BASE_URL}/api/users/${userId}/unfollow`, {
      method: "POST",
      headers: { ...getAuthHeaders() },
    });

    if (!res.ok) {
      const body = await res.json().catch(() => ({}));
      followMap.update((m) => {
        m.set(userId, true);
        return m;
      });
      return { ok: false, error: body.error ?? "Unfollow failed" };
    }

    return { ok: true };
  } catch {
    followMap.update((m) => {
      m.set(userId, true);
      return m;
    });
    return { ok: false, error: "Network error" };
  }
}

export async function react(postId, isLike, postOwnerId) {
  const current = get(reactionMap).get(postId) ?? null;
  const incoming = isLike ? "like" : "dislike";
  const next = current === incoming ? null : incoming;

  reactionMap.update((m) => {
    m.set(postId, next);
    return m;
  });

  try {
    const res = await fetch(`${BASE_URL}/api/posts/${postId}/react`, {
      method: "POST",
      headers: { "Content-Type": "application/json", ...getAuthHeaders() },
      body: JSON.stringify({ is_like: isLike }),
    });

    if (!res.ok) {
      const body = await res.json().catch(() => ({}));
      reactionMap.update((m) => {
        m.set(postId, current);
        return m;
      });
      return {
        ok: false,
        toggled: false,
        error: body.error ?? "Reaction failed",
      };
    }

    if (next !== null && postOwnerId != null) {
      followMap.update((m) => {
        if (!m.get(postOwnerId)) m.set(postOwnerId, true);
        return m;
      });
    }

    return { ok: true, toggled: next === null };
  } catch {
    reactionMap.update((m) => {
      m.set(postId, current);
      return m;
    });
    return { ok: false, toggled: false, error: "Network error" };
  }
}
