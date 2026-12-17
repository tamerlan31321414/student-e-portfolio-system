# API Contract — Student E-Portfolio System

**Version:** 1.0 (MVP)  
**Base URL (local):** `http://localhost:8080/api`  
**Frontend env variable:** `VITE_API_URL=http://localhost:8080/api`  
**Related Docs:** [Agreed MVP](MVP.md) · [Technology Comparison](05_technology_comparison.md)

This document is the single source of truth for all HTTP endpoints, request/response JSON payloads, validation rules, and error codes across the Go (`src/backend/`) and React + TypeScript (`src/frontend/`) codebases.

---

## Global Conventions

- **Content-Type:** `application/json` for all endpoints except file uploads (`multipart/form-data`).
- **Authentication:** Protected endpoints require an HTTP header:
  ```http
  Authorization: Bearer <jwt_token>
  ```
- **JSON Naming:** `snake_case` for all JSON object keys.
- **Empty Collections:** Always return `[]`, never `null`.
- **Timestamps & Dates:**
  - Timestamps (`created_at`, `updated_at`, `timestamp`): RFC3339 UTC (`"2026-12-17T18:00:00Z"`).
  - Achievement dates (`date`): ISO date `YYYY-MM-DD` (`"2026-10-12"`).
  - Monthly buckets (`month`): `YYYY-MM` (`"2026-10"`).
- **Standard Error Body:**
  ```json
  {
    "error": "human-readable error message"
  }
  ```

### Standard HTTP Status Codes

| Code | Meaning | Typical Cause |
|---|---|---|
| `200` | OK | Successful `GET`, `PUT`, `DELETE`, or `POST /api/auth/login` |
| `201` | Created | Resource created (`register`, create achievement, upload file) |
| `400` | Bad Request | Validation failure, malformed JSON, invalid path/query parameter |
| `401` | Unauthorized | Missing/invalid/expired JWT token or invalid login credentials |
| `403` | Forbidden | Authenticated user attempted to access another user's private resource |
| `404` | Not Found | Target user, achievement, or file does not exist |
| `409` | Conflict | Duplicate unique field (e.g., email already registered) |
| `413` | Payload Too Large | Uploaded file exceeds the `10 MB` limit |
| `415` | Unsupported Media Type | Disallowed file MIME type or extension |
| `500` | Internal Server Error | Unexpected database, Redis, MinIO, or server failure |
| `503` | Service Unavailable | Health check reports unreachable database |

---

## 0. Health Check (`DIP-14` — Implemented)

### `GET /api/health`
Public endpoint verifying API and PostgreSQL availability.

**Response `200 OK`:**
```json
{
  "status": "ok",
  "service": "e-portfolio-backend",
  "database": "ok",
  "timestamp": "2026-12-17T18:00:00Z"
}
```

**Response `503 Service Unavailable`:**
```json
{
  "status": "degraded",
  "service": "e-portfolio-backend",
  "database": "unreachable",
  "timestamp": "2026-12-17T18:00:00Z"
}
```

---

## 1. Authentication (`DIP-14` — Implemented)

Matches the live Go implementation in `src/backend/internal/handlers/auth.go` and `src/backend/internal/models/user.go`.

### `User` Object
```json
{
  "id": 1,
  "full_name": "Dilnaz Kairkulova",
  "email": "dilnaz@aitu.edu.kz",
  "role": "student",
  "created_at": "2026-12-17T18:00:00Z"
}
```
> Note: `password_hash` is stored in PostgreSQL only and is **never** included in JSON responses (`json:"-"`).

### `POST /api/auth/register`
Creates a new user account and returns a signed JWT.

**Request Body:**
```json
{
  "full_name": "Dilnaz Kairkulova",
  "email": "dilnaz@aitu.edu.kz",
  "password": "password123",
  "role": "student"
}
```

| Field | Type | Required | Rules |
|---|---|---|---|
| `full_name` | `string` | Yes | Trimmed length `2..255` |
| `email` | `string` | Yes | Valid email, max `255`, normalized to lowercase |
| `password` | `string` | Yes | Length `6..72` (bcrypt limit) |
| `role` | `string` | No | `"student"` (default) or `"supervisor"` |

**Response `201 Created`:**
```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "user": {
    "id": 1,
    "full_name": "Dilnaz Kairkulova",
    "email": "dilnaz@aitu.edu.kz",
    "role": "student",
    "created_at": "2026-12-17T18:00:00Z"
  }
}
```

