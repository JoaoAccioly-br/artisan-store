#!/usr/bin/env node
import { spawn } from 'node:child_process'
import { mkdirSync, existsSync, readFileSync, statSync } from 'node:fs'
import http from 'node:http'
import { createRequire } from 'node:module'
import { dirname, extname, join, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

const __dirname = dirname(fileURLToPath(import.meta.url))
const ROOT = resolve(__dirname, '..')
const WEB_DIR = join(ROOT, 'web')
const DESKTOP_FE_DIR = join(ROOT, 'desktop', 'frontend')
const ASSETS_DIR = join(ROOT, 'docs', 'assets')

mkdirSync(ASSETS_DIR, { recursive: true })

const requireFromWeb = createRequire(join(WEB_DIR, 'package.json'))
let chromium
try {
  ;({ chromium } = requireFromWeb('@playwright/test'))
} catch (err) {
  console.error(
    'Failed to load @playwright/test from web/node_modules. Run `(cd web && npm ci && npx playwright install chromium)` first.',
  )
  throw err
}

function runCommand(cmd, args, cwd, env = process.env) {
  return new Promise((resolvePromise, reject) => {
    const child = spawn(cmd, args, { cwd, env, stdio: 'inherit' })
    child.on('error', reject)
    child.on('exit', (code) => {
      if (code === 0) resolvePromise()
      else reject(new Error(`${cmd} ${args.join(' ')} exited with code ${code}`))
    })
  })
}

async function waitForURL(url, timeoutMs = 30000, abortCheck = null) {
  const deadline = Date.now() + timeoutMs
  while (Date.now() < deadline) {
    if (abortCheck) abortCheck()
    try {
      const res = await fetch(url)
      if (res.ok) return
    } catch {
      // retry until ready
    }
    await new Promise((r) => setTimeout(r, 300))
  }
  throw new Error(`Timed out waiting for ${url}`)
}

function makeArtisanSVG(bg1, bg2, accent, title, subtitle) {
  const svg = `<svg xmlns="http://www.w3.org/2000/svg" width="800" height="600" viewBox="0 0 800 600">
  <defs>
    <linearGradient id="g" x1="0%" y1="0%" x2="100%" y2="100%">
      <stop offset="0%" stop-color="${bg1}"/>
      <stop offset="100%" stop-color="${bg2}"/>
    </linearGradient>
  </defs>
  <rect width="800" height="600" fill="url(#g)"/>
  <circle cx="400" cy="250" r="145" fill="${accent}" opacity="0.18"/>
  <circle cx="400" cy="250" r="105" fill="${accent}" opacity="0.28"/>
  <circle cx="400" cy="250" r="68" fill="${accent}"/>
  <circle cx="378" cy="230" r="14" fill="#FFF8F0" opacity="0.45"/>
  <text x="400" y="455" text-anchor="middle" font-family="Georgia, serif" font-size="34" font-weight="bold" fill="#2C1E1A">${title}</text>
  <text x="400" y="495" text-anchor="middle" font-family="system-ui, sans-serif" font-size="20" fill="#6E554B">${subtitle}</text>
</svg>`
  return svg
}

const SAMPLE_BR_CODE =
  '00020126580014BR.GOV.BCB.PIX0136123e4567-e89b-12d3-a456-426655440000520400005303986540574.005802BR5913Artisan Store6009Sao Paulo62070503***6304ABCD'

function createMockPublicAPIServer(port) {
  const images = {
    'brigadeiro.svg': makeArtisanSVG('#F5E6D3', '#E8CFAF', '#5A3222', 'Brigadeiro Belga', 'Callebaut 54% · Pronta Entrega'),
    'pistache.svg': makeArtisanSVG('#EAF2DF', '#D4E4C0', '#6B8E4E', 'Bolo de Pistache', 'Massa Amanteigada · Sob Encomenda'),
    'torta.svg': makeArtisanSVG('#FDF4D7', '#F4DF9B', '#C98A2E', 'Torta de Limão Siciliano', 'Merengue Maçaricado'),
    'cookie.svg': makeArtisanSVG('#F7E3D4', '#E6C2A8', '#8C4A27', 'Cookie Red Velvet', 'Recheio de Cream Cheese'),
  }

  const baseURL = `http://127.0.0.1:${port}`
  const store = {
    store_name: 'Artisan Store Doceria',
    description: 'Doces artesanais feitos diariamente com chocolate belga e ingredientes selecionados.',
    phone: '(11) 3333-4444',
    whatsapp: '5511999998888',
    email: 'contato@artisanstore.local',
    address_line: 'Rua das Flores, 123 — Jardins, São Paulo/SP',
    opening_hours: {
      monday: { open: '09:00', close: '19:00', closed: false },
      tuesday: { open: '09:00', close: '19:00', closed: false },
      wednesday: { open: '09:00', close: '19:00', closed: false },
      thursday: { open: '09:00', close: '19:00', closed: false },
      friday: { open: '09:00', close: '20:00', closed: false },
      saturday: { open: '10:00', close: '18:00', closed: false },
      sunday: { open: '10:00', close: '14:00', closed: false },
    },
    accepted_payment_methods: ['pix_online', 'cartao_entrega', 'dinheiro_entrega', 'pagamento_retirada'],
    manual_status: 'open',
    is_open_now: true,
    allow_scheduling: true,
    pix_reservation_ttl_minutes: 15,
    auto_hide_out_of_stock: false,
  }

  const menu = {
    categories: [
      {
        id: '0193309a-0001-7000-8000-000000000001',
        name: 'Docinhos & Cookies',
        slug: 'docinhos',
        sort_order: 1,
        products: [
          {
            id: '0193309a-1111-7000-8000-000000000001',
            category_id: '0193309a-0001-7000-8000-000000000001',
            category_name: 'Docinhos & Cookies',
            category_slug: 'docinhos',
            name: 'Brigadeiro Belga Callebaut',
            slug: 'brigadeiro-belga',
            description: 'Brigadeiro cremoso preparado diariamente com chocolate belga 54% e granulado nobre.',
            image_url: `${baseURL}/uploads/brigadeiro.svg`,
            service_type: 'pronta_entrega',
            prep_time_minutes: 10,
            featured: true,
            in_stock: true,
            variants: [
              { id: '0193309a-2222-7000-8000-000000000011', name: 'Caixa com 6', sku: 'BRIG-6', price_cents: 2800, in_stock: true, available_stock: 12, sort_order: 1 },
              { id: '0193309a-2222-7000-8000-000000000012', name: 'Caixa com 12', sku: 'BRIG-12', price_cents: 5200, in_stock: true, available_stock: 6, sort_order: 2 },
            ],
          },
          {
            id: '0193309a-1111-7000-8000-000000000004',
            category_id: '0193309a-0001-7000-8000-000000000001',
            category_name: 'Docinhos & Cookies',
            category_slug: 'docinhos',
            name: 'Cookie Red Velvet Recheado',
            slug: 'cookie-red-velvet',
            description: 'Massa macia de cacau com gotas de chocolate branco e recheio cremoso de cream cheese.',
            image_url: `${baseURL}/uploads/cookie.svg`,
            service_type: 'pronta_entrega',
            prep_time_minutes: 10,
            featured: true,
            in_stock: true,
            variants: [
              { id: '0193309a-2222-7000-8000-000000000041', name: 'Unidade 120g', sku: 'COOK-RV', price_cents: 1600, in_stock: true, available_stock: 9, sort_order: 1 },
            ],
          },
        ],
      },
      {
        id: '0193309a-0001-7000-8000-000000000002',
        name: 'Bolos & Tortas',
        slug: 'bolos',
        sort_order: 2,
        products: [
          {
            id: '0193309a-1111-7000-8000-000000000002',
            category_id: '0193309a-0001-7000-8000-000000000002',
            category_name: 'Bolos & Tortas',
            category_slug: 'bolos',
            name: 'Bolo de Pistache Artesanal',
            slug: 'bolo-de-pistache',
            description: 'Massa amanteigada com pasta pura de pistache tostado e ganache suave.',
            image_url: `${baseURL}/uploads/pistache.svg`,
            service_type: 'sob_encomenda',
            prep_time_minutes: 120,
            featured: true,
            in_stock: true,
            variants: [
              { id: '0193309a-2222-7000-8000-000000000021', name: 'Aro 15cm (10 fatias)', sku: 'BOLO-PIST-15', price_cents: 13500, in_stock: true, available_stock: 0, sort_order: 1 },
            ],
          },
          {
            id: '0193309a-1111-7000-8000-000000000003',
            category_id: '0193309a-0001-7000-8000-000000000002',
            category_name: 'Bolos & Tortas',
            category_slug: 'bolos',
            name: 'Torta de Limão Siciliano',
            slug: 'torta-de-limao',
            description: 'Base sablée crocante, curd de limão siciliano fresco e merengue suíço maçaricado.',
            image_url: `${baseURL}/uploads/torta.svg`,
            service_type: 'pronta_entrega',
            prep_time_minutes: 15,
            featured: false,
            in_stock: true,
            variants: [
              { id: '0193309a-2222-7000-8000-000000000031', name: 'Inteira (8 fatias)', sku: 'TORTA-LIM-8', price_cents: 9400, in_stock: true, available_stock: 4, sort_order: 1 },
            ],
          },
        ],
      },
    ],
  }

  const orderExpiresAt = new Date(Date.now() + 12 * 60 * 1000).toISOString()
  const sampleOrder = {
    id: '0193309a-9999-7000-8000-000000000099',
    order_number: 1042,
    public_token: 'tok_demo_pix_1042',
    origin: 'web',
    type: 'entrega',
    status: 'novo',
    payment_method: 'pix_online',
    payment_status: 'pendente',
    subtotal_cents: 6800,
    delivery_fee_cents: 800,
    discount_cents: 0,
    total_cents: 7600,
    customer_name: 'Marina Duarte',
    customer_phone: '11998765432',
    customer_email: 'marina@exemplo.com',
    delivery_address: {
      street: 'Alameda Santos',
      number: '840',
      complement: 'Apto 72',
      neighborhood: 'Jardins',
      city: 'São Paulo',
      state: 'SP',
      zip_code: '01418100',
    },
    notes: 'Enviar cartão de aniversário',
    cancellation_reason: '',
    reservation_expires_at: orderExpiresAt,
    payment: {
      id: '0193309a-7777-7000-8000-000000000077',
      order_id: '0193309a-9999-7000-8000-000000000099',
      provider: 'pix',
      method: 'pix_online',
      status: 'pendente',
      amount_cents: 7600,
      txid: 'ART1042DEMOPIX0001',
      qr_code_payload: SAMPLE_BR_CODE,
      expires_at: orderExpiresAt,
    },
    items: [
      {
        id: '0193309a-8888-7000-8000-000000000001',
        product_id: '0193309a-1111-7000-8000-000000000001',
        product_variant_id: '0193309a-2222-7000-8000-000000000012',
        product_name: 'Brigadeiro Belga Callebaut',
        variant_name: 'Caixa com 12',
        service_type: 'pronta_entrega',
        price_cents: 5200,
        quantity: 1,
        line_total_cents: 5200,
        notes: '',
      },
      {
        id: '0193309a-8888-7000-8000-000000000002',
        product_id: '0193309a-1111-7000-8000-000000000004',
        product_variant_id: '0193309a-2222-7000-8000-000000000041',
        product_name: 'Cookie Red Velvet Recheado',
        variant_name: 'Unidade 120g',
        service_type: 'pronta_entrega',
        price_cents: 1600,
        quantity: 1,
        line_total_cents: 1600,
        notes: '',
      },
    ],
    created_at: new Date(Date.now() - 3 * 60 * 1000).toISOString(),
    updated_at: new Date().toISOString(),
  }

  const server = http.createServer((req, res) => {
    const url = new URL(req.url, baseURL)
    res.setHeader('Access-Control-Allow-Origin', '*')
    res.setHeader('Access-Control-Allow-Methods', 'GET, POST, OPTIONS')
    res.setHeader('Access-Control-Allow-Headers', 'Content-Type, Idempotency-Key')

    if (req.method === 'OPTIONS') {
      res.writeHead(204)
      res.end()
      return
    }

    if (url.pathname.startsWith('/uploads/')) {
      const name = url.pathname.replace('/uploads/', '')
      if (images[name]) {
        res.writeHead(200, { 'Content-Type': 'image/svg+xml' })
        res.end(images[name])
        return
      }
    }

    if (url.pathname === '/api/v1/public/store') {
      res.writeHead(200, { 'Content-Type': 'application/json' })
      res.end(JSON.stringify(store))
      return
    }

    if (url.pathname === '/api/v1/public/menu') {
      const featuredOnly = url.searchParams.get('featured_only') === 'true'
      const payload = featuredOnly
        ? {
            categories: menu.categories
              .map((c) => ({ ...c, products: c.products.filter((p) => p.featured) }))
              .filter((c) => c.products.length > 0),
          }
        : menu
      res.writeHead(200, { 'Content-Type': 'application/json' })
      res.end(JSON.stringify(payload))
      return
    }

    if (url.pathname === `/api/v1/public/orders/${sampleOrder.id}`) {
      res.writeHead(200, { 'Content-Type': 'application/json' })
      res.end(JSON.stringify(sampleOrder))
      return
    }

    res.writeHead(404, { 'Content-Type': 'application/json' })
    res.end(JSON.stringify({ error: { code: 'NOT_FOUND', message: 'Not found' } }))
  })

  return new Promise((resolvePromise, reject) => {
    server.once('error', reject)
    server.listen(port, '127.0.0.1', () => {
      server.removeListener('error', reject)
      resolvePromise(server)
    })
  })
}

function createStaticServer(distDir, port) {
  const resolvedDistDir = resolve(distDir)
  const mime = {
    '.html': 'text/html; charset=utf-8',
    '.js': 'application/javascript; charset=utf-8',
    '.css': 'text/css; charset=utf-8',
    '.svg': 'image/svg+xml',
    '.png': 'image/png',
    '.woff2': 'font/woff2',
    '.json': 'application/json',
  }

  const server = http.createServer((req, res) => {
    const reqPath = new URL(req.url, `http://127.0.0.1:${port}`).pathname
    const relativePath = reqPath === '/' ? 'index.html' : reqPath.replace(/^\/+/, '')
    let filePath = resolve(resolvedDistDir, relativePath)
    const isInsideDist = filePath === resolvedDistDir || filePath.startsWith(`${resolvedDistDir}/`)
    if (!isInsideDist || !existsSync(filePath) || !statSync(filePath).isFile()) {
      filePath = join(resolvedDistDir, 'index.html')
    }
    const content = readFileSync(filePath)
    res.writeHead(200, { 'Content-Type': mime[extname(filePath)] || 'application/octet-stream' })
    res.end(content)
  })

  return new Promise((resolvePromise, reject) => {
    server.once('error', reject)
    server.listen(port, '127.0.0.1', () => {
      server.removeListener('error', reject)
      resolvePromise(server)
    })
  })
}

function getDesktopMockInitScript() {
  return () => {
    const now = Date.now()
    const minsAgo = (m) => new Date(now - m * 60000).toISOString()
    const minsFromNow = (m) => new Date(now + m * 60000).toISOString()

    const adminUser = {
      id: 'usr-admin-1',
      name: 'Clara Mendes',
      email: 'clara@artisanstore.local',
      role: 'admin',
      active: true,
      created_at: minsAgo(6000),
      updated_at: minsAgo(6000),
    }

    const orders = [
      {
        id: 'ord-1042',
        order_number: 1042,
        public_token: 'tok-1042',
        origin: 'web',
        type: 'entrega',
        status: 'novo',
        payment_method: 'pix_online',
        payment_status: 'pendente',
        subtotal_cents: 6800,
        delivery_fee_cents: 800,
        discount_cents: 0,
        total_cents: 7600,
        customer_name: 'Marina Duarte',
        customer_phone: '11998765432',
        customer_email: 'marina@exemplo.com',
        notes: 'Cartão: Feliz aniversário!',
        cancellation_reason: '',
        reservation_expires_at: minsFromNow(11),
        items: [
          {
            id: 'it-1',
            product_id: 'p-1',
            product_variant_id: 'v-1',
            product_name: 'Brigadeiro Belga Callebaut',
            variant_name: 'Caixa com 12',
            service_type: 'pronta_entrega',
            price_cents: 5200,
            unit_cost_snapshot_cents: 1850,
            quantity: 1,
            line_total_cents: 5200,
            notes: '',
          },
          {
            id: 'it-2',
            product_id: 'p-4',
            product_variant_id: 'v-4',
            product_name: 'Cookie Red Velvet',
            variant_name: 'Unidade 120g',
            service_type: 'pronta_entrega',
            price_cents: 1600,
            unit_cost_snapshot_cents: 520,
            quantity: 1,
            line_total_cents: 1600,
            notes: '',
          },
        ],
        low_stock_alerts: [],
        created_at: minsAgo(4),
        updated_at: minsAgo(4),
      },
      {
        id: 'ord-1041',
        order_number: 1041,
        public_token: 'tok-1041',
        origin: 'web',
        type: 'entrega',
        status: 'confirmado',
        payment_method: 'pix_online',
        payment_status: 'pago',
        subtotal_cents: 13500,
        delivery_fee_cents: 1000,
        discount_cents: 0,
        total_cents: 14500,
        customer_name: 'Lucas Ferreira',
        customer_phone: '11981112233',
        customer_email: 'lucas@exemplo.com',
        notes: 'Sem castanhas na decoração',
        cancellation_reason: '',
        items: [
          {
            id: 'it-3',
            product_id: 'p-2',
            product_variant_id: 'v-2',
            product_name: 'Bolo de Pistache Artesanal',
            variant_name: 'Aro 15cm',
            service_type: 'sob_encomenda',
            price_cents: 13500,
            unit_cost_snapshot_cents: 4600,
            quantity: 1,
            line_total_cents: 13500,
            notes: 'Escrever Parabéns no topo',
          },
        ],
        low_stock_alerts: [],
        created_at: minsAgo(14),
        updated_at: minsAgo(12),
      },
      {
        id: 'ord-1040',
        order_number: 1040,
        public_token: 'tok-1040',
        origin: 'balcao',
        type: 'retirada',
        status: 'em_preparo',
        payment_method: 'pagamento_retirada',
        payment_status: 'pago',
        subtotal_cents: 9400,
        delivery_fee_cents: 0,
        discount_cents: 0,
        total_cents: 9400,
        customer_name: 'Beatriz Lima',
        customer_phone: '11977776655',
        customer_email: '',
        notes: 'Retirada às 16h30',
        cancellation_reason: '',
        items: [
          {
            id: 'it-4',
            product_id: 'p-3',
            product_variant_id: 'v-3',
            product_name: 'Torta de Limão Siciliano',
            variant_name: 'Inteira (8 fatias)',
            service_type: 'pronta_entrega',
            price_cents: 9400,
            unit_cost_snapshot_cents: 3100,
            quantity: 1,
            line_total_cents: 9400,
            notes: 'Maçaricar na hora',
          },
        ],
        low_stock_alerts: [],
        created_at: minsAgo(26),
        updated_at: minsAgo(18),
      },
      {
        id: 'ord-1039',
        order_number: 1039,
        public_token: 'tok-1039',
        origin: 'whatsapp',
        type: 'retirada',
        status: 'pronto',
        payment_method: 'pix_online',
        payment_status: 'pago',
        subtotal_cents: 5600,
        delivery_fee_cents: 0,
        discount_cents: 0,
        total_cents: 5600,
        customer_name: 'Rafael Oliveira',
        customer_phone: '11966665544',
        customer_email: '',
        notes: '',
        cancellation_reason: '',
        items: [
          {
            id: 'it-5',
            product_id: 'p-1',
            product_variant_id: 'v-1a',
            product_name: 'Brigadeiro Belga Callebaut',
            variant_name: 'Caixa com 6',
            service_type: 'pronta_entrega',
            price_cents: 2800,
            unit_cost_snapshot_cents: 920,
            quantity: 2,
            line_total_cents: 5600,
            notes: '',
          },
        ],
        low_stock_alerts: [],
        created_at: minsAgo(42),
        updated_at: minsAgo(8),
      },
      {
        id: 'ord-1038',
        order_number: 1038,
        public_token: 'tok-1038',
        origin: 'web',
        type: 'entrega',
        status: 'saiu_para_entrega',
        payment_method: 'cartao_entrega',
        payment_status: 'pendente',
        subtotal_cents: 8000,
        delivery_fee_cents: 800,
        discount_cents: 0,
        total_cents: 8800,
        customer_name: 'Fernanda Costa',
        customer_phone: '11955554433',
        customer_email: 'fernanda@exemplo.com',
        notes: 'Interfone 42B',
        cancellation_reason: '',
        items: [
          {
            id: 'it-6',
            product_id: 'p-4',
            product_variant_id: 'v-4',
            product_name: 'Cookie Red Velvet',
            variant_name: 'Unidade 120g',
            service_type: 'pronta_entrega',
            price_cents: 1600,
            unit_cost_snapshot_cents: 520,
            quantity: 5,
            line_total_cents: 8000,
            notes: '',
          },
        ],
        low_stock_alerts: [],
        created_at: minsAgo(55),
        updated_at: minsAgo(6),
      },
    ]

    const suppliers = [
      { id: 'sup-1', name: 'Cacau Sul Importadora', contact_name: 'Marcos Silva', phone: '11999990001', email: 'vendas@cacausul.com', notes: '', active: true, created_at: minsAgo(2000), updated_at: minsAgo(2000) },
      { id: 'sup-2', name: 'Laticínios Serra Verde', contact_name: 'Ana Paula', phone: '11999990002', email: 'pedidos@serraverde.com', notes: '', active: true, created_at: minsAgo(2000), updated_at: minsAgo(2000) },
    ]

    const materials = [
      {
        id: 'mat-1',
        supplier_id: 'sup-1',
        name: 'Chocolate Belga Callebaut 54%',
        base_unit: 'g',
        current_stock_milli: 4800000,
        reserved_stock_milli: 450000,
        available_stock_milli: 4350000,
        min_stock_milli: 1500000,
        avg_unit_cost_cents: 12,
        avg_unit_cost_micro_cents: 12400000,
        low_stock: false,
        active: true,
        created_at: minsAgo(1500),
        updated_at: minsAgo(60),
      },
      {
        id: 'mat-2',
        supplier_id: 'sup-1',
        name: 'Pasta Pura de Pistache',
        base_unit: 'g',
        current_stock_milli: 650000,
        reserved_stock_milli: 200000,
        available_stock_milli: 450000,
        min_stock_milli: 800000,
        avg_unit_cost_cents: 29,
        avg_unit_cost_micro_cents: 28500000,
        low_stock: true,
        active: true,
        created_at: minsAgo(1500),
        updated_at: minsAgo(30),
      },
      {
        id: 'mat-3',
        supplier_id: 'sup-2',
        name: 'Creme de Leite Fresco 35%',
        base_unit: 'ml',
        current_stock_milli: 3200000,
        reserved_stock_milli: 0,
        available_stock_milli: 3200000,
        min_stock_milli: 1000000,
        avg_unit_cost_cents: 4,
        avg_unit_cost_micro_cents: 3800000,
        low_stock: false,
        active: true,
        created_at: minsAgo(1500),
        updated_at: minsAgo(45),
      },
      {
        id: 'mat-4',
        supplier_id: 'sup-2',
        name: 'Embalagem Presente Caixa c/ 12',
        base_unit: 'un',
        current_stock_milli: 14000,
        reserved_stock_milli: 2000,
        available_stock_milli: 12000,
        min_stock_milli: 20000,
        avg_unit_cost_cents: 390,
        avg_unit_cost_micro_cents: 390000,
        low_stock: true,
        active: true,
        created_at: minsAgo(1500),
        updated_at: minsAgo(20),
      },
    ]

    const alerts = {
      materials: [
        { target_type: 'material', target_id: 'mat-2', name: 'Pasta Pura de Pistache', unit: 'g', available: 450000, min_stock: 800000 },
        { target_type: 'material', target_id: 'mat-4', name: 'Embalagem Presente Caixa c/ 12', unit: 'un', available: 12000, min_stock: 20000 },
      ],
      variants: [
        { target_type: 'product_variant', target_id: 'v-3', name: 'Torta de Limão Siciliano — Inteira', unit: 'un', available: 2, min_stock: 4 },
      ],
    }

    const batches = [
      {
        id: 'batch-1',
        product_variant_id: 'v-1',
        product_name: 'Brigadeiro Belga Callebaut',
        variant_name: 'Caixa com 12',
        quantity_produced: 20,
        total_material_cost_cents: 37000,
        unit_cost_cents: 1850,
        notes: 'Fornada manhã — lote padrão',
        produced_by: adminUser.id,
        produced_by_name: adminUser.name,
        created_at: minsAgo(180),
      },
    ]

    const meta = (total) => ({ page: 1, page_size: 50, total_items: total, total_pages: 1 })

    window.runtime = {
      EventsOn: () => () => {},
    }

    window.go = {
      main: {
        App: {
          RestoreSession: async () => adminUser,
          Login: async () => ({ user: adminUser }),
          Logout: async () => {},
          GetAPIBaseURL: async () => 'https://api.artisanstore.local',
          SetAPIBaseURL: async () => {},
          GetSSEStatus: async () => ({ status: 'connected', last_error: '', updated_at: minsAgo(1) }),
          ReconnectSSE: async () => {},
          GetPrinterConfig: async () => ({ mode: 'html', host: '192.168.1.50', port: 9100, paper_width: 80, store_name: 'Artisan Store Doceria' }),
          ListOrders: async (params = {}) => {
            const filtered = params.status ? orders.filter((o) => o.status === params.status) : orders
            return { data: filtered, meta: meta(filtered.length) }
          },
          GetOrder: async (id) => orders.find((o) => o.id === id) || orders[0],
          ListSuppliers: async () => ({ data: suppliers, meta: meta(suppliers.length) }),
          ListMaterials: async () => ({ data: materials, meta: meta(materials.length) }),
          ListProductionBatches: async () => ({ data: batches, meta: meta(batches.length) }),
          ListStockMovements: async () => ({ data: [], meta: meta(0) }),
          ListStockAlerts: async () => alerts,
          ListProducts: async () => ({ data: [], meta: meta(0) }),
          ListRecipes: async () => ({ data: [], meta: meta(0) }),
          ListCategories: async () => ({ data: [], meta: meta(0) }),
          ListDeliveries: async () => ({ data: [], meta: meta(0) }),
          ListCustomers: async () => ({ data: [], meta: meta(0) }),
          ListDeliveryZones: async () => ({ data: [], meta: meta(0) }),
          ListUsers: async () => ({ data: [adminUser], meta: meta(1) }),
          GetStoreSettings: async () => ({ store_name: 'Artisan Store Doceria' }),
        },
      },
    }
  }
}

function closeServer(server) {
  if (!server) return Promise.resolve()
  server.closeAllConnections?.()
  return new Promise((resolvePromise) => {
    server.close(() => resolvePromise())
  })
}

async function stopChildProcess(child) {
  if (!child || child.exitCode !== null || child.signalCode !== null) return
  await new Promise((resolvePromise) => {
    const timer = setTimeout(() => {
      try {
        child.kill('SIGKILL')
      } catch {
        // ignore if already exited
      }
      resolvePromise()
    }, 5000)
    child.once('exit', () => {
      clearTimeout(timer)
      resolvePromise()
    })
    try {
      child.kill('SIGTERM')
    } catch {
      clearTimeout(timer)
      resolvePromise()
    }
  })
}

async function main() {
  console.log('==> Building Nuxt web storefront and Desktop Vue frontend...')
  if (!existsSync(join(WEB_DIR, '.output', 'server', 'index.mjs'))) {
    await runCommand('npm', ['run', 'build'], WEB_DIR)
  }
  if (!existsSync(join(DESKTOP_FE_DIR, 'dist', 'index.html'))) {
    await runCommand('npm', ['run', 'build'], DESKTOP_FE_DIR)
  }

  const MOCK_API_PORT = 18080
  const WEB_PORT = 14174
  const DESKTOP_PORT = 14175

  let mockApiServer
  let desktopStaticServer
  let nuxtProc
  let browser
  let cleaningUp = false
  const nuxtLogs = []

  const cleanup = async () => {
    if (cleaningUp) return
    cleaningUp = true
    if (browser) {
      await browser.close().catch(() => {})
      browser = undefined
    }
    await stopChildProcess(nuxtProc)
    await Promise.all([closeServer(mockApiServer), closeServer(desktopStaticServer)])
  }

  const handleSignal = (signal) => {
    cleanup().finally(() => {
      process.exit(signal === 'SIGINT' ? 130 : 143)
    })
  }
  process.once('SIGINT', handleSignal)
  process.once('SIGTERM', handleSignal)

  try {
    mockApiServer = await createMockPublicAPIServer(MOCK_API_PORT)
    desktopStaticServer = await createStaticServer(join(DESKTOP_FE_DIR, 'dist'), DESKTOP_PORT)

    nuxtProc = spawn('node', ['.output/server/index.mjs'], {
      cwd: WEB_DIR,
      env: {
        ...process.env,
        HOST: '127.0.0.1',
        PORT: String(WEB_PORT),
        NUXT_API_BASE_INTERNAL: `http://127.0.0.1:${MOCK_API_PORT}`,
        NUXT_PUBLIC_API_BASE: `http://127.0.0.1:${MOCK_API_PORT}`,
        NUXT_PUBLIC_SITE_URL: `http://127.0.0.1:${WEB_PORT}`,
      },
      stdio: ['ignore', 'pipe', 'pipe'],
    })

    const appendLog = (chunk) => {
      nuxtLogs.push(chunk.toString())
      if (nuxtLogs.length > 40) nuxtLogs.shift()
    }
    nuxtProc.stdout?.on('data', appendLog)
    nuxtProc.stderr?.on('data', appendLog)

    let nuxtExitError = null
    nuxtProc.once('error', (err) => {
      nuxtExitError = err
    })
    nuxtProc.once('exit', (code, signal) => {
      if (!cleaningUp) {
        const tail = nuxtLogs.join('').trim()
        nuxtExitError = new Error(
          `Nuxt server exited unexpectedly (code=${code}, signal=${signal})${tail ? `:\n${tail}` : ''}`,
        )
      }
    })

    await waitForURL(`http://127.0.0.1:${WEB_PORT}/robots.txt`, 30000, () => {
      if (nuxtExitError) throw nuxtExitError
    })
    await waitForURL(`http://127.0.0.1:${DESKTOP_PORT}/`, 10000)

    browser = await chromium.launch({ headless: true })

    // 1. Web Storefront Screenshots
    const webCtx = await browser.newContext({ viewport: { width: 1440, height: 900 }, deviceScaleFactor: 1 })
    const webPage = await webCtx.newPage()

    console.log('==> Capturing Web Storefront: web-home.png')
    await webPage.goto(`http://127.0.0.1:${WEB_PORT}/`, { waitUntil: 'networkidle' })
    await webPage.waitForTimeout(500)
    await webPage.screenshot({ path: join(ASSETS_DIR, 'web-home.png') })

    console.log('==> Capturing Web Storefront: web-menu.png')
    await webPage.goto(`http://127.0.0.1:${WEB_PORT}/cardapio`, { waitUntil: 'networkidle' })
    await webPage.waitForTimeout(500)
    await webPage.screenshot({ path: join(ASSETS_DIR, 'web-menu.png') })

    console.log('==> Capturing Web Storefront: web-checkout-pix.png')
    await webPage.goto(
      `http://127.0.0.1:${WEB_PORT}/pedidos/0193309a-9999-7000-8000-000000000099?token=tok_demo_pix_1042`,
      { waitUntil: 'networkidle' },
    )
    await webPage.waitForTimeout(700)
    await webPage.screenshot({ path: join(ASSETS_DIR, 'web-checkout-pix.png') })
    await webCtx.close()

    // 2. Desktop App Screenshots
    const desktopCtx = await browser.newContext({ viewport: { width: 1440, height: 900 }, deviceScaleFactor: 1 })
    await desktopCtx.addInitScript(getDesktopMockInitScript())
    const desktopPage = await desktopCtx.newPage()

    console.log('==> Capturing Desktop App: desktop-kanban.png')
    await desktopPage.goto(`http://127.0.0.1:${DESKTOP_PORT}/#/orders`, { waitUntil: 'networkidle' })
    await desktopPage.waitForTimeout(600)
    await desktopPage.screenshot({ path: join(ASSETS_DIR, 'desktop-kanban.png') })

    console.log('==> Capturing Desktop App: desktop-kds.png')
    await desktopPage.goto(`http://127.0.0.1:${DESKTOP_PORT}/#/kitchen`, { waitUntil: 'networkidle' })
    await desktopPage.waitForTimeout(600)
    await desktopPage.screenshot({ path: join(ASSETS_DIR, 'desktop-kds.png') })

    console.log('==> Capturing Desktop App: desktop-inventory.png')
    await desktopPage.goto(`http://127.0.0.1:${DESKTOP_PORT}/#/inventory`, { waitUntil: 'networkidle' })
    await desktopPage.waitForTimeout(600)
    await desktopPage.screenshot({ path: join(ASSETS_DIR, 'desktop-inventory.png') })
    await desktopCtx.close()

    console.log('==> All 6 portfolio screenshots captured in docs/assets/!')
  } finally {
    process.removeListener('SIGINT', handleSignal)
    process.removeListener('SIGTERM', handleSignal)
    await cleanup()
  }
}

main().catch((err) => {
  console.error(err)
  process.exit(1)
})
