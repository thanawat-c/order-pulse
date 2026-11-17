<script setup lang="ts">
import { ref } from 'vue'
import type { Order } from '../types/order'
import { buildLineOrderSummary } from '../utils/export'
import { CheckCircle2, Printer, X, Ban, Copy } from 'lucide-vue-next'

const props = withDefaults(
  defineProps<{
    order: Order | null
    canCancel?: boolean
    canConfirmPayment?: boolean
  }>(),
  {
    canCancel: true,
    canConfirmPayment: true,
  }
)

const emit = defineEmits<{
  (e: 'close'): void
  (e: 'cancel-order', orderId: number): void
  (e: 'confirm-payment', orderId: number): void
}>()

const copiedLine = ref(false)

async function copyOrderForLine() {
  if (!props.order) return
  await navigator.clipboard.writeText(buildLineOrderSummary(props.order))
  copiedLine.value = true
  setTimeout(() => {
    copiedLine.value = false
  }, 2000)
}

function formatCurrency(val: number): string {
  return new Intl.NumberFormat('th-TH', {
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  }).format(val)
}

function formatDate(iso: string): string {
  if (!iso) return '-'
  return new Date(iso).toLocaleString('th-TH', {
    dateStyle: 'medium',
    timeStyle: 'short',
  })
}

function printInvoice() {
  window.print()
}
</script>

