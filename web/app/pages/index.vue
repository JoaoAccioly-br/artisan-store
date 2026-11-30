<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { ArrowRight, CalendarClock, MapPin, MessageCircle, Phone, Sparkles } from 'lucide-vue-next'
import type { PublicProductResponse } from '~/composables/usePublicApi'
import { usePublicApi } from '~/composables/usePublicApi'
import { useStoreInfoStore } from '~/stores/storeInfo'
import { WEEKDAY_ORDER, weekdayLabel } from '~/utils/format'

const config = useRuntimeConfig()
const api = usePublicApi()
const storeInfo = useStoreInfoStore()

const {
  data: featuredMenu,
  pending: featuredPending,
  error: featuredError,
  refresh: refreshFeaturedMenu,
} = await useAsyncData('home-featured-menu', () => api.getMenu({ featured_only: true }))

onMounted(() => {
  if (!featuredMenu.value && featuredError.value) {
    void refreshFeaturedMenu()
  }
})

const featuredProducts = computed<PublicProductResponse[]>(() => {
  const categories = featuredMenu.value?.categories ?? []
  return categories.flatMap((category) => category.products ?? []).slice(0, 6)
})

const siteUrl = computed(() =>
  (config.public.siteUrl || 'http://localhost:3000').replace(/\/+$/, ''),
)

const whatsappHref = computed(() => {
  const digits = (storeInfo.store?.whatsapp || '').replace(/\D/g, '')
  if (!digits) return null
  return `https://wa.me/${digits}`
})

const mapsHref = computed(() => {
  const address = storeInfo.store?.address_line
  if (!address) return null
  return `https://www.google.com/maps/search/?api=1&query=${encodeURIComponent(address)}`
})

const seoTitle = computed(() => `${storeInfo.storeName} — Confeitaria Artesanal`)
const seoDescription = computed(
  () =>
    storeInfo.store?.description ||
    'Doces artesanais feitos diariamente com ingredientes selecionados. Peça online para entrega ou retirada.',
)

useSeoMeta({
  title: seoTitle,
  description: seoDescription,
  ogTitle: seoTitle,
  ogDescription: seoDescription,
  ogType: 'website',
  twitterCard: 'summary_large_image',
})

useHead(() => {
  const schema = {
    '@context': 'https://schema.org',
    '@type': ['Bakery', 'LocalBusiness'],
    name: storeInfo.storeName,
    description: seoDescription.value,
    url: `${siteUrl.value}/`,
    telephone: storeInfo.store?.phone || undefined,
    email: storeInfo.store?.email || undefined,
    address: storeInfo.store?.address_line
      ? {
          '@type': 'PostalAddress',
          streetAddress: storeInfo.store.address_line,
          addressCountry: 'BR',
        }
      : undefined,
  }

  return {
    link: [{ rel: 'canonical', href: `${siteUrl.value}/` }],
    script: [
      {
        type: 'application/ld+json',
        innerHTML: JSON.stringify(schema),
      },
    ],
  }
})
</script>

