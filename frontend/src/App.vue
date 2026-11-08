<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import {
  Sparkles,
  Package,
  FileCheck2,
  AlertTriangle,
  CheckCircle2,
  ArrowRightLeft,
  Plus,
  Trash2,
  RefreshCw,
  Clock,
  TrendingUp,
  ShieldCheck,
  Search,
  MessageSquareText,
  Layers,
  Receipt,
  PlusCircle,
  RotateCcw,
  Ban,
  Copy,
  Download,
} from 'lucide-vue-next'
import { api } from './services/api'
import { CHAT_PRESETS } from './data/presets'
import {
  buildLineDraftSummary,
  exportOrdersToCsv,
  exportProductsToCsv,
} from './utils/export'
import type {
  DashboardStats,
  Order,
  ParseOrderResult,
  ParsedOrderItem,
  Product,
} from './types/order'
import InvoiceModal from './components/InvoiceModal.vue'
import ConcurrencySimulator from './components/ConcurrencySimulator.vue'

const activeTab = ref<'workbench' | 'inventory' | 'orders'>('workbench')

// Data state
const stats = ref<DashboardStats | null>(null)
const products = ref<Product[]>([])
const orders = ref<Order[]>([])
const loadingInit = ref(false)

// Inventory filter state
const searchQuery = ref('')
const selectedCategory = ref('ALL')
const restockingId = ref<number | null>(null)

// Chat Workbench state
const rawChatInput = ref(CHAT_PRESETS[0].text)
const sourceChannel = ref('LINE OA')
const isParsing = ref(false)
const isConfirming = ref(false)
const parseError = ref('')
const confirmError = ref('')
const successBanner = ref('')

// Editable Draft Order
const draftOrder = ref<ParseOrderResult | null>(null)
const currentIdempotencyKey = ref('')
const selectedInvoiceOrder = ref<Order | null>(null)
const copiedDraftLine = ref(false)

async function handleCopyDraftForLine() {
  if (!draftOrder.value) return
  await navigator.clipboard.writeText(buildLineDraftSummary(draftOrder.value))
  copiedDraftLine.value = true
  setTimeout(() => {
    copiedDraftLine.value = false
  }, 2000)
}

// New manual item selector
const manualProductId = ref<number>(0)
const manualQty = ref<number>(1)

const categories = computed(() => {
  const set = new Set<string>(['ALL'])
  products.value.forEach((p) => set.add(p.category))
  return Array.from(set)
})

const filteredProducts = computed(() => {
  return products.value.filter((p) => {
    const matchCat = selectedCategory.value === 'ALL' || p.category === selectedCategory.value
    const q = searchQuery.value.trim().toLowerCase()
    if (!q) return matchCat
    return (
      matchCat &&
      (p.sku.toLowerCase().includes(q) ||
        p.name.toLowerCase().includes(q) ||
        p.aliases.toLowerCase().includes(q))
    )
  })
})

function generateIdempotencyKey(): string {
  return `ORD-${Date.now()}-${Math.random().toString(36).substring(2, 7).toUpperCase()}`
}

function formatCurrency(val: number): string {
  return new Intl.NumberFormat('th-TH', {
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  }).format(val || 0)
}

function formatDate(iso: string): string {
  if (!iso) return '-'
  return new Date(iso).toLocaleString('th-TH', {
    dateStyle: 'short',
    timeStyle: 'short',
  })
}

async function loadAllData() {
  loadingInit.value = true
  try {
    const [statsData, productsData, ordersData] = await Promise.all([
      api.getStats(),
      api.getProducts(),
      api.getOrders(),
    ])
    stats.value = statsData
    products.value = productsData
    orders.value = ordersData
    if (productsData.length > 0 && !manualProductId.value) {
      manualProductId.value = productsData[0].id
    }
  } catch (err: any) {
    parseError.value = err.message || 'ไม่สามารถเชื่อมต่อกับเซิร์ฟเวอร์ Backend ได้'
  } finally {
    loadingInit.value = false
  }
}

function selectPreset(preset: (typeof CHAT_PRESETS)[0]) {
  rawChatInput.value = preset.text
  sourceChannel.value = preset.channel
  parseError.value = ''
  confirmError.value = ''
  handleParseChat()
}

async function handleParseChat() {
  if (!rawChatInput.value.trim()) {
    parseError.value = 'กรุณาวางข้อความแชทของลูกค้าก่อนสกัดออเดอร์'
    return
  }
  isParsing.value = true
  parseError.value = ''
  confirmError.value = ''
  successBanner.value = ''

  try {
    const res = await api.parseChatOrder(rawChatInput.value)
    draftOrder.value = res
    currentIdempotencyKey.value = generateIdempotencyKey()
  } catch (err: any) {
    parseError.value = err.message || 'เกิดข้อผิดพลาดในการวิเคราะห์ข้อความแชท'
  } finally {
    isParsing.value = false
  }
}

function recalculateDraftTotals() {
  if (!draftOrder.value) return
  let subTotal = 0
  let hasWarnings = false

  draftOrder.value.items.forEach((item) => {
    if (item.requested_qty < 1) item.requested_qty = 1
    // Refresh latest stock from local catalog
    const latestProd = products.value.find((p) => p.id === item.matched_product.id)
    if (latestProd) {
      item.matched_product = latestProd
      item.available_stock = latestProd.stock
    }
    item.line_total = Number((item.matched_product.unit_price * item.requested_qty).toFixed(2))
    subTotal += item.line_total

    if (item.available_stock === 0) {
      item.stock_status = 'OUT_OF_STOCK'
      hasWarnings = true
    } else if (item.available_stock < item.requested_qty) {
      item.stock_status = 'INSUFFICIENT_STOCK'
      hasWarnings = true
    } else {
      item.stock_status = 'IN_STOCK'
    }
  })

  draftOrder.value.sub_total = Number(subTotal.toFixed(2))
  draftOrder.value.vat_amount = Number((subTotal * 0.07).toFixed(2))
  draftOrder.value.grand_total = Number((draftOrder.value.sub_total + draftOrder.value.vat_amount).toFixed(2))
  draftOrder.value.has_stock_warnings = hasWarnings
}

function swapWithSubstitute(item: ParsedOrderItem) {
  if (!item.substitute_product) return
  const sub = item.substitute_product
  item.matched_product = sub
  item.available_stock = sub.stock
  item.match_confidence = 0.96
  item.match_reason = 'Swapped to Recommended Substitute'
  item.substitute_product = undefined
  recalculateDraftTotals()
}