**Error Responses:**
- `400 Bad Request` — invalid payload, `full_name` shorter than 2 chars, invalid email, password `< 6` chars, or invalid `role`.
- `409 Conflict` — `{ "error": "an account with this email already exists" }`.
- `500 Internal Server Error` — hashing, DB insert, or JWT signing failure.

---

### `POST /api/auth/login`
Authenticates an existing user and returns a signed JWT.

**Request Body:**
```json
{
  "email": "dilnaz@aitu.edu.kz",
  "password": "password123"
}
```

**Response `200 OK`:**
```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "user": {
    "id": 1,
    "full_name": "Dilnaz Kairkulova",
    "email": "dilnaz@aitu.edu.kz",
    "role": "student",
    "created_at": "2026-12-17T18:00:00Z"
  }
}
```

**Error Responses:**
- `400 Bad Request` — `{ "error": "valid email and password are required" }`.
- `401 Unauthorized` — `{ "error": "invalid email or password" }`.
- `500 Internal Server Error` — DB or token generation error.

---

### `GET /api/auth/me`
**Auth:** Required (`Bearer <token>`).  
Returns the currently authenticated user.

**Response `200 OK`:**
```json
{
  "user": {
    "id": 1,
    "full_name": "Dilnaz Kairkulova",
    "email": "dilnaz@aitu.edu.kz",
    "role": "student",
    "created_at": "2026-12-17T18:00:00Z"
  }
}
```

**Error Responses:**
- `401 Unauthorized` — missing `Authorization` header, non-`Bearer` scheme, invalid/expired token, or user no longer exists.
- `500 Internal Server Error` — failed to load user profile.

---

## 2. Student Profile (`DIP-15`)

### `Profile` Object
```json
{
  "user_id": 1,
  "email": "murat@aitu.edu.kz",
  "role": "student",
  "full_name": "Murat Tamerlan",
  "university": "Astana IT University",
  "major": "Software Engineering",
  "course": 4,
  "bio": "Undergraduate student specializing in backend systems and analytics.",
  "avatar_url": "https://example.com/avatars/murat.png",
  "updated_at": "2026-12-17T18:10:00Z"
}
```

### `GET /api/profile`
**Auth:** Required (`Bearer <token>`).  
Returns the authenticated user's profile. If extended profile fields have not been set yet, returns empty strings (`""`) for text fields and `null` for `course`.

**Response `200 OK`:**
```json
{
  "profile": {
    "user_id": 1,
    "email": "murat@aitu.edu.kz",
    "role": "student",
    "full_name": "Murat Tamerlan",
    "university": "Astana IT University",
    "major": "Software Engineering",
    "course": 4,
    "bio": "Undergraduate student specializing in backend systems and analytics.",
    "avatar_url": "",
    "updated_at": "2026-12-17T18:10:00Z"
  }
}
```

**Error Responses:** `401 Unauthorized`, `404 Not Found`, `500 Internal Server Error`.

---

### `PUT /api/profile`
**Auth:** Required (`Bearer <token>`).  
Updates the authenticated user's profile fields (and keeps `users.full_name` synchronized).

**Request Body:**
```json
{
  "full_name": "Murat Tamerlan",
  "university": "Astana IT University",
  "major": "Software Engineering",
  "course": 4,
  "bio": "Undergraduate student specializing in backend systems and analytics.",
  "avatar_url": "https://example.com/avatars/murat.png"
}
```

| Field | Type | Required | Rules |
|---|---|---|---|
| `full_name` | `string` | Yes | Trimmed length `2..255` |
| `university` | `string` | No | Max `255` chars (default `""`) |
| `major` | `string` | No | Max `255` chars (default `""`) |
| `course` | `integer \| null` | No | Integer `1..6` or `null` |
| `bio` | `string` | No | Max `1000` chars (default `""`) |
| `avatar_url` | `string` | No | Empty string or valid `http://`/`https://` URL, max `500` chars |

**Response `200 OK`:**
```json
{
  "profile": {
    "user_id": 1,
    "email": "murat@aitu.edu.kz",
    "role": "student",
    "full_name": "Murat Tamerlan",
    "university": "Astana IT University",
    "major": "Software Engineering",
    "course": 4,
    "bio": "Undergraduate student specializing in backend systems and analytics.",
    "avatar_url": "https://example.com/avatars/murat.png",
    "updated_at": "2026-12-17T18:15:00Z"
  }
}
```

