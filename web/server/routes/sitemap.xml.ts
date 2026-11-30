interface SitemapProduct {
  slug?: string
}

interface SitemapCategory {
  products?: SitemapProduct[]
}

interface SitemapMenuResponse {
  categories?: SitemapCategory[]
}

function escapeXml(value: string): string {
  return value
    .replaceAll('&', '&amp;')
    .replaceAll('<', '&lt;')
    .replaceAll('>', '&gt;')
    .replaceAll('"', '&quot;')
    .replaceAll("'", '&apos;')
}

export default defineEventHandler(async (event) => {
  const config = useRuntimeConfig(event)
  const siteUrl = (config.public.siteUrl || 'http://localhost:3000').replace(/\/+$/, '')
  const apiBase = (
    config.apiBaseInternal ||
    config.public.apiBase ||
    'http://localhost:8080'
  ).replace(/\/+$/, '')

  const staticPaths = ['/', '/cardapio', '/privacidade']
  const productSlugs = new Set<string>()

  try {
    const controller = new AbortController()
    const timer = setTimeout(() => controller.abort(), 2500)
    try {
      const response = await $fetch<SitemapMenuResponse>(`${apiBase}/api/v1/public/menu`, {
        signal: controller.signal,
      })
      for (const category of response.categories ?? []) {
        for (const product of category.products ?? []) {
          if (product.slug) {
            productSlugs.add(product.slug)
          }
        }
      }
    } finally {
      clearTimeout(timer)
    }
  } catch {
    // Fallback seguro: se a API estiver offline durante build/SSR, mantém as rotas estáticas no sitemap.
  }

  const urls: Array<{ loc: string; changefreq: string; priority: string }> = [
    ...staticPaths.map((path, index) => ({
      loc: `${siteUrl}${path}`,
      changefreq: index === 2 ? 'monthly' : 'daily',
      priority: index === 0 ? '1.0' : index === 1 ? '0.9' : '0.4',
    })),
    ...Array.from(productSlugs).map((slug) => ({
      loc: `${siteUrl}/produtos/${encodeURIComponent(slug)}`,
      changefreq: 'daily',
      priority: '0.8',
    })),
  ]

  const xmlItems = urls
    .map(
      (item) =>
        `  <url>\n    <loc>${escapeXml(item.loc)}</loc>\n    <changefreq>${item.changefreq}</changefreq>\n    <priority>${item.priority}</priority>\n  </url>`,
    )
    .join('\n')

  const xml = `<?xml version="1.0" encoding="UTF-8"?>\n<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">\n${xmlItems}\n</urlset>\n`

  setHeader(event, 'Content-Type', 'application/xml; charset=utf-8')
  setHeader(event, 'Cache-Control', 'public, max-age=300')
  return xml
})