function adjustQtyToAvailable(item: ParsedOrderItem) {
  if (item.available_stock > 0) {
    item.requested_qty = item.available_stock
    recalculateDraftTotals()
  }
}

function changeItemProduct(item: ParsedOrderItem, newProductId: number) {
  const found = products.value.find((p) => p.id === Number(newProductId))
  if (!found) return
  item.matched_product = found
  item.available_stock = found.stock
  item.match_confidence = 1.0
  item.match_reason = 'Manual Admin Selection'
  item.substitute_product = undefined
  recalculateDraftTotals()
}

function removeDraftItem(index: number) {
  if (!draftOrder.value) return
  draftOrder.value.items.splice(index, 1)
  recalculateDraftTotals()
}

function addManualDraftItem() {
  if (!draftOrder.value) return
  const found = products.value.find((p) => p.id === Number(manualProductId.value))
  if (!found) return

  const qty = Math.max(1, Number(manualQty.value) || 1)
  draftOrder.value.items.push({
    original_text: `เพิ่มโดยแอดมิน (${found.name})`,
    requested_qty: qty,
    matched_product: found,
    match_confidence: 1.0,
    match_reason: 'Manual Addition',
    stock_status: found.stock >= qty ? 'IN_STOCK' : 'INSUFFICIENT_STOCK',
    available_stock: found.stock,
    line_total: found.unit_price * qty,
  })
  manualQty.value = 1
  recalculateDraftTotals()
}

async function handleConfirmOrder() {
  if (!draftOrder.value || draftOrder.value.items.length === 0) return
  isConfirming.value = true
  confirmError.value = ''
  successBanner.value = ''

  try {
    const payload = {
      idempotency_key: currentIdempotencyKey.value || generateIdempotencyKey(),
      customer_name: draftOrder.value.customer_name,
      customer_company: draftOrder.value.customer_company,
      customer_phone: draftOrder.value.customer_phone,
      shipping_address: draftOrder.value.shipping_address,
      tax_id: draftOrder.value.tax_id,
      needs_tax_invoice: draftOrder.value.needs_tax_invoice,
      source_channel: sourceChannel.value,
      raw_chat_text: rawChatInput.value,
      extraction_engine: draftOrder.value.extraction_engine,
      extraction_latency_ms: draftOrder.value.extraction_latency_ms,
      notes: draftOrder.value.notes,
      items: draftOrder.value.items.map((i) => ({
        product_id: i.matched_product.id,
        quantity: i.requested_qty,
        original_raw_text: i.original_text,
        match_confidence: i.match_confidence,
      })),
    }

    const res = await api.confirmOrder(payload)
    await loadAllData()
    recalculateDraftTotals()
    selectedInvoiceOrder.value = res.order
    successBanner.value = `ยืนยันคำสั่งซื้อ ${res.order.order_number} และตัดสต็อกแบบ Atomic Transaction สำเร็จ!`
  } catch (err: any) {
    confirmError.value = err.message || 'ไม่สามารถยืนยันคำสั่งซื้อได้'
  } finally {
    isConfirming.value = false
  }
}

async function handleQuickRestock(product: Product, amount = 10) {
  restockingId.value = product.id
  try {
    await api.restockProduct(product.id, amount, 'เติมสต็อกด่วนจากหน้า Dashboard')
    await loadAllData()
    if (draftOrder.value) {
      recalculateDraftTotals()
    }
  } catch (err: any) {
    alert(err.message || 'เกิดข้อผิดพลาดในการเติมสต็อก')
  } finally {
    restockingId.value = null
  }
}

async function handleResetDemo() {
  loadingInit.value = true
  try {
    await api.resetDemoData()
    await loadAllData()
    await handleParseChat()
    successBanner.value = 'รีเซ็ตข้อมูลสต็อกสินค้าและประวัติการสั่งซื้อกลับเป็นค่าเริ่มต้นสำหรับ Demo เรียบร้อยแล้ว'
  } finally {
    loadingInit.value = false
  }
}

async function handleCancelOrder(orderId: number) {
  try {
    const cancelled = await api.cancelOrder(orderId, 'ยกเลิกบิลและคืนสต็อกอัตโนมัติ (Admin Reversal)')
    await loadAllData()
    if (draftOrder.value) {
      recalculateDraftTotals()
    }
    if (selectedInvoiceOrder.value && selectedInvoiceOrder.value.id === orderId) {
      selectedInvoiceOrder.value = cancelled
    }
    successBanner.value = `ยกเลิกใบสั่งซื้อ ${cancelled.order_number} และคืนสต็อกสินค้ากลับเข้าคลังเรียบร้อยแล้ว!`
  } catch (err: any) {
    alert(err.message || 'ไม่สามารถยกเลิกใบสั่งซื้อได้')
  }
}

onMounted(async () => {
  await loadAllData()
  await handleParseChat()
})
</script>

