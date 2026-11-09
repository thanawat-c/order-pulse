<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import {
  Sparkles,
  AlertTriangle,
  CheckCircle2,
  ArrowRightLeft,
  Plus,
  Trash2,
  RefreshCw,
  Search,
  MessageSquareText,
  Layers,
  Receipt,
  RotateCcw,
  Ban,
  Copy,
  Download,
  Send,
} from 'lucide-vue-next'
import { api } from './services/api'
import { CHAT_PRESETS } from './data/presets'
import {
  buildLineDraftSummary,
  exportOrdersToCsv,
  exportProductsToCsv,
} from './utils/export'
import type {
  ChatMessage,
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

const stats = ref<DashboardStats | null>(null)
const products = ref<Product[]>([])
const orders = ref<Order[]>([])
const inboxMessages = ref<ChatMessage[]>([])
const activeInboxId = ref<number | undefined>(undefined)
const loadingInit = ref(false)

const showWebhookSim = ref(false)
const simSenderName = ref('คุณวรพล (บจก. สยามเทค)')
const simChannel = ref('LINE OA')
const simText = ref(
  `คุณวรพล บริษัท สยามเทค จำกัด โทร 082-333-4444
สั่งของด่วนครับ:
- สายแลน cat6 10 เมตร 4 เส้น
- เครื่องสำรองไฟ ups 1 เครื่อง
ส่งที่ 55 ถ.พระราม 9 ห้วยขวาง กทม. 10310
ขอใบกำกับภาษี เลขผู้เสียภาษี 0105562223334`
)
const isSendingWebhook = ref(false)

const searchQuery = ref('')
const selectedCategory = ref('ALL')
const restockingId = ref<number | null>(null)

const rawChatInput = ref(CHAT_PRESETS[0].text)
const sourceChannel = ref('LINE OA')
const isParsing = ref(false)
const isConfirming = ref(false)
const parseError = ref('')
const confirmError = ref('')
const successBanner = ref('')

const draftOrder = ref<ParseOrderResult | null>(null)
const currentIdempotencyKey = ref('')
const selectedInvoiceOrder = ref<Order | null>(null)
const copiedDraftLine = ref(false)

const manualProductId = ref<number>(0)
const manualQty = ref<number>(1)

const shortPresetNames: Record<string, string> = {
  'office-it-urgent': 'ตัวอย่าง 1: สั่งปกติ',
  'out-of-stock-substitute': 'ตัวอย่าง 2: ของหมด/สลับรุ่น',
  'pos-retail-branch': 'ตัวอย่าง 3: ร้านค้าปลีก',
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
    const [statsData, productsData, ordersData, inboxData] = await Promise.all([
      api.getStats(),
      api.getProducts(),
      api.getOrders(),
      api.getInboxMessages(),
    ])
    stats.value = statsData
    products.value = productsData
    orders.value = ordersData
    inboxMessages.value = inboxData
    if (productsData.length > 0 && !manualProductId.value) {
      manualProductId.value = productsData[0].id
    }
    if (inboxData.length > 0 && !activeInboxId.value) {
      const firstPending = inboxData.find((m) => m.status === 'PENDING') || inboxData[0]
      activeInboxId.value = firstPending.id
      rawChatInput.value = firstPending.raw_text
      sourceChannel.value = firstPending.channel
    }
  } catch (err: any) {
    parseError.value = err.message || 'ไม่สามารถเชื่อมต่อเซิร์ฟเวอร์ได้'
  } finally {
    loadingInit.value = false
  }
}

function selectInboxMessage(msg: ChatMessage) {
  activeInboxId.value = msg.id
  rawChatInput.value = msg.raw_text
  sourceChannel.value = msg.channel
  parseError.value = ''
  confirmError.value = ''
  handleParseChat()
}

async function handleSendWebhookSim() {
  if (!simText.value.trim()) return
  isSendingWebhook.value = true
  try {
    const newMsg = await api.sendWebhookMessage({
      sender_name: simSenderName.value,
      channel: simChannel.value,
      text: simText.value,
    })
    await loadAllData()
    showWebhookSim.value = false
    selectInboxMessage(newMsg)
    successBanner.value = `ได้รับแชทใหม่จาก ${newMsg.sender_name} ผ่าน Webhook แล้ว`
  } catch (err: any) {
    parseError.value = err.message || 'ไม่สามารถส่ง Webhook ได้'
  } finally {
    isSendingWebhook.value = false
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
    parseError.value = 'กรุณากรอกข้อความแชท'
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
    parseError.value = err.message || 'ไม่สามารถสกัดออเดอร์ได้'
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
  item.match_reason = 'Swapped'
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
  item.match_reason = 'Manual'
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
    original_text: found.name,
    requested_qty: qty,
    matched_product: found,
    match_confidence: 1.0,
    match_reason: 'Manual',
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
      inbox_message_id: activeInboxId.value,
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
    successBanner.value = `ยืนยันใบสั่งซื้อ ${res.order.order_number} เรียบร้อยแล้ว`
  } catch (err: any) {
    confirmError.value = err.message || 'ไม่สามารถยืนยันคำสั่งซื้อได้'
  } finally {
    isConfirming.value = false
  }
}

