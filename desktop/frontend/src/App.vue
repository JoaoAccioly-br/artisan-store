<script setup lang="ts">
import { onMounted, onUnmounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import AppShell from '@/layouts/AppShell.vue'
import { useAuthStore } from '@/stores/auth'
import { useOrdersStore } from '@/stores/orders'
import { useRealtimeStore } from '@/stores/realtime'

const route = useRoute()
const router = useRouter()
const auth = useAuthStore()
const realtime = useRealtimeStore()
const ordersStore = useOrdersStore()

let unsubSession: (() => void) | null = null

watch(
  () => auth.isAuthenticated,
  (loggedIn) => {
    if (loggedIn) {
      realtime.start()
    } else {
      realtime.stop()
      ordersStore.clear()
    }
  },
  { immediate: true },
)

onMounted(() => {
  unsubSession = auth.subscribeSessionEvents(() => {
    realtime.stop()
    ordersStore.clear()
    void router.replace('/login')
  })
})

onUnmounted(() => {
  if (unsubSession) unsubSession()
  realtime.stop()
})
</script>

<template>
  <RouterView v-if="route.meta.public" />
  <AppShell v-else>
    <RouterView />
  </AppShell>
</template>