<template>
  <div
    v-if="order"
    class="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/40 p-3 sm:p-4 backdrop-blur-xs"
    @click.self="emit('close')"
  >
    <div
      id="printable-invoice"
      class="relative flex max-h-[90vh] w-full max-w-2xl flex-col overflow-hidden rounded-2xl border border-slate-200 bg-white shadow-xl"
    >
      <!-- Top Header: Title on Left, Close (X) pinned on Top-Right -->
      <div class="flex items-start justify-between gap-4 border-b border-slate-100 px-5 py-4 sm:px-6">
        <div class="min-w-0">
          <div class="flex flex-wrap items-center gap-2">
            <h3 class="text-base font-bold text-slate-900 sm:text-lg">
              {{ order.needs_tax_invoice ? 'ใบกำกับภาษี / ใบเสร็จรับเงิน' : 'ใบยืนยันคำสั่งซื้อ' }}
            </h3>
            <span
              v-if="order.status === 'CANCELLED'"
              class="inline-flex items-center gap-1 rounded-full bg-rose-50 px-2.5 py-0.5 text-xs font-medium text-rose-600"
            >
              <Ban class="h-3 w-3" />
              ยกเลิกแล้ว
            </span>
            <span
              v-else
              class="inline-flex items-center gap-1 rounded-full bg-emerald-50 px-2.5 py-0.5 text-xs font-medium text-emerald-700"
            >
              <CheckCircle2 class="h-3 w-3" />
              ยืนยันแล้ว
            </span>

            <span
              v-if="order.status !== 'CANCELLED' && order.payment_status === 'PAID'"
              class="rounded-full bg-emerald-100 px-2.5 py-0.5 text-xs font-semibold text-emerald-800"
            >
              ชำระเงินแล้ว
            </span>
            <span
              v-else-if="order.status !== 'CANCELLED' && order.payment_status === 'SLIP_UPLOADED'"
              class="rounded-full bg-blue-50 px-2.5 py-0.5 text-xs font-semibold text-blue-700"
            >
              แจ้งโอนแล้ว (รอตรวจสลิป)
            </span>
            <span
              v-else-if="order.status !== 'CANCELLED' && order.payment_status === 'CREDIT'"
              class="rounded-full bg-slate-100 px-2.5 py-0.5 text-xs font-medium text-slate-700"
            >
              เครดิต 30 วัน
            </span>
            <span
              v-else-if="order.status !== 'CANCELLED'"
              class="rounded-full bg-amber-50 px-2.5 py-0.5 text-xs font-medium text-amber-800"
            >
              รอชำระเงิน
            </span>
          </div>
          <p class="mt-0.5 tabular-nums text-xs text-slate-500">
            {{ order.order_number }} • {{ formatDate(order.created_at) }}
          </p>
        </div>

        <button
          @click="emit('close')"
          class="no-print -mr-1 -mt-1 flex h-8 w-8 shrink-0 items-center justify-center rounded-lg text-slate-400 transition hover:bg-slate-100 hover:text-slate-700"
          title="ปิดหน้าต่าง"
        >
          <X class="h-5 w-5" />
        </button>
      </div>

      <!-- Scrollable Body -->
      <div class="flex-1 overflow-y-auto px-5 py-5 sm:px-6">
        <!-- Customer Info -->
        <div class="mb-5 grid grid-cols-1 gap-4 rounded-xl bg-slate-50 p-4 text-xs sm:grid-cols-2">
          <div class="space-y-1">
            <div class="text-slate-400">ลูกค้า</div>
            <div class="text-sm font-semibold text-slate-900">{{ order.customer_name }}</div>
            <div class="text-slate-600">{{ order.customer_company || '-' }}</div>
            <div class="text-slate-600">โทร: {{ order.customer_phone || '-' }}</div>
            <div v-if="order.tax_id" class="font-mono text-slate-700">เลขผู้เสียภาษี: {{ order.tax_id }}</div>
          </div>
          <div class="space-y-1">
            <div class="text-slate-400">ที่อยู่จัดส่ง</div>
            <div class="leading-relaxed text-slate-700">{{ order.shipping_address || '-' }}</div>
            <div v-if="order.notes" class="pt-1 text-amber-700">หมายเหตุ: {{ order.notes }}</div>
          </div>
        </div>

        <!-- Items List -->
        <div class="mb-5 divide-y divide-slate-100 rounded-xl border border-slate-200">
          <div
            v-for="(item, idx) in order.items"
            :key="item.id"
            class="flex items-center justify-between gap-3 px-4 py-3 text-xs sm:text-sm"
          >
            <div class="min-w-0 flex-1">
              <div class="flex items-center gap-2">
                <span class="text-xs text-slate-400">{{ idx + 1 }}.</span>
                <span class="rounded bg-slate-100 px-1.5 py-0.5 text-xs font-medium text-slate-600">{{ item.sku }}</span>
                <span class="truncate font-medium text-slate-900">{{ item.product_name }}</span>
              </div>
              <div class="mt-0.5 pl-5 text-xs text-slate-500">
                {{ item.quantity }} {{ item.unit }} × ฿{{ formatCurrency(item.unit_price) }}
              </div>
            </div>
            <div class="shrink-0 tabular-nums font-semibold text-slate-900">
              ฿{{ formatCurrency(item.line_total) }}
            </div>
          </div>
        </div>

        <!-- Totals -->
        <div class="ml-auto max-w-xs space-y-1.5 text-xs sm:text-sm">
          <div class="flex justify-between text-slate-500">
            <span>ยอดก่อนภาษี</span>
            <span class="tabular-nums text-slate-800">฿{{ formatCurrency(order.sub_total) }}</span>
          </div>
          <div class="flex justify-between text-slate-500">
            <span>VAT 7%</span>
            <span class="tabular-nums text-slate-800">฿{{ formatCurrency(order.vat_amount) }}</span>
          </div>
          <div class="flex justify-between border-t border-slate-200 pt-2 text-base font-bold text-slate-900">
            <span>ยอดสุทธิ</span>
            <span class="tabular-nums text-slate-900">฿{{ formatCurrency(order.grand_total) }}</span>
          </div>
        </div>
      </div>

      <!-- Bottom Action Footer -->
      <div class="no-print flex flex-col gap-2.5 border-t border-slate-100 bg-slate-50/70 px-4 py-3 sm:flex-row sm:items-center sm:justify-between sm:px-6">
        <div class="flex flex-wrap items-center gap-2">
          <button
            v-if="order.status !== 'CANCELLED' && order.payment_status !== 'PAID'"
            @click="emit('confirm-payment', order.id)"
            :disabled="!canConfirmPayment"
            :title="!canConfirmPayment ? 'ไม่มีสิทธิ์ยืนยันรับชำระเงิน' : 'ยืนยันรับชำระเงินแล้ว'"
            :class="[
              'inline-flex w-full sm:w-auto items-center justify-center gap-1.5 rounded-lg px-3 py-2 text-xs font-semibold transition',
              canConfirmPayment
                ? 'bg-emerald-600 text-white hover:bg-emerald-700'
                : 'cursor-not-allowed bg-slate-200 text-slate-400 opacity-60'
            ]"
          >
            <CheckCircle2 class="h-3.5 w-3.5" />
            ยืนยันรับชำระเงินแล้ว
          </button>

          <button
            v-if="order.status !== 'CANCELLED'"
            @click="emit('cancel-order', order.id)"
            :disabled="!canCancel"
            :title="!canCancel ? 'บทบาทของคุณไม่มีสิทธิ์ยกเลิกบิล (เฉพาะผู้จัดการ/Superadmin)' : 'ยกเลิกบิล & คืนสต็อก'"
            :class="[
              'inline-flex w-full sm:w-auto items-center justify-center gap-1.5 rounded-lg border px-3 py-2 text-xs font-semibold transition',
              canCancel
                ? 'border-rose-200 bg-rose-50 text-rose-700 hover:bg-rose-100'
                : 'cursor-not-allowed border-slate-200 bg-slate-100 text-slate-400 opacity-60'
            ]"
          >
            <Ban class="h-3.5 w-3.5" />
            ยกเลิกบิล & คืนสต็อก
          </button>
        </div>

        <div class="flex items-center justify-end gap-2">
          <button
            @click="copyOrderForLine"
            class="inline-flex flex-1 sm:flex-none items-center justify-center gap-1.5 rounded-lg border border-slate-200 bg-white px-3 py-2 text-xs font-semibold text-slate-700 hover:bg-slate-50"
          >
            <Copy class="h-3.5 w-3.5" />
            {{ copiedLine ? 'คัดลอกแล้ว' : 'คัดลอกส่ง LINE' }}
          </button>
          <button
            @click="printInvoice"
            class="inline-flex flex-1 sm:flex-none items-center justify-center gap-1.5 rounded-lg bg-slate-900 px-3.5 py-2 text-xs font-semibold text-white hover:bg-slate-800"
          >
            <Printer class="h-3.5 w-3.5" />
            พิมพ์เอกสาร
          </button>
        </div>
      </div>
    </div>
  </div>
</template>