**Error Responses:**
- `400 Bad Request` — invalid `full_name`, `course` outside `1..6`, invalid `avatar_url`, or field exceeds max length.
- `401 Unauthorized` — missing or invalid JWT.
- `500 Internal Server Error` — database update failure.

---

## 3. Achievements (`DIP-16`)

### Allowed Enum Values
- **`category`:** `"academic"` | `"competition"` | `"certification"` | `"project"` | `"research"` | `"extracurricular"` | `"other"`
- **`visibility`:** `"public"` | `"private"` (default: `"public"`)

### `Achievement` Object
```json
{
  "id": 101,
  "user_id": 1,
  "title": "1st Place — AITU Hackathon 2026",
  "category": "competition",
  "description": "Built a real-time student analytics prototype in 24 hours.",
  "date": "2026-10-12",
  "organization": "Astana IT University",
  "visibility": "public",
  "files": [],
  "created_at": "2026-12-17T18:20:00Z",
  "updated_at": "2026-12-17T18:20:00Z"
}
```

### `GET /api/achievements`
**Auth:** Required (`Bearer <token>`).  
Lists all achievements belonging to the authenticated user, ordered by `date DESC, id DESC`.

**Optional Query Parameters:**
- `category` — filter by one of the allowed `category` values (e.g. `?category=competition`).
- `visibility` — filter by `"public"` or `"private"`.
- `search` — case-insensitive substring match against `title` or `organization`.

**Response `200 OK`:**
```json
{
  "achievements": [
    {
      "id": 101,
      "user_id": 1,
      "title": "1st Place — AITU Hackathon 2026",
      "category": "competition",
      "description": "Built a real-time student analytics prototype in 24 hours.",
      "date": "2026-10-12",
      "organization": "Astana IT University",
      "visibility": "public",
      "files": [],
      "created_at": "2026-12-17T18:20:00Z",
      "updated_at": "2026-12-17T18:20:00Z"
    }
  ],
  "total": 1
}
```

**Error Responses:** `400 Bad Request` (invalid `category` or `visibility` query), `401 Unauthorized`, `500 Internal Server Error`.

---

### `POST /api/achievements`
**Auth:** Required (`Bearer <token>`).  
Creates a new achievement for the authenticated user (and invalidates cached analytics in Redis).

**Request Body:**
```json
{
  "title": "1st Place — AITU Hackathon 2026",
  "category": "competition",
  "description": "Built a real-time student analytics prototype in 24 hours.",
  "date": "2026-10-12",
  "organization": "Astana IT University",
  "visibility": "public"
}
```

| Field | Type | Required | Rules |
|---|---|---|---|
| `title` | `string` | Yes | Trimmed length `2..255` |
| `category` | `string` | Yes | One of allowed `category` values |
| `description` | `string` | No | Max `2000` chars (default `""`) |
| `date` | `string` | Yes | Valid `YYYY-MM-DD` date |
| `organization` | `string` | No | Max `255` chars (default `""`) |
| `visibility` | `string` | No | `"public"` (default) or `"private"` |

**Response `201 Created`:**
```json
{
  "achievement": {
    "id": 101,
    "user_id": 1,
    "title": "1st Place — AITU Hackathon 2026",
    "category": "competition",
    "description": "Built a real-time student analytics prototype in 24 hours.",
    "date": "2026-10-12",
    "organization": "Astana IT University",
    "visibility": "public",
    "files": [],
    "created_at": "2026-12-17T18:20:00Z",
    "updated_at": "2026-12-17T18:20:00Z"
  }
}
```

**Error Responses:** `400 Bad Request`, `401 Unauthorized`, `500 Internal Server Error`.

---

### `GET /api/achievements/:id`
**Auth:** Required (`Bearer <token>`).  
Returns a single achievement (including its attached `files` metadata) owned by the authenticated user.

**Response `200 OK`:**
```json
{
  "achievement": {
    "id": 101,
    "user_id": 1,
    "title": "1st Place — AITU Hackathon 2026",
    "category": "competition",
    "description": "Built a real-time student analytics prototype in 24 hours.",
    "date": "2026-10-12",
    "organization": "Astana IT University",
    "visibility": "public",
    "files": [
      {
        "id": 10,
        "achievement_id": 101,
        "file_name": "certificate.pdf",
        "content_type": "application/pdf",
        "size_bytes": 248312,
        "url": "/api/files/10",
        "created_at": "2026-12-17T18:22:00Z"
      }
    ],
    "created_at": "2026-12-17T18:20:00Z",
    "updated_at": "2026-12-17T18:20:00Z"
  }
}
```

