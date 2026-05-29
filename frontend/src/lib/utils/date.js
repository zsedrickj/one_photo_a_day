const DEFAULT_TIMEZONE = "Asia/Manila";

function dayKey(date, timezone = DEFAULT_TIMEZONE) {
  const timeZone = timezone || DEFAULT_TIMEZONE;
  try {
    return new Intl.DateTimeFormat("en-CA", {
      timeZone,
      year: "numeric",
      month: "2-digit",
      day: "2-digit",
    }).format(date);
  } catch {
    return dayKey(date, DEFAULT_TIMEZONE);
  }
}

export function isTodayInTimezone(iso, timezone = DEFAULT_TIMEZONE) {
  if (!iso) return false;
  return dayKey(new Date(iso), timezone) === dayKey(new Date(), timezone);
}

export function userPostedToday(posts, userId, timezone = DEFAULT_TIMEZONE) {
  if (!userId || !posts?.length) return false;
  return posts.some(
    (p) => p.user_id === userId && isTodayInTimezone(p.created_at, timezone),
  );
}

export const manilaDayKey = (date) =>
  new Intl.DateTimeFormat("en-CA", {
    timeZone: DEFAULT_TIMEZONE,
    year: "numeric",
    month: "2-digit",
    day: "2-digit",
  }).format(date);

export function isTodayManila(iso) {
  if (!iso) return false;
  return isTodayInTimezone(iso, DEFAULT_TIMEZONE);
}
