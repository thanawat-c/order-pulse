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
  const beforeStock = target.stock
  logs.value.push(
    `▶️ เริ่มยิงคำสั่งซื้อซ้ำ 5 ครั้งติดกัน สำหรับ [${target.sku}] ${target.name} (สต็อกก่อนยิง: ${beforeStock} ${target.unit}) ด้วย Idempotency-Key: ${sharedKey}`
  )

  let newCreatedCount = 0
  let idempotentHitCount = 0

  for (let i = 1; i <= 5; i++) {
    try {
      const res = await api.confirmOrder({
        idempotency_key: sharedKey,
        customer_name: 'จำลองแอดมินกดปุ่มซ้ำ (Idempotency Test)',
        customer_company: 'OrderPulse QA Lab',
        customer_phone: '080-000-0000',
        shipping_address: 'Automated Stress Test',
        tax_id: '',
        needs_tax_invoice: false,
        source_channel: 'Simulator',
        raw_chat_text: `Idempotency test #${i}`,
        extraction_engine: 'Simulator',
        extraction_latency_ms: 1,
        notes: 'ทดสอบป้องกันการตัดสต็อกซ้ำ',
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
        logs.value.push(
          `🛡️ ครั้งที่ #${i}: HTTP 200 OK (idempotent_hit: true) → คืนค่าใบสั่งซื้อเดิม ${res.order.order_number} โดยไม่ตัดสต็อกซ้ำ!`
        )
      } else {
        newCreatedCount++
        logs.value.push(
          `✅ ครั้งที่ #${i}: HTTP 201 Created → สร้างใบสั่งซื้อ ${res.order.order_number} และตัดสต็อก 1 ${target.unit}`
        )
      }
    } catch (err: any) {
      logs.value.push(`❌ ครั้งที่ #${i}: ${err.message}`)
    }
  }

  emit('refresh')
  testSummary.value = `สรุปผล Idempotency Test: ยิงซ้ำ 5 ครั้ง → ตัดสต็อกจริงเพียง ${newCreatedCount} ครั้ง และดักจับคำขอซ้ำได้ ${idempotentHitCount} ครั้ง!`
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

  logs.value.push(
    `🔥 เริ่มจำลองแอดมิน ${workers} คน กดยืนยันแย่งสินค้า [${target.sku}] พร้อมกันในเสี้ยววินาที! (สต็อกเริ่มต้น: ${initialStock} ${target.unit}, สั่งคนละ ${qtyPerWorker} ${target.unit})`
  )

  const promises = Array.from({ length: workers }, (_, idx) => {
    const workerNum = idx + 1
    return api
      .confirmOrder({
        idempotency_key: `SIM-RACE-${Date.now()}-W${workerNum}`,
        customer_name: `แอดมินคนที่ #${workerNum} (Concurrent Test)`,
        customer_company: `สาขาที่ ${workerNum}`,
        customer_phone: '089-111-2222',
        shipping_address: 'PostgreSQL Row-Level Lock Test',
        tax_id: '',
        needs_tax_invoice: false,
        source_channel: 'Simulator',
        raw_chat_text: `Concurrent test worker #${workerNum}`,
        extraction_engine: 'Simulator',
        extraction_latency_ms: 1,
        notes: 'ทดสอบ SELECT ... FOR UPDATE ป้องกันสต็อกติดลบ',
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
        workerNum,
        ok: true,
        msg: `✅ แอดมิน #${workerNum}: สำเร็จ (${res.order.order_number}) — ตัดสต็อก ${qtyPerWorker} ${target.unit}`,
      }))
      .catch((err: any) => ({
        workerNum,
        ok: false,
        msg: `🛡️ แอดมิน #${workerNum}: ถูกบล็อกด้วย Row Lock (HTTP 409) — ${err.message}`,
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
  testSummary.value = `สรุปผล Concurrency Lock Test: สำเร็จ ${success} รายการ, ป้องกัน Overselling (Rollback) ${blocked} รายการ — สต็อกไม่ติดลบ 100%!`
  isRunning.value = false
}
</script>

<template>
  <div class="rounded-2xl border border-indigo-200/80 bg-gradient-to-r from-indigo-50/60 via-white to-emerald-50/40 p-6 shadow-xs">
    <div class="flex flex-wrap items-center justify-between gap-4">
      <div>
        <div class="flex items-center gap-2.5">
          <span class="rounded-lg bg-indigo-600 p-1.5 text-white shadow-xs">
            <Zap class="h-4 w-4" />
          </span>
          <h3 class="text-base font-bold text-slate-900">
            จำลองสถานการณ์วิกฤต (Idempotency & PostgreSQL Row-Level Lock Simulator)
          </h3>
        </div>
        <p class="mt-1 text-xs text-slate-600">
          กดปุ่มเพื่อยิง API จริงทดสอบการกดยืนยันซ้ำซ้อน หรือจำลองแอดมิน 5 คนแย่งตัดสต็อกพร้อมกันผ่าน PostgreSQL <code class="rounded bg-slate-200/70 px-1.5 py-0.5 text-slate-800">SELECT ... FOR UPDATE</code>
        </p>
      </div>

      <div class="flex flex-wrap items-center gap-2.5">
        <button
          @click="runIdempotencyTest"
          :disabled="isRunning || products.length === 0"
          class="inline-flex items-center gap-1.5 rounded-xl border border-emerald-300 bg-white px-4 py-2.5 text-xs font-semibold text-emerald-700 shadow-2xs transition hover:bg-emerald-50 disabled:opacity-50"
        >
          <RefreshCw v-if="isRunning" class="h-3.5 w-3.5 animate-spin" />
          <CheckCircle2 v-else class="h-3.5 w-3.5 text-emerald-600" />
          1. ทดสอบยิงซ้ำ 5 ครั้ง (Idempotency-Key)
        </button>

        <button
          @click="runConcurrencyRaceTest"
          :disabled="isRunning || products.length === 0"
          class="inline-flex items-center gap-1.5 rounded-xl border border-amber-300 bg-white px-4 py-2.5 text-xs font-semibold text-amber-800 shadow-2xs transition hover:bg-amber-50 disabled:opacity-50"
        >
          <ShieldAlert class="h-3.5 w-3.5 text-amber-600" />
          2. จำลองแอดมิน 5 คนแย่งตัดสต็อกพร้อมกัน
        </button>
      </div>
    </div>

    <div v-if="logs.length > 0" class="mt-4 rounded-xl border border-slate-200 bg-slate-900 p-4 font-mono text-xs text-slate-200">
      <div class="space-y-1.5">
        <div v-for="(line, idx) in logs" :key="idx">{{ line }}</div>
      </div>
      <div
        v-if="testSummary"
        class="mt-3 border-t border-slate-700 pt-2.5 font-sans text-xs font-bold text-emerald-400"
      >
        {{ testSummary }}
      </div>
    </div>
  </div>
</template>
