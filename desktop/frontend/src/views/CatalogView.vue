<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import {
  Plus,
  Pencil,
  Trash2,
  Upload,
  Layers,
  Tag,
  Package,
  RefreshCw,
  ImageIcon,
} from 'lucide-vue-next'
import AppBadge from '@/components/ui/AppBadge.vue'
import AppButton from '@/components/ui/AppButton.vue'
import AppDrawer from '@/components/ui/AppDrawer.vue'
import AppInput from '@/components/ui/AppInput.vue'
import AppModal from '@/components/ui/AppModal.vue'
import AppSelect from '@/components/ui/AppSelect.vue'
import CurrencyInput from '@/components/ui/CurrencyInput.vue'
import {
  getDesktopBridge,
  type CategoryResponse,
  type ProductResponse,
  type ProductVariantResponse,
  type ServiceType,
} from '@/api/bridge'
import { useUIStore } from '@/stores/ui'
import { formatBRL } from '@/utils/format'

const ui = useUIStore()

const activeTab = ref<'products' | 'categories'>('products')
const loading = ref(false)
const categories = ref<CategoryResponse[]>([])
const products = ref<ProductResponse[]>([])
const searchQuery = ref('')
const categoryFilter = ref('')

// Categoria Modal
const categoryModalOpen = ref(false)
const editingCategory = ref<CategoryResponse | null>(null)
const catName = ref('')
const catSlug = ref('')
const catSortOrder = ref('0')
const catActive = ref(true)
const savingCategory = ref(false)

// Produto Modal
const productModalOpen = ref(false)
const editingProduct = ref<ProductResponse | null>(null)
const prodCategoryId = ref('')
const prodName = ref('')
const prodSlug = ref('')
const prodDescription = ref('')
const prodServiceType = ref<ServiceType>('pronta_entrega')
const prodPrepTime = ref('0')
const prodSortOrder = ref('0')
const prodActive = ref(true)
const prodAvailableOnline = ref(true)
const prodFeatured = ref(false)
// Variante inicial na criação do produto
const initVarName = ref('Padrão')
const initVarSku = ref('')
const initVarPriceCents = ref(0)
const initVarStock = ref('0')
const initVarMinStock = ref('0')
const savingProduct = ref(false)
const uploadingImageId = ref<string | null>(null)

// Drawer de Variantes
const variantsDrawerOpen = ref(false)
const selectedProductForVariants = ref<ProductResponse | null>(null)
const variantModalOpen = ref(false)
const editingVariant = ref<ProductVariantResponse | null>(null)
const varName = ref('')
const varSku = ref('')
const varPriceCents = ref(0)
const varCurrentStock = ref('0')
const varMinStock = ref('0')
const varSortOrder = ref('0')
const varActive = ref(true)
const savingVariant = ref(false)

const categoryOptions = computed(() =>
  categories.value.map((c) => ({ value: c.id, label: c.name })),
)

const categoryFilterOptions = computed(() => [
  { value: '', label: 'Todas as categorias' },
  ...categoryOptions.value,
])

const serviceTypeOptions = [
  { value: 'pronta_entrega', label: 'Pronta Entrega' },
  { value: 'sob_encomenda', label: 'Sob Encomenda' },
]

const filteredProducts = computed(() => {
  const q = searchQuery.value.trim().toLowerCase()
  return products.value.filter((p) => {
    if (categoryFilter.value && p.category_id !== categoryFilter.value) return false
    if (q && !p.name.toLowerCase().includes(q) && !p.slug.toLowerCase().includes(q)) return false
    return true
  })
})

function categoryNameById(id: string): string {
  return categories.value.find((c) => c.id === id)?.name ?? 'Sem categoria'
}

