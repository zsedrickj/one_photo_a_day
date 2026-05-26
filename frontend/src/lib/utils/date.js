const manilaDayKey = (date) =>
  new Intl.DateTimeFormat("en-CA", {
    timeZone: "Asia/Manila",
    year: "numeric",
    month: "2-digit",
    day: "2-digit",
  }).format(date);

export function isTodayManila(iso) {
  if (!iso) return false;
  return manilaDayKey(new Date(iso)) === manilaDayKey(new Date());
}

export function userPostedToday(posts, userId) {
  if (!userId || !posts?.length) return false;
  return posts.some((p) => p.user_id === userId && isTodayManila(p.created_at));
}
