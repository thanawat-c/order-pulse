<script setup lang="ts">
import { ref, watch, computed } from 'vue'
import { X, PackagePlus, FileText, Truck, ShieldCheck, Hash, DollarSign } from 'lucide-vue-next'
import type { Product, RestockInput, AuthUser } from '../types/order'

const props = defineProps<{
  product: Product | null
  loading?: boolean
  currentUser?: AuthUser | null
}>()

const emit = defineEmits<{
  (e: 'close'): void
  (e: 'submit', payload: RestockInput & { product: Product }): void
}>()

const quantity = ref<number>(20)
const costPrice = ref<number>(0)
const supplier = ref('')
const poNumber = ref('')
const batchNo = ref('')
const inspector = ref('')
const reason = ref('รับสินค้าเข้าคลังตามใบสั่งซื้อ')

watch(
  () => props.product,
  (prod) => {
    if (prod) {
      quantity.value = 20
      costPrice.value = prod.cost_price || Math.round(prod.unit_price * 0.7)
      supplier.value = prod.supplier || ''
      const today = new Date().toISOString().slice(0, 10).replace(/-/g, '')
      poNumber.value = `PO-${today}-${Math.floor(100 + Math.random() * 900)}`
      batchNo.value = `LOT-${today}`
      inspector.value = props.currentUser?.full_name || 'เจ้าหน้าที่คลังสินค้า'
      reason.value = 'รับสินค้าเข้าคลังตามใบสั่งซื้อ'
    }
  },
  { immediate: true }
)

const projectedStock = computed(() => {
  if (!props.product) return 0
  const add = Number(quantity.value) || 0
  return props.product.stock + (add > 0 ? add : 0)
})

const totalCost = computed(() => {
  const qty = Number(quantity.value) || 0
  const cost = Number(costPrice.value) || 0
  return qty * cost
})

function formatCurrency(val: number): string {
  return new Intl.NumberFormat('th-TH', { minimumFractionDigits: 2, maximumFractionDigits: 2 }).format(val || 0)
}

function handleSubmit() {
  if (!props.product) return
  const qty = Number(quantity.value)
  if (!qty || qty < 1) return

  emit('submit', {
    product: props.product,
    quantity: qty,
    cost_price: Number(costPrice.value) || 0,
    supplier: supplier.value.trim() || undefined,
    po_number: poNumber.value.trim() || undefined,
    batch_no: batchNo.value.trim() || undefined,
    inspector: inspector.value.trim() || undefined,
    reason: reason.value.trim() || 'รับสินค้าเข้าคลัง',
  })
}
</script>