async function loadCatalog(): Promise<void> {
  loading.value = true
  try {
    const [catsResp, prodsResp] = await Promise.all([
      getDesktopBridge().listCategories(1, 100, null),
      getDesktopBridge().listProducts(1, 100, '', null),
    ])
    categories.value = catsResp.data ?? []
    products.value = prodsResp.data ?? []
    if (selectedProductForVariants.value) {
      selectedProductForVariants.value =
        products.value.find((p) => p.id === selectedProductForVariants.value?.id) ?? null
    }
  } catch (err) {
    ui.pushToast({
      type: 'error',
      title: 'Erro ao carregar catálogo',
      message: err instanceof Error ? err.message : undefined,
    })
  } finally {
    loading.value = false
  }
}

function openCategoryModal(category?: CategoryResponse): void {
  editingCategory.value = category ?? null
  catName.value = category?.name ?? ''
  catSlug.value = category?.slug ?? ''
  catSortOrder.value = String(category?.sort_order ?? 0)
  catActive.value = category?.active ?? true
  categoryModalOpen.value = true
}

async function saveCategory(): Promise<void> {
  if (!catName.value.trim()) {
    ui.pushToast({ type: 'warning', title: 'Informe o nome da categoria' })
    return
  }
  savingCategory.value = true
  try {
    const sortOrder = Number.parseInt(catSortOrder.value, 10) || 0
    if (editingCategory.value) {
      await getDesktopBridge().updateCategory(editingCategory.value.id, {
        name: catName.value.trim(),
        slug: catSlug.value.trim() || undefined,
        sort_order: sortOrder,
        active: catActive.value,
      })
      ui.pushToast({ type: 'success', title: 'Categoria atualizada' })
    } else {
      await getDesktopBridge().createCategory({
        name: catName.value.trim(),
        slug: catSlug.value.trim() || undefined,
        sort_order: sortOrder,
        active: catActive.value,
      })
      ui.pushToast({ type: 'success', title: 'Categoria criada' })
    }
    categoryModalOpen.value = false
    await loadCatalog()
  } catch (err) {
    ui.pushToast({
      type: 'error',
      title: 'Erro ao salvar categoria',
      message: err instanceof Error ? err.message : undefined,
    })
  } finally {
    savingCategory.value = false
  }
}

async function toggleCategoryActive(cat: CategoryResponse): Promise<void> {
  try {
    await getDesktopBridge().updateCategory(cat.id, { active: !cat.active })
    await loadCatalog()
  } catch (err) {
    ui.pushToast({
      type: 'error',
      title: 'Erro ao atualizar status da categoria',
      message: err instanceof Error ? err.message : undefined,
    })
  }
}

async function removeCategory(cat: CategoryResponse): Promise<void> {
  try {
    await getDesktopBridge().deleteCategory(cat.id)
    ui.pushToast({ type: 'success', title: 'Categoria removida' })
    await loadCatalog()
  } catch (err) {
    ui.pushToast({
      type: 'error',
      title: 'Não foi possível remover a categoria',
      message: err instanceof Error ? err.message : undefined,
    })
  }
}

function openProductModal(product?: ProductResponse): void {
  editingProduct.value = product ?? null
  prodCategoryId.value = product?.category_id ?? categories.value[0]?.id ?? ''
  prodName.value = product?.name ?? ''
  prodSlug.value = product?.slug ?? ''
  prodDescription.value = product?.description ?? ''
  prodServiceType.value = product?.service_type ?? 'pronta_entrega'
  prodPrepTime.value = String(product?.prep_time_minutes ?? 0)
  prodSortOrder.value = String(product?.sort_order ?? 0)
  prodActive.value = product?.active ?? true
  prodAvailableOnline.value = product?.available_online ?? true
  prodFeatured.value = product?.featured ?? false
  initVarName.value = 'Padrão'
  initVarSku.value = ''
  initVarPriceCents.value = 0
  initVarStock.value = '0'
  initVarMinStock.value = '0'
  productModalOpen.value = true
}

