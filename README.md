# HomeDocs

**HomeDocs** is a lightweight, single-binary household vault for tracking **document expirations** (passports, IDs, insurance, contracts) and **product warranties & receipts** — storing structured metadata and schedules in **SQLite** and backing up uploaded files directly to **Google Drive** (with local disk fallback).

---

## Features

- **Unified Expiration Timeline:** Manage Documents & Warranties together with color-coded countdown status (`Expired`, `Expiring Soon`, `Active`, `Lifetime`, `Archived`).
- **Configurable Warnings:** Set global default warning windows (e.g. `30, 7, 1` days before expiry) and override per item (e.g. `90` days for passports).
- **Google Drive Storage (`/HomeDocs/`):** Uploads PDFs, receipts, and scans directly to `/HomeDocs/Documents/` and `/HomeDocs/Warranties/` using OAuth 2.0 (`drive.file` scope). Falls back to `/data/uploads` if Drive is not linked yet, with one-click migration once connected.
- **Safe Deletion:** Deleting an attachment in HomeDocs moves the file to **Google Drive Trash** (recoverable for 30 days) instead of permanently erasing it.
- **Inline Preview & Direct Drive Link:** Preview PDFs, images, and text files inside HomeDocs or jump straight to Google Drive.
- **Warranty Duration Calculator:** Enter a purchase date and click `6 mo`, `1 yr`, `2 yr`, `3 yr`, `5 yr`, or custom months to calculate the expiration date.
- **Renewal Workflow:** Click **Mark as Renewed** to archive the old item and pre-fill its replacement while keeping renewal lineage linked.
- **Fast Search & Single-Binary Footprint:** SQLite WAL + FTS5 full-text search + embedded Svelte 5 UI compiled into a single Go binary.

---

## Quick Start

### Option 1: Docker Compose

1. Copy `.env.example` to `.env` and customize `HOMEDOCS_BASE_URL` (and optional Google Drive credentials).
2. Start HomeDocs:
   ```bash
   docker compose up -d --build
   ```
3. Open `http://localhost:8080` and create your household account on first run.

### Option 2: Build Single Binary from Source

Requires Go `1.26+`, Node `22+`, and `pnpm`:

```bash
make build
./bin/homedocs
```

---

## Google Drive OAuth Setup (5-Minute Guide)

HomeDocs uses **OAuth 2.0 User Authorization** with the non-sensitive `https://www.googleapis.com/auth/drive.file` scope so files are stored using your personal Google Drive quota and only HomeDocs-created files are accessible.

1. Open [Google Cloud Console](https://console.cloud.google.com/) and create a project (e.g. `HomeDocs`).
2. Go to **APIs & Services → Library**, search for **Google Drive API**, and click **Enable**.
3. Go to **APIs & Services → OAuth consent screen**:
   - Select **External** user type and fill in App Name (`HomeDocs`) and your email.
   - Add the non-sensitive scope: `https://www.googleapis.com/auth/drive.file`.
   - **Important:** Click **Publish App** to move the consent screen from *Testing* to **Production** (so refresh tokens do not expire after 7 days; because `drive.file` is non-sensitive, no restricted-scope security audit is required for personal usage).
4. Go to **APIs & Services → Credentials → Create Credentials → OAuth client ID**:
   - Application type: **Web application**
   - Authorized redirect URI: `http://localhost:8080/api/v1/gdrive/callback` (replace `http://localhost:8080` with your `HOMEDOCS_BASE_URL` if hosted on a domain/LAN IP).
5. Set `HOMEDOCS_GDRIVE_CLIENT_ID` and `HOMEDOCS_GDRIVE_CLIENT_SECRET` in `.env` or environment variables, restart HomeDocs, and click **Connect Google Drive** in **Settings**.

---

## Configuration

| Variable | Default | Description |
|---|---|---|
| `HOMEDOCS_ADDR` | `:8080` | HTTP server bind address |
| `HOMEDOCS_DATA_DIR` | `./data` | Directory for `homedocs.db`, `secret.key`, and local fallback `uploads/` |
| `HOMEDOCS_BASE_URL` | `http://localhost:8080` | Public URL used for Google OAuth redirect URI |
| `HOMEDOCS_SECRET_KEY` | *(auto-generated)* | 32-byte key (64-char hex or base64) encrypting stored OAuth tokens |
| `HOMEDOCS_MAX_UPLOAD_MB` | `25` | Max attachment upload size in MB |
| `HOMEDOCS_GDRIVE_CLIENT_ID` | *(empty)* | Google OAuth Client ID |
| `HOMEDOCS_GDRIVE_CLIENT_SECRET` | *(empty)* | Google OAuth Client Secret |
| `HOMEDOCS_COOKIE_SECURE` | *(auto from HTTPS)* | Override `Secure` attribute on session cookies |
