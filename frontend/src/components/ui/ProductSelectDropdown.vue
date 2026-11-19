<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { ChevronDown, Check, Search, X, Package, ArrowRightLeft } from 'lucide-vue-next'
import type { Product } from '../../types/order'

const props = withDefaults(
  defineProps<{
    modelValue: string
    products: Product[]
    placeholder?: string
    disabled?: boolean
  }>(),
  {
    placeholder: '-- ไม่ระบุสินค้าทดแทน --',
    disabled: false,
  }
)

const emit = defineEmits<{
  (e: 'update:modelValue', sku: string): void
  (e: 'change', product: Product | null): void
}>()

const isOpen = ref(false)
const searchQuery = ref('')
const containerRef = ref<HTMLElement | null>(null)

const selectedProduct = computed(() => {
  if (!props.modelValue) return null
  return props.products.find((p) => p.sku === props.modelValue) || null
})

const filteredProducts = computed(() => {
  if (!searchQuery.value.trim()) {
    return props.products
  }
  const q = searchQuery.value.toLowerCase().trim()
  return props.products.filter(
    (p) =>
      p.name.toLowerCase().includes(q) ||
      p.sku.toLowerCase().includes(q) ||
      p.category.toLowerCase().includes(q) ||
      (p.aliases && p.aliases.toLowerCase().includes(q))
  )
})

function toggleDropdown() {
  if (props.disabled) return
  isOpen.value = !isOpen.value
  if (isOpen.value) {
    searchQuery.value = ''
  }
}

function selectProduct(prod: Product | null) {
  const newSku = prod ? prod.sku : ''
  emit('update:modelValue', newSku)
  emit('change', prod)
  isOpen.value = false
  searchQuery.value = ''
}

function clearSelection(event: MouseEvent) {
  event.stopPropagation()
  emit('update:modelValue', '')
  emit('change', null)
}

function handleClickOutside(event: MouseEvent) {
  if (containerRef.value && !containerRef.value.contains(event.target as Node)) {
    isOpen.value = false
  }
}

function handleKeyDown(event: KeyboardEvent) {
  if (event.key === 'Escape' && isOpen.value) {
    isOpen.value = false
  }
}

onMounted(() => {
  document.addEventListener('click', handleClickOutside)
  document.addEventListener('keydown', handleKeyDown)
})

onUnmounted(() => {
  document.removeEventListener('click', handleClickOutside)
  document.removeEventListener('keydown', handleKeyDown)
})
</script>

