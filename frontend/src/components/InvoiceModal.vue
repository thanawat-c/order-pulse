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
    class="fixed inset-0 z-50 flex items-center justify-center bg-slate-950/80 p-4 backdrop-blur-sm"
    @click.self="emit('close')"
  >
    <div class="relative max-h-[90vh] w-full max-w-3xl overflow-y-auto rounded-2xl border border-slate-800 bg-slate-900 p-6 shadow-2xl">
      <!-- Header Actions -->
      <div class="mb-6 flex items-center justify-between border-b border-slate-800 pb-4">
        <div class="flex items-center gap-3">
          <div class="flex h-10 w-10 items-center justify-center rounded-xl bg-emerald-500/15 text-emerald-400">
            <FileText class="h-5 w-5" />
          </div>
          <div>
            <div class="flex items-center gap-2">
              <h3 class="text-lg font-bold text-white">
                {{ order.needs_tax_invoice ? 'ใบกำกับภาษี / ใบเสร็จรับเงิน (Tax Invoice)' : 'ใบยืนยันคำสั่งซื้อ / ใบส่งของ (Delivery Order)' }}
              </h3>
              <span
                v-if="order.status === 'CANCELLED'"
                class="inline-flex items-center gap-1 rounded-full bg-rose-500/15 px-2.5 py-0.5 text-xs font-medium text-rose-400"
              >
                <Ban class="h-3.5 w-3.5" />
                ยกเลิกบิล & คืนสต็อกแล้ว
              </span>
              <span
                v-else
                class="inline-flex items-center gap-1 rounded-full bg-emerald-500/15 px-2.5 py-0.5 text-xs font-medium text-emerald-400"
              >
                <CheckCircle2 class="h-3.5 w-3.5" />
                ตัดสต็อกแล้ว
              </span>
            </div>
            <p class="text-xs text-slate-400">
              เลขที่เอกสาร: <span class="font-mono text-slate-200">{{ order.order_number }}</span> • วันที่: {{ formatDate(order.created_at) }}
            </p>
          </div>
        </div>

        <div class="flex items-center gap-2">
          <button
            v-if="order.status !== 'CANCELLED'"
            @click="emit('cancel-order', order.id)"
            class="inline-flex items-center gap-1.5 rounded-lg border border-rose-500/40 bg-rose-500/10 px-3 py-1.5 text-xs font-medium text-rose-300 hover:bg-rose-500/20"
          >
            <Ban class="h-3.5 w-3.5" />
            ยกเลิกบิล & คืนสต็อก
          </button>
          <button
            @click="copyOrderForLine"
            class="inline-flex items-center gap-1.5 rounded-lg border border-emerald-500/40 bg-emerald-500/15 px-3 py-1.5 text-xs font-semibold text-emerald-300 hover:bg-emerald-500/25"
          >
            <Copy class="h-4 w-4" />
            {{ copiedLine ? 'คัดลอกข้อความ LINE แล้ว!' : 'คัดลอกบิลส่ง LINE' }}
          </button>
          <button
            @click="printInvoice"
            class="inline-flex items-center gap-1.5 rounded-lg border border-slate-700 bg-slate-800 px-3 py-1.5 text-xs font-medium text-slate-200 hover:bg-slate-700"
          >
            <Printer class="h-4 w-4" />
            พิมพ์เอกสาร
          </button>
          <button
            @click="emit('close')"
            class="rounded-lg p-1.5 text-slate-400 hover:bg-slate-800 hover:text-white"
          >
            <X class="h-5 w-5" />
          </button>
        </div>
      </div>

      <!-- Customer & Order Metadata -->
      <div class="mb-6 grid grid-cols-1 gap-4 rounded-xl border border-slate-800/90 bg-slate-950/60 p-4 md:grid-cols-2">
        <div class="space-y-1.5 text-sm">
          <div class="text-xs font-semibold uppercase tracking-wider text-slate-400">ข้อมูลลูกค้า / ผู้ซื้อ</div>
          <div class="font-semibold text-white">{{ order.customer_name }}</div>
          <div class="flex items-center gap-1.5 text-slate-300">
            <Building2 class="h-3.5 w-3.5 text-slate-400" />
            <span>{{ order.customer_company || '-' }}</span>
          </div>
          <div class="flex items-center gap-1.5 text-slate-300">
            <Phone class="h-3.5 w-3.5 text-slate-400" />
            <span>{{ order.customer_phone || '-' }}</span>
          </div>
          <div v-if="order.tax_id" class="flex items-center gap-1.5 text-emerald-300">
            <Hash class="h-3.5 w-3.5" />
            <span class="font-mono text-xs">เลขผู้เสียภาษี: {{ order.tax_id }}</span>
          </div>
        </div>

        <div class="space-y-1.5 text-sm">
          <div class="text-xs font-semibold uppercase tracking-wider text-slate-400">สถานที่จัดส่ง & ระบบประมวลผล</div>
          <div class="flex items-start gap-1.5 text-slate-300">
            <MapPin class="mt-0.5 h-3.5 w-3.5 shrink-0 text-slate-400" />
            <span>{{ order.shipping_address || 'จัดส่งตามที่อยู่ในระบบ' }}</span>
          </div>
          <div class="pt-1 text-xs text-slate-400">
            Idempotency Key: <span class="font-mono text-slate-300">{{ order.idempotency_key }}</span>
          </div>
          <div class="text-xs text-slate-400">
            AI Engine: <span class="text-indigo-300">{{ order.extraction_engine }} ({{ order.extraction_latency_ms }} ms)</span>
          </div>
        </div>
      </div>

      <!-- Line Items Table -->
      <div class="mb-6 overflow-hidden rounded-xl border border-slate-800">
        <table class="w-full text-left text-sm">
          <thead class="bg-slate-800/70 text-xs uppercase text-slate-400">
            <tr>
              <th class="px-4 py-3">#</th>
              <th class="px-4 py-3">รหัสสินค้า (SKU)</th>
              <th class="px-4 py-3">รายการสินค้า</th>
              <th class="px-4 py-3 text-right">จำนวน</th>
              <th class="px-4 py-3 text-right">ราคา/หน่วย</th>
              <th class="px-4 py-3 text-right">รวมเป็นเงิน</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-slate-800/80 bg-slate-950/40">
            <tr v-for="(item, idx) in order.items" :key="item.id">
              <td class="px-4 py-3 text-slate-400">{{ idx + 1 }}</td>
              <td class="px-4 py-3 font-mono text-xs font-semibold text-indigo-300">{{ item.sku }}</td>
              <td class="px-4 py-3">
                <div class="font-medium text-white">{{ item.product_name }}</div>
                <div v-if="item.original_raw_text" class="text-xs text-slate-400">
                  จากข้อความแชท: "{{ item.original_raw_text }}"
                </div>
              </td>
              <td class="px-4 py-3 text-right font-mono text-slate-200">
                {{ item.quantity }} {{ item.unit }}
              </td>
              <td class="px-4 py-3 text-right font-mono text-slate-300">
                ฿{{ formatCurrency(item.unit_price) }}
              </td>
              <td class="px-4 py-3 text-right font-mono font-semibold text-white">
                ฿{{ formatCurrency(item.line_total) }}
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <!-- Totals & Raw Chat Proof -->
      <div class="grid grid-cols-1 gap-4 md:grid-cols-12">
        <div class="rounded-xl border border-slate-800 bg-slate-950/60 p-4 md:col-span-7">
          <div class="mb-1 text-xs font-semibold text-slate-400">ข้อความแชทต้นฉบับจากลูกค้า ({{ order.source_channel }}):</div>
          <p class="whitespace-pre-line text-xs italic text-slate-300">"{{ order.raw_chat_text }}"</p>
          <div v-if="order.notes" class="mt-2 border-t border-slate-800/80 pt-2 text-xs text-amber-300">
            หมายเหตุ: {{ order.notes }}
          </div>
        </div>

        <div class="space-y-2 rounded-xl border border-slate-800 bg-slate-950/80 p-4 md:col-span-5">
          <div class="flex justify-between text-sm text-slate-300">
            <span>รวมมูลค่าสินค้า (Subtotal)</span>
            <span class="font-mono">฿{{ formatCurrency(order.sub_total) }}</span>
          </div>
          <div class="flex justify-between text-sm text-slate-300">
            <span>ภาษีมูลค่าเพิ่ม (VAT 7%)</span>
            <span class="font-mono">฿{{ formatCurrency(order.vat_amount) }}</span>
          </div>
          <div class="flex justify-between border-t border-slate-800 pt-2 text-base font-bold text-emerald-400">
            <span>ยอดสุทธิ (Grand Total)</span>
            <span class="font-mono">฿{{ formatCurrency(order.grand_total) }}</span>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

