# 🧠 Mindful Ink API

A backend service for **Mindful Ink**, a digital product store that enables seamless checkout, payment, and automatic delivery of downloadable assets via email.

Built with **Golang**, **Gin**, **Supabase**, and **PayPal API** — designed with scalability and clean architecture principles.

---

## 🏗️ System Overview

### 🔸 High-level Flow

User (Buyer) → Frontend (Next.js CMS + Store) → Backend (Golang API) → PayPal API → Resend Email API → Supabase DB & Storage

Flow Summary:
1. Buyer checks out through frontend
2. Backend creates PayPal order
3. PayPal notifies backend via webhook
4. Backend updates order, generates secure download token
5. Resend API sends purchase email with download link
6. Supabase handles database and file storage

---

## ⚙️ Tech Stack

Layer | Technology
------|-------------
Language | Go 1.23+
Framework | Gin Gonic
ORM | GORM
Database | Supabase PostgreSQL
Storage | Supabase Storage
Payment Gateway | PayPal REST API
Email Service | Resend
Authentication | JWT (Admin only)
Deployment | Railway / Render (Backend), Vercel (Frontend)

---

## 🧩 Architecture Overview

Mindful Ink API is built using a **modular monolith** architecture with clean separation of concerns.

Project Structure:
mindful-ink-api/
│
├── config/           → DB connection, environment setup
├── handlers/         → HTTP controllers (route handlers)
├── middleware/       → Auth, error handling, etc.
├── models/           → Database models (GORM)
├── repositories/     → Data access layer
├── services/         → Business logic (Email, Payment, Download)
├── seed/             → Initial admin setup
├── main.go           → Entry point
└── Dockerfile        → Container setup

Layered Design:
Router → Controllers → Services → Repositories → External Clients (PayPal, Resend, Supabase)

---

## 📦 Features

### ✅ Phase 1 — Core Features
- PayPal Integration (sandbox & live ready)
- Webhook Listener for completed payments
- Orders & Products CRUD
- Admin Auth (JWT)
- Email Delivery via Resend

### 🚧 Phase 2 — Advanced Features (In Progress)
- Secure File Download (token-based)
- CMS Dashboard (Next.js)
- Invoice Generator (PDF)
- Analytics Dashboard
- Coupon Codes System
- Telegram Notifier

---

## 🧰 API Endpoints

Endpoint | Method | Description
----------|--------|-------------
/api/v1/payment/create | POST | Create a new PayPal order
/api/v1/payment/webhook | POST | Handle PayPal payment completion
/api/v1/payment/capture/:orderID | POST | Capture PayPal order manually
/api/v1/download/:token | GET | Verify token & return file link
/api/v1/test/email | POST | Test email sending (Resend API)
/api/v1/admin/login | POST | Admin authentication
/api/v1/admin/me | GET | Verify admin session
/api/v1/products | CRUD | Manage product data

---

## 🧾 Database Schema (Simplified)

ADMINS
- id
- email
- password_hash
- role
- created_at

PRODUCTS
- id
- title
- price
- description
- file_url
- is_active

ORDERS
- id
- order_number
- buyer_email
- total_amount
- status
- pay_pal_order_id
- paid_at

ORDER_ITEMS
- id
- order_id
- product_id
- quantity
- subtotal

DOWNLOAD_TOKENS
- id
- order_id
- product_id
- token
- expires_at

EMAIL_TEMPLATES
- id
- name
- subject
- body_html

Relationships:
- ADMIN manages EMAIL_TEMPLATES
- ORDERS contain ORDER_ITEMS
- PRODUCTS sold_as ORDER_ITEMS
- ORDERS issue DOWNLOAD_TOKENS
- PRODUCTS available_for DOWNLOAD_TOKENS

---

## 🧠 Webhook Flow

1. PayPal sends POST /api/v1/payment/webhook
2. Backend updates order → COMPLETED
3. Backend creates download token (24-hour expiry)
4. Backend sends email with download link
5. Buyer clicks link → verified token → gets file

---

## 💾 Local Development

### Requirements
- Go 1.23+
- Docker
- PostgreSQL / Supabase
- PayPal Developer Account
- Resend API Key

### Setup

1. Install dependencies:
   go mod tidy

2. Start PostgreSQL via Docker:
   docker-compose up -d

3. Run server:
   go run main.go

API runs on: http://localhost:8080

---

## 🔑 Environment Variables (.env)

# Database
DB_HOST=localhost
DB_USER=postgres
DB_PASS=postgres
DB_NAME=mindfulink
DB_PORT=5432

# PayPal
PAYPAL_CLIENT_ID=your_sandbox_client_id
PAYPAL_SECRET=your_sandbox_secret
PAYPAL_API_URL=https://api-m.sandbox.paypal.com
FRONTEND_SUCCESS_URL=http://localhost:3000/success
FRONTEND_CANCEL_URL=http://localhost:3000/cancel

# Email (Resend)
EMAIL_PROVIDER=resend
EMAIL_API_URL=https://api.resend.com/emails
EMAIL_API_KEY=re_xxxxxxx
EMAIL_SENDER="Mindful Ink <onboarding@resend.team>"

# General
FRONTEND_BASE_URL=http://localhost:3000
JWT_SECRET=supersecret

---

## 🧩 Deployment Plan

Component | Platform
-----------|----------
Backend API | Railway / Render
Frontend CMS | Vercel
Database & Storage | Supabase Cloud
Payment Gateway | PayPal Live
Email Service | Resend (verified domain)

---

## 🧠 Author

**Bonaventura Octavito Cahyawan**  
Developer & Architect — Mindful Ink Project  
Portfolio: https://itskindaven.vercel.app  
GitHub: https://github.com/Itskindavenven

---

## 🧾 License

This project is licensed under the MIT License.
See LICENSE file for details.