<template>
  <div ref="containerRef" class="relative w-full">
    <!-- Trigger Button -->
    <button
      type="button"
      @click="toggleDropdown"
      :disabled="disabled"
      :class="[
        'flex w-full items-center justify-between gap-2 rounded-lg border bg-white px-3 py-2 text-left text-xs transition focus:outline-none',
        isOpen ? 'border-slate-900 ring-1 ring-slate-900' : 'border-slate-300 hover:border-slate-400',
        disabled ? 'cursor-not-allowed bg-slate-100 text-slate-400 opacity-60' : 'text-slate-900'
      ]"
    >
      <!-- Selected State -->
      <div v-if="selectedProduct" class="flex min-w-0 flex-1 items-center gap-2">
        <span class="rounded bg-slate-100 px-1.5 py-0.5 font-mono text-[11px] font-bold text-slate-700 border border-slate-200">
          {{ selectedProduct.sku }}
        </span>
        <span class="truncate font-semibold text-slate-900">{{ selectedProduct.name }}</span>
        <span
          :class="[
            'shrink-0 rounded-full px-2 py-0.5 text-[10px] font-semibold',
            selectedProduct.stock > 0 ? 'bg-emerald-50 text-emerald-700 border border-emerald-200' : 'bg-rose-50 text-rose-700 border border-rose-200'
          ]"
        >
          {{ selectedProduct.stock > 0 ? `คงเหลือ: ${selectedProduct.stock} ${selectedProduct.unit}` : 'หมดสต็อก' }}
        </span>
      </div>

      <!-- Empty / Placeholder State -->
      <div v-else class="flex min-w-0 flex-1 items-center gap-1.5 text-slate-400">
        <ArrowRightLeft class="h-3.5 w-3.5 text-slate-400" />
        <span class="truncate">{{ placeholder }}</span>
      </div>

      <div class="flex items-center gap-1">
        <button
          v-if="selectedProduct && !disabled"
          type="button"
          @click="clearSelection"
          class="rounded p-0.5 text-slate-400 hover:bg-slate-100 hover:text-slate-600"
          title="ยกเลิกการเลือก"
        >
          <X class="h-3.5 w-3.5" />
        </button>
        <ChevronDown
          :class="[
            'h-4 w-4 shrink-0 text-slate-400 transition-transform duration-150',
            isOpen ? 'rotate-180 text-slate-700' : ''
          ]"
        />
      </div>
    </button>

    <!-- Floating Dropdown Popover -->
    <div
      v-if="isOpen"
      class="absolute left-0 top-full z-50 mt-1.5 max-h-72 w-full overflow-hidden rounded-xl border border-slate-200 bg-white shadow-2xl animate-in fade-in zoom-in-95 duration-100"
    >
      <!-- Search Box with Live Filter -->
      <div class="border-b border-slate-100 p-2.5 bg-slate-50/50">
        <div class="relative">
          <Search class="absolute left-2.5 top-2.5 h-3.5 w-3.5 text-slate-400" />
          <input
            v-model="searchQuery"
            type="text"
            autofocus
            placeholder="ค้นหาชื่อสินค้า, SKU, หมวดหมู่..."
            class="w-full rounded-lg border border-slate-200 bg-white py-1.5 pl-8 pr-3 text-xs text-slate-900 placeholder:text-slate-400 focus:border-slate-900 focus:outline-none"
            @click.stop
          />
        </div>
      </div>

      <!-- Items List -->
      <div class="max-h-60 overflow-y-auto p-1.5 space-y-0.5">
        <!-- Option: None / Deselect -->
        <button
          type="button"
          @click="selectProduct(null)"
          :class="[
            'flex w-full items-center justify-between gap-2 rounded-lg px-3 py-2 text-left text-xs transition',
            !modelValue ? 'bg-slate-100 font-semibold text-slate-900' : 'text-slate-500 hover:bg-slate-50 hover:text-slate-900'
          ]"
        >
          <div class="flex items-center gap-2">
            <X class="h-3.5 w-3.5 text-slate-400" />
            <span>-- ไม่ระบุสินค้าทดแทน --</span>
          </div>
          <Check v-if="!modelValue" class="h-3.5 w-3.5 text-slate-900" />
        </button>

        <div v-if="filteredProducts.length === 0" class="py-6 text-center text-xs text-slate-400">
          ไม่พบสินค้าที่ตรงกับการค้นหา
        </div>

        <!-- Product Items -->
        <button
          v-for="prod in filteredProducts"
          :key="prod.id"
          type="button"
          @click="selectProduct(prod)"
          :class="[
            'flex w-full items-center justify-between gap-3 rounded-lg px-3 py-2 text-left text-xs transition',
            prod.sku === modelValue
              ? 'bg-slate-100 font-semibold text-slate-900'
              : 'text-slate-700 hover:bg-slate-50 hover:text-slate-900'
          ]"
        >
          <div class="min-w-0 flex-1">
            <div class="flex items-center gap-2">
              <span class="rounded bg-slate-100 px-1.5 py-0.2 font-mono text-[10px] font-bold text-slate-700 border border-slate-200/80">
                {{ prod.sku }}
              </span>
              <span class="truncate font-medium text-slate-900">{{ prod.name }}</span>
            </div>
            <div class="mt-0.5 flex items-center gap-2 text-[11px] text-slate-400">
              <span>{{ prod.category }}</span>
              <span>•</span>
              <span>฿{{ prod.unit_price }} / {{ prod.unit }}</span>
            </div>
          </div>

          <div class="flex shrink-0 items-center gap-2">
            <span
              :class="[
                'rounded-full px-2 py-0.5 text-[10px] font-semibold',
                prod.stock > 0
                  ? 'bg-emerald-50 text-emerald-700 border border-emerald-200'
                  : 'bg-rose-50 text-rose-700 border border-rose-200'
              ]"
            >
              {{ prod.stock > 0 ? `เหลือ ${prod.stock} ${prod.unit}` : 'หมดสต็อก' }}
            </span>
            <Check v-if="prod.sku === modelValue" class="h-4 w-4 text-slate-900" />
          </div>
        </button>
      </div>
    </div>
  </div>
</template>

