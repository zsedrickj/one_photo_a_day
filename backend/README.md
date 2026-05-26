# One Photo A Day — Backend API Documentation

REST API documentation para sa frontend team. Lahat ng data ay kukunin mula sa endpoints na nakalista dito.

---

## Table of Contents

- [Overview](#overview)
- [Running the Backend](#running-the-backend)
- [Environment Variables](#environment-variables)
- [Base URL & CORS](#base-url--cors)
- [Authentication](#authentication)
- [API Endpoints](#api-endpoints)
- [Response Schemas](#response-schemas)
- [Static Files (Images)](#static-files-images)
- [Business Rules](#business-rules)
- [Error Format](#error-format)
- [Testing with curl](#testing-with-curl)
- [Known Limitations](#known-limitations)
- [Project Structure](#project-structure)

---

## Overview

| Item | Value |
|------|-------|
| Stack | Go (Gin), PostgreSQL, JWT |
| Base URL (local) | `http://localhost:8080` |
| API prefix | `/api` |
| Static files | `/uploads` |
| Auth | `Authorization: Bearer <token>` |

### App rules

- **1 post per day** per user (timezone: `Asia/Manila`)
- **Max 7 posts** per user
- Posts older than **7 days** are deleted automatically
- Images are processed asynchronously (resize + 16-color dither → PNG)
- Reacting to a post **auto-follows** the post owner
- Like / dislike — toggle off kung same reaction ulit; pwede mag-switch

---

## Running the Backend

### Prerequisites

- Go 1.26+
- PostgreSQL

### Setup

```bash
# 1. Create database
createdb one_photo_a_day
psql -d one_photo_a_day -f database/schema.sql

# 2. Create backend/.env (see Environment Variables)

# 3. Run
cd backend
go run .
```

Server: **`http://localhost:8080`**

---

## Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| `DB_HOST` | `localhost` | PostgreSQL host |
| `DB_PORT` | `5432` | PostgreSQL port |
| `DB_USER` | `postgres` | Database user |
| `DB_PASSWORD` | *(empty)* | Database password |
| `DB_NAME` | `one_photo_a_day` | Database name |
| `JWT_SECRET` | *(dev default)* | JWT signing secret — palitan sa production |
| `PORT` | `8080` | HTTP port |
| `UPLOAD_DIR` | `./uploads` | Upload folder |

Example `.env`:

```env
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your_password
DB_NAME=one_photo_a_day
JWT_SECRET=change_this_in_production
PORT=8080
UPLOAD_DIR=./uploads
```

---

## Base URL & CORS

### Saan kukuha ng data ang frontend

| Resource | URL |
|----------|-----|
| Lahat ng API | `http://localhost:8080/api/...` |
| Images | `http://localhost:8080` + `image_url` mula sa JSON |

Halimbawa: kung `image_url` ay `/uploads/processed/maria_123.png`, buong URL:

```text
http://localhost:8080/uploads/processed/maria_123.png
```

### CORS (allowed origins)

Naka-configure sa `main.go`:

- `http://localhost:5173`
- `https://yourdomain.com`

Kung ibang origin ang frontend dev server, idagdag sa `AllowOrigins` sa `main.go`.

### Request types summary

| Endpoint | Method | Content-Type | Auth |
|----------|--------|--------------|------|
| `/api/register` | POST | `multipart/form-data` | Hindi |
| `/api/login` | POST | `application/json` | Hindi |
| `/api/feed` | GET | — | Hindi |
| `/api/users/:username` | GET | — | Hindi |
| `/api/posts` | POST | `multipart/form-data` | **Bearer token** |
| `/api/posts/:id/react` | POST | `application/json` | **Bearer token** |
| `/api/users/:id/unfollow` | POST | — | **Bearer token** |

---

## Authentication

### Paano makakuha ng token

**`POST /api/login`**

```json
{ "email": "user@example.com", "password": "secret123" }
```

Response:

```json
{
  "token": "eyJhbGciOiJIUzI1NiIs...",
  "user": { "id": 1, "username": "juan", ... }
}
```

### Paano gamitin ang token

Sa lahat ng **protected** endpoints, magpadala ng header:

```http
Authorization: Bearer <token>
```

| Detail | Value |
|--------|-------|
| Algorithm | HS256 |
| Expiry | 72 hours |
| JWT claims | `user_id`, `username` |

### Auth errors

| Status | Response |
|--------|----------|
| `401` | `{ "error": "missing token" }` |
| `401` | `{ "error": "invalid token" }` |

---

## API Endpoints

### Route map

#### Public — walang token

| Method | Endpoint | Kukunin dito |
|--------|----------|--------------|
| POST | `/api/register` | Bagong user account |
| POST | `/api/login` | JWT token + user data |
| GET | `/api/feed` | Listahan ng public posts (max 50) |
| GET | `/api/users/:username` | User profile + recent/top posts |

#### Protected — kailangan `Authorization: Bearer <token>`

| Method | Endpoint | Kukunin / gagawin dito |
|--------|----------|------------------------|
| POST | `/api/posts` | Mag-upload ng bagong post |
| POST | `/api/posts/:id/react` | Like o dislike |
| POST | `/api/users/:id/unfollow` | I-unfollow ang user |

> **Walang** `POST /api/users/:id/follow`. Auto-follow lang kapag nag-react sa post.

---

### POST `/api/register`

**Content-Type:** `multipart/form-data`

| Field | Required | Description |
|-------|----------|-------------|
| `username` | Yes | Unique |
| `email` | Yes | Unique |
| `password` | Yes | |
| `avatar` | No | Image file |

**Response `201`**

```json
{
  "message": "user registered successfully",
  "user": {
    "id": 1,
    "username": "juan",
    "email": "juan@example.com",
    "avatar_url": "/uploads/processed/avatar_juan.png",
    "created_at": "2026-05-26T10:00:00Z",
    "updated_at": "2026-05-26T10:00:00Z"
  }
}
```

| Status | `error` |
|--------|---------|
| `400` | `username, email, and password are required` |
| `409` | `username or email already taken` |

---

### POST `/api/login`

**Content-Type:** `application/json`

**Request**

```json
{
  "email": "juan@example.com",
  "password": "secret123"
}
```

**Response `200`**

```json
{
  "token": "eyJhbGciOiJIUzI1NiIs...",
  "user": {
    "id": 1,
    "username": "juan",
    "email": "juan@example.com",
    "avatar_url": "/uploads/processed/avatar_juan.png",
    "created_at": "2026-05-26T10:00:00Z",
    "updated_at": "2026-05-26T10:00:00Z"
  }
}
```

| Status | `error` |
|--------|---------|
| `400` | `invalid request` |
| `401` | `invalid credentials` |

---

### GET `/api/feed`

Public posts — newest first, max 50. **Walang auth.**

**Response `200`** — array ng `Post` (may `author_username`, `author_avatar`)

```json
[
  {
    "id": 5,
    "user_id": 2,
    "image_url": "/uploads/processed/maria_1716634567890.png",
    "title": "Sunset today",
    "is_public": true,
    "likes_count": 3,
    "dislikes_count": 0,
    "created_at": "2026-05-26T10:00:00Z",
    "updated_at": "2026-05-26T10:00:05Z",
    "author_username": "maria",
    "author_avatar": "/uploads/processed/avatar_maria.png"
  }
]
```

---

### GET `/api/users/:username`

**URL param:** `username` (hindi numeric ID)

**Response `200`**

```json
{
  "id": 2,
  "username": "maria",
  "avatar_url": "/uploads/processed/avatar_maria.png",
  "date_joined": "May 2026",
  "followers_count": 10,
  "is_following": false,
  "recent_posts": [],
  "top_posts": []
}
```

| Field | Description |
|-------|-------------|
| `recent_posts` | Huling 2 posts (public lang, maliban kung sariling profile) |
| `top_posts` | Top 5 posts by `likes_count` (public lang) |
| `is_following` | Kung fina-follow ng naka-login user *(see limitations)* |

| Status | `error` |
|--------|---------|
| `404` | `user not found` |

---

### POST `/api/posts`

**Auth required.** **Content-Type:** `multipart/form-data`

| Field | Required | Description |
|-------|----------|-------------|
| `image` | Yes | Photo file |
| `title` | No | Max 50 words |
| `is_public` | No | Default `true`; `"false"` = private |

**Response `201`**

```json
{
  "message": "post created (processing image)",
  "post_id": 12,
  "status": "processing"
}
```

> Pagkatapos mag-post, ang `image_url` sa feed/profile ay maaaring **blank** muna habang pinoproseso. I-refresh ang feed pagkalipas ng ilang segundo.

| Status | `error` |
|--------|---------|
| `400` | `image is required` |
| `400` | `title cannot exceed 50 words` |
| `401` | `missing token` / `invalid token` |
| `403` | `maximum of 7 posts reached. wait for older posts to be removed.` |
| `429` | `you can only post once per day` |

---

### POST `/api/posts/:id/react`

**Auth required.** **Content-Type:** `application/json`

**URL param:** `id` = post ID (integer)

**Request**

```json
{ "is_like": true }
```

| `is_like` | Meaning |
|-----------|---------|
| `true` | Like |
| `false` | Dislike |

**Behavior**

- Same reaction ulit → tinatanggal (toggle off)
- Mag-switch ng like ↔ dislike → ina-update ang counts
- Hindi pwedeng mag-react sa sariling post
- Auto-follow ang may-ari ng post

**Response `200`**

```json
{ "message": "reaction saved" }
```

| Status | `error` |
|--------|---------|
| `400` | `invalid post id` / `invalid request body` |
| `403` | `cannot react to your own post` |
| `404` | `post not found` |

---

### POST `/api/users/:id/unfollow`

**Auth required.**

**URL param:** `id` = numeric **user ID** (hindi username)

**Response `200`**

```json
{ "message": "unfollowed user 5" }
```

| Status | `error` |
|--------|---------|
| `400` | `invalid user id` |

---

## Response Schemas

### User

| Field | Type | Notes |
|-------|------|-------|
| `id` | number | |
| `username` | string | |
| `email` | string | Hindi laging kasama sa response |
| `avatar_url` | string | Relative path — tingnan [Static Files](#static-files-images) |
| `created_at` | string | ISO 8601 |
| `updated_at` | string | ISO 8601 |

### Post

| Field | Type | Notes |
|-------|------|-------|
| `id` | number | |
| `user_id` | number | |
| `image_url` | string | Puwedeng `""` habang processing |
| `title` | string | |
| `is_public` | boolean | |
| `likes_count` | number | |
| `dislikes_count` | number | |
| `created_at` | string \| null | ISO 8601 |
| `updated_at` | string \| null | ISO 8601 |
| `author_username` | string | Feed lang |
| `author_avatar` | string | Feed lang |

### UserProfile

| Field | Type | Notes |
|-------|------|-------|
| `id` | number | |
| `username` | string | |
| `avatar_url` | string | |
| `date_joined` | string | Hal. `"May 2026"` |
| `followers_count` | number | |
| `is_following` | boolean | |
| `recent_posts` | Post[] | Max 2 |
| `top_posts` | Post[] | Max 5 |

---

## Static Files (Images)

Ang API ay nagbabalik ng **relative path** sa `avatar_url` at `image_url`.

| `image_url` value | Buong URL |
|-------------------|-----------|
| `/uploads/processed/photo.png` | `http://localhost:8080/uploads/processed/photo.png` |
| `""` (empty) | Post ay pinoproseso pa — mag-refresh mamaya |

**Direct static route:** `GET http://localhost:8080/uploads/...`

---

## Business Rules

| Rule | Endpoint | Signal |
|------|----------|--------|
| 1 post per day (PHT) | `POST /api/posts` | `429` + `you can only post once per day` |
| Max 7 posts per user | `POST /api/posts` | `403` + `maximum of 7 posts reached...` |
| Async image processing | Feed / profile | `image_url` = `""` hanggang tapos ang worker |
| Public feed only | `GET /api/feed` | Private posts hindi lumalabas |
| No self-reactions | `POST /api/posts/:id/react` | `403` + `cannot react to your own post` |
| Follow via react only | — | Walang follow endpoint |
| Unfollow | `POST /api/users/:id/unfollow` | `:id` = user ID |
| Auto-delete old posts | — | Posts > 7 days — mawawala sa feed |

---

## Error Format

Lahat ng errors ay JSON:

```json
{ "error": "description of what went wrong" }
```

---

## Testing with curl

```bash
# Register
curl -X POST http://localhost:8080/api/register \
  -F "username=testuser" \
  -F "email=test@test.com" \
  -F "password=pass123"

# Login
curl -X POST http://localhost:8080/api/login \
  -H "Content-Type: application/json" \
  -d '{"email":"test@test.com","password":"pass123"}'

# Feed
curl http://localhost:8080/api/feed

# Profile
curl http://localhost:8080/api/users/testuser

# Create post
curl -X POST http://localhost:8080/api/posts \
  -H "Authorization: Bearer TOKEN" \
  -F "image=@/path/to/photo.jpg" \
  -F "title=My photo today"

# React
curl -X POST http://localhost:8080/api/posts/1/react \
  -H "Authorization: Bearer TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"is_like": true}'

# Unfollow
curl -X POST http://localhost:8080/api/users/2/unfollow \
  -H "Authorization: Bearer TOKEN"
```

---

## Known Limitations

| Issue | Notes |
|-------|-------|
| `GET /api/users/:username` walang auth | `is_following` laging `false` kahit may token |
| Walang follow endpoint | Follow lang sa pamamagitan ng react |
| Async image processing | `image_url` blank muna pagkatapos mag-post |
| Avatar path sa register | I-verify kung tama ang image URL sa browser |
| CORS fixed list | Idagdag ang production URL sa `main.go` |

---

## Project Structure

```text
backend/
├── main.go              # Routes, CORS
├── config/              # Environment
├── database/            # DB + schema.sql
├── handlers/            # auth, user, posts
├── middleware/          # JWT
├── models/              # User, Post, UserProfile
├── pipeline/            # Image processing
├── workers/             # Image queue + cleanup
├── jobs/
└── uploads/             # Gitignored
```

---

## Quick Reference

| What | Value |
|------|-------|
| Base URL | `http://localhost:8080` |
| API | `http://localhost:8080/api` |
| Images | `http://localhost:8080` + `image_url` |
| Login | `POST /api/login` — JSON |
| Register / Post | `POST` — `multipart/form-data` |
| Feed | `GET /api/feed` |
| Profile | `GET /api/users/:username` |
| Auth header | `Authorization: Bearer <token>` |
