/** Client-side validation aligned with backend rules (PSD + handlers). */

const USERNAME_RE = /^[a-zA-Z0-9_]{3,30}$/;
const EMAIL_RE = /^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$/;

const ALLOWED_IMAGE_TYPES = new Set([
  "image/jpeg",
  "image/png",
  "image/gif",
  "image/webp",
]);

const ALLOWED_IMAGE_EXT = /\.(jpe?g|png|gif|webp)$/i;

export const LIMITS = {
  usernameMin: 3,
  usernameMax: 30,
  passwordMin: 8,
  passwordMax: 72,
  titleMaxWords: 50,
  maxAvatarBytes: 5 * 1024 * 1024,
  maxPostImageBytes: 15 * 1024 * 1024,
};

export function wordCount(text) {
  const trimmed = text.trim();
  if (!trimmed) return 0;
  return trimmed.split(/\s+/).length;
}

export function validateImageFile(file, { maxBytes, label = "Image" }) {
  if (!file) {
    return { ok: false, error: `${label} is required.` };
  }
  const typeOk =
    ALLOWED_IMAGE_TYPES.has(file.type) || ALLOWED_IMAGE_EXT.test(file.name);
  if (!typeOk) {
    return {
      ok: false,
      error: `${label} must be JPG, PNG, GIF, or WebP (HEIC not supported).`,
    };
  }
  if (file.size > maxBytes) {
    const mb = Math.round(maxBytes / (1024 * 1024));
    return { ok: false, error: `${label} must be under ${mb} MB.` };
  }
  return { ok: true };
}

export function validateUsername(username) {
  const u = username.trim();
  if (!u) return { ok: false, error: "Username is required." };
  if (!USERNAME_RE.test(u)) {
    return {
      ok: false,
      error: `Username must be ${LIMITS.usernameMin}–${LIMITS.usernameMax} characters (letters, numbers, underscore only).`,
    };
  }
  return { ok: true, value: u };
}

export function validateEmail(email) {
  const e = email.trim();
  if (!e) return { ok: false, error: "Email is required." };
  if (!EMAIL_RE.test(e)) {
    return { ok: false, error: "Enter a valid email address." };
  }
  return { ok: true, value: e };
}

export function validatePassword(password, { required = true } = {}) {
  if (!password) {
    return required
      ? { ok: false, error: "Password is required." }
      : { ok: true, value: "" };
  }
  if (password.length < LIMITS.passwordMin) {
    return {
      ok: false,
      error: `Password must be at least ${LIMITS.passwordMin} characters.`,
    };
  }
  if (password.length > LIMITS.passwordMax) {
    return {
      ok: false,
      error: `Password must not exceed ${LIMITS.passwordMax} characters.`,
    };
  }
  return { ok: true, value: password };
}

export function validateLogin(email, password) {
  const e = validateEmail(email);
  if (!e.ok) return e;
  const p = validatePassword(password);
  if (!p.ok) return p;
  return { ok: true, email: e.value, password: p.value };
}

export function validateRegister({ username, email, password, avatarFile }) {
  const u = validateUsername(username);
  if (!u.ok) return u;
  const e = validateEmail(email);
  if (!e.ok) return e;
  const p = validatePassword(password);
  if (!p.ok) return p;

  if (avatarFile) {
    const img = validateImageFile(avatarFile, {
      maxBytes: LIMITS.maxAvatarBytes,
      label: "Avatar",
    });
    if (!img.ok) return img;
  }

  return {
    ok: true,
    username: u.value,
    email: e.value,
    password: p.value,
  };
}

export function validatePost({ title, imageFile }) {
  const words = wordCount(title);
  if (words > LIMITS.titleMaxWords) {
    return {
      ok: false,
      error: `Caption cannot exceed ${LIMITS.titleMaxWords} words (${words} used).`,
    };
  }

  const img = validateImageFile(imageFile, {
    maxBytes: LIMITS.maxPostImageBytes,
    label: "Photo",
  });
  if (!img.ok) return img;

  return { ok: true, title: title.trim() };
}
