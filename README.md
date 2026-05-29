# One Photo a Day

A minimalist social platform built around a single highly optimized 16-color image upload per user per day. The app focuses on constraint, curation, and ephemeral content.

## Project Structure

- `backend/` - Gin-based Go API server, image processing pipeline, database models, authentication, background workers.
- `frontend/` - Svelte + Tailwind UI, authentication modal, feed and profile pages, lightweight state management.

## Key Features

- User registration and login with optional avatar upload.
- One public or private post per day, enforced by server-side timezone-aware rate limiting.
- Automatic 7-day retention for posts; older posts are deleted by a scheduled background worker.
- Like/dislike reactions with auto-follow behavior when a user reacts to another user’s post.
- 16-color indexed PNG image processing pipeline with Bayer dithering and maximum compression.
- Profile pages showing recent posts and top liked posts.
- Minimalist dark/light theme support with pixelated rendering for processed images.
- Single-page 404 route using the same app design system.

## Backend Overview

### Tech Stack

- Go
- Gin framework
- GORM
- PostgreSQL
- robfig/cron
- disintegration/imaging
- golang.org/x/image/webp

### Important Backend Files

- `backend/main.go` - application entry point, router and worker startup.
- `backend/routes/routes.go` - API route definitions.
- `backend/handlers/` - request handlers for auth, posts, and user profile operations.
- `backend/services/` - business logic for posts, auth, user profiles, and timezone handling.
- `backend/pipeline/image.go` - image processing pipeline for resizing, quantization, dithering, and PNG encoding.
- `backend/workers/cleanup.go` - hourly cleanup of posts older than 7 days.
- `backend/database/schema.sql` - PostgreSQL schema for users, posts, follows, and reactions.

### API Endpoints

- `POST /api/register` - register new accounts, optionally process avatar upload.
- `POST /api/login` - authenticate and issue JWT.
- `GET /api/users/:username` - fetch public profile data, recent posts, and top posts.
- `GET /api/users/:username/followers` - fetch follower list.
- `POST /api/users/:id/unfollow` - unfollow a user.
- `POST /api/posts` - create a new post (multipart form upload).
- `POST /api/posts/:id/react` - like or dislike a post.
- `GET /api/feed` - fetch public feed.
- `GET /api/posts/:id` - fetch a single post.

## Frontend Overview

### Tech Stack

- Svelte
- Tailwind CSS
- Vite

### Important Frontend Files

- `frontend/src/routes/+page.svelte` - public feed and post composer.
- `frontend/src/routes/profile/[username]/+page.svelte` - profile page view.
- `frontend/src/lib/components/AuthModal.svelte` - login/register modal.
- `frontend/src/lib/components/PostComposer.svelte` - post creation UI.
- `frontend/src/lib/components/PostGrid.svelte` - feed and profile post grid.
- `frontend/src/lib/components/ProfileHeader.svelte` - profile header UI.
- `frontend/src/lib/components/NotFoundPage.svelte` - 404 page.
- `frontend/src/lib/api/client.js` - API client helper functions.
- `frontend/src/app.css` - theme variables and pixelated image utilities.

## Getting Started

### Backend

1. Install Go and PostgreSQL.
2. Create the database and run migrations using `backend/database/schema.sql`.
3. Configure environment variables or update `backend/config/config.go`.
4. Run the backend:

```bash
cd backend
go run .
```

### Frontend

1. Install Node.js.
2. Install dependencies:

```bash
cd frontend
npm install
```

3. Run the frontend:

```bash
npm run dev
```

## Notes

- Image uploads are processed into 16-color indexed PNGs on the backend.
- Private posts are hidden from public feed and appear only on the author’s profile.
- The 7-day cleanup worker runs hourly with `robfig/cron`.
- The site uses a dark-mode-friendly design system with `image-rendering: pixelated` for pixel art clarity.

## License

This repository does not include a license file by default.
