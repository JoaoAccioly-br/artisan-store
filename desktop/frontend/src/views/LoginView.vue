<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { z } from 'zod'
import { Croissant, Settings2 } from 'lucide-vue-next'
import AppButton from '@/components/ui/AppButton.vue'
import AppInput from '@/components/ui/AppInput.vue'
import { useAuthStore } from '@/stores/auth'
import { useRealtimeStore } from '@/stores/realtime'

const auth = useAuthStore()
const realtime = useRealtimeStore()
const router = useRouter()

const email = ref('')
const password = ref('')
const apiUrlInput = ref(auth.apiBaseURL)
const showApiConfig = ref(false)
const formError = ref('')
const fieldErrors = ref<{ email?: string; password?: string; apiUrl?: string }>({})

const loginSchema = z.object({
  email: z.string().trim().email('Informe um e-mail válido'),
  password: z.string().min(8, 'A senha deve ter no mínimo 8 caracteres'),
})

onMounted(async () => {
  await auth.loadConfig()
  apiUrlInput.value = auth.apiBaseURL
})

async function handleSubmit(): Promise<void> {
  formError.value = ''
  fieldErrors.value = {}

  const parsed = loginSchema.safeParse({
    email: email.value,
    password: password.value,
  })
  if (!parsed.success) {
    for (const issue of parsed.error.issues) {
      if (issue.path[0] === 'email') fieldErrors.value.email = issue.message
      if (issue.path[0] === 'password') fieldErrors.value.password = issue.message
    }
    return
  }

  try {
    if (
      showApiConfig.value &&
      apiUrlInput.value.trim() &&
      apiUrlInput.value.trim() !== auth.apiBaseURL
    ) {
      const urlCheck = z.string().url('URL da API inválida').safeParse(apiUrlInput.value.trim())
      if (!urlCheck.success) {
        fieldErrors.value.apiUrl = urlCheck.error.issues[0]?.message ?? 'URL inválida'
        return
      }
      await auth.updateAPIBaseURL(apiUrlInput.value.trim())
    }

    const user = await auth.login(parsed.data.email, parsed.data.password)
    realtime.start()
    if (user.role === 'cozinha') {
      await router.replace('/kitchen')
    } else if (user.role === 'entregador') {
      await router.replace('/deliveries')
    } else {
      await router.replace('/orders')
    }
  } catch (err) {
    formError.value =
      err instanceof Error ? err.message : 'Não foi possível entrar. Verifique suas credenciais.'
  }
}
</script>

<template>
  <div
    class="flex min-h-full items-center justify-center bg-cream-50 px-4 py-10 dark:bg-espresso-950"
  >
    <div
      class="w-full max-w-md rounded-2xl border border-stone-200 bg-white p-8 shadow-xl dark:border-stone-800 dark:bg-stone-900"
    >
      <div class="mb-6 flex items-center gap-3">
        <div
          class="flex h-11 w-11 items-center justify-center rounded-xl bg-amber-700 text-white shadow-sm"
        >
          <Croissant class="h-6 w-6" />
        </div>
        <div>
          <h1 class="text-xl font-bold text-stone-900 dark:text-stone-100">Artisan Store</h1>
          <p class="text-xs text-stone-500 dark:text-stone-400">
            Painel interno de pedidos, balcão e cozinha
          </p>
        </div>
      </div>

      <div
        v-if="!auth.initialized && auth.loading"
        class="flex flex-col items-center justify-center gap-3 py-10 text-sm text-stone-600 dark:text-stone-300"
      >
        <span
          class="h-7 w-7 animate-spin rounded-full border-3 border-amber-700 border-t-transparent"
        />
        <span>Restaurando sessão salva...</span>
      </div>

      <form v-else class="space-y-4" novalidate @submit.prevent="handleSubmit">
        <div
          v-if="formError"
          role="alert"
          class="rounded-xl border border-rose-300 bg-rose-50 px-3.5 py-2.5 text-sm text-rose-800 dark:border-rose-800 dark:bg-rose-950/60 dark:text-rose-200"
        >
          {{ formError }}
        </div>

        <AppInput
          id="login-email"
          v-model="email"
          type="email"
          label="E-mail"
          placeholder="atendente@doceria.com"
          autocomplete="email"
          :error="fieldErrors.email"
        />

        <AppInput
          id="login-password"
          v-model="password"
          type="password"
          label="Senha"
          placeholder="••••••••"
          autocomplete="current-password"
          :error="fieldErrors.password"
        />

        <div class="pt-1">
          <button
            type="button"
            class="inline-flex items-center gap-1.5 text-xs font-medium text-stone-500 hover:text-stone-800 dark:text-stone-400 dark:hover:text-stone-200 cursor-pointer"
            @click="showApiConfig = !showApiConfig"
          >
            <Settings2 class="h-3.5 w-3.5" />
            <span>{{
              showApiConfig ? 'Ocultar servidor da API' : 'Configurar servidor da API'
            }}</span>
          </button>

          <div v-if="showApiConfig" class="mt-3">
            <AppInput
              id="login-api-url"
              v-model="apiUrlInput"
              label="URL base da API"
              placeholder="http://localhost:8080"
              :error="fieldErrors.apiUrl"
            />
          </div>
        </div>

        <AppButton type="submit" class="w-full" size="lg" :loading="auth.loading">
          Entrar no painel
        </AppButton>
      </form>
    </div>
  </div>
</template>
