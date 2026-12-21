<p align="center">
  <img src="frontend/assets/logo.png" alt="G-CATION logo" width="160">
</p>

<h1 align="center">G-CATION</h1>

<p align="center"><b>Learn. Grow. Succeed.</b><br>
An online education platform where students join courses, pay with UPI, and learn with live classes,
community and updates, all in one place.</p>

<p align="center">
  <a href="https://gcation.vercel.app"><img src="https://img.shields.io/badge/%E2%96%B2%20Live%20website-gcation.vercel.app-7c3aed?style=for-the-badge&logo=vercel&logoColor=white&labelColor=000000" alt="Live website: gcation.vercel.app"></a>
  <a href="https://gcation.onrender.com"><img src="https://img.shields.io/badge/API-gcation.onrender.com-46E3B7?style=for-the-badge&logo=render&logoColor=white&labelColor=000000" alt="API: gcation.onrender.com"></a>
  <a href="https://github.com/anikchand461/gcation"><img src="https://img.shields.io/badge/GitHub-anikchand461%2Fgcation-24292f?style=for-the-badge&logo=github&logoColor=white&labelColor=000000" alt="GitHub repository"></a>
  <a href="https://github.com/anikchand461/gcation/releases/latest/download/gcation.apk"><img src="https://img.shields.io/badge/Download-Android%20APK-3DDC84?style=for-the-badge&logo=android&logoColor=white&labelColor=000000" alt="Download the Android app"></a>
</p>

<p align="center">
  <img src="https://img.shields.io/badge/FastAPI-009688?style=flat-square&logo=fastapi&logoColor=white" alt="FastAPI">
  <img src="https://img.shields.io/badge/Python-3.12-3776AB?style=flat-square&logo=python&logoColor=white" alt="Python">
  <img src="https://img.shields.io/badge/Postgres-Neon-00E599?style=flat-square&logo=postgresql&logoColor=white" alt="Neon Postgres">
  <img src="https://img.shields.io/badge/JavaScript-vanilla-F7DF1E?style=flat-square&logo=javascript&logoColor=black" alt="Vanilla JavaScript">
  <img src="https://img.shields.io/badge/Payments-UPI%20QR-5f259f?style=flat-square" alt="UPI QR payments">
</p>

<p align="center">
  <a href="https://gcation.vercel.app"><b>Open the website</b></a> &nbsp;·&nbsp;
  <a href="https://github.com/anikchand461/gcation/releases/latest/download/gcation.apk"><b>Download the Android app</b></a> &nbsp;·&nbsp;
  <a href="backend/API.md"><b>API reference</b></a>
</p>

---

## Overview

G-CATION runs any kind of course: academic subjects, languages, skills, test preparation,
bootcamps and more. Students register, choose a course, pay by UPI QR or cash, and get access
for a fixed period once the admin verifies the payment. Each access grant has a PDF receipt
available on demand. No payment gateway is needed.

| Layer | Technology | Hosting |
|---|---|---|
| Web frontend | HTML, CSS and vanilla JavaScript | Vercel |
| Backend API | FastAPI and Python 3.12 | Render |
| Android app | Go + Gio | GitHub Releases |
| Database | Neon Postgres | Neon |

## Contents