async function saveProduct(): Promise<void> {
  if (!prodCategoryId.value || !prodName.value.trim()) {
    ui.pushToast({ type: 'warning', title: 'Preencha categoria e nome do produto' })
    return
  }
  savingProduct.value = true
  try {
    const prepTime = Number.parseInt(prodPrepTime.value, 10) || 0
    const sortOrder = Number.parseInt(prodSortOrder.value, 10) || 0
    if (editingProduct.value) {
      await getDesktopBridge().updateProduct(editingProduct.value.id, {
        category_id: prodCategoryId.value,
        name: prodName.value.trim(),
        slug: prodSlug.value.trim() || undefined,
        description: prodDescription.value.trim(),
        service_type: prodServiceType.value,
        prep_time_minutes: prepTime,
        sort_order: sortOrder,
        active: prodActive.value,
        available_online: prodAvailableOnline.value,
        featured: prodFeatured.value,
      })
      ui.pushToast({ type: 'success', title: 'Produto atualizado' })
    } else {
      await getDesktopBridge().createProduct({
        category_id: prodCategoryId.value,
        name: prodName.value.trim(),
        slug: prodSlug.value.trim() || undefined,
        description: prodDescription.value.trim(),
        service_type: prodServiceType.value,
        prep_time_minutes: prepTime,
        sort_order: sortOrder,
        active: prodActive.value,
        available_online: prodAvailableOnline.value,
        featured: prodFeatured.value,
        variants: [
          {
            name: initVarName.value.trim() || 'Padrão',
            sku: initVarSku.value.trim() || null,
            price_cents: initVarPriceCents.value,
            current_stock: Number.parseInt(initVarStock.value, 10) || 0,
            min_stock: Number.parseInt(initVarMinStock.value, 10) || 0,
            sort_order: 0,
            active: true,
          },
        ],
      })
      ui.pushToast({ type: 'success', title: 'Produto cadastrado' })
    }
    productModalOpen.value = false
    await loadCatalog()
  } catch (err) {
    ui.pushToast({
      type: 'error',
      title: 'Erro ao salvar produto',
      message: err instanceof Error ? err.message : undefined,
    })
  } finally {
    savingProduct.value = false
  }
}

async function toggleOnline(product: ProductResponse): Promise<void> {
  try {
    await getDesktopBridge().updateProduct(product.id, {
      available_online: !product.available_online,
    })
    await loadCatalog()
  } catch (err) {
    ui.pushToast({
      type: 'error',
      title: 'Erro ao atualizar disponibilidade online',
      message: err instanceof Error ? err.message : undefined,
    })
  }
}

async function removeProduct(product: ProductResponse): Promise<void> {
  try {
    await getDesktopBridge().deleteProduct(product.id)
    ui.pushToast({ type: 'success', title: 'Produto removido' })
    await loadCatalog()
  } catch (err) {
    ui.pushToast({
      type: 'error',
      title: 'Não foi possível remover o produto',
      message: err instanceof Error ? err.message : undefined,
    })
  }
}

function readFileAsBase64(file: File): Promise<string> {
  return new Promise((resolve, reject) => {
    const reader = new FileReader()
    reader.onload = () => {
      if (typeof reader.result === 'string') {
        resolve(reader.result)
      } else {
        reject(new Error('Falha ao ler arquivo de imagem'))
      }
    }
    reader.onerror = () => reject(new Error('Erro ao ler arquivo selecionado'))
    reader.readAsDataURL(file)
  })
}

async function handleImageSelected(product: ProductResponse, event: Event): Promise<void> {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  if (!file) return

  uploadingImageId.value = product.id
  try {
    const dataUrl = await readFileAsBase64(file)
    await getDesktopBridge().uploadProductImage(product.id, file.name, dataUrl)
    ui.pushToast({ type: 'success', title: 'Imagem atualizada' })
    await loadCatalog()
  } catch (err) {
    ui.pushToast({
      type: 'error',
      title: 'Erro ao enviar imagem',
      message: err instanceof Error ? err.message : undefined,
    })
  } finally {
    uploadingImageId.value = null
    input.value = ''
  }
}

