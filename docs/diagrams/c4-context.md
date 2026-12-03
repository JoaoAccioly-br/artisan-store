# C4 Model — Level 1: System Context

> High-level context showing the actors and external systems interacting with **Artisan Store** (*Doceria*).

```mermaid
flowchart TB
    Customer["Customer<br/>(Browser / Mobile Web)<br/>Browses menu, places orders, pays via Pix, tracks status"]
    Admin["Store Admin & Attendant<br/>(Desktop App)<br/>Manages catalog, orders Kanban, POS, deliveries, reports"]
    Kitchen["Kitchen Staff<br/>(Desktop KDS)<br/>Prepares orders, logs production batches & losses"]
    Courier["Delivery Driver<br/>(Desktop / Operations)<br/>Views assigned deliveries and updates delivery status"]

    subgraph Boundary["Artisan Store System"]
        System["Artisan Store Platform<br/>Online Storefront (Nuxt 3) + Internal Desktop App (Wails v2 + Vue 3)<br/>+ Central API (Go + chi + PostgreSQL)"]
    end

    PixGW["Pix Payment Gateway<br/>Generates dynamic BR Code / QR Code<br/>and sends HMAC-SHA256 webhooks"]
    ObjStorage["Object Storage (Optional)<br/>AWS S3 / Cloudflare R2 / MinIO<br/>Stores product images & off-site DB backups"]
    ACME["Let's Encrypt (ACME)<br/>Automated TLS certificates via Caddy"]
    Printer["80mm Thermal Printer / OS Print<br/>ESC/POS TCP/USB or HTML/PDF kitchen tickets"]

    Customer -->|"Browse catalog, checkout, track order (HTTPS)"| System
    Admin -->|"Manage operations, POS, inventory, reports"| System
    Kitchen -->|"Track KDS queue & log production batches"| System
    Courier -->|"Advance delivery status"| System

    System -->|"Create Pix charge (HTTPS REST)"| PixGW
    PixGW -->|"Payment confirmation webhook (HTTPS + HMAC-SHA256)"| System
    System -->|"Upload / read product images & backups (S3 API)"| ObjStorage
    System -->|"ACME TLS challenge & renewal (HTTP/HTTPS)"| ACME
    System -->|"Print 80mm kitchen & customer receipts"| Printer
```

## Actors & Trust Boundaries

| Actor / External System | Channel | Authentication |
|---|---|---|
| **Customer** | Public Web Storefront (`https://<WEB_DOMAIN>`) | Anonymous + cryptographic `public_token` for order tracking & `Idempotency-Key` on checkout |
| **Store Staff** (`admin`, `atendente`, `cozinha`, `entregador`) | Wails v2 Desktop App → `https://<API_DOMAIN>` | Argon2id login → 15m JWT access token + rotating hashed refresh token stored in OS Keyring; strict RBAC per OpenAPI `operationId` |
| **Pix Payment Gateway** | Inbound `POST /api/v1/public/payments/pix/webhook` | `X-Webhook-Signature` HMAC-SHA256 verified over raw request body bytes |
| **Object Storage (S3/R2/MinIO)** | Outbound from API / Backup script | IAM / Static credentials (`STORAGE_DRIVER=s3`) or local Docker volume (`STORAGE_DRIVER=local`) |