**Error Responses:** `400 Bad Request` (non-numeric `:id`), `401 Unauthorized`, `403 Forbidden` (belongs to another user), `404 Not Found`, `500 Internal Server Error`.

---

### `PUT /api/achievements/:id`
**Auth:** Required (`Bearer <token>`).  
Updates an existing achievement owned by the authenticated user (and invalidates cached analytics in Redis).

**Request Body:** Same schema and validation rules as `POST /api/achievements`.

**Response `200 OK`:**
```json
{
  "achievement": {
    "id": 101,
    "user_id": 1,
    "title": "1st Place — AITU Hackathon 2026 (Updated)",
    "category": "competition",
    "description": "Updated description.",
    "date": "2026-10-12",
    "organization": "Astana IT University",
    "visibility": "private",
    "files": [],
    "created_at": "2026-12-17T18:20:00Z",
    "updated_at": "2026-12-17T18:25:00Z"
  }
}
```

**Error Responses:** `400 Bad Request`, `401 Unauthorized`, `403 Forbidden`, `404 Not Found`, `500 Internal Server Error`.

---

### `DELETE /api/achievements/:id`
**Auth:** Required (`Bearer <token>`).  
Deletes an achievement owned by the authenticated user, removes any attached files from MinIO & PostgreSQL, and invalidates cached analytics in Redis.

**Response `200 OK`:**
```json
{
  "message": "achievement deleted"
}
```

**Error Responses:** `400 Bad Request`, `401 Unauthorized`, `403 Forbidden`, `404 Not Found`, `500 Internal Server Error`.

---

## 4. Supporting Files & Certificates (`DIP-17`)

Files are stored in **MinIO (S3-compatible object storage)** and indexed in PostgreSQL.

- **Allowed MIME types:** `application/pdf`, `image/png`, `image/jpeg`, `image/webp`
- **Maximum file size:** `10 MB` (`10485760` bytes)

### `File` Metadata Object
```json
{
  "id": 10,
  "achievement_id": 101,
  "file_name": "hackathon_certificate.pdf",
  "content_type": "application/pdf",
  "size_bytes": 248312,
  "url": "/api/files/10",
  "created_at": "2026-12-17T18:22:00Z"
}
```

### `POST /api/achievements/:id/files`
**Auth:** Required (`Bearer <token>`).  
**Content-Type:** `multipart/form-data`  
Uploads a supporting document and attaches it to achievement `:id` (must belong to the authenticated user).

**Form Fields:**
| Field | Type | Required | Rules |
|---|---|---|---|
| `file` | binary file | Yes | Max `10 MB`; MIME must be PDF, PNG, JPEG, or WebP |

**Response `201 Created`:**
```json
{
  "file": {
    "id": 10,
    "achievement_id": 101,
    "file_name": "hackathon_certificate.pdf",
    "content_type": "application/pdf",
    "size_bytes": 248312,
    "url": "/api/files/10",
    "created_at": "2026-12-17T18:22:00Z"
  }
}
```

**Error Responses:**
- `400 Bad Request` — invalid `:id` or missing `file` form field.
- `401 Unauthorized` — missing or invalid JWT.
- `403 Forbidden` — achievement belongs to another user.
- `404 Not Found` — achievement not found.
- `413 Payload Too Large` — `{ "error": "file exceeds maximum allowed size of 10MB" }`.
- `415 Unsupported Media Type` — `{ "error": "unsupported file type; allowed: PDF, PNG, JPEG, WebP" }`.
- `500 Internal Server Error` — MinIO upload or DB error.

---

### `GET /api/files/:id`
**Auth:** Required (`Bearer <token>`).  
Streams the binary file from MinIO if owned by the authenticated user.

**Optional Query Parameters:**
- `download=true` — sets `Content-Disposition: attachment; filename="<file_name>"` instead of `inline`.

**Response `200 OK`:**
- Headers:
  - `Content-Type: <stored content_type>`
  - `Content-Disposition: inline; filename="<file_name>"` (or `attachment`)
  - `Content-Length: <size_bytes>`
- Body: raw file bytes.

**Error Responses:** `400 Bad Request`, `401 Unauthorized`, `403 Forbidden`, `404 Not Found`, `500 Internal Server Error`.