function openVariantsDrawer(product: ProductResponse): void {
  selectedProductForVariants.value = product
  variantsDrawerOpen.value = true
}

function openVariantModal(variant?: ProductVariantResponse): void {
  editingVariant.value = variant ?? null
  varName.value = variant?.name ?? ''
  varSku.value = variant?.sku ?? ''
  varPriceCents.value = variant?.price_cents ?? 0
  varCurrentStock.value = String(variant?.current_stock ?? 0)
  varMinStock.value = String(variant?.min_stock ?? 0)
  varSortOrder.value = String(variant?.sort_order ?? 0)
  varActive.value = variant?.active ?? true
  variantModalOpen.value = true
}

async function saveVariant(): Promise<void> {
  if (!selectedProductForVariants.value || !varName.value.trim()) {
    ui.pushToast({ type: 'warning', title: 'Informe o nome da variante' })
    return
  }
  savingVariant.value = true
  try {
    const productId = selectedProductForVariants.value.id
    const minStock = Number.parseInt(varMinStock.value, 10) || 0
    const sortOrder = Number.parseInt(varSortOrder.value, 10) || 0
    if (editingVariant.value) {
      await getDesktopBridge().updateProductVariant(productId, editingVariant.value.id, {
        name: varName.value.trim(),
        sku: varSku.value.trim() || null,
        price_cents: varPriceCents.value,
        min_stock: minStock,
        sort_order: sortOrder,
        active: varActive.value,
      })
      ui.pushToast({ type: 'success', title: 'Variante atualizada' })
    } else {
      await getDesktopBridge().createProductVariant(productId, {
        name: varName.value.trim(),
        sku: varSku.value.trim() || null,
        price_cents: varPriceCents.value,
        current_stock: Number.parseInt(varCurrentStock.value, 10) || 0,
        min_stock: minStock,
        sort_order: sortOrder,
        active: varActive.value,
      })
      ui.pushToast({ type: 'success', title: 'Variante adicionada' })
    }
    variantModalOpen.value = false
    await loadCatalog()
  } catch (err) {
    ui.pushToast({
      type: 'error',
      title: 'Erro ao salvar variante',
      message: err instanceof Error ? err.message : undefined,
    })
  } finally {
    savingVariant.value = false
  }
}

async function removeVariant(variant: ProductVariantResponse): Promise<void> {
  if (!selectedProductForVariants.value) return
  try {
    await getDesktopBridge().deleteProductVariant(selectedProductForVariants.value.id, variant.id)
    ui.pushToast({ type: 'success', title: 'Variante removida' })
    await loadCatalog()
  } catch (err) {
    ui.pushToast({
      type: 'error',
      title: 'Não foi possível remover a variante',
      message: err instanceof Error ? err.message : undefined,
    })
  }
}

onMounted(loadCatalog)
</script>