<template>
  <div class="min-h-screen bg-slate-950 text-slate-100">
    <!-- Top Header -->
    <header class="sticky top-0 z-30 border-b border-slate-800/80 bg-slate-950/90 backdrop-blur-md">
      <div class="mx-auto flex max-w-7xl flex-wrap items-center justify-between gap-4 px-4 py-3.5 sm:px-6">
        <div class="flex items-center gap-3">
          <div class="flex h-10 w-10 items-center justify-center rounded-xl bg-gradient-to-br from-emerald-500 to-indigo-600 shadow-lg shadow-emerald-500/20">
            <Sparkles class="h-5 w-5 text-white" />
          </div>
          <div>
            <div class="flex items-center gap-2">
              <h1 class="text-lg font-bold tracking-tight text-white">OrderPulse AI</h1>
              <span class="rounded-full border border-emerald-500/30 bg-emerald-500/10 px-2.5 py-0.5 text-[11px] font-semibold text-emerald-400">
                B2B Chat-to-ERP Engine
              </span>
            </div>
            <p class="text-xs text-slate-400">
              ระบบสกัดใบสั่งซื้อจากแชท LINE / Facebook พร้อมตรวจสอบและตัดสต็อกแบบ Atomic Transaction
            </p>
          </div>
        </div>

        <!-- Navigation Tabs -->
        <div class="flex items-center gap-2">
          <nav class="flex rounded-xl border border-slate-800 bg-slate-900/90 p-1">
            <button
              @click="activeTab = 'workbench'"
              :class="[
                'flex items-center gap-1.5 rounded-lg px-3.5 py-1.5 text-xs font-semibold transition',
                activeTab === 'workbench'
                  ? 'bg-emerald-500 text-slate-950 shadow-sm'
                  : 'text-slate-300 hover:text-white',
              ]"
            >
              <MessageSquareText class="h-3.5 w-3.5" />
              AI สกัดออเดอร์จากแชท
            </button>
            <button
              @click="activeTab = 'inventory'"
              :class="[
                'flex items-center gap-1.5 rounded-lg px-3.5 py-1.5 text-xs font-semibold transition',
                activeTab === 'inventory'
                  ? 'bg-emerald-500 text-slate-950 shadow-sm'
                  : 'text-slate-300 hover:text-white',
              ]"
            >
              <Layers class="h-3.5 w-3.5" />
              คลังสินค้า & Stock Ledger
              <span
                v-if="stats && stats.low_stock_count > 0"
                class="ml-1 rounded-full bg-amber-500/20 px-1.5 py-0.2 text-[10px] font-bold text-amber-300"
              >
                {{ stats.low_stock_count }}
              </span>
            </button>
            <button
              @click="activeTab = 'orders'"
              :class="[
                'flex items-center gap-1.5 rounded-lg px-3.5 py-1.5 text-xs font-semibold transition',
                activeTab === 'orders'
                  ? 'bg-emerald-500 text-slate-950 shadow-sm'
                  : 'text-slate-300 hover:text-white',
              ]"
            >
              <Receipt class="h-3.5 w-3.5" />
              ประวัติใบสั่งซื้อ ({{ orders.length }})
            </button>
          </nav>

          <button
            @click="handleResetDemo"
            title="รีเซ็ตข้อมูลสต็อกกลับมาเริ่มต้นใหม่"
            class="inline-flex items-center gap-1.5 rounded-xl border border-slate-800 bg-slate-900 px-3 py-2 text-xs font-medium text-slate-300 hover:border-slate-700 hover:bg-slate-800 hover:text-white"
          >
            <RotateCcw class="h-3.5 w-3.5" />
            <span class="hidden sm:inline">รีเซ็ตข้อมูล Demo</span>
          </button>
        </div>
      </div>
    </header>

    <!-- Main Container -->
    <main class="mx-auto max-w-7xl px-4 py-6 sm:px-6">
      <!-- Real-time Operational KPI Strip -->
      <div class="mb-6 grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
        <div class="rounded-2xl border border-slate-800/90 bg-slate-900/70 p-4">
          <div class="flex items-center justify-between text-xs text-slate-400">
            <span>ยอดขายที่ยืนยันแล้ว (รวม VAT)</span>
            <TrendingUp class="h-4 w-4 text-emerald-400" />
          </div>
          <div class="mt-2 font-mono text-2xl font-bold text-white">
            ฿{{ formatCurrency(stats?.total_revenue || 0) }}
          </div>
          <div class="mt-1 text-xs text-emerald-400">
            จากคำสั่งซื้อทั้งหมด {{ stats?.total_orders || 0 }} รายการ
          </div>
        </div>

        <div class="rounded-2xl border border-slate-800/90 bg-slate-900/70 p-4">
          <div class="flex items-center justify-between text-xs text-slate-400">
            <span>ความแม่นยำ AI Matching เฉลี่ย</span>
            <ShieldCheck class="h-4 w-4 text-indigo-400" />
          </div>
          <div class="mt-2 font-mono text-2xl font-bold text-white">
            {{ stats ? Math.round(stats.avg_confidence * 100) : 95 }}%
          </div>
          <div class="mt-1 text-xs text-indigo-300">
            ความเร็วสกัดออเดอร์เฉลี่ย {{ stats?.avg_latency_ms || 14 }} ms
          </div>
        </div>

        <div class="rounded-2xl border border-slate-800/90 bg-slate-900/70 p-4">
          <div class="flex items-center justify-between text-xs text-slate-400">
            <span>สินค้าใกล้หมดสต็อก (Low Stock Alert)</span>
            <AlertTriangle class="h-4 w-4 text-amber-400" />
          </div>
          <div class="mt-2 font-mono text-2xl font-bold text-amber-400">
            {{ stats?.low_stock_count || 0 }} <span class="text-sm font-normal text-slate-400">รายการ</span>
          </div>
          <div class="mt-1 text-xs text-slate-400">
            จากสินค้าในระบบทั้งหมด {{ stats?.total_products || 0 }} SKUs
          </div>
        </div>

        <div class="rounded-2xl border border-slate-800/90 bg-slate-900/70 p-4">
          <div class="flex items-center justify-between text-xs text-slate-400">
            <span>เวลาทำงานที่ลดลงของทีม Admin</span>
            <Clock class="h-4 w-4 text-cyan-400" />
          </div>
          <div class="mt-2 font-mono text-2xl font-bold text-cyan-300">
            ~{{ stats?.estimated_minutes_saved || 0 }} <span class="text-sm font-normal text-slate-400">นาที</span>
          </div>
          <div class="mt-1 text-xs text-slate-400">
            ประหยัดเวลาคีย์มือเฉลี่ย 8 นาที / ออเดอร์
          </div>
        </div>
      </div>

      <!-- Success Banner -->
      <div
        v-if="successBanner"
        class="mb-6 flex items-center justify-between rounded-xl border border-emerald-500/40 bg-emerald-500/10 px-4 py-3 text-sm text-emerald-300"
      >
        <div class="flex items-center gap-2">
          <CheckCircle2 class="h-4 w-4 shrink-0 text-emerald-400" />
          <span>{{ successBanner }}</span>
        </div>
        <button @click="successBanner = ''" class="text-xs text-emerald-400 underline">ปิด</button>
      </div>

      <!-- ==================== TAB 1: AI CHAT-TO-ORDER WORKBENCH ==================== -->
      <div v-if="activeTab === 'workbench'" class="grid grid-cols-1 gap-6 lg:grid-cols-12">
        <!-- Left Column: Unstructured Chat Input & Presets -->
        <div class="space-y-5 lg:col-span-5">
          <div class="rounded-2xl border border-slate-800 bg-slate-900/80 p-5 shadow-xl">
            <div class="mb-3 flex items-center justify-between">
              <h2 class="flex items-center gap-2 text-base font-bold text-white">
                <MessageSquareText class="h-4 w-4 text-emerald-400" />
                1. ข้อความแชทสั่งซื้อจากลูกค้า (Raw Input)
              </h2>
              <select
                v-model="sourceChannel"
                class="rounded-lg border border-slate-700 bg-slate-800 px-2.5 py-1 text-xs font-medium text-slate-200 focus:border-emerald-500 focus:outline-none"
              >
                <option value="LINE OA">ช่องทาง: LINE OA</option>
                <option value="Facebook Page">ช่องทาง: Facebook Page</option>
                <option value="Email / PO">ช่องทาง: Email / PO</option>
              </select>
            </div>

            <!-- Preset Scenarios -->
            <div class="mb-3">
              <div class="mb-1.5 text-xs font-medium text-slate-400">
                ทดลองคลิกข้อความตัวอย่างจากสถานการณ์จริง (Sample Scenarios):
              </div>
              <div class="space-y-1.5">
                <button
                  v-for="preset in CHAT_PRESETS"
                  :key="preset.id"
                  @click="selectPreset(preset)"
                  class="flex w-full items-center justify-between rounded-xl border border-slate-800 bg-slate-950/70 px-3 py-2 text-left text-xs transition hover:border-emerald-500/50 hover:bg-slate-800/80"
                >
                  <span class="font-medium text-slate-200">{{ preset.label }}</span>
                  <span class="rounded-md bg-slate-800 px-2 py-0.5 text-[10px] font-semibold text-emerald-400">
                    {{ preset.badge }}
                  </span>
                </button>
              </div>
            </div>

            <!-- Chat Textarea -->
            <textarea
              v-model="rawChatInput"
              rows="8"
              placeholder="วางข้อความแชทลูกค้าจาก LINE หรือ Facebook ที่นี่..."
              class="w-full rounded-xl border border-slate-700 bg-slate-950 p-3.5 text-sm leading-relaxed text-slate-100 placeholder-slate-500 focus:border-emerald-500 focus:outline-none"
            ></textarea>

            <div v-if="parseError" class="mt-2 text-xs text-rose-400">
              {{ parseError }}
            </div>

            <button
              @click="handleParseChat"
              :disabled="isParsing"
              class="mt-3 flex w-full items-center justify-center gap-2 rounded-xl bg-gradient-to-r from-emerald-500 to-teal-500 px-4 py-3 text-sm font-bold text-slate-950 shadow-lg shadow-emerald-500/20 transition hover:brightness-110 disabled:opacity-50"
            >
              <RefreshCw v-if="isParsing" class="h-4 w-4 animate-spin" />
              <Sparkles v-else class="h-4 w-4" />
              {{ isParsing ? 'กำลังวิเคราะห์และเทียบสต็อก...' : 'สกัดใบสั่งซื้อ & เช็คสต็อกอัตโนมัติ (AI Parse)' }}
            </button>
          </div>

          <!-- Quick Mini-Catalog Reference Card -->
          <div class="rounded-2xl border border-slate-800 bg-slate-900/60 p-4">
            <div class="mb-2.5 flex items-center justify-between">
              <h3 class="text-xs font-bold uppercase tracking-wider text-slate-400">
                สต็อกสินค้าคงเหลือแบบเรียลไทม์ (Live Stock Snapshot)
              </h3>
              <button
                @click="activeTab = 'inventory'"
                class="text-xs font-medium text-emerald-400 hover:underline"
              >
                จัดการคลังสินค้าทั้งหมด →
              </button>
            </div>
            <div class="max-h-60 divide-y divide-slate-800/70 overflow-y-auto pr-1 text-xs">
              <div
                v-for="prod in products"
                :key="prod.id"
                class="flex items-center justify-between py-2"
              >
                <div>
                  <div class="font-medium text-slate-200">
                    <span class="font-mono text-[11px] text-indigo-400">{{ prod.sku }}</span> • {{ prod.name }}
                  </div>
                  <div class="text-[11px] text-slate-400">
                    คำเรียกในแชท: {{ prod.aliases }}
                  </div>
                </div>
                <div class="text-right">
                  <span
                    :class="[
                      'inline-flex items-center rounded-full px-2 py-0.5 font-mono text-[11px] font-bold',
                      prod.stock <= prod.min_stock
                        ? 'bg-amber-500/15 text-amber-300'
                        : 'bg-emerald-500/15 text-emerald-300',
                    ]"
                  >
                    คงเหลือ {{ prod.stock }} {{ prod.unit }}
                  </span>
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- Right Column: Structured Draft Order & Atomic Stock Reservation -->
        <div class="lg:col-span-7">
          <div
            v-if="draftOrder"
            class="rounded-2xl border border-slate-800 bg-slate-900/80 p-5 shadow-xl"
          >
            <!-- Workbench Header -->
            <div class="mb-4 flex flex-wrap items-center justify-between gap-2 border-b border-slate-800 pb-3">
              <div>
                <h2 class="flex items-center gap-2 text-base font-bold text-white">
                  <FileCheck2 class="h-4 w-4 text-emerald-400" />
                  2. ตรวจสอบใบสั่งซื้อร่าง & สถานะสต็อก (Draft Order Verification)
                </h2>
                <p class="text-xs text-slate-400">
                  ประมวลผลด้วย <span class="font-mono text-indigo-300">{{ draftOrder.extraction_engine }}</span>
                  ใช้เวลา {{ draftOrder.extraction_latency_ms }} ms • ความมั่นใจรวม
                  <span class="font-semibold text-emerald-400">{{ Math.round(draftOrder.overall_confidence * 100) }}%</span>
                </p>
              </div>

              <span
                v-if="draftOrder.has_stock_warnings"
                class="inline-flex items-center gap-1.5 rounded-full border border-amber-500/40 bg-amber-500/15 px-3 py-1 text-xs font-semibold text-amber-300"
              >
                <AlertTriangle class="h-3.5 w-3.5" />
                พบรายการที่สต็อกไม่พอ กรุณาปรับจำนวนหรือเลือกสินค้าทดแทน
              </span>
              <span
                v-else
                class="inline-flex items-center gap-1.5 rounded-full border border-emerald-500/40 bg-emerald-500/15 px-3 py-1 text-xs font-semibold text-emerald-300"
              >
                <CheckCircle2 class="h-3.5 w-3.5" />
                สต็อกพร้อมส่งทุกรายการ
              </span>
            </div>

            <!-- Customer Details Form -->
            <div class="mb-5 grid grid-cols-1 gap-3 rounded-xl border border-slate-800/90 bg-slate-950/60 p-4 sm:grid-cols-3">
              <div>
                <label class="block text-[11px] font-medium text-slate-400">ชื่อผู้ติดต่อ</label>
                <input
                  v-model="draftOrder.customer_name"
                  type="text"
                  class="mt-1 w-full rounded-lg border border-slate-800 bg-slate-900 px-2.5 py-1.5 text-xs text-white focus:border-emerald-500 focus:outline-none"
                />
              </div>
              <div>
                <label class="block text-[11px] font-medium text-slate-400">ชื่อร้าน / บริษัท</label>
                <input
                  v-model="draftOrder.customer_company"
                  type="text"
                  class="mt-1 w-full rounded-lg border border-slate-800 bg-slate-900 px-2.5 py-1.5 text-xs text-white focus:border-emerald-500 focus:outline-none"
                />
              </div>
              <div>
                <label class="block text-[11px] font-medium text-slate-400">เบอร์โทรศัพท์</label>
                <input
                  v-model="draftOrder.customer_phone"
                  type="text"
                  class="mt-1 w-full rounded-lg border border-slate-800 bg-slate-900 px-2.5 py-1.5 text-xs text-white focus:border-emerald-500 focus:outline-none"
                />
              </div>
              <div class="sm:col-span-2">
                <label class="block text-[11px] font-medium text-slate-400">ที่อยู่จัดส่ง</label>
                <input
                  v-model="draftOrder.shipping_address"
                  type="text"
                  class="mt-1 w-full rounded-lg border border-slate-800 bg-slate-900 px-2.5 py-1.5 text-xs text-white focus:border-emerald-500 focus:outline-none"
                />
              </div>
              <div>
                <div class="flex items-center justify-between">
                  <label class="block text-[11px] font-medium text-slate-400">เลขผู้เสียภาษี (13 หลัก)</label>
                  <label class="flex items-center gap-1 text-[10px] text-emerald-400">
                    <input v-model="draftOrder.needs_tax_invoice" type="checkbox" class="rounded" />
                    ออกใบกำกับภาษี
                  </label>
                </div>
                <input
                  v-model="draftOrder.tax_id"
                  type="text"
                  placeholder="ระบุเมื่อต้องการใบกำกับภาษี"
                  class="mt-1 w-full rounded-lg border border-slate-800 bg-slate-900 px-2.5 py-1.5 font-mono text-xs text-white focus:border-emerald-500 focus:outline-none"
                />
              </div>
            </div>

            <!-- Matched Order Line Items -->
            <div v-if="!draftOrder.items || draftOrder.items.length === 0" class="mb-4 rounded-xl border border-amber-500/30 bg-amber-500/10 p-4 text-xs text-amber-300">
              ไม่พบชื่อสินค้าที่ตรงกับคลังสินค้าในข้อความแชท สามารถเลือกเพิ่มสินค้าจากแถบด้านล่าง หรือคลิกปุ่ม Sample Scenarios ทางซ้ายมือได้เลยครับ
            </div>
            <div v-else class="mb-4 space-y-3">
              <div
                v-for="(item, idx) in draftOrder.items"
                :key="idx"
                :class="[
                  'rounded-xl border p-3.5 transition',
                  item.stock_status === 'IN_STOCK'
                    ? 'border-slate-800 bg-slate-950/60'
                    : 'border-amber-500/50 bg-amber-950/15',
                ]"
              >
                <div class="flex flex-wrap items-start justify-between gap-2">
                  <div class="space-y-1">
                    <div class="flex flex-wrap items-center gap-2">
                      <span class="rounded bg-indigo-500/20 px-2 py-0.5 font-mono text-xs font-bold text-indigo-300">
                        {{ item.matched_product.sku }}
                      </span>
                      <!-- Product selector in case admin wants to override SKU -->
                      <select
                        :value="item.matched_product.id"
                        @change="changeItemProduct(item, Number(($event.target as HTMLSelectElement).value))"
                        class="rounded-lg border border-slate-800 bg-slate-900 px-2 py-1 text-xs font-semibold text-white focus:border-emerald-500 focus:outline-none"
                      >
                        <option v-for="p in products" :key="p.id" :value="p.id">
                          {{ p.name }} (฿{{ formatCurrency(p.unit_price) }}/{{ p.unit }})
                        </option>
                      </select>

                      <span class="rounded-full bg-slate-800 px-2 py-0.5 text-[10px] text-slate-300">
                        AI Match {{ Math.round(item.match_confidence * 100) }}%
                      </span>
                    </div>

                    <div class="text-xs text-slate-400">
                      ข้อความจากแชท: <span class="italic text-slate-300">"{{ item.original_text }}"</span>
                    </div>
                  </div>

                  <!-- Quantity, Stock Status & Line Total -->
                  <div class="flex items-center gap-3">
                    <div class="text-right">
                      <label class="block text-[10px] text-slate-400">จำนวน ({{ item.matched_product.unit }})</label>
                      <input
                        v-model.number="item.requested_qty"
                        @input="recalculateDraftTotals"
                        type="number"
                        min="1"
                        class="mt-0.5 w-20 rounded-lg border border-slate-700 bg-slate-900 px-2 py-1 text-right font-mono text-xs font-bold text-white focus:border-emerald-500 focus:outline-none"
                      />
                    </div>

                    <div class="min-w-[100px] text-right">
                      <div class="text-[10px] text-slate-400">รวมเป็นเงิน</div>
                      <div class="font-mono text-sm font-bold text-white">
                        ฿{{ formatCurrency(item.line_total) }}
                      </div>
                    </div>

                    <button
                      @click="removeDraftItem(idx)"
                      class="rounded-lg p-1.5 text-slate-500 hover:bg-rose-500/15 hover:text-rose-400"
                      title="ลบรายการนี้"
                    >
                      <Trash2 class="h-4 w-4" />
                    </button>
                  </div>
                </div>

                <!-- Stock Status & Smart Substitute Action Bar -->
                <div class="mt-2.5 flex flex-wrap items-center justify-between gap-2 border-t border-slate-800/80 pt-2 text-xs">
                  <div class="flex items-center gap-2">
                    <span
                      v-if="item.stock_status === 'IN_STOCK'"
                      class="inline-flex items-center gap-1 text-emerald-400"
                    >
                      <CheckCircle2 class="h-3.5 w-3.5" />
                      พร้อมส่ง (สต็อกคงเหลือ {{ item.available_stock }} {{ item.matched_product.unit }})
                    </span>
                    <span v-else class="inline-flex items-center gap-1 font-medium text-amber-300">
                      <AlertTriangle class="h-3.5 w-3.5" />
                      สต็อกไม่พอ! ลูกค้าสั่ง {{ item.requested_qty }} {{ item.matched_product.unit }} แต่มีพร้อมส่งเพียง
                      {{ item.available_stock }} {{ item.matched_product.unit }}
                    </span>
                  </div>

                  <!-- Quick Remediation Buttons when stock is insufficient -->
                  <div v-if="item.stock_status !== 'IN_STOCK'" class="flex flex-wrap items-center gap-2">
                    <button
                      v-if="item.available_stock > 0"
                      @click="adjustQtyToAvailable(item)"
                      class="rounded-lg border border-slate-700 bg-slate-800 px-2.5 py-1 text-[11px] font-medium text-slate-200 hover:bg-slate-700"
                    >
                      ปรับจำนวนเป็น {{ item.available_stock }} {{ item.matched_product.unit }}
                    </button>

                    <button
                      v-if="item.substitute_product"
                      @click="swapWithSubstitute(item)"
                      class="inline-flex items-center gap-1 rounded-lg bg-amber-500/20 px-2.5 py-1 text-[11px] font-semibold text-amber-300 hover:bg-amber-500/30"
                    >
                      <ArrowRightLeft class="h-3 w-3" />
                      สลับใช้สินค้าทดแทน: {{ item.substitute_product.name }} (มี {{ item.substitute_product.stock }} {{ item.substitute_product.unit }})
                    </button>
                  </div>
                </div>
              </div>
            </div>

            <!-- Add Manual Item Bar -->
            <div class="mb-5 flex flex-wrap items-center gap-2 rounded-xl border border-dashed border-slate-800 bg-slate-950/40 p-3">
              <span class="text-xs font-medium text-slate-400">เพิ่มสินค้าเพิ่มเติม:</span>
              <select
                v-model="manualProductId"
                class="flex-1 rounded-lg border border-slate-800 bg-slate-900 px-2.5 py-1.5 text-xs text-slate-200"
              >
                <option v-for="p in products" :key="p.id" :value="p.id">
                  [{{ p.sku }}] {{ p.name }} — คงเหลือ {{ p.stock }} {{ p.unit }} (฿{{ formatCurrency(p.unit_price) }})
                </option>
              </select>
              <input
                v-model.number="manualQty"
                type="number"
                min="1"
                class="w-16 rounded-lg border border-slate-800 bg-slate-900 px-2 py-1.5 text-right font-mono text-xs text-white"
              />
              <button
                @click="addManualDraftItem"
                class="inline-flex items-center gap-1 rounded-lg border border-slate-700 bg-slate-800 px-3 py-1.5 text-xs font-semibold text-slate-200 hover:bg-slate-700"
              >
                <Plus class="h-3.5 w-3.5" />
                เพิ่มรายการ
              </button>
            </div>

            <!-- Summary & Atomic Confirm Button -->
            <div class="grid grid-cols-1 gap-4 border-t border-slate-800 pt-4 sm:grid-cols-12">
              <div class="space-y-1.5 text-xs text-slate-400 sm:col-span-6">
                <div>
                  หมายเหตุจัดส่ง:
                  <input
                    v-model="draftOrder.notes"
                    type="text"
                    placeholder="ระบุหมายเหตุเพิ่มเติม..."
                    class="mt-1 w-full rounded-lg border border-slate-800 bg-slate-950 px-2.5 py-1.5 text-xs text-slate-200"
                  />
                </div>
                <div class="pt-1 font-mono text-[11px] text-slate-500">
                  Idempotency Key: {{ currentIdempotencyKey }}
                </div>
              </div>

              <div class="space-y-1.5 rounded-xl bg-slate-950/90 p-3.5 sm:col-span-6">
                <div class="flex justify-between text-xs text-slate-400">
                  <span>ยอดรวมก่อนภาษี (Subtotal)</span>
                  <span class="font-mono text-slate-200">฿{{ formatCurrency(draftOrder.sub_total) }}</span>
                </div>
                <div class="flex justify-between text-xs text-slate-400">
                  <span>ภาษีมูลค่าเพิ่ม (VAT 7%)</span>
                  <span class="font-mono text-slate-200">฿{{ formatCurrency(draftOrder.vat_amount) }}</span>
                </div>
                <div class="flex justify-between border-t border-slate-800 pt-1.5 text-base font-bold text-emerald-400">
                  <span>ยอดสุทธิ (Grand Total)</span>
                  <span class="font-mono">฿{{ formatCurrency(draftOrder.grand_total) }}</span>
                </div>
              </div>
            </div>

            <div v-if="confirmError" class="mt-3 rounded-lg border border-rose-500/40 bg-rose-500/10 p-3 text-xs text-rose-300">
              {{ confirmError }}
            </div>

            <div class="mt-4 flex flex-col gap-2.5 sm:flex-row">
              <button
                @click="handleCopyDraftForLine"
                :disabled="!draftOrder.items || draftOrder.items.length === 0"
                class="inline-flex items-center justify-center gap-1.5 rounded-xl border border-slate-700 bg-slate-800 px-4 py-3.5 text-xs font-semibold text-slate-200 transition hover:bg-slate-700 disabled:opacity-50"
              >
                <Copy class="h-4 w-4 text-emerald-400" />
                {{ copiedDraftLine ? 'คัดลอกข้อความสรุปบิลแล้ว!' : 'คัดลอกสรุปบิลส่งกลับ LINE' }}
              </button>

              <button
                @click="handleConfirmOrder"
                :disabled="isConfirming || draftOrder.has_stock_warnings || !draftOrder.items || draftOrder.items.length === 0"
                class="flex flex-1 items-center justify-center gap-2 rounded-xl bg-emerald-500 px-5 py-3.5 text-sm font-bold text-slate-950 shadow-lg shadow-emerald-500/20 transition hover:bg-emerald-400 disabled:cursor-not-allowed disabled:bg-slate-800 disabled:text-slate-500 disabled:shadow-none"
              >
                <CheckCircle2 class="h-4 w-4" />
                {{
                  draftOrder.has_stock_warnings
                    ? 'ไม่สามารถยืนยันได้เนื่องจากสต็อกไม่พอ (กรุณาปรับจำนวนหรือสลับสินค้าทดแทนด้านบน)'
                    : isConfirming
                      ? 'กำลังบันทึกและตัดสต็อกแบบ Atomic Transaction...'
                      : 'ยืนยันใบสั่งซื้อ & ตัดสต็อกทันที (Confirm & Deduct Stock)'
                }}
              </button>
            </div>
          </div>
        </div>
      </div>

      <!-- ==================== TAB 2: INVENTORY & AUDIT LEDGER ==================== -->
      <div v-if="activeTab === 'inventory'" class="space-y-6">
        <ConcurrencySimulator :products="products" @refresh="loadAllData" />

        <div class="rounded-2xl border border-slate-800 bg-slate-900/80 p-5">
          <div class="mb-4 flex flex-wrap items-center justify-between gap-3">
            <div>
              <h2 class="text-base font-bold text-white">คลังสินค้า B2B และเกณฑ์แจ้งเตือนสต็อกขั้นต่ำ (SKU Catalog)</h2>
              <p class="text-xs text-slate-400">
                สามารถกดปุ่ม "+10 เติมสต็อกด่วน" เพื่อทดสอบการอัปเดตสต็อกและกลับไปยืนยันออเดอร์ที่ค้างอยู่ได้ทันที
              </p>
            </div>

            <div class="flex flex-wrap items-center gap-2">
              <div class="relative">
                <Search class=" absolute left-3 top-2.5 h-3.5 w-3.5 text-slate-400" />
                <input
                  v-model="searchQuery"
                  type="text"
                  placeholder="ค้นหา SKU, ชื่อสินค้า, คำพ้อง..."
                  class="rounded-xl border border-slate-700 bg-slate-950 pl-8 pr-3 py-1.5 text-xs text-white focus:border-emerald-500 focus:outline-none"
                />
              </div>

              <select
                v-model="selectedCategory"
                class="rounded-xl border border-slate-700 bg-slate-950 px-3 py-1.5 text-xs text-slate-200"
              >
                <option v-for="cat in categories" :key="cat" :value="cat">
                  หมวดหมู่: {{ cat }}
                </option>
              </select>

              <button
                @click="exportProductsToCsv(filteredProducts)"
                class="inline-flex items-center gap-1.5 rounded-xl border border-slate-700 bg-slate-800 px-3 py-1.5 text-xs font-semibold text-slate-200 hover:bg-slate-700"
              >
                <Download class="h-3.5 w-3.5 text-emerald-400" />
                Export CSV
              </button>
            </div>
          </div>

          <div class="overflow-x-auto rounded-xl border border-slate-800">
            <table class="w-full text-left text-xs">
              <thead class="bg-slate-800/80 uppercase text-slate-400">
                <tr>
                  <th class="px-4 py-3">รหัส SKU</th>
                  <th class="px-4 py-3">ชื่อสินค้า & คำเรียกในแชท (Aliases)</th>
                  <th class="px-4 py-3">หมวดหมู่</th>
                  <th class="px-4 py-3 text-right">ราคา/หน่วย</th>
                  <th class="px-4 py-3 text-right">สต็อกคงเหลือ</th>
                  <th class="px-4 py-3 text-center">สถานะ</th>
                  <th class="px-4 py-3 text-right">จัดการสต็อก</th>
                </tr>
              </thead>
              <tbody class="divide-y divide-slate-800 bg-slate-950/50">
                <tr v-for="prod in filteredProducts" :key="prod.id" class="hover:bg-slate-900/60">
                  <td class="px-4 py-3 font-mono font-semibold text-indigo-300">{{ prod.sku }}</td>
                  <td class="px-4 py-3">
                    <div class="font-semibold text-white">{{ prod.name }}</div>
                    <div class="text-[11px] text-slate-400">Aliases: {{ prod.aliases }}</div>
                  </td>
                  <td class="px-4 py-3 text-slate-300">{{ prod.category }}</td>
                  <td class="px-4 py-3 text-right font-mono text-slate-200">
                    ฿{{ formatCurrency(prod.unit_price) }} / {{ prod.unit }}
                  </td>
                  <td class="px-4 py-3 text-right font-mono text-sm font-bold text-white">
                    {{ prod.stock }} {{ prod.unit }}
                  </td>
                  <td class="px-4 py-3 text-center">
                    <span
                      v-if="prod.stock <= prod.min_stock"
                      class="inline-flex items-center gap-1 rounded-full bg-amber-500/15 px-2.5 py-0.5 text-[11px] font-semibold text-amber-300"
                    >
                      <AlertTriangle class="h-3 w-3" />
                      ต่ำกว่าเกณฑ์ ({{ prod.min_stock }})
                    </span>
                    <span
                      v-else
                      class="inline-flex items-center gap-1 rounded-full bg-emerald-500/15 px-2.5 py-0.5 text-[11px] font-semibold text-emerald-300"
                    >
                      ปกติ
                    </span>
                  </td>
                  <td class="px-4 py-3 text-right">
                    <button
                      @click="handleQuickRestock(prod, 10)"
                      :disabled="restockingId === prod.id"
                      class="inline-flex items-center gap-1 rounded-lg border border-emerald-500/40 bg-emerald-500/10 px-2.5 py-1 text-xs font-semibold text-emerald-300 hover:bg-emerald-500/20 disabled:opacity-50"
                    >
                      <PlusCircle class="h-3.5 w-3.5" />
                      +10 {{ prod.unit }}
                    </button>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>

        <!-- Stock Movement Audit Ledger -->
        <div class="rounded-2xl border border-slate-800 bg-slate-900/80 p-5">
          <h3 class="mb-3 text-sm font-bold text-white">
            สมุดบัญชีความเคลื่อนไหวสต็อก (Stock Movement Audit Ledger)
          </h3>
          <div
            v-if="!stats?.recent_movements || stats.recent_movements.length === 0"
            class="rounded-xl border border-slate-800 bg-slate-950/50 p-6 text-center text-xs text-slate-400"
          >
            ยังไม่มีประวัติการตัดสต็อกหรือเติมสต็อกในรอบนี้ ลองกดยืนยันคำสั่งซื้อที่แท็บแรกเพื่อดู Audit Log
          </div>
          <div v-else class="overflow-x-auto rounded-xl border border-slate-800">
            <table class="w-full text-left text-xs">
              <thead class="bg-slate-800/70 uppercase text-slate-400">
                <tr>
                  <th class="px-4 py-2.5">เวลา</th>
                  <th class="px-4 py-2.5">SKU</th>
                  <th class="px-4 py-2.5">สินค้า</th>
                  <th class="px-4 py-2.5 text-right">ยอดเปลี่ยนแปลง</th>
                  <th class="px-4 py-2.5 text-right">คงเหลือหลังรายการ</th>
                  <th class="px-4 py-2.5">อ้างอิง / สาเหตุ</th>
                </tr>
              </thead>
              <tbody class="divide-y divide-slate-800 bg-slate-950/50">
                <tr v-for="mov in stats.recent_movements" :key="mov.id">
                  <td class="px-4 py-2.5 text-slate-400">{{ formatDate(mov.created_at) }}</td>
                  <td class="px-4 py-2.5 font-mono text-indigo-300">{{ mov.sku }}</td>
                  <td class="px-4 py-2.5 text-white">{{ mov.product_name }}</td>
                  <td
                    :class="[
                      'px-4 py-2.5 text-right font-mono font-bold',
                      mov.change_qty < 0 ? 'text-rose-400' : 'text-emerald-400',
                    ]"
                  >
                    {{ mov.change_qty > 0 ? `+${mov.change_qty}` : mov.change_qty }}
                  </td>
                  <td class="px-4 py-2.5 text-right font-mono text-slate-200">{{ mov.balance_after }}</td>
                  <td class="px-4 py-2.5 text-slate-300">
                    <span class="font-mono text-emerald-300">{{ mov.reference_id }}</span> • {{ mov.reason }}
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
      </div>

      <!-- ==================== TAB 3: CONFIRMED ORDERS & TAX INVOICES ==================== -->
      <div v-if="activeTab === 'orders'" class="rounded-2xl border border-slate-800 bg-slate-900/80 p-5">
        <div class="mb-4 flex flex-wrap items-center justify-between gap-2">
          <div>
            <h2 class="text-base font-bold text-white">ประวัติใบสั่งซื้อและใบกำกับภาษี (Confirmed Orders)</h2>
            <p class="text-xs text-slate-400">คลิกที่ปุ่ม "ดูใบกำกับภาษี / ใบส่งของ" เพื่อตรวจสอบเอกสารและสั่งพิมพ์</p>
          </div>
          <button
            v-if="orders.length > 0"
            @click="exportOrdersToCsv(orders)"
            class="inline-flex items-center gap-1.5 rounded-xl border border-slate-700 bg-slate-800 px-3.5 py-2 text-xs font-semibold text-slate-200 hover:bg-slate-700"
          >
            <Download class="h-3.5 w-3.5 text-emerald-400" />
            Export ประวัติใบสั่งซื้อ (.CSV)
          </button>
        </div>

        <div
          v-if="orders.length === 0"
          class="rounded-xl border border-slate-800 bg-slate-950/60 p-8 text-center text-sm text-slate-400"
        >
          ยังไม่มีคำสั่งซื้อที่ยืนยันแล้ว
        </div>

        <div v-else class="space-y-3">
          <div
            v-for="ord in orders"
            :key="ord.id"
            class="flex flex-wrap items-center justify-between gap-4 rounded-xl border border-slate-800 bg-slate-950/70 p-4 transition hover:border-slate-700"
          >
            <div class="space-y-1">
              <div class="flex items-center gap-2">
                <span class="font-mono text-sm font-bold text-emerald-400">{{ ord.order_number }}</span>
                <span class="rounded-full bg-slate-800 px-2.5 py-0.5 text-[11px] text-slate-300">
                  {{ ord.source_channel }}
                </span>
                <span
                  v-if="ord.status === 'CANCELLED'"
                  class="rounded-full bg-rose-500/20 px-2.5 py-0.5 text-[11px] font-semibold text-rose-300"
                >
                  ยกเลิกบิล & คืนสต็อกแล้ว
                </span>
                <span
                  v-else
                  class="rounded-full bg-emerald-500/15 px-2.5 py-0.5 text-[11px] font-semibold text-emerald-300"
                >
                  ยืนยันตัดสต็อกแล้ว
                </span>
                <span
                  v-if="ord.needs_tax_invoice"
                  class="rounded-full bg-indigo-500/20 px-2.5 py-0.5 text-[11px] font-medium text-indigo-300"
                >
                  ใบกำกับภาษีเต็มรูป
                </span>
              </div>
              <div class="text-sm font-semibold text-white">
                {{ ord.customer_name }} ({{ ord.customer_company || 'ลูกค้าทั่วไป' }})
              </div>
              <div class="text-xs text-slate-400">
                วันที่: {{ formatDate(ord.created_at) }} • จำนวน {{ ord.items?.length || 0 }} รายการ • ที่อยู่:
                {{ ord.shipping_address }}
              </div>
            </div>

            <div class="flex items-center gap-4">
              <div class="text-right">
                <div class="text-xs text-slate-400">ยอดสุทธิ (รวม VAT 7%)</div>
                <div class="font-mono text-base font-bold text-white">฿{{ formatCurrency(ord.grand_total) }}</div>
              </div>

              <button
                v-if="ord.status !== 'CANCELLED'"
                @click="handleCancelOrder(ord.id)"
                class="inline-flex items-center gap-1.5 rounded-xl border border-rose-500/40 bg-rose-500/10 px-3 py-2 text-xs font-semibold text-rose-300 hover:bg-rose-500/20"
              >
                <Ban class="h-3.5 w-3.5" />
                ยกเลิกบิล & คืนสต็อก
              </button>

              <button
                @click="selectedInvoiceOrder = ord"
                class="inline-flex items-center gap-1.5 rounded-xl border border-emerald-500/40 bg-emerald-500/15 px-3.5 py-2 text-xs font-semibold text-emerald-300 hover:bg-emerald-500/25"
              >
                <Package class="h-4 w-4" />
                ดูใบกำกับภาษี / ใบส่งของ
              </button>
            </div>
          </div>
        </div>
      </div>
    </main>

    <!-- Tax Invoice & Delivery Order Modal -->
    <InvoiceModal
      :order="selectedInvoiceOrder"
      @close="selectedInvoiceOrder = null"
      @cancel-order="handleCancelOrder"
    />
  </div>
</template>
