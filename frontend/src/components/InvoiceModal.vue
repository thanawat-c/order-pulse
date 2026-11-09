<script setup lang="ts">
import { ref } from 'vue'
import type { Order } from '../types/order'
import { buildLineOrderSummary } from '../utils/export'
import { CheckCircle2, FileText, Printer, X, Building2, Phone, MapPin, Hash, Ban, Copy } from 'lucide-vue-next'

const props = defineProps<{
  order: Order | null
}>()

const emit = defineEmits<{
  (e: 'close'): void
  (e: 'cancel-order', orderId: number): void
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
    class="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/50 p-4 backdrop-blur-xs"
    @click.self="emit('close')"
  >
    <div class="relative max-h-[90vh] w-full max-w-3xl overflow-y-auto rounded-2xl border border-slate-200 bg-white p-7 shadow-2xl">
      <!-- Header Actions -->
      <div class="mb-6 flex flex-wrap items-center justify-between gap-4 border-b border-slate-200 pb-5">
        <div class="flex items-center gap-3.5">
          <div class="flex h-11 w-11 items-center justify-center rounded-xl bg-indigo-50 text-indigo-600">
            <FileText class="h-5 w-5" />
          </div>
          <div>
            <div class="flex flex-wrap items-center gap-2.5">
              <h3 class="text-lg font-bold text-slate-900">
                {{ order.needs_tax_invoice ? 'ใบกำกับภาษี / ใบเสร็จรับเงิน (Tax Invoice)' : 'ใบยืนยันคำสั่งซื้อ / ใบส่งของ (Delivery Order)' }}
              </h3>
              <span
                v-if="order.status === 'CANCELLED'"
                class="inline-flex items-center gap-1 rounded-full bg-rose-50 px-2.5 py-0.5 text-xs font-semibold text-rose-600 ring-1 ring-rose-200"
              >
                <Ban class="h-3.5 w-3.5" />
                ยกเลิกบิล & คืนสต็อกแล้ว
              </span>
              <span
                v-else
                class="inline-flex items-center gap-1 rounded-full bg-emerald-50 px-2.5 py-0.5 text-xs font-semibold text-emerald-700 ring-1 ring-emerald-200"
              >
                <CheckCircle2 class="h-3.5 w-3.5" />
                ตัดสต็อกแล้ว
              </span>
            </div>
            <p class="mt-0.5 text-xs text-slate-500">
              เลขที่เอกสาร: <span class="font-mono font-semibold text-slate-800">{{ order.order_number }}</span> • วันที่: {{ formatDate(order.created_at) }}
            </p>
          </div>
        </div>

        <div class="flex flex-wrap items-center gap-2">
          <button
            v-if="order.status !== 'CANCELLED'"
            @click="emit('cancel-order', order.id)"
            class="inline-flex items-center gap-1.5 rounded-lg border border-rose-200 bg-rose-50 px-3 py-2 text-xs font-semibold text-rose-700 hover:bg-rose-100"
          >
            <Ban class="h-3.5 w-3.5" />
            ยกเลิกบิล & คืนสต็อก
          </button>
          <button
            @click="copyOrderForLine"
            class="inline-flex items-center gap-1.5 rounded-lg border border-emerald-200 bg-emerald-50 px-3 py-2 text-xs font-semibold text-emerald-700 hover:bg-emerald-100"
          >
            <Copy class="h-4 w-4" />
            {{ copiedLine ? 'คัดลอกข้อความแล้ว!' : 'คัดลอกบิลส่ง LINE' }}
          </button>
          <button
            @click="printInvoice"
            class="inline-flex items-center gap-1.5 rounded-lg border border-slate-200 bg-white px-3 py-2 text-xs font-semibold text-slate-700 shadow-2xs hover:bg-slate-50"
          >
            <Printer class="h-4 w-4" />
            พิมพ์เอกสาร
          </button>
          <button
            @click="emit('close')"
            class="rounded-lg p-2 text-slate-400 hover:bg-slate-100 hover:text-slate-700"
          >
            <X class="h-5 w-5" />
          </button>
        </div>
      </div>

      <!-- Customer & Order Metadata -->
      <div class="mb-6 grid grid-cols-1 gap-6 rounded-xl border border-slate-200 bg-slate-50/70 p-5 md:grid-cols-2">
        <div class="space-y-1.5 text-sm">
          <div class="text-xs font-bold uppercase tracking-wider text-slate-400">ข้อมูลลูกค้า / ผู้ซื้อ</div>
          <div class="text-base font-bold text-slate-900">{{ order.customer_name }}</div>
          <div class="flex items-center gap-2 text-slate-600">
            <Building2 class="h-4 w-4 text-slate-400" />
            <span>{{ order.customer_company || '-' }}</span>
          </div>
          <div class="flex items-center gap-2 text-slate-600">
            <Phone class="h-4 w-4 text-slate-400" />
            <span>{{ order.customer_phone || '-' }}</span>
          </div>
          <div v-if="order.tax_id" class="flex items-center gap-2 pt-1 font-medium text-indigo-700">
            <Hash class="h-4 w-4" />
            <span class="font-mono text-xs">เลขประจำตัวผู้เสียภาษี: {{ order.tax_id }}</span>
          </div>
        </div>

        <div class="space-y-1.5 text-sm">
          <div class="text-xs font-bold uppercase tracking-wider text-slate-400">สถานที่จัดส่ง & ข้อมูลอ้างอิง</div>
          <div class="flex items-start gap-2 text-slate-700">
            <MapPin class="mt-0.5 h-4 w-4 shrink-0 text-slate-400" />
            <span>{{ order.shipping_address || 'จัดส่งตามที่อยู่ในระบบ' }}</span>
          </div>
          <div class="pt-2 text-xs text-slate-500">
            Idempotency Key: <span class="font-mono text-slate-700">{{ order.idempotency_key }}</span>
          </div>
          <div class="text-xs text-slate-500">
            ประมวลผลด้วย: <span class="font-medium text-indigo-600">{{ order.extraction_engine }} ({{ order.extraction_latency_ms }} ms)</span>
          </div>
        </div>
      </div>

      <!-- Line Items Table -->
      <div class="mb-6 overflow-hidden rounded-xl border border-slate-200">
        <table class="w-full text-left text-sm">
          <thead class="border-b border-slate-200 bg-slate-50 text-xs font-semibold uppercase text-slate-500">
            <tr>
              <th class="px-4 py-3">#</th>
              <th class="px-4 py-3">รหัส SKU</th>
              <th class="px-4 py-3">รายการสินค้า</th>
              <th class="px-4 py-3 text-right">จำนวน</th>
              <th class="px-4 py-3 text-right">ราคา/หน่วย</th>
              <th class="px-4 py-3 text-right">จำนวนเงิน</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-slate-200 bg-white">
            <tr v-for="(item, idx) in order.items" :key="item.id">
              <td class="px-4 py-3.5 text-slate-400">{{ idx + 1 }}</td>
              <td class="px-4 py-3.5 font-mono text-xs font-bold text-indigo-600">{{ item.sku }}</td>
              <td class="px-4 py-3.5">
                <div class="font-semibold text-slate-900">{{ item.product_name }}</div>
                <div v-if="item.original_raw_text" class="text-xs text-slate-500">
                  จากแชท: "{{ item.original_raw_text }}"
                </div>
              </td>
              <td class="px-4 py-3.5 text-right font-mono font-medium text-slate-700">
                {{ item.quantity }} {{ item.unit }}
              </td>
              <td class="px-4 py-3.5 text-right font-mono text-slate-600">
                ฿{{ formatCurrency(item.unit_price) }}
              </td>
              <td class="px-4 py-3.5 text-right font-mono font-bold text-slate-900">
                ฿{{ formatCurrency(item.line_total) }}
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <!-- Totals & Raw Chat Proof -->
      <div class="grid grid-cols-1 gap-6 md:grid-cols-12">
        <div class="rounded-xl border border-slate-200 bg-slate-50 p-4 md:col-span-7">
          <div class="mb-1.5 text-xs font-bold text-slate-500">ข้อความแชทต้นฉบับจากลูกค้า ({{ order.source_channel }}):</div>
          <p class="whitespace-pre-line text-xs leading-relaxed text-slate-600">"{{ order.raw_chat_text }}"</p>
          <div v-if="order.notes" class="mt-3 border-t border-slate-200 pt-2 text-xs font-medium text-amber-700">
            หมายเหตุ: {{ order.notes }}
          </div>
        </div>

        <div class="space-y-2.5 rounded-xl border border-slate-200 bg-slate-50/60 p-4 md:col-span-5">
          <div class="flex justify-between text-sm text-slate-600">
            <span>รวมมูลค่าสินค้า (Subtotal)</span>
            <span class="font-mono font-medium text-slate-900">฿{{ formatCurrency(order.sub_total) }}</span>
          </div>
          <div class="flex justify-between text-sm text-slate-600">
            <span>ภาษีมูลค่าเพิ่ม (VAT 7%)</span>
            <span class="font-mono font-medium text-slate-900">฿{{ formatCurrency(order.vat_amount) }}</span>
          </div>
          <div class="flex justify-between border-t border-slate-200 pt-2.5 text-base font-bold text-indigo-700">
            <span>ยอดสุทธิ (Grand Total)</span>
            <span class="font-mono">฿{{ formatCurrency(order.grand_total) }}</span>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