<template>
  <div class="space-y-5">
    <div class="flex flex-wrap items-center justify-between gap-3">
      <div>
        <h1 class="text-xl font-bold text-stone-900 dark:text-stone-100">Catálogo de Produtos</h1>
        <p class="text-xs text-stone-500 dark:text-stone-400">
          Gerencie categorias, produtos, imagens e variantes com estoque e preço.
        </p>
      </div>
      <div class="flex items-center gap-2">
        <AppButton variant="secondary" :loading="loading" @click="loadCatalog">
          <RefreshCw class="h-4 w-4" />
          <span>Atualizar</span>
        </AppButton>
        <AppButton v-if="activeTab === 'categories'" @click="openCategoryModal()">
          <Plus class="h-4 w-4" />
          <span>Nova Categoria</span>
        </AppButton>
        <AppButton v-else @click="openProductModal()">
          <Plus class="h-4 w-4" />
          <span>Novo Produto</span>
        </AppButton>
      </div>
    </div>

    <!-- Abas -->
    <div class="flex gap-2 border-b border-stone-200 dark:border-stone-800">
      <button
        type="button"
        :class="[
          'inline-flex items-center gap-2 border-b-2 px-4 py-2.5 text-sm font-semibold transition-colors cursor-pointer',
          activeTab === 'products'
            ? 'border-amber-700 text-amber-800 dark:border-amber-500 dark:text-amber-300'
            : 'border-transparent text-stone-500 hover:text-stone-800 dark:text-stone-400',
        ]"
        @click="activeTab = 'products'"
      >
        <Package class="h-4 w-4" />
        <span>Produtos & Variantes ({{ products.length }})</span>
      </button>
      <button
        type="button"
        :class="[
          'inline-flex items-center gap-2 border-b-2 px-4 py-2.5 text-sm font-semibold transition-colors cursor-pointer',
          activeTab === 'categories'
            ? 'border-amber-700 text-amber-800 dark:border-amber-500 dark:text-amber-300'
            : 'border-transparent text-stone-500 hover:text-stone-800 dark:text-stone-400',
        ]"
        @click="activeTab = 'categories'"
      >
        <Tag class="h-4 w-4" />
        <span>Categorias ({{ categories.length }})</span>
      </button>
    </div>

    <!-- Aba Categorias -->
    <div
      v-if="activeTab === 'categories'"
      class="overflow-hidden rounded-2xl border border-stone-200 bg-white dark:border-stone-800 dark:bg-stone-900"
    >
      <table class="w-full text-left text-sm">
        <thead
          class="border-b border-stone-200 bg-stone-50 text-xs uppercase text-stone-500 dark:border-stone-800 dark:bg-stone-950/60"
        >
          <tr>
            <th class="px-4 py-3">Ordem</th>
            <th class="px-4 py-3">Nome</th>
            <th class="px-4 py-3">Slug</th>
            <th class="px-4 py-3">Status</th>
            <th class="px-4 py-3 text-right">Ações</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-stone-100 dark:divide-stone-800">
          <tr v-if="categories.length === 0">
            <td colspan="5" class="px-4 py-8 text-center text-stone-500">
              Nenhuma categoria cadastrada.
            </td>
          </tr>
          <tr v-for="cat in categories" :key="cat.id">
            <td class="px-4 py-3 tabular-nums">{{ cat.sort_order }}</td>
            <td class="px-4 py-3 font-semibold text-stone-900 dark:text-stone-100">
              {{ cat.name }}
            </td>
            <td class="px-4 py-3 font-mono text-xs text-stone-500">{{ cat.slug }}</td>
            <td class="px-4 py-3">
              <button type="button" class="cursor-pointer" @click="toggleCategoryActive(cat)">
                <AppBadge :tone="cat.active ? 'emerald' : 'neutral'">
                  {{ cat.active ? 'Ativa' : 'Inativa' }}
                </AppBadge>
              </button>
            </td>
            <td class="px-4 py-3 text-right">
              <div class="inline-flex items-center gap-1">
                <AppButton variant="ghost" size="sm" @click="openCategoryModal(cat)">
                  <Pencil class="h-3.5 w-3.5" />
                </AppButton>
                <AppButton variant="ghost" size="sm" @click="removeCategory(cat)">
                  <Trash2 class="h-3.5 w-3.5 text-rose-600" />
                </AppButton>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- Aba Produtos -->
    <div v-else class="space-y-4">
      <div
        class="grid grid-cols-1 gap-3 rounded-2xl border border-stone-200 bg-white p-4 sm:grid-cols-2 dark:border-stone-800 dark:bg-stone-900"
      >
        <AppInput v-model="searchQuery" label="Buscar produto" placeholder="Nome ou slug..." />
        <AppSelect v-model="categoryFilter" label="Categoria" :options="categoryFilterOptions" />
      </div>

      <div
        v-if="filteredProducts.length === 0"
        class="rounded-2xl border border-dashed border-stone-300 bg-white p-10 text-center text-sm text-stone-500 dark:border-stone-700 dark:bg-stone-900"
      >
        Nenhum produto encontrado.
      </div>

      <div v-else class="grid grid-cols-1 gap-4 lg:grid-cols-2">
        <article
          v-for="product in filteredProducts"
          :key="product.id"
          class="flex flex-col justify-between gap-4 rounded-2xl border border-stone-200 bg-white p-4 shadow-2xs dark:border-stone-800 dark:bg-stone-900"
        >
          <div class="flex gap-4">
            <div
              class="relative flex h-24 w-24 shrink-0 items-center justify-center overflow-hidden rounded-xl border border-stone-200 bg-stone-100 dark:border-stone-700 dark:bg-stone-800"
            >
              <img
                v-if="product.image_url"
                :src="product.image_url"
                :alt="product.name"
                class="h-full w-full object-cover"
              />
              <ImageIcon v-else class="h-8 w-8 text-stone-400" />
            </div>

            <div class="min-w-0 flex-1 space-y-1.5">
              <div class="flex flex-wrap items-center gap-2">
                <h3 class="truncate text-base font-bold text-stone-900 dark:text-stone-100">
                  {{ product.name }}
                </h3>
                <AppBadge :tone="product.service_type === 'pronta_entrega' ? 'emerald' : 'purple'">
                  {{
                    product.service_type === 'pronta_entrega' ? 'Pronta Entrega' : 'Sob Encomenda'
                  }}
                </AppBadge>
                <AppBadge :tone="product.active ? 'amber' : 'neutral'">
                  {{ product.active ? 'Ativo' : 'Inativo' }}
                </AppBadge>
              </div>
              <p class="text-xs text-stone-500 dark:text-stone-400">
                {{ categoryNameById(product.category_id) }} · {{ product.variants.length }}
                variante(s)
              </p>
              <p class="line-clamp-2 text-xs text-stone-600 dark:text-stone-300">
                {{ product.description || 'Sem descrição.' }}
              </p>
              <div class="flex flex-wrap items-center gap-2 pt-1">
                <button type="button" class="cursor-pointer" @click="toggleOnline(product)">
                  <AppBadge :tone="product.available_online ? 'sky' : 'neutral'">
                    {{ product.available_online ? 'Online: Visível' : 'Online: Oculto' }}
                  </AppBadge>
                </button>
              </div>
            </div>
          </div>

          <div
            class="flex flex-wrap items-center justify-between gap-2 border-t border-stone-100 pt-3 dark:border-stone-800"
          >
            <label
              class="inline-flex cursor-pointer items-center gap-1.5 rounded-lg border border-stone-300 px-3 py-1.5 text-xs font-medium text-stone-700 hover:bg-stone-50 dark:border-stone-700 dark:text-stone-200 dark:hover:bg-stone-800"
            >
              <Upload class="h-3.5 w-3.5" />
              <span>{{ uploadingImageId === product.id ? 'Enviando...' : 'Enviar Foto' }}</span>
              <input
                type="file"
                accept="image/jpeg,image/png,image/webp,image/*"
                class="hidden"
                :aria-label="`Enviar foto de ${product.name}`"
                @change="handleImageSelected(product, $event)"
              />
            </label>

            <div class="flex items-center gap-1.5">
              <AppButton variant="secondary" size="sm" @click="openVariantsDrawer(product)">
                <Layers class="h-3.5 w-3.5" />
                <span>Variantes</span>
              </AppButton>
              <AppButton variant="ghost" size="sm" @click="openProductModal(product)">
                <Pencil class="h-3.5 w-3.5" />
              </AppButton>
              <AppButton variant="ghost" size="sm" @click="removeProduct(product)">
                <Trash2 class="h-3.5 w-3.5 text-rose-600" />
              </AppButton>
            </div>
          </div>
        </article>
      </div>
    </div>

    <!-- Modal Categoria -->
    <AppModal
      :open="categoryModalOpen"
      :title="editingCategory ? 'Editar Categoria' : 'Nova Categoria'"
      @close="categoryModalOpen = false"
    >
      <form class="space-y-4" @submit.prevent="saveCategory">
        <AppInput v-model="catName" label="Nome" placeholder="Ex.: Brigadeiros Gourmet" />
        <AppInput v-model="catSlug" label="Slug (opcional)" placeholder="brigadeiros-gourmet" />
        <AppInput v-model="catSortOrder" label="Ordem de exibição" type="number" />
        <label class="flex items-center gap-2 text-sm text-stone-700 dark:text-stone-300">
          <input v-model="catActive" type="checkbox" class="rounded" />
          <span>Categoria ativa</span>
        </label>
        <div class="flex justify-end gap-2 pt-2">
          <AppButton variant="ghost" @click="categoryModalOpen = false">Cancelar</AppButton>
          <AppButton type="submit" :loading="savingCategory">Salvar Categoria</AppButton>
        </div>
      </form>
    </AppModal>

    <!-- Modal Produto -->
    <AppModal
      :open="productModalOpen"
      :title="editingProduct ? 'Editar Produto' : 'Novo Produto'"
      max-width-class="max-w-2xl"
      @close="productModalOpen = false"
    >
      <form class="max-h-[75vh] space-y-4 overflow-y-auto pr-1" @submit.prevent="saveProduct">
        <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
          <AppSelect v-model="prodCategoryId" label="Categoria" :options="categoryOptions" />
          <AppSelect
            v-model="prodServiceType"
            label="Tipo de atendimento"
            :options="serviceTypeOptions"
          />
          <AppInput v-model="prodName" label="Nome do produto" placeholder="Ex.: Torta de Limão" />
          <AppInput v-model="prodSlug" label="Slug (opcional)" placeholder="torta-de-limao" />
          <AppInput v-model="prodPrepTime" label="Tempo de preparo (min)" type="number" />
          <AppInput v-model="prodSortOrder" label="Ordem" type="number" />
        </div>

        <AppInput
          v-model="prodDescription"
          label="Descrição"
          placeholder="Descrição exibida na loja..."
        />

        <div class="flex flex-wrap gap-4 text-sm text-stone-700 dark:text-stone-300">
          <label class="flex items-center gap-2">
            <input v-model="prodActive" type="checkbox" />
            <span>Produto ativo</span>
          </label>
          <label class="flex items-center gap-2">
            <input v-model="prodAvailableOnline" type="checkbox" />
            <span>Disponível na loja online</span>
          </label>
          <label class="flex items-center gap-2">
            <input v-model="prodFeatured" type="checkbox" />
            <span>Destaque</span>
          </label>
        </div>

        <div
          v-if="!editingProduct"
          class="space-y-3 rounded-xl border border-stone-200 bg-stone-50 p-4 dark:border-stone-800 dark:bg-stone-950/60"
        >
          <p class="text-xs font-bold uppercase tracking-wide text-stone-600 dark:text-stone-400">
            Variante inicial obrigatória
          </p>
          <div class="grid grid-cols-1 gap-3 sm:grid-cols-3">
            <AppInput v-model="initVarName" label="Nome da variante" placeholder="Caixa c/ 6" />
            <AppInput v-model="initVarSku" label="SKU (opcional)" placeholder="BRIG-6" />
            <CurrencyInput v-model="initVarPriceCents" label="Preço de venda" />
            <AppInput v-model="initVarStock" label="Estoque inicial" type="number" />
            <AppInput v-model="initVarMinStock" label="Estoque mínimo" type="number" />
          </div>
        </div>

        <div class="flex justify-end gap-2 pt-2">
          <AppButton variant="ghost" @click="productModalOpen = false">Cancelar</AppButton>
          <AppButton type="submit" :loading="savingProduct">Salvar Produto</AppButton>
        </div>
      </form>
    </AppModal>

    <!-- Drawer Variantes -->
    <AppDrawer
      :open="variantsDrawerOpen"
      :title="`Variantes — ${selectedProductForVariants?.name ?? ''}`"
      subtitle="Gerencie SKUs, preços em centavos e estoque mínimo."
      @close="variantsDrawerOpen = false"
    >
      <div class="space-y-4">
        <div class="flex justify-end">
          <AppButton size="sm" @click="openVariantModal()">
            <Plus class="h-4 w-4" />
            <span>Adicionar Variante</span>
          </AppButton>
        </div>

        <div class="space-y-2.5">
          <div
            v-for="v in selectedProductForVariants?.variants ?? []"
            :key="v.id"
            class="flex items-center justify-between gap-3 rounded-xl border border-stone-200 p-3 dark:border-stone-800"
          >
            <div class="min-w-0">
              <div class="flex items-center gap-2">
                <p class="font-semibold text-stone-900 dark:text-stone-100">{{ v.name }}</p>
                <AppBadge :tone="v.active ? 'emerald' : 'neutral'">
                  {{ v.active ? 'Ativa' : 'Inativa' }}
                </AppBadge>
              </div>
              <p class="text-xs text-stone-500 tabular-nums dark:text-stone-400">
                Preço: <strong>{{ formatBRL(v.price_cents) }}</strong>
                <template v-if="v.sku"> · SKU: {{ v.sku }}</template>
              </p>
              <p class="text-xs text-stone-500 tabular-nums dark:text-stone-400">
                Estoque físico: {{ v.current_stock }} · Disponível: {{ v.available_stock }} ·
                Mínimo: {{ v.min_stock }}
              </p>
            </div>
            <div class="flex items-center gap-1">
              <AppButton variant="ghost" size="sm" @click="openVariantModal(v)">
                <Pencil class="h-3.5 w-3.5" />
              </AppButton>
              <AppButton variant="ghost" size="sm" @click="removeVariant(v)">
                <Trash2 class="h-3.5 w-3.5 text-rose-600" />
              </AppButton>
            </div>
          </div>
        </div>
      </div>
    </AppDrawer>

    <!-- Modal Variante -->
    <AppModal
      :open="variantModalOpen"
      :title="editingVariant ? 'Editar Variante' : 'Nova Variante'"
      @close="variantModalOpen = false"
    >
      <form class="space-y-4" @submit.prevent="saveVariant">
        <AppInput v-model="varName" label="Nome" placeholder="Ex.: Caixa com 12" />
        <AppInput v-model="varSku" label="SKU (opcional)" placeholder="BRIG-12" />
        <CurrencyInput v-model="varPriceCents" label="Preço de venda" />
        <div class="grid grid-cols-2 gap-3">
          <AppInput
            v-if="!editingVariant"
            v-model="varCurrentStock"
            label="Estoque inicial"
            type="number"
          />
          <AppInput v-model="varMinStock" label="Estoque mínimo" type="number" />
          <AppInput v-model="varSortOrder" label="Ordem" type="number" />
        </div>
        <label class="flex items-center gap-2 text-sm text-stone-700 dark:text-stone-300">
          <input v-model="varActive" type="checkbox" />
          <span>Variante ativa</span>
        </label>
        <div class="flex justify-end gap-2 pt-2">
          <AppButton variant="ghost" @click="variantModalOpen = false">Cancelar</AppButton>
          <AppButton type="submit" :loading="savingVariant">Salvar Variante</AppButton>
        </div>
      </form>
    </AppModal>
  </div>
</template>