<template>
  <div
    v-if="product"
    class="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/50 p-3 sm:p-4 backdrop-blur-xs"
    @click.self="emit('close')"
  >
    <div class="flex max-h-[90vh] w-full max-w-lg flex-col overflow-hidden rounded-2xl border border-slate-200 bg-white shadow-2xl">
      <!-- Header -->
      <div class="flex items-center justify-between border-b border-slate-100 bg-slate-50/50 px-4 py-3 sm:px-6 sm:py-4">
        <div class="flex items-center gap-3">
          <div class="flex h-9 w-9 sm:h-10 sm:w-10 items-center justify-center rounded-xl bg-blue-600 text-white shadow-xs shrink-0">
            <PackagePlus class="h-4 w-4 sm:h-5 sm:w-5" />
          </div>
          <div class="min-w-0">
            <h3 class="text-sm sm:text-base font-bold text-slate-900 truncate">บันทึกรับสินค้าเข้าคลัง (Goods Receipt)</h3>
            <p class="text-[11px] sm:text-xs text-slate-500 truncate">บันทึกรายการรับเข้า สต็อก ต้นทุน และประวัติตรวจรับสินค้า</p>
          </div>
        </div>
        <button
          @click="emit('close')"
          class="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg text-slate-400 hover:bg-slate-100 hover:text-slate-700"
        >
          <X class="h-4 w-4" />
        </button>
      </div>

      <!-- Body -->
      <form @submit.prevent="handleSubmit" class="flex-1 overflow-y-auto p-4 sm:p-6 space-y-4">
        <!-- Product Summary Header -->
        <div class="rounded-xl border border-blue-100 bg-blue-50/40 p-4">
          <div class="flex items-center justify-between">
            <span class="rounded bg-blue-100 px-2 py-0.5 text-[11px] font-bold text-blue-800">
              {{ product.sku }}
            </span>
            <span class="text-xs text-slate-500">{{ product.category }}</span>
          </div>
          <div class="mt-1 text-sm font-bold text-slate-900">{{ product.name }}</div>

          <div class="mt-3 grid grid-cols-2 gap-3 border-t border-blue-100 pt-3 text-xs">
            <div>
              <span class="text-slate-500">สต็อกคงเหลือปัจจุบัน:</span>
              <div class="font-bold tabular-nums text-slate-800">{{ product.stock }} {{ product.unit }}</div>
            </div>
            <div>
              <span class="text-slate-500">สต็อกหลังรับเข้า:</span>
              <div class="font-bold tabular-nums text-emerald-700">{{ projectedStock }} {{ product.unit }}</div>
            </div>
          </div>
        </div>

        <!-- Quantity & Cost Price -->
        <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
          <div>
            <label class="mb-1 block text-xs font-semibold text-slate-700">
              จำนวนรับเข้า ({{ product.unit }}) <span class="text-rose-500">*</span>
            </label>
            <input
              v-model.number="quantity"
              type="number"
              min="1"
              required
              class="w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm font-semibold tabular-nums text-slate-900 focus:border-blue-600 focus:ring-1 focus:ring-blue-600 focus:outline-none"
            />
            <!-- Quick Chips -->
            <div class="mt-1.5 flex gap-1">
              <button
                v-for="preset in [10, 20, 50, 100]"
                :key="preset"
                type="button"
                @click="quantity = (quantity || 0) + preset"
                class="rounded border border-slate-200 bg-slate-50 px-1.5 py-0.5 text-[10px] font-medium text-slate-600 hover:bg-slate-100 hover:text-slate-900"
              >
                +{{ preset }}
              </button>
            </div>
          </div>

          <div>
            <label class="mb-1 block text-xs font-semibold text-slate-700">
              ราคาทุนต่อหน่วย (บาท)
            </label>
            <div class="relative">
              <span class="absolute left-3 top-2 text-xs font-medium text-slate-400">฿</span>
              <input
                v-model.number="costPrice"
                type="number"
                step="0.01"
                min="0"
                class="w-full rounded-lg border border-slate-300 bg-white py-2 pl-7 pr-3 text-sm font-semibold tabular-nums text-slate-900 focus:border-blue-600 focus:ring-1 focus:ring-blue-600 focus:outline-none"
              />
            </div>
            <p class="mt-1 text-[11px] text-slate-500">ราคาขาย: ฿{{ formatCurrency(product.unit_price) }}</p>
          </div>
        </div>

        <!-- Total Cost Banner -->
        <div class="flex items-center justify-between rounded-lg bg-slate-900 px-4 py-2.5 text-xs text-white">
          <span class="text-slate-300">มูลค่าสินค้ารับเข้าทั้งหมด:</span>
          <span class="text-sm font-bold tabular-nums text-emerald-400">
            ฿{{ formatCurrency(totalCost) }}
          </span>
        </div>

        <!-- Vendor & PO Reference -->
        <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
          <div>
            <label class="mb-1 flex items-center gap-1 text-xs font-semibold text-slate-700">
              <Truck class="h-3 w-3 text-slate-400" />
              ซัพพลายเออร์ / ผู้จัดจำหน่าย
            </label>
            <input
              v-model="supplier"
              type="text"
              placeholder="เช่น บจก. ซิสเท็มส์ ดิสทริบิวชั่น"
              class="w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-xs text-slate-900 focus:border-blue-600 focus:ring-1 focus:ring-blue-600 focus:outline-none"
            />
          </div>

          <div>
            <label class="mb-1 flex items-center gap-1 text-xs font-semibold text-slate-700">
              <FileText class="h-3 w-3 text-slate-400" />
              เลขที่ใบสั่งซื้อ (PO No.)
            </label>
            <input
              v-model="poNumber"
              type="text"
              placeholder="PO-2026-0001"
              class="w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-xs text-slate-900 focus:border-blue-600 focus:ring-1 focus:ring-blue-600 focus:outline-none"
            />
          </div>
        </div>

        <!-- Batch & Inspector -->
        <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
          <div>
            <label class="mb-1 flex items-center gap-1 text-xs font-semibold text-slate-700">
              <Hash class="h-3 w-3 text-slate-400" />
              หมายเลขล็อต (Batch / Lot No.)
            </label>
            <input
              v-model="batchNo"
              type="text"
              placeholder="LOT-202611"
              class="w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-xs text-slate-900 focus:border-blue-600 focus:ring-1 focus:ring-blue-600 focus:outline-none"
            />
          </div>

          <div>
            <label class="mb-1 flex items-center gap-1 text-xs font-semibold text-slate-700">
              <ShieldCheck class="h-3 w-3 text-slate-400" />
              ผู้ตรวจรับสินค้า (QC / Inspector)
            </label>
            <input
              v-model="inspector"
              type="text"
              placeholder="ชื่อผู้ตรวจรับ"
              class="w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-xs text-slate-900 focus:border-blue-600 focus:ring-1 focus:ring-blue-600 focus:outline-none"
            />
          </div>
        </div>

        <!-- Reason / Remark -->
        <div>
          <label class="mb-1 block text-xs font-semibold text-slate-700">
            หมายเหตุการรับเข้า
          </label>
          <input
            v-model="reason"
            type="text"
            placeholder="เช่น รับของตามรอบจัดซื้อประจำสัปดาห์, สินค้าสมบูรณ์ 100%"
            class="w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-xs text-slate-900 focus:border-blue-600 focus:ring-1 focus:ring-blue-600 focus:outline-none"
          />
        </div>

        <!-- Actions -->
        <div class="flex items-center justify-end gap-2 border-t border-slate-100 pt-4">
          <button
            type="button"
            @click="emit('close')"
            class="rounded-lg border border-slate-300 px-4 py-2 text-xs font-semibold text-slate-700 hover:bg-slate-50"
          >
            ยกเลิก
          </button>
          <button
            type="submit"
            :disabled="loading"
            class="flex items-center gap-2 rounded-lg bg-blue-600 px-5 py-2 text-xs font-semibold text-white shadow-xs hover:bg-blue-700 disabled:opacity-50"
          >
            <template v-if="loading">
              <span class="inline-block h-3.5 w-3.5 animate-spin rounded-full border-2 border-white border-t-transparent"></span>
              กำลังบันทึก...
            </template>
            <template v-else>
              <PackagePlus class="h-4 w-4" />
              ยืนยันรับสินค้าเข้าคลัง
            </template>
          </button>
        </div>
      </form>
    </div>
  </div>
</template>