async function handleQuickRestock(product: Product, amount = 10) {
  restockingId.value = product.id
  try {
    await api.restockProduct(product.id, amount, 'เติมสต็อก')
    await loadAllData()
    if (draftOrder.value) {
      recalculateDraftTotals()
    }
  } catch (err: any) {
    alert(err.message || 'เกิดข้อผิดพลาด')
  } finally {
    restockingId.value = null
  }
}

async function handleResetDemo() {
  loadingInit.value = true
  try {
    activeInboxId.value = undefined
    await api.resetDemoData()
    await loadAllData()
    await handleParseChat()
    successBanner.value = 'รีเซ็ตข้อมูลกลับเป็นค่าเริ่มต้นแล้ว'
  } finally {
    loadingInit.value = false
  }
}

async function handleCancelOrder(orderId: number) {
  try {
    const cancelled = await api.cancelOrder(orderId, 'ยกเลิกบิลและคืนสต็อก')
    await loadAllData()
    if (draftOrder.value) {
      recalculateDraftTotals()
    }
    if (selectedInvoiceOrder.value && selectedInvoiceOrder.value.id === orderId) {
      selectedInvoiceOrder.value = cancelled
    }
    successBanner.value = `ยกเลิกบิล ${cancelled.order_number} และคืนสต็อกแล้ว`
  } catch (err: any) {
    alert(err.message || 'ไม่สามารถยกเลิกบิลได้')
  }
}

onMounted(async () => {
  await loadAllData()
  await handleParseChat()
})
</script>

