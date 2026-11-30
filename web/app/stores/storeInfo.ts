import { defineStore } from 'pinia'
import type { PublicStoreResponse } from '~/composables/usePublicApi'
import { toPublicApiError, usePublicApi } from '~/composables/usePublicApi'
import type { PaymentMethod } from '~/utils/format'

export const useStoreInfoStore = defineStore('storeInfo', {
  state: () => ({
    store: null as PublicStoreResponse | null,
    loading: false,
    error: null as string | null,
  }),

  getters: {
    storeName: (state): string => state.store?.store_name || 'Artisan Store Doceria',
    isOpenNow: (state): boolean => state.store?.is_open_now ?? true,
    allowScheduling: (state): boolean => state.store?.allow_scheduling ?? false,
    acceptedPaymentMethods: (state): PaymentMethod[] =>
      state.store?.accepted_payment_methods ?? ['pix_online'],
  },

  actions: {
    async fetchStore(force = false): Promise<PublicStoreResponse | null> {
      if (this.store && !force) {
        return this.store
      }

      this.loading = true
      this.error = null
      try {
        const api = usePublicApi()
        this.store = await api.getStore()
        return this.store
      } catch (err) {
        this.error = toPublicApiError(err).message
        return null
      } finally {
        this.loading = false
      }
    },
  },
})