- [Architecture](#architecture)
- [Features](#features)
- [How it works](#how-it-works)
- [Android app](#android-app)
- [Project structure](#project-structure)
- [Local setup](#local-setup)
- [Deployment](#deployment)
- [Security and operations](#security-and-operations)
- [API reference](#api-reference)

## Architecture

![G-CATION high-level architecture](frontend/assets/gcation-hld.png)

[Open the full-size HLD image](frontend/assets/gcation-hld.png)

**Request flow:** `Web / Android -> FastAPI -> Neon Postgres`. Google OAuth is used for student
and management sign-in; the admin has its own login.

## Features

### Students

- Register and log in with a mobile number and password, or Google; older accounts can use email
- Browse courses with thumbnails, highlights, price and duration
- Pay with a **primary** or **secondary** UPI QR, open a UPI app directly, or choose cash
- Send payment details, including payer, app/bank, UTR, screenshot and referral information
- Follow verification and see active courses, days left and classroom links
- Read updates with unread counts and optional browser alerts
- Download a PDF receipt for every access grant

### Admin

- One login with no public sign-up
- Overview of payments to verify, courses expiring soon and recent payments
- Search and filter students; give, extend or revoke access and reset passwords
- Review payment notes and history, export CSV and download PDF receipts
- Manage courses, thumbnails, highlights, pricing and visibility
- Manage both payment QR slots and the support phone number
- Post updates to management, all paid students, or selected courses
- Manage management members, invite codes and update-posting permissions

### Management

- View courses and prices and share a **GCM### Management ID**
- Register with an admin-provided invite code or Google sign-in
- Receive updates targeted to the management team
- Post updates when the admin enables `can_post_updates`
- Management members cannot enroll students

### Everyone

- Light and dark themes that follow the device until a preference is chosen
- Responsive layouts for phones and laptops
- Logo loading screen and smooth page transitions

## How it works

### Payment and access

1. A student registers, opens a course and selects a payment method.
2. They pay by UPI or cash and submit the payment details.
3. The admin checks the payment and clicks **Give access**, choosing the period.
4. The course unlocks immediately; renewals add time after the current end date.
5. Access is evaluated from the saved enrollment periods, so expired access ends automatically.

### Receipts

Each access grant has an on-demand PDF receipt built from the saved payment record. It contains:

- Receipt number (`GC-<year>-<number>`), date and student details
- Course, access period and amount paid
- Payment details, including bank, payer and UTR when available
- A **PAID** stamp, or **ACCESS REVOKED** if the grant was revoked later

Students can open receipts from **Profile → Payment receipts** or a paid course. Admins can open
them from **Payments** or a student's access and payment history. The PDF uses standard fonts,
so names should be written in English letters.

### Authentication

- Students and management use mobile/password or Google sign-in; legacy email login remains available
- The admin uses a separate fixed login
- Sessions use opaque hashed tokens with cookies and Bearer-token support
- Password changes and resets revoke other sessions for the account

## Android app

The native Go + Gio app supports student, admin and management flows and uses the same FastAPI
backend as the website.

Download the latest version: **[gcation.apk](https://github.com/anikchand461/gcation/releases/latest/download/gcation.apk)**
(Android 7.0 or newer). All versions are on the [Releases](https://github.com/anikchand461/gcation/releases) page.

1. Download the APK on your phone and open it.
2. If Android asks, allow installs from your browser or file manager.
3. Tap **Install**, then choose **Student**, **Management** or **Admin**.

To build it yourself, see [mobile/README.md](mobile/README.md).

## Project structure

```text
gcation/
├── backend/
│   ├── app/
│   │   ├── main.py          App setup and CORS middleware
│   │   ├── config.py        Settings read from .env
│   │   ├── db.py            Neon connection pool and schema migrations
│   │   ├── auth.py          Sessions, cookies and Bearer tokens
│   │   ├── google.py        Google sign-in and token verification
│   │   ├── access.py        Course access rules and shared helpers
│   │   ├── receipts.py      On-demand PDF receipts
│   │   ├── screenshots.py   Payment screenshot cleanup
│   │   └── routers/         public, accounts, student, admin, management
│   ├── API.md               Endpoint reference
│   ├── requirements.txt
│   └── .env.example         Configuration template
├── frontend/
│   ├── index.html           Public website
│   ├── login.html           Student login and registration
│   ├── dashboard.html       Student dashboard
│   ├── admin-login.html     Admin login
│   ├── admin.html           Admin dashboard
│   ├── management-login.html
│   ├── management.html      Management dashboard
│   ├── assets/              Logos and gcation-hld.png
│   ├── css/style.css        Design system and themes
│   └── js/                  API, dashboard, admin and management code
├── mobile/                  Go + Gio Android app
└── run.sh                   Starts backend and frontend together
```

## Local setup

You need **Python 3.11+** and a free **[Neon](https://neon.tech)** Postgres database.

1. Create the settings file:

   ```bash
   cp backend/.env.example backend/.env
   ```

2. Fill in `backend/.env`:

   | Key | What to put |
   |---|---|
   | `DATABASE_URL` | Neon dashboard → **Connect** → connection string |
   | `ADMIN_USERNAME`, `ADMIN_PASSWORD` | First admin login; password at least 8 characters |
   | `UPI_ID`, `UPI_PAYEE_NAME`, `CONTACT_PHONE` | Optional initial QR and support details |
   | `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET` | Optional Google sign-in credentials |
   | `API_PUBLIC_URL` | Public backend URL used for the Google callback |
   | `COOKIE_SECURE` | `false` locally, `true` on HTTPS |

   After the first start, manage the admin login, QR codes and support number from the admin dashboard.
   For Google sign-in, register `<API_PUBLIC_URL>/api/auth/google/callback` in Google Cloud.

3. Run the project:

   ```bash
   ./run.sh
   ```

   The first run creates the Python environment and installs packages. Tables are created in Neon
   automatically on first start, and existing databases are upgraded in place.

   - Website: http://127.0.0.1:5500
   - Admin: http://127.0.0.1:5500/admin-login.html

> Use **127.0.0.1** for local development. Browsers treat `localhost` and `127.0.0.1` as different
> sites, which can affect login-cookie behavior.

<details>
<summary>Running the two servers by hand</summary>

```bash
# Terminal 1: backend on port 8000
cd backend
python3 -m venv .venv
.venv/bin/pip install -r requirements.txt
.venv/bin/uvicorn app.main:app --reload --port 8000

# Terminal 2: frontend on port 5500
cd frontend
python3 -m http.server 5500
```

</details>

## Deployment

The live setup uses **Vercel** for the static frontend, **Render** for the API and **Neon** for Postgres.

| Layer | Platform | Notes |
|---|---|---|
| Web frontend | Vercel | Static site; no build command |
| Backend API | Render | Singapore region; `uvicorn app.main:app` |
| Database | Neon | Postgres in Singapore; scale-to-zero friendly |

### Render web service

| Setting | Value |
|---|---|
| Language | Python 3 |
| Root Directory | `backend` |
| Build Command | `pip install -r requirements.txt` |
| Start Command | `uvicorn app.main:app --host 0.0.0.0 --port $PORT` |
| Health Check Path | `/` |
| Environment | `PYTHON_VERSION=3.12.8`, `DATABASE_URL`, `ADMIN_USERNAME`, `ADMIN_PASSWORD`, `COOKIE_SECURE=true` |

### Connect the frontend and backend

1. Set `API_BASE` in `frontend/js/config.js` to the backend address.
2. Add the website address to `allow_origins` in `backend/app/main.py`.
3. Set `API_PUBLIC_URL` to the public backend URL and register its Google callback in Google Cloud.

The website sends the session token as `Authorization: Bearer …`, so Vercel and Render can be on
different domains. Cookie fallback is also supported.

## Security and operations

### Security

- `backend/.env` contains secrets and is git-ignored; never commit it or put `DATABASE_URL` in the frontend
- Passwords are hashed with scrypt, and repeated wrong logins are throttled
- Write requests require JSON, and CORS allows only the configured frontend origins
- Web clients store tokens and send Bearer headers; logging out removes them
- Password changes and resets end other sessions
- Students can only download their own receipts
- Google client secrets stay in backend environment variables

### Admin recovery

From the `backend` folder on the server, run:

```bash
.venv/bin/python -m app.reset_admin
```

This resets the admin login to `ADMIN_USERNAME` / `ADMIN_PASSWORD` from `backend/.env` and logs out
all admin sessions.

### Operational notes

- Login throttling and screenshot cleanup state are per process; the current deployment uses one
  Render instance
- Payment screenshots are deleted five minutes after claim approval
- Uploaded thumbnails, QR images and screenshots are stored as `BYTEA`; there is no object storage
- Payment verification is manual; there is no payment-gateway webhook

## API reference

See [`backend/API.md`](backend/API.md) for the complete endpoint reference.

Native apps log in with `"client": "app"` to receive a token, then send it as
`Authorization: Bearer <token>`. The Android build and signing guide is in
[`mobile/README.md`](mobile/README.md).
