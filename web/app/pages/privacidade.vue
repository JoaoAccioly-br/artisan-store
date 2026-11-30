<script setup lang="ts">
import { computed } from 'vue'
import { ShieldCheck } from 'lucide-vue-next'
import { useStoreInfoStore } from '~/stores/storeInfo'

const config = useRuntimeConfig()
const storeInfo = useStoreInfoStore()

const siteUrl = computed(() =>
  (config.public.siteUrl || 'http://localhost:3000').replace(/\/+$/, ''),
)

useSeoMeta({
  title: () => `Política de Privacidade e Termos — ${storeInfo.storeName}`,
  description:
    'Política de Privacidade, proteção de dados pessoais (LGPD) e termos de uso da loja online.',
})

useHead(() => ({
  link: [{ rel: 'canonical', href: `${siteUrl.value}/privacidade` }],
}))
</script>

<template>
  <article class="mx-auto max-w-3xl px-4 py-10 sm:px-6 sm:py-14">
    <div class="rounded-3xl border border-linen-200 bg-white p-6 shadow-xs sm:p-10">
      <div class="flex items-center gap-2.5 text-caramel-700">
        <ShieldCheck class="h-5 w-5" aria-hidden="true" />
        <span class="text-xs font-semibold tracking-wider uppercase"> Transparência & LGPD </span>
      </div>

      <h1 class="mt-2 font-display text-3xl font-bold text-cacao-900 sm:text-4xl">
        Política de Privacidade e Termos de Uso
      </h1>
      <p class="mt-3 text-sm leading-relaxed text-cacao-700">
        A {{ storeInfo.storeName }} respeita a sua privacidade e trata seus dados pessoais em
        conformidade com a Lei Geral de Proteção de Dados (Lei nº 13.709/2018 — LGPD).
      </p>

      <div class="mt-8 space-y-6 text-sm leading-relaxed text-cacao-800">
        <section>
          <h2 class="font-display text-xl font-bold text-cacao-900">
            1. Quais dados coletamos e por quê
          </h2>
          <p class="mt-2">
            Não exigimos cadastro prévio nem senha para comprar em nossa loja online. No momento do
            checkout, solicitamos apenas o mínimo necessário para preparar, entregar e confirmar o
            seu pedido:
          </p>
          <ul class="mt-2 list-disc space-y-1 pl-5">
            <li>
              <strong>Nome e telefone:</strong> identificação do pedido e contato rápido sobre a
              entrega ou retirada.
            </li>
            <li>
              <strong>E-mail (opcional):</strong> registro complementar de contato quando informado
              por você.
            </li>
            <li>
              <strong>Endereço de entrega (quando aplicável):</strong> cálculo de zona de frete e
              realização da entrega.
            </li>
          </ul>
        </section>

        <section>
          <h2 class="font-display text-xl font-bold text-cacao-900">
            2. Armazenamento local no navegador (localStorage)
          </h2>
          <p class="mt-2">
            Utilizamos apenas o armazenamento local do seu navegador (<code>localStorage</code>)
            para manter os itens da sua sacola (<code>artisan-store:cart:v1</code>) e o atalho do
            seu pedido mais recente (<code>artisan-store:recent-order:v1</code>). Não utilizamos
            cookies de rastreamento publicitário ou compartilhamento com redes de anúncios.
          </p>
        </section>

        <section>
          <h2 class="font-display text-xl font-bold text-cacao-900">
            3. Segurança do link de acompanhamento do pedido
          </h2>
          <p class="mt-2">
            Cada pedido gera um token exclusivo e não adivinhável (<code>public_token</code>) na URL
            de acompanhamento (<code>/pedidos/{id}?token=...</code>). Essas páginas utilizam a
            diretiva <code>noindex, nofollow</code> para não serem indexadas por mecanismos de
            busca. Evite compartilhar o link completo com terceiros.
          </p>
        </section>

        <section>
          <h2 class="font-display text-xl font-bold text-cacao-900">
            4. Seus direitos (anonimização e exclusão — LGPD)
          </h2>
          <p class="mt-2">
            A qualquer momento você pode solicitar a confirmação, correção, anonimização ou exclusão
            dos seus dados pessoais cadastrais em nosso sistema, preservando apenas os registros
            fiscais ou contábeis exigidos por lei.
          </p>
          <p class="mt-2">
            Para exercer seus direitos ou tirar dúvidas, entre em contato pelos nossos canais de
            atendimento:
            <strong v-if="storeInfo.store?.email">{{ storeInfo.store.email }}</strong>
            <span v-if="storeInfo.store?.email && storeInfo.store?.phone"> ou </span>
            <strong v-if="storeInfo.store?.phone">{{ storeInfo.store.phone }}</strong>
            <span v-if="!storeInfo.store?.email && !storeInfo.store?.phone">
              informados no rodapé da loja </span
            >.
          </p>
        </section>

        <section>
          <h2 class="font-display text-xl font-bold text-cacao-900">
            5. Pagamentos via Pix e reservas de estoque
          </h2>
          <p class="mt-2">
            Ao escolher pagamento via Pix Online, os itens do pedido ficam reservados pelo prazo
            informado no checkout (por padrão,
            {{ storeInfo.store?.pix_reservation_ttl_minutes ?? 15 }}
            minutos). Caso o pagamento não seja confirmado dentro do prazo, a reserva é liberada
            automaticamente.
          </p>
        </section>
      </div>
    </div>
  </article>
</template>
