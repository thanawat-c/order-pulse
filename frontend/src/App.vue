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
  Database,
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
const activePresetId = ref<string>(CHAT_PRESETS[0].id)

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

// New manual item selector
const manualProductId = ref<number>(0)
const manualQty = ref<number>(1)

const shortPresetNames: Record<string, string> = {
  'office-it-urgent': '1. สั่งของปกติ (พร้อมส่ง)',
  'out-of-stock-substitute': '2. สินค้าหมด + แนะนำรุ่นทดแทน',
  'pos-retail-branch': '3. ร้านค้าปลีกสั่งหลายรายการ',
}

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

async function handleCopyDraftForLine() {
  if (!draftOrder.value) return
  await navigator.clipboard.writeText(buildLineDraftSummary(draftOrder.value))
  copiedDraftLine.value = true
  setTimeout(() => {
    copiedDraftLine.value = false
  }, 2000)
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
  activePresetId.value = preset.id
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
  <div class="min-h-screen bg-slate-50 text-slate-900">
    <!-- Clean Top Navigation Bar -->
    <header class="sticky top-0 z-30 border-b border-slate-200 bg-white/95 backdrop-blur-md">
      <div class="mx-auto flex max-w-7xl flex-wrap items-center justify-between gap-4 px-4 py-3.5 sm:px-6">
        <div class="flex items-center gap-3.5">
          <div class="flex h-10 w-10 items-center justify-center rounded-xl bg-indigo-600 text-white shadow-sm">
            <Sparkles class="h-5 w-5" />
          </div>
          <div>
            <div class="flex items-center gap-2.5">
              <h1 class="text-lg font-bold tracking-tight text-slate-900">OrderPulse AI</h1>
              <span class="inline-flex items-center gap-1 rounded-full bg-indigo-50 px-2.5 py-0.5 text-[11px] font-semibold text-indigo-700 ring-1 ring-indigo-200">
                <Database class="h-3 w-3" />
                PostgreSQL Row-Lock Engine
              </span>
            </div>
            <p class="text-xs text-slate-500">
              ระบบแปลงข้อความแชทสั่งซื้อ B2B เป็นใบกำกับภาษี พร้อมตรวจสอบและตัดสต็อกอัตโนมัติ
            </p>
          </div>
        </div>

        <!-- Navigation Tabs -->
        <div class="flex flex-wrap items-center gap-2.5">
          <nav class="flex rounded-xl border border-slate-200 bg-slate-100/80 p-1">
            <button
              @click="activeTab = 'workbench'"
              :class="[
                'flex items-center gap-1.5 rounded-lg px-4 py-2 text-xs font-semibold transition',
                activeTab === 'workbench'
                  ? 'bg-white text-indigo-600 shadow-xs'
                  : 'text-slate-600 hover:text-slate-900',
              ]"
            >
              <MessageSquareText class="h-3.5 w-3.5" />
              1. สกัดออเดอร์จากแชท
            </button>
            <button
              @click="activeTab = 'inventory'"
              :class="[
                'flex items-center gap-1.5 rounded-lg px-4 py-2 text-xs font-semibold transition',
                activeTab === 'inventory'
                  ? 'bg-white text-indigo-600 shadow-xs'
                  : 'text-slate-600 hover:text-slate-900',
              ]"
            >
              <Layers class="h-3.5 w-3.5" />
              2. คลังสินค้า & Simulator
              <span
                v-if="stats && stats.low_stock_count > 0"
                class="ml-1 rounded-full bg-amber-100 px-1.5 py-0.2 text-[10px] font-bold text-amber-800"
              >
                {{ stats.low_stock_count }}
              </span>
            </button>
            <button
              @click="activeTab = 'orders'"
              :class="[
                'flex items-center gap-1.5 rounded-lg px-4 py-2 text-xs font-semibold transition',
                activeTab === 'orders'
                  ? 'bg-white text-indigo-600 shadow-xs'
                  : 'text-slate-600 hover:text-slate-900',
              ]"
            >
              <Receipt class="h-3.5 w-3.5" />
              3. ประวัติใบสั่งซื้อ ({{ orders.length }})
            </button>
          </nav>

          <button
            @click="handleResetDemo"
            title="รีเซ็ตข้อมูลสต็อกกลับมาเริ่มต้นใหม่"
            class="inline-flex items-center gap-1.5 rounded-xl border border-slate-200 bg-white px-3.5 py-2 text-xs font-semibold text-slate-600 shadow-2xs hover:bg-slate-50 hover:text-slate-900"
          >
            <RotateCcw class="h-3.5 w-3.5" />
            <span class="hidden sm:inline">รีเซ็ตข้อมูล Demo</span>
          </button>
        </div>
      </div>
    </header>

    <!-- Main Container -->
    <main class="mx-auto max-w-7xl px-4 py-6 sm:px-6">
      <!-- Clean KPI Strip -->
      <div class="mb-6 grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
        <div class="rounded-2xl border border-slate-200/90 bg-white p-5 shadow-2xs">
          <div class="flex items-center justify-between text-xs font-medium text-slate-500">
            <span>ยอดขายที่ยืนยันแล้ว (รวม VAT)</span>
            <span class="rounded-lg bg-emerald-50 p-1.5 text-emerald-600">
              <TrendingUp class="h-4 w-4" />
            </span>
          </div>
          <div class="mt-2 font-mono text-2xl font-bold text-slate-900">
            ฿{{ formatCurrency(stats?.total_revenue || 0) }}
          </div>
          <div class="mt-1 text-xs font-medium text-emerald-600">
            ยืนยันแล้ว {{ stats?.total_orders || 0 }} ใบสั่งซื้อ
          </div>
        </div>

        <div class="rounded-2xl border border-slate-200/90 bg-white p-5 shadow-2xs">
          <div class="flex items-center justify-between text-xs font-medium text-slate-500">
            <span>ความแม่นยำ AI Matching เฉลี่ย</span>
            <span class="rounded-lg bg-indigo-50 p-1.5 text-indigo-600">
              <ShieldCheck class="h-4 w-4" />
            </span>
          </div>
          <div class="mt-2 font-mono text-2xl font-bold text-slate-900">
            {{ stats ? Math.round(stats.avg_confidence * 100) : 97 }}%
          </div>
          <div class="mt-1 text-xs text-slate-500">
            ความเร็วเฉลี่ย {{ stats?.avg_latency_ms || 18 }} ms / ออเดอร์
          </div>
        </div>

        <div class="rounded-2xl border border-slate-200/90 bg-white p-5 shadow-2xs">
          <div class="flex items-center justify-between text-xs font-medium text-slate-500">
            <span>สินค้าใกล้หมด / หมดสต็อก</span>
            <span class="rounded-lg bg-amber-50 p-1.5 text-amber-600">
              <AlertTriangle class="h-4 w-4" />
            </span>
          </div>
          <div class="mt-2 font-mono text-2xl font-bold text-amber-600">
            {{ (stats?.low_stock_count || 0) + (stats?.out_of_stock_count || 0) }}
            <span class="font-sans text-xs font-normal text-slate-500">รายการ</span>
          </div>
          <div class="mt-1 text-xs text-slate-500">
            จากคลังสินค้าทั้งหมด {{ stats?.total_products || 0 }} SKUs
          </div>
        </div>

        <div class="rounded-2xl border border-slate-200/90 bg-white p-5 shadow-2xs">
          <div class="flex items-center justify-between text-xs font-medium text-slate-500">
            <span>เวลาทำงานที่ลดลงของทีม Admin</span>
            <span class="rounded-lg bg-cyan-50 p-1.5 text-cyan-600">
              <Clock class="h-4 w-4" />
            </span>
          </div>
          <div class="mt-2 font-mono text-2xl font-bold text-slate-900">
            ~{{ stats?.estimated_minutes_saved || 0 }}
            <span class="font-sans text-xs font-normal text-slate-500">นาที</span>
          </div>
          <div class="mt-1 text-xs text-slate-500">
            ประหยัดเวลาคีย์มือเฉลี่ย 7 นาที / ออเดอร์
          </div>
        </div>
      </div>

      <!-- Success Banner -->
      <div
        v-if="successBanner"
        class="mb-6 flex items-center justify-between rounded-xl border border-emerald-200 bg-emerald-50 px-4 py-3 text-sm font-medium text-emerald-800"
      >
        <div class="flex items-center gap-2">
          <CheckCircle2 class="h-4 w-4 shrink-0 text-emerald-600" />
          <span>{{ successBanner }}</span>
        </div>
        <button @click="successBanner = ''" class="text-xs font-semibold text-emerald-700 underline">ปิด</button>
      </div>

      <!-- ==================== TAB 1: SPACIOUS AI CHAT-TO-ORDER WORKBENCH ==================== -->
      <div v-if="activeTab === 'workbench'" class="grid grid-cols-1 items-start gap-6 lg:grid-cols-12">
        <!-- Left Panel (4 cols): Clean Chat Inbox & Compact Scenario Pills -->
        <div class="rounded-2xl border border-slate-200 bg-white p-6 shadow-xs lg:col-span-4">
          <div class="mb-4 flex items-center justify-between">
            <div>
              <span class="text-[11px] font-bold uppercase tracking-wider text-indigo-600">Step 1</span>
              <h2 class="text-base font-bold text-slate-900">ข้อความแชทจากลูกค้า</h2>
            </div>
            <select
              v-model="sourceChannel"
              class="rounded-lg border border-slate-200 bg-slate-50 px-2.5 py-1.5 text-xs font-semibold text-slate-700 focus:border-indigo-500 focus:outline-none"
            >
              <option value="LINE OA">LINE OA</option>
              <option value="Facebook Page">Facebook</option>
              <option value="Email / PO">Email / PO</option>
            </select>
          </div>

          <!-- Compact Scenario Pill Selector -->
          <div class="mb-4">
            <div class="mb-2 text-xs font-medium text-slate-500">เลือกข้อความตัวอย่างเพื่อทดสอบทันที:</div>
            <div class="flex flex-wrap gap-1.5">
              <button
                v-for="preset in CHAT_PRESETS"
                :key="preset.id"
                @click="selectPreset(preset)"
                :class="[
                  'rounded-lg border px-3 py-1.5 text-xs font-semibold transition',
                  activePresetId === preset.id
                    ? 'border-indigo-600 bg-indigo-50 text-indigo-700'
                    : 'border-slate-200 bg-slate-50 text-slate-600 hover:bg-slate-100',
                ]"
              >
                {{ shortPresetNames[preset.id] || preset.label }}
              </button>
            </div>
          </div>

          <!-- Chat Textarea -->
          <textarea
            v-model="rawChatInput"
            rows="9"
            placeholder="วางข้อความแชทสั่งของจาก LINE หรือ Facebook ที่นี่..."
            class="w-full rounded-xl border border-slate-200 bg-slate-50/70 p-4 text-sm leading-relaxed text-slate-800 placeholder-slate-400 focus:border-indigo-500 focus:bg-white focus:outline-none"
          ></textarea>

          <div v-if="parseError" class="mt-2 text-xs font-medium text-rose-600">
            {{ parseError }}
          </div>

          <button
            @click="handleParseChat"
            :disabled="isParsing"
            class="mt-4 flex w-full items-center justify-center gap-2 rounded-xl bg-indigo-600 px-4 py-3 text-sm font-bold text-white shadow-sm transition hover:bg-indigo-700 disabled:opacity-50"
          >
            <RefreshCw v-if="isParsing" class="h-4 w-4 animate-spin" />
            <Sparkles v-else class="h-4 w-4" />
            {{ isParsing ? 'กำลังสกัดรายการและเช็คสต็อก...' : 'สกัดใบสั่งซื้อ & เช็คสต็อกอัตโนมัติ' }}
          </button>

          <div class="mt-4 flex items-center justify-between border-t border-slate-100 pt-3 text-xs text-slate-500">
            <span>คลังสินค้าทั้งหมด {{ products.length }} SKUs</span>
            <button
              @click="activeTab = 'inventory'"
              class="font-semibold text-indigo-600 hover:underline"
            >
              ดูสต็อกคงเหลือทั้งหมด →
            </button>
          </div>
        </div>

        <!-- Right Panel (8 cols): Clean B2B Order & Tax Invoice Sheet -->
        <div class="lg:col-span-8">
          <div
            v-if="draftOrder"
            class="rounded-2xl border border-slate-200 bg-white p-6 shadow-xs sm:p-7"
          >
            <!-- Document Header -->
            <div class="mb-6 flex flex-wrap items-start justify-between gap-4 border-b border-slate-200 pb-4">
              <div>
                <span class="text-[11px] font-bold uppercase tracking-wider text-indigo-600">Step 2</span>
                <h2 class="text-lg font-bold text-slate-900">
                  ใบสั่งซื้อร่าง & ตรวจสอบสต็อก (Draft Order Sheet)
                </h2>
                <p class="mt-0.5 text-xs text-slate-500">
                  AI Match ความมั่นใจรวม
                  <span class="font-bold text-emerald-600">{{ Math.round(draftOrder.overall_confidence * 100) }}%</span>
                  • ใช้เวลาประมวลผล {{ draftOrder.extraction_latency_ms }} ms
                </p>
              </div>

              <span
                v-if="draftOrder.has_stock_warnings"
                class="inline-flex items-center gap-1.5 rounded-full bg-amber-50 px-3.5 py-1.5 text-xs font-bold text-amber-800 ring-1 ring-amber-200"
              >
                <AlertTriangle class="h-4 w-4 text-amber-600" />
                พบรายการที่สต็อกไม่พอ กรุณาเลือกสินค้าทดแทนด้านล่าง
              </span>
              <span
                v-else
                class="inline-flex items-center gap-1.5 rounded-full bg-emerald-50 px-3.5 py-1.5 text-xs font-bold text-emerald-700 ring-1 ring-emerald-200"
              >
                <CheckCircle2 class="h-4 w-4 text-emerald-600" />
                สต็อกพร้อมส่งทุกรายการ
              </span>
            </div>

            <!-- Customer Details Section -->
            <div class="mb-6 grid grid-cols-1 gap-4 rounded-xl border border-slate-200/80 bg-slate-50/60 p-4 sm:grid-cols-3">
              <div>
                <label class="block text-xs font-semibold text-slate-600">ชื่อผู้ติดต่อ</label>
                <input
                  v-model="draftOrder.customer_name"
                  type="text"
                  class="mt-1.5 w-full rounded-lg border border-slate-200 bg-white px-3 py-2 text-sm text-slate-900 focus:border-indigo-500 focus:outline-none"
                />
              </div>
              <div>
                <label class="block text-xs font-semibold text-slate-600">ชื่อร้าน / บริษัท</label>
                <input
                  v-model="draftOrder.customer_company"
                  type="text"
                  class="mt-1.5 w-full rounded-lg border border-slate-200 bg-white px-3 py-2 text-sm text-slate-900 focus:border-indigo-500 focus:outline-none"
                />
              </div>
              <div>
                <label class="block text-xs font-semibold text-slate-600">เบอร์โทรศัพท์</label>
                <input
                  v-model="draftOrder.customer_phone"
                  type="text"
                  class="mt-1.5 w-full rounded-lg border border-slate-200 bg-white px-3 py-2 text-sm text-slate-900 focus:border-indigo-500 focus:outline-none"
                />
              </div>
              <div class="sm:col-span-2">
                <label class="block text-xs font-semibold text-slate-600">สถานที่จัดส่ง</label>
                <input
                  v-model="draftOrder.shipping_address"
                  type="text"
                  class="mt-1.5 w-full rounded-lg border border-slate-200 bg-white px-3 py-2 text-sm text-slate-900 focus:border-indigo-500 focus:outline-none"
                />
              </div>
              <div>
                <div class="flex items-center justify-between">
                  <label class="block text-xs font-semibold text-slate-600">เลขผู้เสียภาษี (13 หลัก)</label>
                  <label class="flex cursor-pointer items-center gap-1.5 text-xs font-semibold text-indigo-600">
                    <input v-model="draftOrder.needs_tax_invoice" type="checkbox" class="rounded text-indigo-600" />
                    ใบกำกับภาษี
                  </label>
                </div>
                <input
                  v-model="draftOrder.tax_id"
                  type="text"
                  placeholder="ระบุเลขผู้เสียภาษี"
                  class="mt-1.5 w-full rounded-lg border border-slate-200 bg-white px-3 py-2 font-mono text-sm text-slate-900 focus:border-indigo-500 focus:outline-none"
                />
              </div>
            </div>

            <!-- Clean Order Line-Items Table -->
            <div v-if="!draftOrder.items || draftOrder.items.length === 0" class="mb-6 rounded-xl border border-amber-200 bg-amber-50 p-5 text-center text-sm text-amber-800">
              ไม่พบรายการสินค้าที่ตรงกับคลังสินค้า กรุณาเลือกข้อความตัวอย่างทางซ้าย หรือกดเพิ่มสินค้าด้านล่างครับ
            </div>

            <div v-else class="mb-5 overflow-hidden rounded-xl border border-slate-200">
              <table class="w-full text-left text-sm">
                <thead class="border-b border-slate-200 bg-slate-50 text-xs font-semibold uppercase text-slate-500">
                  <tr>
                    <th class="px-4 py-3">รายการสินค้า (SKU)</th>
                    <th class="px-3 py-3 text-center">สถานะสต็อก</th>
                    <th class="px-3 py-3 text-right">จำนวน</th>
                    <th class="px-4 py-3 text-right">รวมเป็นเงิน</th>
                    <th class="px-3 py-3 text-center"></th>
                  </tr>
                </thead>
                <tbody class="divide-y divide-slate-200 bg-white">
                  <template v-for="(item, idx) in draftOrder.items" :key="idx">
                    <tr :class="item.stock_status !== 'IN_STOCK' ? 'bg-amber-50/40' : 'hover:bg-slate-50/60'">
                      <td class="px-4 py-3.5">
                        <div class="flex flex-wrap items-center gap-2">
                          <span class="rounded bg-indigo-50 px-2 py-0.5 font-mono text-xs font-bold text-indigo-700">
                            {{ item.matched_product.sku }}
                          </span>
                          <select
                            :value="item.matched_product.id"
                            @change="changeItemProduct(item, Number(($event.target as HTMLSelectElement).value))"
                            class="max-w-xs rounded-lg border border-slate-200 bg-white px-2.5 py-1 text-sm font-semibold text-slate-900 focus:border-indigo-500 focus:outline-none sm:max-w-md"
                          >
                            <option v-for="p in products" :key="p.id" :value="p.id">
                              {{ p.name }} (฿{{ formatCurrency(p.unit_price) }}/{{ p.unit }})
                            </option>
                          </select>
                        </div>
                        <div class="mt-1 flex items-center gap-2 text-xs text-slate-500">
                          <span>จากแชท: "{{ item.original_text }}"</span>
                          <span class="rounded bg-slate-100 px-1.5 py-0.5 text-[10px] font-semibold text-slate-600">
                            AI {{ Math.round(item.match_confidence * 100) }}%
                          </span>
                        </div>
                      </td>

                      <td class="px-3 py-3.5 text-center">
                        <span
                          v-if="item.stock_status === 'IN_STOCK'"
                          class="inline-flex items-center gap-1 rounded-full bg-emerald-50 px-2.5 py-1 text-xs font-semibold text-emerald-700"
                        >
                          <CheckCircle2 class="h-3.5 w-3.5" />
                          มี {{ item.available_stock }} {{ item.matched_product.unit }}
                        </span>
                        <span
                          v-else
                          class="inline-flex items-center gap-1 rounded-full bg-amber-100 px-2.5 py-1 text-xs font-bold text-amber-800"
                        >
                          <AlertTriangle class="h-3.5 w-3.5" />
                          เหลือ {{ item.available_stock }} {{ item.matched_product.unit }}
                        </span>
                      </td>

                      <td class="px-3 py-3.5 text-right">
                        <div class="inline-flex items-center gap-1.5">
                          <input
                            v-model.number="item.requested_qty"
                            @input="recalculateDraftTotals"
                            type="number"
                            min="1"
                            class="w-16 rounded-lg border border-slate-300 bg-white px-2 py-1 text-right font-mono text-sm font-bold text-slate-900 focus:border-indigo-500 focus:outline-none"
                          />
                          <span class="text-xs text-slate-500">{{ item.matched_product.unit }}</span>
                        </div>
                      </td>

                      <td class="px-4 py-3.5 text-right font-mono text-sm font-bold text-slate-900">
                        ฿{{ formatCurrency(item.line_total) }}
                      </td>

                      <td class="px-3 py-3.5 text-center">
                        <button
                          @click="removeDraftItem(idx)"
                          class="rounded-lg p-1.5 text-slate-400 hover:bg-rose-50 hover:text-rose-600"
                          title="ลบรายการนี้"
                        >
                          <Trash2 class="h-4 w-4" />
                        </button>
                      </td>
                    </tr>

                    <!-- Inline Remediation Strip ONLY when stock is insufficient -->
                    <tr v-if="item.stock_status !== 'IN_STOCK'" class="bg-amber-50/90">
                      <td colspan="5" class="px-4 py-2.5">
                        <div class="flex flex-wrap items-center justify-between gap-2 text-xs">
                          <span class="font-semibold text-amber-900">
                            ⚠️ สต็อกไม่พอสำหรับคำสั่งซื้อ ({{ item.requested_qty }} {{ item.matched_product.unit }}) — เลือกวิธีแก้ไขได้ในคลิกเดียว:
                          </span>
                          <div class="flex flex-wrap items-center gap-2">
                            <button
                              v-if="item.available_stock > 0"
                              @click="adjustQtyToAvailable(item)"
                              class="rounded-lg border border-amber-300 bg-white px-3 py-1 font-semibold text-amber-900 shadow-2xs hover:bg-amber-100"
                            >
                              ปรับจำนวนเป็น {{ item.available_stock }} {{ item.matched_product.unit }}
                            </button>
                            <button
                              v-if="item.substitute_product"
                              @click="swapWithSubstitute(item)"
                              class="inline-flex items-center gap-1.5 rounded-lg bg-amber-600 px-3 py-1 font-bold text-white shadow-2xs hover:bg-amber-700"
                            >
                              <ArrowRightLeft class="h-3.5 w-3.5" />
                              สลับใช้รุ่นทดแทน: {{ item.substitute_product.name }} (มี {{ item.substitute_product.stock }} {{ item.substitute_product.unit }})
                            </button>
                          </div>
                        </div>
                      </td>
                    </tr>
                  </template>
                </tbody>
              </table>
            </div>

            <!-- Quick Add Item Bar -->
            <div class="mb-6 flex flex-wrap items-center gap-2 rounded-xl border border-dashed border-slate-300 bg-slate-50/60 p-3">
              <span class="text-xs font-semibold text-slate-500">เพิ่มรายการสินค้า:</span>
              <select
                v-model="manualProductId"
                class="flex-1 rounded-lg border border-slate-200 bg-white px-3 py-1.5 text-xs font-medium text-slate-800"
              >
                <option v-for="p in products" :key="p.id" :value="p.id">
                  [{{ p.sku }}] {{ p.name }} — คงเหลือ {{ p.stock }} {{ p.unit }} (฿{{ formatCurrency(p.unit_price) }})
                </option>
              </select>
              <input
                v-model.number="manualQty"
                type="number"
                min="1"
                class="w-16 rounded-lg border border-slate-200 bg-white px-2.5 py-1.5 text-right font-mono text-xs font-bold text-slate-900"
              />
              <button
                @click="addManualDraftItem"
                class="inline-flex items-center gap-1 rounded-lg border border-slate-200 bg-white px-3 py-1.5 text-xs font-semibold text-slate-700 shadow-2xs hover:bg-slate-100"
              >
                <Plus class="h-3.5 w-3.5" />
                เพิ่มลงบิล
              </button>
            </div>

            <!-- Totals & Notes Footer -->
            <div class="grid grid-cols-1 gap-6 border-t border-slate-200 pt-5 sm:grid-cols-12">
              <div class="space-y-2 sm:col-span-6">
                <label class="block text-xs font-semibold text-slate-600">หมายเหตุท้ายบิล / การจัดส่ง</label>
                <input
                  v-model="draftOrder.notes"
                  type="text"
                  placeholder="ระบุหมายเหตุเพิ่มเติม..."
                  class="w-full rounded-lg border border-slate-200 bg-slate-50 px-3 py-2 text-xs text-slate-800 focus:border-indigo-500 focus:bg-white focus:outline-none"
                />
                <div class="font-mono text-[11px] text-slate-400">
                  Idempotency-Key: {{ currentIdempotencyKey }}
                </div>
              </div>

              <div class="space-y-2 rounded-xl border border-slate-200 bg-slate-50/70 p-4 sm:col-span-6">
                <div class="flex justify-between text-xs text-slate-600">
                  <span>ยอดรวมก่อนภาษี (Subtotal)</span>
                  <span class="font-mono font-medium text-slate-900">฿{{ formatCurrency(draftOrder.sub_total) }}</span>
                </div>
                <div class="flex justify-between text-xs text-slate-600">
                  <span>ภาษีมูลค่าเพิ่ม (VAT 7%)</span>
                  <span class="font-mono font-medium text-slate-900">฿{{ formatCurrency(draftOrder.vat_amount) }}</span>
                </div>
                <div class="flex justify-between border-t border-slate-200 pt-2 text-base font-bold text-indigo-700">
                  <span>ยอดชำระสุทธิ (Grand Total)</span>
                  <span class="font-mono">฿{{ formatCurrency(draftOrder.grand_total) }}</span>
                </div>
              </div>
            </div>

            <div v-if="confirmError" class="mt-4 rounded-xl border border-rose-200 bg-rose-50 p-3 text-xs font-medium text-rose-700">
              {{ confirmError }}
            </div>

            <!-- Action Buttons -->
            <div class="mt-5 flex flex-col gap-3 sm:flex-row">
              <button
                @click="handleCopyDraftForLine"
                :disabled="!draftOrder.items || draftOrder.items.length === 0"
                class="inline-flex items-center justify-center gap-2 rounded-xl border border-slate-200 bg-white px-4 py-3.5 text-xs font-bold text-slate-700 shadow-2xs transition hover:bg-slate-50 disabled:opacity-50"
              >
                <Copy class="h-4 w-4 text-indigo-600" />
                {{ copiedDraftLine ? 'คัดลอกข้อความสรุปบิลแล้ว!' : 'คัดลอกสรุปบิลส่งกลับ LINE' }}
              </button>

              <button
                @click="handleConfirmOrder"
                :disabled="isConfirming || draftOrder.has_stock_warnings || !draftOrder.items || draftOrder.items.length === 0"
                class="flex flex-1 items-center justify-center gap-2 rounded-xl bg-emerald-600 px-5 py-3.5 text-sm font-bold text-white shadow-sm transition hover:bg-emerald-700 disabled:cursor-not-allowed disabled:bg-slate-200 disabled:text-slate-400"
              >
                <CheckCircle2 class="h-4 w-4" />
                {{
                  draftOrder.has_stock_warnings
                    ? 'กรุณาปรับจำนวนหรือสลับสินค้าทดแทนก่อนยืนยัน'
                    : isConfirming
                      ? 'กำลังบันทึกและล็อกสต็อก...'
                      : 'ยืนยันใบสั่งซื้อ & ตัดสต็อกทันที (Confirm Order)'
                }}
              </button>
            </div>
          </div>
        </div>
      </div>

      <!-- ==================== TAB 2: INVENTORY & AUDIT LEDGER ==================== -->
      <div v-if="activeTab === 'inventory'" class="space-y-6">
        <ConcurrencySimulator :products="products" @refresh="loadAllData" />

        <div class="rounded-2xl border border-slate-200 bg-white p-6 shadow-xs">
          <div class="mb-5 flex flex-wrap items-center justify-between gap-3">
            <div>
              <h2 class="text-base font-bold text-slate-900">คลังสินค้า B2B และเกณฑ์แจ้งเตือนสต็อกขั้นต่ำ (SKU Catalog)</h2>
              <p class="text-xs text-slate-500">
                สามารถกดปุ่ม "+10 เติมสต็อก" เพื่อเพิ่มสต็อกสินค้าและบันทึกลง Audit Ledger ได้ทันที
              </p>
            </div>

            <div class="flex flex-wrap items-center gap-2">
              <div class="relative">
                <Search class="absolute left-3 top-2.5 h-3.5 w-3.5 text-slate-400" />
                <input
                  v-model="searchQuery"
                  type="text"
                  placeholder="ค้นหา SKU, ชื่อสินค้า..."
                  class="rounded-xl border border-slate-200 bg-slate-50 pl-8 pr-3 py-1.5 text-xs text-slate-900 focus:border-indigo-500 focus:bg-white focus:outline-none"
                />
              </div>

              <select
                v-model="selectedCategory"
                class="rounded-xl border border-slate-200 bg-slate-50 px-3 py-1.5 text-xs font-medium text-slate-700"
              >
                <option v-for="cat in categories" :key="cat" :value="cat">
                  หมวดหมู่: {{ cat }}
                </option>
              </select>

              <button
                @click="exportProductsToCsv(filteredProducts)"
                class="inline-flex items-center gap-1.5 rounded-xl border border-slate-200 bg-white px-3 py-1.5 text-xs font-semibold text-slate-700 shadow-2xs hover:bg-slate-50"
              >
                <Download class="h-3.5 w-3.5 text-indigo-600" />
                Export CSV
              </button>
            </div>
          </div>

          <div class="overflow-x-auto rounded-xl border border-slate-200">
            <table class="w-full text-left text-xs">
              <thead class="border-b border-slate-200 bg-slate-50 font-semibold uppercase text-slate-500">
                <tr>
                  <th class="px-4 py-3">รหัส SKU</th>
                  <th class="px-4 py-3">ชื่อสินค้า & คำเรียกในแชท (Aliases)</th>
                  <th class="px-4 py-3">หมวดหมู่</th>
                  <th class="px-4 py-3 text-right">ราคา/หน่วย</th>
                  <th class="px-4 py-3 text-right">สต็อกคงเหลือ</th>
                  <th class="px-4 py-3 text-center">สถานะ</th>
                  <th class="px-4 py-3 text-right">เติมสต็อก</th>
                </tr>
              </thead>
              <tbody class="divide-y divide-slate-200 bg-white">
                <tr v-for="prod in filteredProducts" :key="prod.id" class="hover:bg-slate-50/70">
                  <td class="px-4 py-3.5 font-mono font-bold text-indigo-600">{{ prod.sku }}</td>
                  <td class="px-4 py-3.5">
                    <div class="font-semibold text-slate-900">{{ prod.name }}</div>
                    <div class="mt-0.5 text-[11px] text-slate-500">คำพ้อง: {{ prod.aliases }}</div>
                  </td>
                  <td class="px-4 py-3.5 text-slate-600">{{ prod.category }}</td>
                  <td class="px-4 py-3.5 text-right font-mono font-medium text-slate-700">
                    ฿{{ formatCurrency(prod.unit_price) }} / {{ prod.unit }}
                  </td>
                  <td class="px-4 py-3.5 text-right font-mono text-sm font-bold text-slate-900">
                    {{ prod.stock }} {{ prod.unit }}
                  </td>
                  <td class="px-4 py-3.5 text-center">
                    <span
                      v-if="prod.stock <= prod.min_stock"
                      class="inline-flex items-center gap-1 rounded-full bg-amber-100 px-2.5 py-0.5 text-[11px] font-semibold text-amber-800"
                    >
                      <AlertTriangle class="h-3 w-3" />
                      ต่ำกว่าเกณฑ์ ({{ prod.min_stock }})
                    </span>
                    <span
                      v-else
                      class="inline-flex items-center gap-1 rounded-full bg-emerald-50 px-2.5 py-0.5 text-[11px] font-semibold text-emerald-700"
                    >
                      พร้อมขาย
                    </span>
                  </td>
                  <td class="px-4 py-3.5 text-right">
                    <button
                      @click="handleQuickRestock(prod, 10)"
                      :disabled="restockingId === prod.id"
                      class="inline-flex items-center gap-1 rounded-lg border border-emerald-200 bg-emerald-50 px-2.5 py-1 text-xs font-semibold text-emerald-700 hover:bg-emerald-100 disabled:opacity-50"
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
        <div class="rounded-2xl border border-slate-200 bg-white p-6 shadow-xs">
          <h3 class="mb-4 text-sm font-bold text-slate-900">
            สมุดบัญชีความเคลื่อนไหวสต็อก (Stock Movement Audit Ledger)
          </h3>
          <div
            v-if="!stats?.recent_movements || stats.recent_movements.length === 0"
            class="rounded-xl border border-slate-200 bg-slate-50 p-6 text-center text-xs text-slate-500"
          >
            ยังไม่มีประวัติความเคลื่อนไหวสต็อก
          </div>
          <div v-else class="overflow-x-auto rounded-xl border border-slate-200">
            <table class="w-full text-left text-xs">
              <thead class="border-b border-slate-200 bg-slate-50 font-semibold uppercase text-slate-500">
                <tr>
                  <th class="px-4 py-3">เวลา</th>
                  <th class="px-4 py-3">SKU</th>
                  <th class="px-4 py-3">สินค้า</th>
                  <th class="px-4 py-3 text-right">เปลี่ยนแปลง</th>
                  <th class="px-4 py-3 text-right">คงเหลือสุทธิ</th>
                  <th class="px-4 py-3">อ้างอิง / สาเหตุ</th>
                </tr>
              </thead>
              <tbody class="divide-y divide-slate-200 bg-white">
                <tr v-for="mov in stats.recent_movements" :key="mov.id">
                  <td class="px-4 py-3 text-slate-500">{{ formatDate(mov.created_at) }}</td>
                  <td class="px-4 py-3 font-mono font-bold text-indigo-600">{{ mov.sku }}</td>
                  <td class="px-4 py-3 font-medium text-slate-900">{{ mov.product_name }}</td>
                  <td
                    :class="[
                      'px-4 py-3 text-right font-mono font-bold',
                      mov.change_qty < 0 ? 'text-rose-600' : 'text-emerald-600',
                    ]"
                  >
                    {{ mov.change_qty > 0 ? `+${mov.change_qty}` : mov.change_qty }}
                  </td>
                  <td class="px-4 py-3 text-right font-mono font-semibold text-slate-800">{{ mov.balance_after }}</td>
                  <td class="px-4 py-3 text-slate-600">
                    <span class="font-mono font-semibold text-indigo-600">{{ mov.reference_id }}</span> • {{ mov.reason }}
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
      </div>

      <!-- ==================== TAB 3: CONFIRMED ORDERS & TAX INVOICES ==================== -->
      <div v-if="activeTab === 'orders'" class="rounded-2xl border border-slate-200 bg-white p-6 shadow-xs">
        <div class="mb-5 flex flex-wrap items-center justify-between gap-2">
          <div>
            <h2 class="text-base font-bold text-slate-900">ประวัติใบสั่งซื้อและใบกำกับภาษี (Order History)</h2>
            <p class="text-xs text-slate-500">คลิกที่ปุ่ม "ดูใบกำกับภาษี" เพื่อเปิดเอกสาร สั่งพิมพ์ หรือกดยกเลิกบิลเพื่อคืนสต็อก</p>
          </div>
          <button
            v-if="orders.length > 0"
            @click="exportOrdersToCsv(orders)"
            class="inline-flex items-center gap-1.5 rounded-xl border border-slate-200 bg-white px-3.5 py-2 text-xs font-semibold text-slate-700 shadow-2xs hover:bg-slate-50"
          >
            <Download class="h-3.5 w-3.5 text-indigo-600" />
            Export ประวัติใบสั่งซื้อ (.CSV)
          </button>
        </div>

        <div
          v-if="orders.length === 0"
          class="rounded-xl border border-slate-200 bg-slate-50 p-8 text-center text-sm text-slate-500"
        >
          ยังไม่มีคำสั่งซื้อที่ยืนยันแล้ว
        </div>

        <div v-else class="space-y-3">
          <div
            v-for="ord in orders"
            :key="ord.id"
            class="flex flex-wrap items-center justify-between gap-4 rounded-xl border border-slate-200 bg-white p-4 transition hover:border-slate-300 hover:shadow-2xs"
          >
            <div class="space-y-1">
              <div class="flex flex-wrap items-center gap-2">
                <span class="font-mono text-sm font-bold text-indigo-600">{{ ord.order_number }}</span>
                <span class="rounded-full bg-slate-100 px-2.5 py-0.5 text-[11px] font-medium text-slate-700">
                  {{ ord.source_channel }}
                </span>
                <span
                  v-if="ord.status === 'CANCELLED'"
                  class="rounded-full bg-rose-50 px-2.5 py-0.5 text-[11px] font-semibold text-rose-700 ring-1 ring-rose-200"
                >
                  ยกเลิกบิล & คืนสต็อกแล้ว
                </span>
                <span
                  v-else
                  class="rounded-full bg-emerald-50 px-2.5 py-0.5 text-[11px] font-semibold text-emerald-700 ring-1 ring-emerald-200"
                >
                  ยืนยันตัดสต็อกแล้ว
                </span>
                <span
                  v-if="ord.needs_tax_invoice"
                  class="rounded-full bg-indigo-50 px-2.5 py-0.5 text-[11px] font-medium text-indigo-700"
                >
                  ใบกำกับภาษี
                </span>
              </div>
              <div class="text-sm font-bold text-slate-900">
                {{ ord.customer_name }} ({{ ord.customer_company || 'ลูกค้าทั่วไป' }})
              </div>
              <div class="text-xs text-slate-500">
                วันที่: {{ formatDate(ord.created_at) }} • จำนวน {{ ord.items?.length || 0 }} รายการ • จัดส่ง:
                {{ ord.shipping_address }}
              </div>
            </div>

            <div class="flex items-center gap-3">
              <div class="text-right">
                <div class="text-xs text-slate-500">ยอดสุทธิ (รวม VAT)</div>
                <div class="font-mono text-base font-bold text-slate-900">฿{{ formatCurrency(ord.grand_total) }}</div>
              </div>

              <button
                v-if="ord.status !== 'CANCELLED'"
                @click="handleCancelOrder(ord.id)"
                class="inline-flex items-center gap-1.5 rounded-xl border border-rose-200 bg-rose-50 px-3 py-2 text-xs font-semibold text-rose-700 hover:bg-rose-100"
              >
                <Ban class="h-3.5 w-3.5" />
                ยกเลิกบิล
              </button>

              <button
                @click="selectedInvoiceOrder = ord"
                class="inline-flex items-center gap-1.5 rounded-xl bg-indigo-600 px-3.5 py-2 text-xs font-semibold text-white shadow-2xs hover:bg-indigo-700"
              >
                <Package class="h-4 w-4" />
                ดูใบกำกับภาษี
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
