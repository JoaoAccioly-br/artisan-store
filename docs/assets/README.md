# Portfolio Visual Assets

Screenshots in this directory are generated automatically from the live **Nuxt 3 Web Storefront** and **Wails v2 / Vue 3 Desktop Frontend** using mocked API/Wails fixtures:

- `web-home.png` — Storefront landing page & featured artisanal products
- `web-menu.png` — Public catalog with category filters and variant pricing
- `web-checkout-pix.png` — Live order tracking with dynamic Pix QR Code & 15-minute reservation countdown
- `desktop-kanban.png` — Real-time Orders Kanban with SSE live status indicator
- `desktop-kds.png` — Kitchen Display System (KDS) production queue
- `desktop-inventory.png` — Hybrid inventory dashboard with milli-unit materials and low-stock alerts

## Regenerate Screenshots

```bash
make screenshots
```

Requires Node.js 24+ and Playwright Chromium (`cd web && npx playwright install chromium`).