---

### `DELETE /api/files/:id`
**Auth:** Required (`Bearer <token>`).  
Deletes the file from MinIO and removes its metadata record from PostgreSQL (owner only).

**Response `200 OK`:**
```json
{
  "message": "file deleted"
}
```

**Error Responses:** `400 Bad Request`, `401 Unauthorized`, `403 Forbidden`, `404 Not Found`, `500 Internal Server Error`.

---

## 5. Privacy Settings (`DIP-18`)

### `PrivacySettings` Object
```json
{
  "portfolio_visibility": "private",
  "show_email": false,
  "show_analytics": true,
  "updated_at": "2026-12-17T18:30:00Z"
}
```
Default values for newly created users:
- `portfolio_visibility`: `"private"`
- `show_email`: `false`
- `show_analytics`: `true`

### `GET /api/settings/privacy`
**Auth:** Required (`Bearer <token>`).  
Returns the authenticated user's privacy settings.

**Response `200 OK`:**
```json
{
  "privacy": {
    "portfolio_visibility": "private",
    "show_email": false,
    "show_analytics": true,
    "updated_at": "2026-12-17T18:30:00Z"
  }
}
```

**Error Responses:** `401 Unauthorized`, `500 Internal Server Error`.

---

### `PUT /api/settings/privacy`
**Auth:** Required (`Bearer <token>`).  
Updates the authenticated user's privacy preferences.

**Request Body:**
```json
{
  "portfolio_visibility": "public",
  "show_email": true,
  "show_analytics": true
}
```

| Field | Type | Required | Rules |
|---|---|---|---|
| `portfolio_visibility` | `string` | Yes | `"public"` or `"private"` |
| `show_email` | `boolean` | Yes | `true` or `false` |
| `show_analytics` | `boolean` | Yes | `true` or `false` |

**Response `200 OK`:**
```json
{
  "privacy": {
    "portfolio_visibility": "public",
    "show_email": true,
    "show_analytics": true,
    "updated_at": "2026-12-17T18:31:00Z"
  }
}
```

**Error Responses:**
- `400 Bad Request` — invalid `portfolio_visibility` or missing boolean field.
- `401 Unauthorized` — missing or invalid JWT.
- `500 Internal Server Error` — database update failure.

---

## 6. Achievement Analytics (`DIP-19`)

### `GET /api/analytics/summary`
**Auth:** Required (`Bearer <token>`).  
Returns descriptive achievement statistics for the authenticated user, ready for rendering in Apache ECharts. Responses may be cached in Redis per user and invalidated whenever achievements are created, updated, or deleted.

**Optional Query Parameters:**
- `from` — start date inclusive (`YYYY-MM-DD`).
- `to` — end date inclusive (`YYYY-MM-DD`).

**Response `200 OK`:**
```json
{
  "total_count": 12,
  "by_category": [
    { "category": "academic", "count": 4 },
    { "category": "competition", "count": 3 },
    { "category": "certification", "count": 3 },
    { "category": "project", "count": 2 }
  ],
  "by_month": [
    { "month": "2026-09", "count": 2 },
    { "month": "2026-10", "count": 5 },
    { "month": "2026-11", "count": 3 },
    { "month": "2026-12", "count": 2 }
  ],
  "recent_achievements": [
    {
      "id": 105,
      "title": "AWS Cloud Practitioner",
      "category": "certification",
      "date": "2026-12-10",
      "organization": "Amazon Web Services",
      "visibility": "public"
    },
    {
      "id": 101,
      "title": "1st Place — AITU Hackathon 2026",
      "category": "competition",
      "date": "2026-10-12",
      "organization": "Astana IT University",
      "visibility": "public"
    }
  ]
}
```

**Field Guarantees:**
- `total_count` (`integer`): total number of matching achievements (`0` if none).
- `by_category` (`array`): `{ "category": string, "count": integer }` sorted by `count DESC`; empty array `[]` if none.
- `by_month` (`array`): `{ "month": "YYYY-MM", "count": integer }` sorted chronologically ascending; empty array `[]` if none.
- `recent_achievements` (`array`): up to `5` most recent achievements ordered by `date DESC, id DESC`; empty array `[]` if none.

**Error Responses:**
- `400 Bad Request` — invalid `from`/`to` date format or `from > to`.
- `401 Unauthorized` — missing or invalid JWT.
- `500 Internal Server Error` — query or cache failure.
