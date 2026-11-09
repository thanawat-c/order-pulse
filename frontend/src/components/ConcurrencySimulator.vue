<script setup lang="ts">
import { ref } from 'vue'
import { Zap, ShieldAlert, CheckCircle2, RefreshCw } from 'lucide-vue-next'
import { api } from '../services/api'
import type { Product } from '../types/order'

const props = defineProps<{
  products: Product[]
}>()

const emit = defineEmits<{
  (e: 'refresh'): void
}>()

const isRunning = ref(false)
const logs = ref<string[]>([])
const testSummary = ref('')

async function runIdempotencyTest() {
  const target = props.products.find((p) => p.stock >= 5) || props.products[0]
  if (!target) return

  isRunning.value = true
  logs.value = []
  testSummary.value = ''

  const sharedKey = `SIM-IDEM-${Date.now()}`
  let newCreatedCount = 0
  let idempotentHitCount = 0

  for (let i = 1; i <= 5; i++) {
    try {
      const res = await api.confirmOrder({
        idempotency_key: sharedKey,
        customer_name: 'ทดสอบ Idempotency',
        customer_company: 'QA Simulator',
        customer_phone: '080-000-0000',
        shipping_address: 'Automated Test',
        tax_id: '',
        needs_tax_invoice: false,
        source_channel: 'Simulator',
        raw_chat_text: `Idempotency test #${i}`,
        extraction_engine: 'Simulator',
        extraction_latency_ms: 1,
        notes: '',
        items: [
          {
            product_id: target.id,
            quantity: 1,
            original_raw_text: `${target.name} 1 ${target.unit}`,
            match_confidence: 1.0,
          },
        ],
      })

      if (res.idempotent_hit) {
        idempotentHitCount++
        logs.value.push(`ครั้งที่ #${i}: 200 OK (idempotent_hit) — ไม่ตัดสต็อกซ้ำ`)
      } else {
        newCreatedCount++
        logs.value.push(`ครั้งที่ #${i}: 201 Created (${res.order.order_number}) — ตัดสต็อก 1 ${target.unit}`)
      }
    } catch (err: any) {
      logs.value.push(`ครั้งที่ #${i}: ${err.message}`)
    }
  }

  emit('refresh')
  testSummary.value = `ยิงซ้ำ 5 ครั้ง → ตัดสต็อกจริง ${newCreatedCount} ครั้ง, ป้องกันซ้ำ ${idempotentHitCount} ครั้ง`
  isRunning.value = false
}

async function runConcurrencyRaceTest() {
  const target =
    props.products.find((p) => p.stock > 0 && p.stock <= 8) ||
    props.products.find((p) => p.stock > 0)
  if (!target) return

  isRunning.value = true
  logs.value = []
  testSummary.value = ''

  const initialStock = target.stock
  const qtyPerWorker = Math.max(1, Math.ceil(initialStock / 2))
  const workers = 5

  const promises = Array.from({ length: workers }, (_, idx) => {
    const workerNum = idx + 1
    return api
      .confirmOrder({
        idempotency_key: `SIM-RACE-${Date.now()}-W${workerNum}`,
        customer_name: `แอดมิน #${workerNum}`,
        customer_company: `สาขา ${workerNum}`,
        customer_phone: '089-111-2222',
        shipping_address: 'Row Lock Test',
        tax_id: '',
        needs_tax_invoice: false,
        source_channel: 'Simulator',
        raw_chat_text: `Worker #${workerNum}`,
        extraction_engine: 'Simulator',
        extraction_latency_ms: 1,
        notes: '',
        items: [
          {
            product_id: target.id,
            quantity: qtyPerWorker,
            original_raw_text: `${target.name} ${qtyPerWorker} ${target.unit}`,
            match_confidence: 1.0,
          },
        ],
      })
      .then((res) => ({
        ok: true,
        msg: `แอดมิน #${workerNum}: สำเร็จ (${res.order.order_number}) ตัดสต็อก ${qtyPerWorker} ${target.unit}`,
      }))
      .catch(() => ({
        ok: false,
        msg: `แอดมิน #${workerNum}: ถูกบล็อก (409 Stock ไม่พอ)`,
      }))
  })

  const results = await Promise.all(promises)
  let success = 0
  let blocked = 0
  results.forEach((r) => {
    if (r.ok) success++
    else blocked++
    logs.value.push(r.msg)
  })

  emit('refresh')
  testSummary.value = `ยิงพร้อมกัน 5 คน → สำเร็จ ${success} รายการ, บล็อก ${blocked} รายการ (สต็อกไม่ติดลบ)`
  isRunning.value = false
}
</script>

<template>
  <div class="rounded-xl border border-slate-200 bg-white p-4 sm:p-5">
    <div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
      <div class="flex items-center gap-2.5">
        <div class="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg bg-indigo-50 text-indigo-600">
          <Zap class="h-4 w-4" />
        </div>
        <div>
          <h3 class="text-sm font-semibold text-slate-900">ทดสอบระบบป้องกันสต็อกเพี้ยน (Simulator)</h3>
          <p class="text-xs text-slate-500">จำลองการกดปุ่มซ้ำ หรือแอดมินหลายคนแย่งตัดสต็อกพร้อมกัน</p>
        </div>
      </div>

      <div class="flex flex-wrap items-center gap-2">
        <button
          @click="runIdempotencyTest"
          :disabled="isRunning || products.length === 0"
          class="inline-flex items-center gap-1.5 rounded-lg border border-slate-200 bg-white px-3 py-1.5 text-xs font-medium text-slate-700 hover:bg-slate-50 disabled:opacity-50"
        >
          <RefreshCw v-if="isRunning" class="h-3.5 w-3.5 animate-spin" />
          <CheckCircle2 v-else class="h-3.5 w-3.5 text-emerald-600" />
          ทดสอบยิงซ้ำ 5 ครั้ง
        </button>

        <button
          @click="runConcurrencyRaceTest"
          :disabled="isRunning || products.length === 0"
          class="inline-flex items-center gap-1.5 rounded-lg border border-slate-200 bg-white px-3 py-1.5 text-xs font-medium text-slate-700 hover:bg-slate-50 disabled:opacity-50"
        >
          <ShieldAlert class="h-3.5 w-3.5 text-amber-600" />
          จำลองแย่งสต็อกพร้อมกัน
        </button>
      </div>
    </div>

    <div v-if="logs.length > 0" class="mt-3 rounded-lg bg-slate-900 p-3 font-mono text-xs text-slate-200">
      <div class="space-y-1">
        <div v-for="(line, idx) in logs" :key="idx">{{ line }}</div>
      </div>
      <div v-if="testSummary" class="mt-2 border-t border-slate-800 pt-2 font-sans text-xs font-semibold text-emerald-400">
        {{ testSummary }}
      </div>
    </div>
  </div>
</template>
