<script setup lang="ts">
import { onMounted } from 'vue'
import { useCartStore } from '~/stores/cart'
import { useStoreInfoStore } from '~/stores/storeInfo'

const storeInfo = useStoreInfoStore()
const cart = useCartStore()

await useAsyncData('public-store-info', () => storeInfo.fetchStore())

onMounted(() => {
  cart.hydrate()
  if (!storeInfo.store) {
    void storeInfo.fetchStore(true)
  }
})
</script>

<template>
  <NuxtLayout>
    <NuxtPage />
  </NuxtLayout>
</template>