<template>
  <div class="min-h-screen bg-slate-50 text-slate-900">
    <!-- Minimal Header -->
    <header class="sticky top-0 z-30 border-b border-slate-200 bg-white/95 backdrop-blur-xs">
      <div class="mx-auto flex max-w-6xl items-center justify-between gap-2 px-4 py-3 sm:px-6">
        <div class="flex items-center gap-2.5">
          <div class="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg bg-indigo-600 text-white">
            <Sparkles class="h-4 w-4" />
          </div>
          <span class="text-base font-bold tracking-tight text-slate-900">OrderPulse</span>
        </div>

        <nav class="flex items-center rounded-lg bg-slate-100 p-1">
          <button
            @click="activeTab = 'workbench'"
            :class="[
              'flex items-center gap-1.5 rounded-md px-3 py-1.5 text-xs font-semibold transition',
              activeTab === 'workbench' ? 'bg-white text-slate-900 shadow-2xs' : 'text-slate-600 hover:text-slate-900',
            ]"
          >
            <MessageSquareText class="h-3.5 w-3.5" />
            <span>สร้างออเดอร์</span>
          </button>
          <button
            @click="activeTab = 'inventory'"
            :class="[
              'flex items-center gap-1.5 rounded-md px-3 py-1.5 text-xs font-semibold transition',
              activeTab === 'inventory' ? 'bg-white text-slate-900 shadow-2xs' : 'text-slate-600 hover:text-slate-900',
            ]"
          >
            <Layers class="h-3.5 w-3.5" />
            <span>คลังสินค้า</span>
            <span
              v-if="stats && stats.low_stock_count > 0"
              class="rounded-full bg-amber-100 px-1.5 text-[10px] font-bold text-amber-800"
            >
              {{ stats.low_stock_count }}
            </span>
          </button>
          <button
            @click="activeTab = 'orders'"
            :class="[
              'flex items-center gap-1.5 rounded-md px-3 py-1.5 text-xs font-semibold transition',
              activeTab === 'orders' ? 'bg-white text-slate-900 shadow-2xs' : 'text-slate-600 hover:text-slate-900',
            ]"
          >
            <Receipt class="h-3.5 w-3.5" />
            <span>ประวัติบิล ({{ orders.length }})</span>
          </button>
        </nav>

        <button
          @click="handleResetDemo"
          title="รีเซ็ตข้อมูล"
          class="inline-flex items-center gap-1.5 rounded-lg border border-slate-200 bg-white px-2.5 py-1.5 text-xs font-medium text-slate-600 hover:bg-slate-50"
        >
          <RotateCcw class="h-3.5 w-3.5" />
          <span class="hidden sm:inline">รีเซ็ต</span>
        </button>
      </div>
    </header>

    <main class="mx-auto max-w-6xl px-4 py-5 sm:px-6">
      <!-- Compact Summary Strip -->
      <div class="mb-5 grid grid-cols-2 gap-3 sm:grid-cols-4">
        <div class="rounded-xl border border-slate-200 bg-white px-4 py-3">
          <div class="text-xs text-slate-500">ยอดขายสุทธิ</div>
          <div class="mt-0.5 font-mono text-lg font-bold text-slate-900 sm:text-xl">
            ฿{{ formatCurrency(stats?.total_revenue || 0) }}
          </div>
        </div>
        <div class="rounded-xl border border-slate-200 bg-white px-4 py-3">
          <div class="text-xs text-slate-500">ออเดอร์ยืนยันแล้ว</div>
          <div class="mt-0.5 font-mono text-lg font-bold text-slate-900 sm:text-xl">
            {{ stats?.total_orders || 0 }} <span class="font-sans text-xs font-normal text-slate-400">บิล</span>
          </div>
        </div>
        <div class="rounded-xl border border-slate-200 bg-white px-4 py-3">
          <div class="text-xs text-slate-500">สินค้าในคลัง</div>
          <div class="mt-0.5 font-mono text-lg font-bold text-slate-900 sm:text-xl">
            {{ stats?.total_products || 0 }} <span class="font-sans text-xs font-normal text-slate-400">รายการ</span>
          </div>
        </div>
        <div class="rounded-xl border border-slate-200 bg-white px-4 py-3">
          <div class="text-xs text-slate-500">สต็อกใกล้หมด / หมด</div>
          <div class="mt-0.5 font-mono text-lg font-bold text-amber-600 sm:text-xl">
            {{ (stats?.low_stock_count || 0) + (stats?.out_of_stock_count || 0) }}
            <span class="font-sans text-xs font-normal text-slate-400">รายการ</span>
          </div>
        </div>
      </div>

      <!-- Notification Banner -->
      <div
        v-if="successBanner"
        class="mb-5 flex items-center justify-between rounded-xl border border-emerald-200 bg-emerald-50 px-4 py-2.5 text-xs sm:text-sm font-medium text-emerald-800"
      >
        <div class="flex items-center gap-2">
          <CheckCircle2 class="h-4 w-4 shrink-0 text-emerald-600" />
          <span>{{ successBanner }}</span>
        </div>
        <button @click="successBanner = ''" class="text-xs text-emerald-700 underline">ปิด</button>
      </div>

      <!-- ==================== TAB 1: WORKBENCH ==================== -->
      <div v-if="activeTab === 'workbench'" class="grid grid-cols-1 items-start gap-5 lg:grid-cols-12">
        <!-- Left Column: Incoming Webhook Inbox & Chat Input (5 cols on lg) -->
        <div class="min-w-0 rounded-xl border border-slate-200 bg-white p-4 sm:p-5 lg:col-span-5">
          <div class="mb-3 flex items-center justify-between gap-2">
            <div>
              <h2 class="text-sm font-bold text-slate-900">แชทสั่งซื้อจากลูกค้า (Webhook)</h2>
              <p class="text-[11px] text-slate-500">เลือกแชทจากคิว หรือวางข้อความแชทเพื่อให้ AI สกัดใบสั่งซื้อ</p>
            </div>
            <button
              @click="showWebhookSim = !showWebhookSim"
              class="inline-flex shrink-0 items-center gap-1 rounded-lg border border-emerald-200 bg-emerald-50 px-2.5 py-1.5 text-xs font-semibold text-emerald-700 hover:bg-emerald-100"
            >
              <Send class="h-3 w-3" />
              {{ showWebhookSim ? 'ปิด' : '+ จำลองทัก LINE' }}
            </button>
          </div>

          <!-- Simulate Incoming Webhook Panel -->
          <div
            v-if="showWebhookSim"
            class="mb-3.5 space-y-2.5 rounded-xl border border-emerald-200 bg-emerald-50/50 p-3"
          >
            <div class="flex items-center justify-between text-xs font-semibold text-emerald-900">
              <span>จำลองลูกค้าส่งข้อความเข้า Webhook (`/api/v1/webhooks/line`)</span>
            </div>
            <div class="grid grid-cols-1 gap-2 sm:grid-cols-3">
              <input
                v-model="simSenderName"
                type="text"
                placeholder="ชื่อผู้ส่ง..."
                class="rounded-lg border border-slate-200 bg-white px-2.5 py-1.5 text-xs text-slate-900 sm:col-span-2"
              />
              <select
                v-model="simChannel"
                class="rounded-lg border border-slate-200 bg-white px-2 py-1.5 text-xs text-slate-700"
              >
                <option value="LINE OA">LINE OA</option>
                <option value="Facebook Page">Facebook</option>
              </select>
            </div>
            <textarea
              v-model="simText"
              rows="4"
              class="w-full rounded-lg border border-slate-200 bg-white p-2.5 text-xs leading-relaxed text-slate-800"
            ></textarea>
            <button
              @click="handleSendWebhookSim"
              :disabled="isSendingWebhook"
              class="flex w-full items-center justify-center gap-1.5 rounded-lg bg-emerald-600 px-3 py-2 text-xs font-semibold text-white hover:bg-emerald-700 disabled:opacity-50"
            >
              <Send class="h-3.5 w-3.5" />
              {{ isSendingWebhook ? 'กำลังส่งเข้า Webhook...' : 'ส่งข้อความเข้า Inbox (ยังไม่ตัดสต็อก)' }}
            </button>
          </div>

          <!-- Incoming Webhook Queue -->
          <div class="mb-3 max-h-48 space-y-1.5 overflow-y-auto pr-0.5">
            <button
              v-for="msg in inboxMessages"
              :key="msg.id"
              @click="selectInboxMessage(msg)"
              :class="[
                'w-full rounded-xl border p-2.5 text-left transition',
                activeInboxId === msg.id
                  ? 'border-indigo-600 bg-indigo-50/50'
                  : 'border-slate-200 bg-white hover:bg-slate-50',
              ]"
            >
              <div class="flex items-center justify-between gap-2">
                <div class="flex min-w-0 items-center gap-1.5">
                  <span
                    :class="[
                      'shrink-0 rounded px-1.5 py-0.5 text-[10px] font-bold',
                      msg.channel.includes('LINE')
                        ? 'bg-emerald-100 text-emerald-800'
                        : 'bg-blue-100 text-blue-800',
                    ]"
                  >
                    {{ msg.channel.includes('LINE') ? 'LINE' : 'FB' }}
                  </span>
                  <span class="truncate text-xs font-semibold text-slate-900">{{ msg.sender_name }}</span>
                </div>
                <span
                  v-if="msg.status === 'PROCESSED'"
                  class="shrink-0 rounded-full bg-emerald-50 px-2 py-0.5 text-[10px] font-semibold text-emerald-700"
                >
                  ออกบิลแล้ว
                </span>
                <span
                  v-else
                  class="shrink-0 rounded-full bg-amber-50 px-2 py-0.5 text-[10px] font-semibold text-amber-700"
                >
                  รอตรวจ
                </span>
              </div>
              <p class="mt-1 truncate text-xs text-slate-500">{{ msg.raw_text }}</p>
            </button>
          </div>

          <!-- Editable Chat Textarea -->
          <div class="mb-1.5 flex items-center justify-between text-xs text-slate-500">
            <span>ข้อความที่เลือก (แก้ไขหรือวางข้อความใหม่ได้)</span>
            <span class="font-medium text-slate-600">{{ sourceChannel }}</span>
          </div>
          <textarea
            v-model="rawChatInput"
            rows="6"
            placeholder="วางข้อความแชทลูกค้าที่นี่..."
            class="w-full rounded-xl border border-slate-200 bg-slate-50 p-3 text-sm leading-relaxed text-slate-800 placeholder-slate-400 focus:border-indigo-500 focus:bg-white focus:outline-none"
          ></textarea>

          <div v-if="parseError" class="mt-2 text-xs text-rose-600">{{ parseError }}</div>

          <button
            @click="handleParseChat"
            :disabled="isParsing"
            class="mt-3 flex w-full items-center justify-center gap-2 rounded-xl bg-indigo-600 px-4 py-2.5 text-sm font-semibold text-white transition hover:bg-indigo-700 disabled:opacity-50"
          >
            <RefreshCw v-if="isParsing" class="h-4 w-4 animate-spin" />
            <Sparkles v-else class="h-4 w-4" />
            {{ isParsing ? 'กำลังวิเคราะห์...' : 'สกัดรายการสั่งซื้อ' }}
          </button>
        </div>

        <!-- Right Column: Draft Order (7 cols on lg) -->
        <div class="min-w-0 lg:col-span-7">
          <div v-if="draftOrder" class="rounded-xl border border-slate-200 bg-white p-4 sm:p-5">
            <!-- Header -->
            <div class="mb-4 flex flex-wrap items-center justify-between gap-2 border-b border-slate-100 pb-3">
              <h2 class="text-sm font-bold text-slate-900">ใบสั่งซื้อ</h2>
              <span
                v-if="draftOrder.has_stock_warnings"
                class="inline-flex items-center gap-1 rounded-full bg-amber-50 px-2.5 py-1 text-xs font-semibold text-amber-800 ring-1 ring-amber-200"
              >
                <AlertTriangle class="h-3.5 w-3.5 text-amber-600" />
                สต็อกไม่พอบางรายการ
              </span>
              <span
                v-else
                class="inline-flex items-center gap-1 rounded-full bg-emerald-50 px-2.5 py-1 text-xs font-semibold text-emerald-700 ring-1 ring-emerald-200"
              >
                <CheckCircle2 class="h-3.5 w-3.5 text-emerald-600" />
                พร้อมส่งทุกรายการ
              </span>
            </div>

            <!-- Customer Form -->
            <div class="mb-4 grid grid-cols-1 gap-3 sm:grid-cols-3">
              <div>
                <label class="block text-xs text-slate-500">ผู้ติดต่อ</label>
                <input
                  v-model="draftOrder.customer_name"
                  type="text"
                  class="mt-1 w-full rounded-lg border border-slate-200 px-3 py-1.5 text-sm text-slate-900 focus:border-indigo-500 focus:outline-none"
                />
              </div>
              <div>
                <label class="block text-xs text-slate-500">บริษัท / ร้านค้า</label>
                <input
                  v-model="draftOrder.customer_company"
                  type="text"
                  class="mt-1 w-full rounded-lg border border-slate-200 px-3 py-1.5 text-sm text-slate-900 focus:border-indigo-500 focus:outline-none"
                />
              </div>
              <div>
                <label class="block text-xs text-slate-500">เบอร์โทร</label>
                <input
                  v-model="draftOrder.customer_phone"
                  type="text"
                  class="mt-1 w-full rounded-lg border border-slate-200 px-3 py-1.5 text-sm text-slate-900 focus:border-indigo-500 focus:outline-none"
                />
              </div>
              <div class="sm:col-span-2">
                <label class="block text-xs text-slate-500">ที่อยู่จัดส่ง</label>
                <input
                  v-model="draftOrder.shipping_address"
                  type="text"
                  class="mt-1 w-full rounded-lg border border-slate-200 px-3 py-1.5 text-sm text-slate-900 focus:border-indigo-500 focus:outline-none"
                />
              </div>
              <div>
                <div class="flex items-center justify-between">
                  <label class="text-xs text-slate-500">เลขผู้เสียภาษี</label>
                  <label class="flex cursor-pointer items-center gap-1 text-xs font-medium text-indigo-600">
                    <input v-model="draftOrder.needs_tax_invoice" type="checkbox" class="rounded" />
                    ใบกำกับภาษี
                  </label>
                </div>
                <input
                  v-model="draftOrder.tax_id"
                  type="text"
                  placeholder="13 หลัก"
                  class="mt-1 w-full rounded-lg border border-slate-200 px-3 py-1.5 font-mono text-sm text-slate-900 focus:border-indigo-500 focus:outline-none"
                />
              </div>
            </div>

            <!-- Responsive Order Line Items (No horizontal table overflow) -->
            <div
              v-if="!draftOrder.items || draftOrder.items.length === 0"
              class="mb-4 rounded-xl border border-slate-200 bg-slate-50 p-6 text-center text-xs text-slate-500"
            >
              ยังไม่มีรายการสินค้า
            </div>

            <div v-else class="mb-4 divide-y divide-slate-200 rounded-xl border border-slate-200">
              <div
                v-for="(item, idx) in draftOrder.items"
                :key="idx"
                :class="['p-3 sm:px-4', item.stock_status !== 'IN_STOCK' ? 'bg-amber-50/50' : 'bg-white']"
              >
                <!-- Row 1: SKU + Product Select + Delete -->
                <div class="flex items-center gap-2">
                  <span class="shrink-0 rounded bg-slate-100 px-2 py-0.5 font-mono text-xs font-semibold text-slate-700">
                    {{ item.matched_product.sku }}
                  </span>
                  <select
                    :value="item.matched_product.id"
                    @change="changeItemProduct(item, Number(($event.target as HTMLSelectElement).value))"
                    class="min-w-0 flex-1 truncate rounded-lg border border-slate-200 bg-white px-2.5 py-1 text-sm font-medium text-slate-900 focus:border-indigo-500 focus:outline-none"
                  >
                    <option v-for="p in products" :key="p.id" :value="p.id">
                      {{ p.name }} (฿{{ formatCurrency(p.unit_price) }})
                    </option>
                  </select>
                  <button
                    @click="removeDraftItem(idx)"
                    class="shrink-0 rounded-lg p-1 text-slate-400 hover:bg-rose-50 hover:text-rose-600"
                    title="ลบ"
                  >
                    <Trash2 class="h-4 w-4" />
                  </button>
                </div>

                <!-- Row 2: Stock Badge + Quantity + Total -->
                <div class="mt-2.5 flex flex-wrap items-center justify-between gap-2 text-xs">
                  <span
                    v-if="item.stock_status === 'IN_STOCK'"
                    class="inline-flex items-center gap-1 text-emerald-700 font-medium"
                  >
                    <CheckCircle2 class="h-3.5 w-3.5 text-emerald-600" />
                    สต็อก {{ item.available_stock }} {{ item.matched_product.unit }}
                  </span>
                  <span v-else class="inline-flex items-center gap-1 font-semibold text-amber-800">
                    <AlertTriangle class="h-3.5 w-3.5 text-amber-600" />
                    มีสต็อกแค่ {{ item.available_stock }} {{ item.matched_product.unit }}
                  </span>

                  <div class="flex items-center gap-3">
                    <div class="flex items-center gap-1.5">
                      <span class="text-slate-500">จำนวน</span>
                      <input
                        v-model.number="item.requested_qty"
                        @input="recalculateDraftTotals"
                        type="number"
                        min="1"
                        class="w-16 rounded-lg border border-slate-200 bg-white px-2 py-1 text-right font-mono text-sm font-semibold text-slate-900 focus:border-indigo-500 focus:outline-none"
                      />
                      <span class="text-slate-500">{{ item.matched_product.unit }}</span>
                    </div>

                    <div class="min-w-[88px] text-right font-mono text-sm font-bold text-slate-900">
                      ฿{{ formatCurrency(item.line_total) }}
                    </div>
                  </div>
                </div>

                <!-- Row 3: Quick Fix Buttons when Out of Stock -->
                <div
                  v-if="item.stock_status !== 'IN_STOCK'"
                  class="mt-2.5 flex flex-wrap items-center gap-2 border-t border-amber-200/70 pt-2 text-xs"
                >
                  <button
                    v-if="item.available_stock > 0"
                    @click="adjustQtyToAvailable(item)"
                    class="rounded-lg border border-amber-300 bg-white px-2.5 py-1 font-medium text-amber-900 hover:bg-amber-100"
                  >
                    ปรับเป็น {{ item.available_stock }} {{ item.matched_product.unit }}
                  </button>
                  <button
                    v-if="item.substitute_product"
                    @click="swapWithSubstitute(item)"
                    class="inline-flex items-center gap-1 rounded-lg bg-amber-600 px-2.5 py-1 font-semibold text-white hover:bg-amber-700"
                  >
                    <ArrowRightLeft class="h-3 w-3" />
                    สลับเป็นรุ่นทดแทน ({{ item.substitute_product.name }})
                  </button>
                </div>
              </div>
            </div>

            <!-- Add Item Bar (Responsive) -->
            <div class="mb-4 flex flex-col gap-2 rounded-xl bg-slate-50 p-2.5 sm:flex-row sm:items-center">
              <select
                v-model="manualProductId"
                class="min-w-0 flex-1 truncate rounded-lg border border-slate-200 bg-white px-2.5 py-1.5 text-xs text-slate-800"
              >
                <option v-for="p in products" :key="p.id" :value="p.id">
                  [{{ p.sku }}] {{ p.name }} — ฿{{ formatCurrency(p.unit_price) }} (มี {{ p.stock }})
                </option>
              </select>
              <div class="flex items-center gap-2">
                <input
                  v-model.number="manualQty"
                  type="number"
                  min="1"
                  class="w-16 rounded-lg border border-slate-200 bg-white px-2 py-1.5 text-right font-mono text-xs font-semibold text-slate-900"
                />
                <button
                  @click="addManualDraftItem"
                  class="inline-flex shrink-0 items-center gap-1 rounded-lg border border-slate-200 bg-white px-3 py-1.5 text-xs font-semibold text-slate-700 hover:bg-slate-100"
                >
                  <Plus class="h-3.5 w-3.5" />
                  เพิ่มสินค้า
                </button>
              </div>
            </div>

            <!-- Summary Footer -->
            <div class="grid grid-cols-1 gap-4 border-t border-slate-100 pt-4 sm:grid-cols-12">
              <div class="sm:col-span-6">
                <label class="block text-xs text-slate-500">หมายเหตุ</label>
                <input
                  v-model="draftOrder.notes"
                  type="text"
                  placeholder="ระบุหมายเหตุจัดส่ง (ถ้ามี)"
                  class="mt-1 w-full rounded-lg border border-slate-200 px-3 py-1.5 text-xs text-slate-800 focus:border-indigo-500 focus:outline-none"
                />
              </div>

              <div class="space-y-1 text-xs sm:col-span-6">
                <div class="flex justify-between text-slate-500">
                  <span>ยอดก่อนภาษี</span>
                  <span class="font-mono text-slate-800">฿{{ formatCurrency(draftOrder.sub_total) }}</span>
                </div>
                <div class="flex justify-between text-slate-500">
                  <span>VAT 7%</span>
                  <span class="font-mono text-slate-800">฿{{ formatCurrency(draftOrder.vat_amount) }}</span>
                </div>
                <div class="flex justify-between border-t border-slate-200 pt-1.5 text-sm font-bold text-slate-900">
                  <span>ยอดสุทธิ</span>
                  <span class="font-mono text-base text-indigo-600">฿{{ formatCurrency(draftOrder.grand_total) }}</span>
                </div>
              </div>
            </div>

            <div v-if="confirmError" class="mt-3 rounded-lg bg-rose-50 p-2.5 text-xs text-rose-700">
              {{ confirmError }}
            </div>

            <!-- Action Buttons -->
            <div class="mt-4 flex flex-col gap-2 sm:flex-row">
              <button
                @click="handleCopyDraftForLine"
                :disabled="!draftOrder.items || draftOrder.items.length === 0"
                class="inline-flex items-center justify-center gap-1.5 rounded-xl border border-slate-200 bg-white px-4 py-2.5 text-xs font-semibold text-slate-700 hover:bg-slate-50 disabled:opacity-50"
              >
                <Copy class="h-3.5 w-3.5 text-slate-500" />
                {{ copiedDraftLine ? 'คัดลอกแล้ว' : 'คัดลอกส่ง LINE' }}
              </button>

              <button
                @click="handleConfirmOrder"
                :disabled="isConfirming || draftOrder.has_stock_warnings || !draftOrder.items || draftOrder.items.length === 0"
                class="flex flex-1 items-center justify-center gap-1.5 rounded-xl bg-emerald-600 px-4 py-2.5 text-sm font-semibold text-white transition hover:bg-emerald-700 disabled:cursor-not-allowed disabled:bg-slate-200 disabled:text-slate-400"
              >
                <CheckCircle2 class="h-4 w-4" />
                {{
                  draftOrder.has_stock_warnings
                    ? 'กรุณาปรับสต็อกก่อนยืนยัน'
                    : isConfirming
                      ? 'กำลังบันทึก...'
                      : 'ยืนยันคำสั่งซื้อ & ตัดสต็อก'
                }}
              </button>
            </div>
          </div>
        </div>
      </div>

      <!-- ==================== TAB 2: INVENTORY ==================== -->
      <div v-if="activeTab === 'inventory'" class="space-y-5">
        <ConcurrencySimulator :products="products" @refresh="loadAllData" />

        <div class="rounded-xl border border-slate-200 bg-white p-4 sm:p-5">
          <div class="mb-4 flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
            <h2 class="text-sm font-bold text-slate-900">รายการสินค้าในคลัง</h2>

            <div class="flex flex-wrap items-center gap-2">
              <div class="relative flex-1 sm:flex-none">
                <Search class="absolute left-2.5 top-2 h-3.5 w-3.5 text-slate-400" />
                <input
                  v-model="searchQuery"
                  type="text"
                  placeholder="ค้นหาสินค้า..."
                  class="w-full rounded-lg border border-slate-200 bg-slate-50 pl-8 pr-3 py-1.5 text-xs text-slate-900 focus:border-indigo-500 focus:bg-white focus:outline-none sm:w-48"
                />
              </div>

              <select
                v-model="selectedCategory"
                class="rounded-lg border border-slate-200 bg-slate-50 px-2.5 py-1.5 text-xs text-slate-700"
              >
                <option v-for="cat in categories" :key="cat" :value="cat">
                  {{ cat === 'ALL' ? 'ทุกหมวดหมู่' : cat }}
                </option>
              </select>

              <button
                @click="exportProductsToCsv(filteredProducts)"
                class="inline-flex items-center gap-1 rounded-lg border border-slate-200 bg-white px-2.5 py-1.5 text-xs font-medium text-slate-700 hover:bg-slate-50"
              >
                <Download class="h-3.5 w-3.5" />
                CSV
              </button>
            </div>
          </div>

          <div class="overflow-x-auto rounded-xl border border-slate-200">
            <table class="w-full text-left text-xs">
              <thead class="border-b border-slate-200 bg-slate-50 text-slate-500">
                <tr>
                  <th class="px-3.5 py-2.5">SKU</th>
                  <th class="px-3.5 py-2.5">สินค้า</th>
                  <th class="px-3.5 py-2.5 text-right">ราคา</th>
                  <th class="px-3.5 py-2.5 text-right">คงเหลือ</th>
                  <th class="px-3.5 py-2.5 text-right">จัดการ</th>
                </tr>
              </thead>
              <tbody class="divide-y divide-slate-100">
                <tr v-for="prod in filteredProducts" :key="prod.id" class="hover:bg-slate-50/60">
                  <td class="whitespace-nowrap px-3.5 py-3 font-mono font-semibold text-indigo-600">
                    {{ prod.sku }}
                  </td>
                  <td class="px-3.5 py-3">
                    <div class="font-medium text-slate-900">{{ prod.name }}</div>
                    <div class="text-[11px] text-slate-400">{{ prod.category }}</div>
                  </td>
                  <td class="whitespace-nowrap px-3.5 py-3 text-right font-mono text-slate-700">
                    ฿{{ formatCurrency(prod.unit_price) }}
                  </td>
                  <td class="whitespace-nowrap px-3.5 py-3 text-right font-mono font-bold">
                    <span :class="prod.stock <= prod.min_stock ? 'text-amber-600' : 'text-slate-900'">
                      {{ prod.stock }} {{ prod.unit }}
                    </span>
                  </td>
                  <td class="whitespace-nowrap px-3.5 py-3 text-right">
                    <button
                      @click="handleQuickRestock(prod, 10)"
                      :disabled="restockingId === prod.id"
                      class="rounded-lg border border-slate-200 bg-white px-2.5 py-1 text-xs font-medium text-slate-700 hover:bg-slate-50 disabled:opacity-50"
                    >
                      +10
                    </button>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>

        <!-- Compact Stock Ledger -->
        <div class="rounded-xl border border-slate-200 bg-white p-4 sm:p-5">
          <h3 class="mb-3 text-sm font-bold text-slate-900">ประวัติความเคลื่อนไหวสต็อก</h3>
          <div
            v-if="!stats?.recent_movements || stats.recent_movements.length === 0"
            class="rounded-lg bg-slate-50 p-4 text-center text-xs text-slate-400"
          >
            ยังไม่มีรายการเคลื่อนไหว
          </div>
          <div v-else class="overflow-x-auto rounded-xl border border-slate-200">
            <table class="w-full text-left text-xs">
              <thead class="border-b border-slate-200 bg-slate-50 text-slate-500">
                <tr>
                  <th class="px-3.5 py-2.5">เวลา</th>
                  <th class="px-3.5 py-2.5">สินค้า</th>
                  <th class="px-3.5 py-2.5 text-right">จำนวน</th>
                  <th class="px-3.5 py-2.5 text-right">คงเหลือ</th>
                  <th class="px-3.5 py-2.5">อ้างอิง</th>
                </tr>
              </thead>
              <tbody class="divide-y divide-slate-100">
                <tr v-for="mov in stats.recent_movements" :key="mov.id">
                  <td class="whitespace-nowrap px-3.5 py-2.5 text-slate-400">{{ formatDate(mov.created_at) }}</td>
                  <td class="px-3.5 py-2.5 font-medium text-slate-900">{{ mov.product_name }}</td>
                  <td
                    :class="[
                      'whitespace-nowrap px-3.5 py-2.5 text-right font-mono font-bold',
                      mov.change_qty < 0 ? 'text-rose-600' : 'text-emerald-600',
                    ]"
                  >
                    {{ mov.change_qty > 0 ? `+${mov.change_qty}` : mov.change_qty }}
                  </td>
                  <td class="whitespace-nowrap px-3.5 py-2.5 text-right font-mono text-slate-700">
                    {{ mov.balance_after }}
                  </td>
                  <td class="px-3.5 py-2.5 text-slate-500">
                    <span class="font-mono text-indigo-600">{{ mov.reference_id }}</span>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
      </div>

      <!-- ==================== TAB 3: ORDERS ==================== -->
      <div v-if="activeTab === 'orders'" class="rounded-xl border border-slate-200 bg-white p-4 sm:p-5">
        <div class="mb-4 flex items-center justify-between gap-2">
          <h2 class="text-sm font-bold text-slate-900">ประวัติใบสั่งซื้อ</h2>
          <button
            v-if="orders.length > 0"
            @click="exportOrdersToCsv(orders)"
            class="inline-flex items-center gap-1 rounded-lg border border-slate-200 bg-white px-2.5 py-1.5 text-xs font-medium text-slate-700 hover:bg-slate-50"
          >
            <Download class="h-3.5 w-3.5" />
            Export CSV
          </button>
        </div>

        <div
          v-if="orders.length === 0"
          class="rounded-xl bg-slate-50 p-8 text-center text-xs text-slate-400"
        >
          ยังไม่มีประวัติใบสั่งซื้อ
        </div>

        <div v-else class="divide-y divide-slate-100 rounded-xl border border-slate-200">
          <div
            v-for="ord in orders"
            :key="ord.id"
            class="flex flex-col justify-between gap-3 p-4 sm:flex-row sm:items-center"
          >
            <div class="min-w-0 space-y-1">
              <div class="flex flex-wrap items-center gap-2">
                <span class="font-mono text-xs font-bold text-indigo-600">{{ ord.order_number }}</span>
                <span
                  v-if="ord.status === 'CANCELLED'"
                  class="rounded-full bg-rose-50 px-2 py-0.5 text-[11px] font-medium text-rose-600"
                >
                  ยกเลิกแล้ว
                </span>
                <span
                  v-else
                  class="rounded-full bg-emerald-50 px-2 py-0.5 text-[11px] font-medium text-emerald-700"
                >
                  ยืนยันแล้ว
                </span>
                <span class="text-xs text-slate-400">{{ formatDate(ord.created_at) }}</span>
              </div>
              <div class="truncate text-sm font-semibold text-slate-900">
                {{ ord.customer_name }}
                <span v-if="ord.customer_company" class="font-normal text-slate-500">({{ ord.customer_company }})</span>
              </div>
            </div>

            <div class="flex items-center justify-between gap-3 sm:justify-end">
              <div class="font-mono text-sm font-bold text-slate-900">
                ฿{{ formatCurrency(ord.grand_total) }}
              </div>
              <div class="flex items-center gap-1.5">
                <button
                  v-if="ord.status !== 'CANCELLED'"
                  @click="handleCancelOrder(ord.id)"
                  class="rounded-lg border border-rose-200 bg-rose-50 px-2.5 py-1.5 text-xs font-medium text-rose-700 hover:bg-rose-100"
                >
                  ยกเลิก
                </button>
                <button
                  @click="selectedInvoiceOrder = ord"
                  class="rounded-lg bg-slate-900 px-3 py-1.5 text-xs font-medium text-white hover:bg-slate-800"
                >
                  ดูบิล
                </button>
              </div>
            </div>
          </div>
        </div>
      </div>
    </main>

    <InvoiceModal
      :order="selectedInvoiceOrder"
      @close="selectedInvoiceOrder = null"
      @cancel-order="handleCancelOrder"
    />
  </div>
</template>