<template>
  <div>
    <StoreClosedBanner
      v-if="storeInfo.store"
      :is-open-now="storeInfo.isOpenNow"
      :allow-scheduling="storeInfo.allowScheduling"
    />

    <section class="relative overflow-hidden border-b border-linen-200 bg-linen-100/70">
      <div
        class="mx-auto grid max-w-6xl items-center gap-10 px-4 py-12 sm:px-6 lg:grid-cols-12 lg:py-20"
      >
        <div class="lg:col-span-7">
          <span
            class="inline-flex items-center gap-2 rounded-full border border-caramel-500/30 bg-white px-3.5 py-1.5 text-xs font-semibold text-caramel-800"
          >
            <Sparkles class="h-3.5 w-3.5 text-caramel-600" aria-hidden="true" />
            Produção artesanal diária
          </span>

          <h1 class="mt-5 font-display text-4xl leading-tight font-bold text-cacao-900 sm:text-5xl">
            {{ storeInfo.storeName }}
          </h1>
          <p class="mt-4 max-w-2xl text-base leading-relaxed text-cacao-700 sm:text-lg">
            {{
              storeInfo.store?.description ||
              'Brigadeiros gourmet, bolos de vitrine, tortas e sobremesas preparadas com chocolate nobre e ingredientes frescos.'
            }}
          </p>

          <div class="mt-8 flex flex-wrap items-center gap-3">
            <NuxtLink
              to="/cardapio"
              class="inline-flex min-h-12 items-center gap-2 rounded-2xl bg-caramel-600 px-6 py-3 text-sm font-semibold text-white shadow-sm transition hover:bg-caramel-700"
              data-testid="hero-menu-cta"
            >
              <span>Ver cardápio</span>
              <ArrowRight class="h-4 w-4" aria-hidden="true" />
            </NuxtLink>

            <a
              href="#como-funciona"
              class="inline-flex min-h-12 items-center rounded-2xl border border-linen-300 bg-white px-6 py-3 text-sm font-semibold text-cacao-900 transition hover:bg-linen-100"
            >
              Pronta entrega & encomendas
            </a>
          </div>
        </div>

        <div class="lg:col-span-5">
          <div class="rounded-3xl border border-linen-200 bg-white p-6 shadow-sm sm:p-8">
            <p class="text-xs font-semibold tracking-wider text-caramel-700 uppercase">
              Atendimento agora
            </p>
            <p class="mt-2 font-display text-2xl font-bold text-cacao-900">
              {{ storeInfo.isOpenNow ? 'Estamos abertos!' : 'Loja fechada agora' }}
            </p>
            <p class="mt-2 text-sm leading-relaxed text-cacao-700">
              <span v-if="storeInfo.isOpenNow">
                Peça pelo cardápio online com pagamento via Pix com QR Code ou na entrega/retirada.
              </span>
              <span v-else-if="storeInfo.allowScheduling">
                Você já pode escolher seus doces e agendar a entrega ou retirada para o próximo
                horário disponível.
              </span>
              <span v-else>
                Confira abaixo nossos horários de funcionamento e volte em breve para fazer seu
                pedido.
              </span>
            </p>

            <dl class="mt-5 grid grid-cols-2 gap-3 border-t border-linen-200 pt-5 text-xs">
              <div class="rounded-2xl bg-linen-50 p-3">
                <dt class="font-semibold text-cacao-600">Modalidades</dt>
                <dd class="mt-1 font-bold text-cacao-900">Entrega e Retirada</dd>
              </div>
              <div class="rounded-2xl bg-linen-50 p-3">
                <dt class="font-semibold text-cacao-600">Pagamento</dt>
                <dd class="mt-1 font-bold text-cacao-900">Pix, Cartão ou Dinheiro</dd>
              </div>
            </dl>
          </div>
        </div>
      </div>
    </section>

    <section class="mx-auto max-w-6xl px-4 py-14 sm:px-6">
      <div class="flex flex-wrap items-end justify-between gap-4">
        <div>
          <p class="text-xs font-semibold tracking-wider text-caramel-700 uppercase">
            Seleção da casa
          </p>
          <h2 class="mt-1 font-display text-3xl font-bold text-cacao-900">Destaques do cardápio</h2>
        </div>

        <NuxtLink
          to="/cardapio"
          class="inline-flex min-h-11 items-center gap-1.5 text-sm font-semibold text-caramel-700 hover:text-caramel-800"
        >
          <span>Ver cardápio completo</span>
          <ArrowRight class="h-4 w-4" aria-hidden="true" />
        </NuxtLink>
      </div>

      <div v-if="featuredPending" class="mt-8 grid gap-6 sm:grid-cols-2 lg:grid-cols-3">
        <div
          v-for="idx in 3"
          :key="idx"
          class="h-80 animate-pulse rounded-3xl border border-linen-200 bg-white"
        />
      </div>

      <div
        v-else-if="featuredProducts.length > 0"
        class="mt-8 grid gap-6 sm:grid-cols-2 lg:grid-cols-3"
        data-testid="featured-products-grid"
      >
        <ProductCard v-for="product in featuredProducts" :key="product.id" :product="product" />
      </div>

      <div v-else class="mt-8 rounded-3xl border border-linen-200 bg-white p-8 text-center">
        <p class="text-sm text-cacao-700">
          Nosso cardápio completo está disponível com opções para pronta entrega e sob encomenda.
        </p>
        <NuxtLink
          to="/cardapio"
          class="mt-4 inline-flex min-h-11 items-center rounded-xl bg-caramel-600 px-5 py-2.5 text-sm font-semibold text-white hover:bg-caramel-700"
        >
          Abrir cardápio
        </NuxtLink>
      </div>
    </section>

    <section id="como-funciona" class="border-y border-linen-200 bg-white py-14">
      <div class="mx-auto max-w-6xl px-4 sm:px-6">
        <div class="max-w-2xl">
          <p class="text-xs font-semibold tracking-wider text-caramel-700 uppercase">
            Como funciona
          </p>
          <h2 class="mt-1 font-display text-3xl font-bold text-cacao-900">
            Duas formas de pedir, o mesmo cuidado artesanal
          </h2>
        </div>

        <div class="mt-8 grid gap-6 md:grid-cols-2">
          <article class="rounded-3xl border border-linen-200 bg-linen-50 p-6 sm:p-8">
            <span
              class="inline-flex rounded-full bg-pistachio-100 px-3 py-1 text-xs font-semibold text-pistachio-800"
            >
              Pronta Entrega
            </span>
            <h3 class="mt-4 font-display text-2xl font-bold text-cacao-900">
              Fresquinhos da vitrine do dia
            </h3>
            <p class="mt-2 text-sm leading-relaxed text-cacao-700">
              Itens produzidos em lotes diários e disponíveis em estoque limitado. Ideais para
              receber no mesmo dia com confirmação rápida.
            </p>
            <NuxtLink
              to="/cardapio?service_type=pronta_entrega"
              class="mt-5 inline-flex min-h-11 items-center gap-1.5 text-sm font-semibold text-caramel-700 hover:text-caramel-800"
            >
              <span>Ver itens de pronta entrega</span>
              <ArrowRight class="h-4 w-4" aria-hidden="true" />
            </NuxtLink>
          </article>

          <article class="rounded-3xl border border-linen-200 bg-linen-50 p-6 sm:p-8">
            <span
              class="inline-flex rounded-full bg-caramel-100 px-3 py-1 text-xs font-semibold text-caramel-800"
            >
              Sob Encomenda
            </span>
            <h3 class="mt-4 font-display text-2xl font-bold text-cacao-900">
              Preparados especialmente para você
            </h3>
            <p class="mt-2 text-sm leading-relaxed text-cacao-700">
              Bolos festivos, caixas personalizadas e doces feitos após a confirmação do pedido,
              respeitando o tempo de preparo artesanal de cada receita.
            </p>
            <NuxtLink
              to="/cardapio?service_type=sob_encomenda"
              class="mt-5 inline-flex min-h-11 items-center gap-1.5 text-sm font-semibold text-caramel-700 hover:text-caramel-800"
            >
              <span>Ver itens sob encomenda</span>
              <ArrowRight class="h-4 w-4" aria-hidden="true" />
            </NuxtLink>
          </article>
        </div>
      </div>
    </section>

    <section class="mx-auto max-w-6xl px-4 py-14 sm:px-6">
      <div class="grid gap-8 lg:grid-cols-12">
        <div class="rounded-3xl border border-linen-200 bg-white p-6 sm:p-8 lg:col-span-6">
          <div class="flex items-center gap-2.5">
            <CalendarClock class="h-5 w-5 text-caramel-700" aria-hidden="true" />
            <h2 class="font-display text-2xl font-bold text-cacao-900">
              Horários de funcionamento
            </h2>
          </div>

          <dl v-if="storeInfo.store?.opening_hours" class="mt-5 divide-y divide-linen-200 text-sm">
            <div
              v-for="day in WEEKDAY_ORDER"
              :key="day"
              class="flex items-center justify-between py-2.5"
            >
              <dt class="font-medium text-cacao-800">{{ weekdayLabel(day) }}</dt>
              <dd
                class="tabular-nums font-semibold"
                :class="
                  storeInfo.store.opening_hours[day].closed ? 'text-cacao-600' : 'text-cacao-900'
                "
              >
                {{
                  storeInfo.store.opening_hours[day].closed
                    ? 'Fechado'
                    : `${storeInfo.store.opening_hours[day].open} às ${storeInfo.store.opening_hours[day].close}`
                }}
              </dd>
            </div>
          </dl>
          <p v-else class="mt-4 text-sm text-cacao-700">Horários indisponíveis no momento.</p>
        </div>

        <div class="rounded-3xl border border-linen-200 bg-white p-6 sm:p-8 lg:col-span-6">
          <h2 class="font-display text-2xl font-bold text-cacao-900">Localização e contato</h2>
          <p class="mt-2 text-sm text-cacao-700">
            Retire seu pedido no balcão ou peça delivery informando seu CEP no checkout.
          </p>

          <div class="mt-5 space-y-4 text-sm">
            <div v-if="storeInfo.store?.address_line" class="rounded-2xl bg-linen-50 p-4">
              <p class="flex items-start gap-2.5 font-semibold text-cacao-900">
                <MapPin class="mt-0.5 h-4 w-4 shrink-0 text-caramel-700" aria-hidden="true" />
                <span>{{ storeInfo.store.address_line }}</span>
              </p>
              <a
                v-if="mapsHref"
                :href="mapsHref"
                target="_blank"
                rel="noopener noreferrer"
                class="mt-2 inline-flex min-h-11 items-center text-xs font-semibold text-caramel-700 underline underline-offset-4 hover:text-caramel-800"
              >
                Abrir endereço no Google Maps
              </a>
            </div>

            <div class="flex flex-wrap gap-3">
              <a
                v-if="whatsappHref"
                :href="whatsappHref"
                target="_blank"
                rel="noopener noreferrer"
                class="inline-flex min-h-11 items-center gap-2 rounded-xl bg-pistachio-700 px-4 py-2.5 text-sm font-semibold text-white transition hover:bg-pistachio-800"
              >
                <MessageCircle class="h-4 w-4" aria-hidden="true" />
                <span>Falar no WhatsApp</span>
              </a>

              <a
                v-if="storeInfo.store?.phone"
                :href="`tel:${storeInfo.store.phone.replace(/\D/g, '')}`"
                class="inline-flex min-h-11 items-center gap-2 rounded-xl border border-linen-300 bg-linen-50 px-4 py-2.5 text-sm font-semibold text-cacao-900 transition hover:bg-linen-100"
              >
                <Phone class="h-4 w-4 text-caramel-700" aria-hidden="true" />
                <span>{{ storeInfo.store.phone }}</span>
              </a>
            </div>
          </div>
        </div>
      </div>
    </section>
  </div>
</template>
