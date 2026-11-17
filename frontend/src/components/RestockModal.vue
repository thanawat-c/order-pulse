<script setup lang="ts">
import { ref, watch, computed } from 'vue'
import { X, PackagePlus } from 'lucide-vue-next'
import type { Product } from '../types/order'

const props = defineProps<{
  product: Product | null
  loading?: boolean
}>()

const emit = defineEmits<{
  (e: 'close'): void
  (e: 'submit', payload: { product: Product; quantity: number; reason: string }): void
}>()

const quantity = ref<number>(10)
const reason = ref('')

watch(
  () => props.product,
  (prod) => {
    if (prod) {
      quantity.value = 10
      reason.value = ''
    }
  }
)

const projectedStock = computed(() => {
  if (!props.product) return 0
  const add = Number(quantity.value) || 0
  return props.product.stock + (add > 0 ? add : 0)
})

function handleSubmit() {
  if (!props.product) return
  const qty = Number(quantity.value)
  if (!qty || qty < 1) return
  emit('submit', {
    product: props.product,
    quantity: qty,
    reason: reason.value.trim() || 'รับสินค้าเข้าคลัง',
  })
}
</script>

<template>
  <div
    v-if="product"
    class="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/40 p-4 backdrop-blur-xs"
    @click.self="emit('close')"
  >
    <div class="w-full max-w-md overflow-hidden rounded-xl border border-slate-200 bg-white shadow-xl">
      <!-- Header -->
      <div class="flex items-center justify-between border-b border-slate-100 px-5 py-4">
        <div class="flex items-center gap-2.5">
          <div class="flex h-8 w-8 items-center justify-center rounded-lg bg-slate-100 text-slate-700">
            <PackagePlus class="h-4 w-4" />
          </div>
          <h3 class="text-base font-bold text-slate-900">รับสต็อกสินค้าเพิ่ม</h3>
        </div>
        <button
          @click="emit('close')"
          class="flex h-8 w-8 items-center justify-center rounded-lg text-slate-400 hover:bg-slate-100 hover:text-slate-700"
        >
          <X class="h-4 w-4" />
        </button>
      </div>

      <!-- Body -->
      <form @submit.prevent="handleSubmit" class="space-y-4 p-5">
        <!-- Product Info Summary -->
        <div class="rounded-lg border border-slate-200 bg-slate-50 p-3.5">
          <div class="text-xs font-medium text-slate-500">{{ product.sku }} • {{ product.category }}</div>
          <div class="mt-0.5 text-sm font-semibold text-slate-900">{{ product.name }}</div>
          <div class="mt-2.5 flex items-center justify-between border-t border-slate-200/80 pt-2.5 text-xs">
            <span class="text-slate-500">
              คงเหลือปัจจุบัน: <strong class="tabular-nums text-slate-800">{{ product.stock }} {{ product.unit }}</strong>
            </span>
            <span class="text-emerald-700">
              หลังรับเข้า: <strong class="tabular-nums">{{ projectedStock }} {{ product.unit }}</strong>
            </span>
          </div>
        </div>

        <!-- Quantity Input + Quick Presets -->
        <div>
          <label class="mb-1.5 block text-sm font-medium text-slate-700">
            จำนวนที่รับเข้า ({{ product.unit }})
          </label>
          <div class="flex items-center gap-2">
            <input
              v-model.number="quantity"
              type="number"
              min="1"
              required
              class="w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm font-semibold tabular-nums text-slate-900 focus:border-blue-600 focus:outline-none"
            />
          </div>
          <div class="mt-2 flex flex-wrap items-center gap-1.5">
            <span class="text-xs text-slate-400">เลือกเร็ว:</span>
            <button
              v-for="preset in [5, 10, 20, 50, 100]"
              :key="preset"
              type="button"
              @click="quantity = preset"
              :class="[
                'rounded-md border px-2.5 py-1 text-xs font-medium tabular-nums transition',
                quantity === preset
                  ? 'border-slate-900 bg-slate-900 text-white'
                  : 'border-slate-200 bg-white text-slate-600 hover:bg-slate-50',
              ]"
            >
              +{{ preset }}
            </button>
          </div>
        </div>

        <!-- Reason / Reference -->
        <div>
          <label class="mb-1.5 block text-sm font-medium text-slate-700">
            หมายเหตุ / เลขใบรับของ (ถ้ามี)
          </label>
          <input
            v-model="reason"
            type="text"
            placeholder="เช่น รับของเข้าคลังล็อตใหม่ PO-2026-08"
            class="w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm text-slate-900 placeholder-slate-400 focus:border-blue-600 focus:outline-none"
          />
        </div>

        <!-- Footer -->
        <div class="flex items-center justify-end gap-2 border-t border-slate-100 pt-4">
          <button
            type="button"
            @click="emit('close')"
            class="rounded-lg border border-slate-200 bg-white px-4 py-2 text-sm font-medium text-slate-700 hover:bg-slate-50"
          >
            ยกเลิก
          </button>
          <button
            type="submit"
            :disabled="loading || !quantity || quantity < 1"
            class="rounded-lg bg-slate-900 px-4 py-2 text-sm font-semibold text-white hover:bg-slate-800 disabled:opacity-50"
          >
            {{ loading ? 'กำลังบันทึก...' : 'ยืนยันรับสต็อก' }}
          </button>
        </div>
      </form>
    </div>
  </div>
</template>

