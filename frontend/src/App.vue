<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import {
  Sparkles,
  AlertTriangle,
  CheckCircle2,
  ArrowRightLeft,
  Plus,
  Minus,
  Trash2,
  Search,
  MessageSquareText,
  Layers,
  Receipt,
  RotateCcw,
  Copy,
  Download,
  Send,
  Pencil,
  X,
  LogOut,
  BarChart3,
} from 'lucide-vue-next'
import { api, getStoredUser, getStoredToken, setOnUnauthorized } from './services/api'
import {
  buildLineDraftSummary,
  exportOrdersToCsv,
  exportProductsToCsv,
} from './utils/export'
import type {
  AuthUser,
  ChatMessage,
  DashboardStats,
  Order,
  ParseOrderResult,
  ParsedOrderItem,
  Product,
} from './types/order'
import InvoiceModal from './components/InvoiceModal.vue'
import ConcurrencySimulator from './components/ConcurrencySimulator.vue'
import LoginView from './components/LoginView.vue'

const currentUser = ref<AuthUser | null>(getStoredToken() ? getStoredUser() : null)
const activeTab = ref<'workbench' | 'orders' | 'inventory' | 'dashboard'>('workbench')
const inventorySubTab = ref<'products' | 'movements'>('products')
const showSimulator = ref(false)

const stats = ref<DashboardStats | null>(null)
const products = ref<Product[]>([])
const orders = ref<Order[]>([])
const inboxMessages = ref<ChatMessage[]>([])
const activeInboxId = ref<number | undefined>(undefined)
const loadingInit = ref(false)

const isEditingCustomer = ref(false)
const showAddItemPicker = ref(false)
const showNewChatBox = ref(false)

const newChatSender = ref('')
const newChatChannel = ref('LINE OA')
const newChatText = ref('')
const isSendingWebhook = ref(false)

const searchQuery = ref('')
const selectedCategory = ref('ALL')
const restockingId = ref<number | null>(null)
const activeRestockProductId = ref<number | null>(null)
const restockQty = ref<number>(10)
const restockNote = ref('')

const rawChatInput = ref('')
const followUpText = ref('')
const isEditingRawChat = ref(false)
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
const pickerSearch = ref('')

const pickerFilteredProducts = computed(() => {
  const q = pickerSearch.value.trim().toLowerCase()
  if (!q) return products.value
  return products.value.filter(
    (p) =>
      p.name.toLowerCase().includes(q) ||
      p.sku.toLowerCase().includes(q) ||
      p.aliases.toLowerCase().includes(q)
  )
})

const showQuickCreateProduct = ref(false)
const newProdName = ref('')
const newProdPrice = ref<number>(150)
const newProdStock = ref<number>(20)
const newProdUnit = ref('ชิ้น')
const newProdAliases = ref('')
const isCreatingProd = ref(false)

function openQuickCreateFromUnmatched(rawPhrase: string) {
  const cleaned = rawPhrase.replace(/^(อยากได้|เอา|สั่ง|ขอ|รับ)\s*/, '').trim()
  newProdName.value = cleaned || rawPhrase
  newProdAliases.value = rawPhrase
  newProdPrice.value = 150
  newProdStock.value = 20
  showQuickCreateProduct.value = true
}

async function handleCreateProduct() {
  if (!newProdName.value.trim()) return
  isCreatingProd.value = true
  try {
    await api.createProduct({
      name: newProdName.value.trim(),
      unit_price: Number(newProdPrice.value) || 100,
      stock: Number(newProdStock.value) || 10,
      unit: newProdUnit.value.trim() || 'ชิ้น',
      aliases: newProdAliases.value.trim(),
    })
    showQuickCreateProduct.value = false
    newProdName.value = ''
    newProdAliases.value = ''
    await loadAllData()
    await handleParseChat()
    successBanner.value = 'เพิ่มสินค้าใหม่เข้าคลังและดึงเข้าใบสั่งซื้อแล้ว'
  } catch (err: any) {
    parseError.value = err.message || 'ไม่สามารถเพิ่มสินค้าได้'
  } finally {
    isCreatingProd.value = false
  }
}

const activeInboxMessage = computed(() =>
  inboxMessages.value.find((m) => m.id === activeInboxId.value)
)

const pendingInboxCount = computed(
  () => inboxMessages.value.filter((m) => m.status === 'PENDING').length
)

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

function getInitial(name: string): string {
  const cleaned = name.replace(/^คุณ/, '').trim()
  return cleaned ? cleaned.charAt(0) : 'ล'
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
  isEditingCustomer.value = false
  isEditingRawChat.value = false
  showAddItemPicker.value = false
  parseError.value = ''
  confirmError.value = ''
  handleParseChat()
}

async function handleSendFollowUp() {
  const added = followUpText.value.trim()
  if (!added) return
  rawChatInput.value = rawChatInput.value.trim()
    ? `${rawChatInput.value.trim()}\n- ${added}`
    : added
  followUpText.value = ''
  await handleParseChat()
}

async function handleSendNewChat() {
  if (!newChatText.value.trim()) return
  isSendingWebhook.value = true
  try {
    const newMsg = await api.sendWebhookMessage({
      sender_name: newChatSender.value.trim() || undefined,
      channel: newChatChannel.value,
      text: newChatText.value,
    })
    newChatText.value = ''
    newChatSender.value = ''
    showNewChatBox.value = false
    await loadAllData()
    selectInboxMessage(newMsg)
  } catch (err: any) {
    parseError.value = err.message || 'ไม่สามารถส่งข้อความได้'
  } finally {
    isSendingWebhook.value = false
  }
}

async function handleParseChat() {
  if (!rawChatInput.value.trim()) return
  isParsing.value = true
  parseError.value = ''
  confirmError.value = ''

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

function stepItemQty(item: ParsedOrderItem, delta: number) {
  const next = item.requested_qty + delta
  if (next < 1) return
  item.requested_qty = next
  recalculateDraftTotals()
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

function removeDraftItem(index: number) {
  if (!draftOrder.value) return
  draftOrder.value.items.splice(index, 1)
  recalculateDraftTotals()
}

function selectProductFromPicker(prod: Product) {
  if (!draftOrder.value) return
  const existing = draftOrder.value.items.find((i) => i.matched_product.id === prod.id)
  if (existing) {
    existing.requested_qty += 1
  } else {
    draftOrder.value.items.push({
      original_text: prod.name,
      requested_qty: 1,
      matched_product: prod,
      match_confidence: 1.0,
      match_reason: 'Manual',
      stock_status: prod.stock >= 1 ? 'IN_STOCK' : 'OUT_OF_STOCK',
      available_stock: prod.stock,
      line_total: prod.unit_price,
    })
  }
  if (draftOrder.value.unmatched_items && draftOrder.value.unmatched_items.length > 0) {
    draftOrder.value.unmatched_items.shift()
  }
  pickerSearch.value = ''
  showAddItemPicker.value = false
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

function openRestockForm(product: Product) {
  activeRestockProductId.value = product.id
  restockQty.value = 10
  restockNote.value = ''
}

async function handleSubmitRestock(product: Product) {
  const amount = Number(restockQty.value)
  if (!amount || amount < 1) return
  restockingId.value = product.id
  try {
    await api.restockProduct(product.id, amount, restockNote.value.trim() || 'รับสินค้าเข้าคลัง')
    activeRestockProductId.value = null
    await loadAllData()
    if (draftOrder.value) {
      recalculateDraftTotals()
    }
    successBanner.value = `เติมสต็อก ${product.name} จำนวน +${amount} ${product.unit} เรียบร้อยแล้ว`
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

async function handleLoginSuccess(user: AuthUser) {
  currentUser.value = user
  await loadAllData()
  await handleParseChat()
}

function handleLogout() {
  api.logout()
  currentUser.value = null
}

onMounted(async () => {
  setOnUnauthorized(() => {
    currentUser.value = null
  })
  if (currentUser.value) {
    await loadAllData()
    await handleParseChat()
  }
})
</script>

<template>
  <LoginView v-if="!currentUser" @login-success="handleLoginSuccess" />

  <div v-else class="min-h-screen bg-slate-100/80 text-slate-900">
    <!-- Top App Bar (Page365 / LINE OA Manager Style) -->
    <header class="sticky top-0 z-30 border-b border-slate-200 bg-white">
      <div class="mx-auto flex h-14 max-w-7xl items-center justify-between gap-3 px-4 sm:px-6">
        <div class="flex items-center gap-6">
          <div class="flex items-center gap-2">
            <div class="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg bg-indigo-600 text-white">
              <Sparkles class="h-4 w-4" />
            </div>
            <span class="text-base font-bold tracking-tight text-slate-900">OrderPulse</span>
          </div>

          <nav class="flex items-center gap-1">
            <button
              @click="activeTab = 'workbench'"
              :class="[
                'flex items-center gap-1.5 rounded-lg px-3 py-1.5 text-xs font-semibold transition',
                activeTab === 'workbench'
                  ? 'bg-indigo-50 text-indigo-700'
                  : 'text-slate-600 hover:bg-slate-100 hover:text-slate-900',
              ]"
            >
              <MessageSquareText class="h-3.5 w-3.5" />
              <span>แชท & ออกบิล</span>
              <span
                v-if="pendingInboxCount > 0"
                class="rounded-full bg-indigo-600 px-1.5 py-0.2 text-[10px] font-bold text-white"
              >
                {{ pendingInboxCount }}
              </span>
            </button>
            <button
              @click="activeTab = 'orders'"
              :class="[
                'flex items-center gap-1.5 rounded-lg px-3 py-1.5 text-xs font-semibold transition',
                activeTab === 'orders'
                  ? 'bg-indigo-50 text-indigo-700'
                  : 'text-slate-600 hover:bg-slate-100 hover:text-slate-900',
              ]"
            >
              <Receipt class="h-3.5 w-3.5" />
              <span>คำสั่งซื้อ</span>
            </button>
            <button
              @click="activeTab = 'inventory'"
              :class="[
                'flex items-center gap-1.5 rounded-lg px-3 py-1.5 text-xs font-semibold transition',
                activeTab === 'inventory'
                  ? 'bg-indigo-50 text-indigo-700'
                  : 'text-slate-600 hover:bg-slate-100 hover:text-slate-900',
              ]"
            >
              <Layers class="h-3.5 w-3.5" />
              <span>คลังสินค้า</span>
              <span
                v-if="stats && stats.low_stock_count + stats.out_of_stock_count > 0"
                class="rounded-full bg-amber-100 px-1.5 py-0.2 text-[10px] font-bold text-amber-800"
              >
                {{ stats.low_stock_count + stats.out_of_stock_count }}
              </span>
            </button>
            <button
              @click="activeTab = 'dashboard'"
              :class="[
                'flex items-center gap-1.5 rounded-lg px-3 py-1.5 text-xs font-semibold transition',
                activeTab === 'dashboard'
                  ? 'bg-indigo-50 text-indigo-700'
                  : 'text-slate-600 hover:bg-slate-100 hover:text-slate-900',
              ]"
            >
              <BarChart3 class="h-3.5 w-3.5" />
              <span>ภาพรวม</span>
            </button>
          </nav>
        </div>

        <div class="flex items-center gap-2.5">
          <div class="hidden items-center gap-2 rounded-lg bg-slate-50 px-2.5 py-1 text-xs sm:flex">
            <span class="h-2 w-2 rounded-full bg-emerald-500"></span>
            <span class="font-medium text-slate-700">{{ currentUser.name }}</span>
            <span class="rounded bg-slate-200/80 px-1.5 py-0.5 text-[10px] font-semibold text-slate-600">
              {{ currentUser.role }}
            </span>
          </div>

          <button
            @click="handleResetDemo"
            title="รีเซ็ตข้อมูลเริ่มต้น"
            class="inline-flex items-center gap-1.5 rounded-lg border border-slate-200 bg-white px-2.5 py-1.5 text-xs font-medium text-slate-600 hover:bg-slate-50"
          >
            <RotateCcw class="h-3.5 w-3.5" />
            <span class="hidden sm:inline">รีเซ็ต</span>
          </button>

          <button
            @click="handleLogout"
            title="ออกจากระบบ"
            class="inline-flex items-center gap-1.5 rounded-lg border border-slate-200 bg-white px-2.5 py-1.5 text-xs font-medium text-slate-600 hover:bg-rose-50 hover:text-rose-600"
          >
            <LogOut class="h-3.5 w-3.5" />
            <span class="hidden sm:inline">ออกจากระบบ</span>
          </button>
        </div>
      </div>
    </header>

    <main class="mx-auto max-w-7xl px-4 py-4 sm:px-6">
      <!-- Notification Banner -->
      <div
        v-if="successBanner"
        class="mb-4 flex items-center justify-between rounded-xl border border-emerald-200 bg-emerald-50 px-4 py-2.5 text-xs font-medium text-emerald-800"
      >
        <div class="flex items-center gap-2">
          <CheckCircle2 class="h-4 w-4 shrink-0 text-emerald-600" />
          <span>{{ successBanner }}</span>
        </div>
        <button @click="successBanner = ''" class="text-xs text-emerald-700 underline">ปิด</button>
      </div>

      <!-- ==================== TAB 1: 3-PANE CHAT COMMERCE DESK (LINE OA / Page365 Template) ==================== -->
      <div
        v-if="activeTab === 'workbench'"
        class="grid min-h-[calc(100vh-7.5rem)] grid-cols-1 overflow-hidden rounded-2xl border border-slate-200 bg-white shadow-2xs lg:grid-cols-12"
      >
        <!-- PANE 1 (Left 3 cols): Customer Chat List -->
        <aside class="flex flex-col border-b border-slate-200 bg-white lg:col-span-3 lg:border-b-0 lg:border-r">
          <div class="flex h-12 items-center justify-between border-b border-slate-100 px-4">
            <span class="text-xs font-bold uppercase tracking-wider text-slate-500">
              แชทลูกค้า ({{ inboxMessages.length }})
            </span>
            <button
              @click="showNewChatBox = !showNewChatBox"
              class="inline-flex items-center gap-1 rounded-md bg-emerald-50 px-2 py-1 text-[11px] font-semibold text-emerald-700 hover:bg-emerald-100"
            >
              <Plus class="h-3 w-3" />
              จำลองแชทเข้า
            </button>
          </div>

          <!-- New Incoming Webhook Simulator Drawer -->
          <div v-if="showNewChatBox" class="border-b border-slate-200 bg-slate-50 p-3 space-y-2">
            <div class="flex items-center justify-between text-xs font-semibold text-slate-700">
              <span>จำลองลูกค้าทักแชทใหม่</span>
              <button @click="showNewChatBox = false" class="text-slate-400 hover:text-slate-600">
                <X class="h-3.5 w-3.5" />
              </button>
            </div>
            <input
              v-model="newChatSender"
              type="text"
              placeholder="ชื่อลูกค้า (เช่น คุณวิชัย บจก. ไทยเทค)"
              class="w-full rounded-lg border border-slate-200 bg-white px-2.5 py-1.5 text-xs text-slate-900 focus:border-indigo-500 focus:outline-none"
            />
            <textarea
              v-model="newChatText"
              rows="3"
              placeholder="พิมพ์ข้อความสั่งซื้อ เช่น สายแลน cat6 10 เมตร 5 เส้น..."
              class="w-full rounded-lg border border-slate-200 bg-white p-2 text-xs text-slate-900 focus:border-indigo-500 focus:outline-none"
            ></textarea>
            <button
              @click="handleSendNewChat"
              :disabled="isSendingWebhook || !newChatText.trim()"
              class="flex w-full items-center justify-center gap-1.5 rounded-lg bg-emerald-600 py-1.5 text-xs font-semibold text-white hover:bg-emerald-700 disabled:opacity-50"
            >
              <Send class="h-3 w-3" />
              ส่งเข้า LINE Webhook
            </button>
          </div>

          <!-- Clean Inbox List -->
          <div class="flex-1 divide-y divide-slate-100 overflow-y-auto">
            <button
              v-for="msg in inboxMessages"
              :key="msg.id"
              @click="selectInboxMessage(msg)"
              :class="[
                'flex w-full items-start gap-3 px-4 py-3.5 text-left transition',
                activeInboxId === msg.id ? 'bg-indigo-50/70' : 'hover:bg-slate-50',
              ]"
            >
              <div
                :class="[
                  'flex h-9 w-9 shrink-0 items-center justify-center rounded-full text-xs font-bold text-white',
                  msg.channel.includes('LINE') ? 'bg-emerald-500' : 'bg-blue-600',
                ]"
              >
                {{ getInitial(msg.sender_name) }}
              </div>
              <div class="min-w-0 flex-1">
                <div class="flex items-center justify-between gap-1">
                  <span class="truncate text-xs font-bold text-slate-900">{{ msg.sender_name }}</span>
                  <span
                    v-if="msg.status === 'PROCESSED'"
                    class="shrink-0 rounded bg-emerald-100 px-1.5 py-0.5 text-[10px] font-semibold text-emerald-800"
                  >
                    ออกบิลแล้ว
                  </span>
                  <span
                    v-else
                    class="h-2 w-2 shrink-0 rounded-full bg-amber-500"
                    title="รอตรวจสอบ"
                  ></span>
                </div>
                <p class="mt-0.5 truncate text-xs text-slate-500">{{ msg.raw_text }}</p>
                <div class="mt-1 flex items-center gap-1.5 text-[10px] text-slate-400">
                  <span>{{ msg.channel }}</span>
                  <span>•</span>
                  <span>{{ formatDate(msg.created_at) }}</span>
                </div>
              </div>
            </button>
          </div>
        </aside>

        <!-- PANE 2 (Center 4 cols): Chat Conversation Stream -->
        <section class="flex flex-col border-b border-slate-200 bg-slate-50/60 lg:col-span-4 lg:border-b-0 lg:border-r">
          <!-- Chat Room Header -->
          <div class="flex h-12 items-center justify-between border-b border-slate-200 bg-white px-4">
            <div class="flex min-w-0 items-center gap-2">
              <span class="truncate text-xs font-bold text-slate-900">
                {{ activeInboxMessage?.sender_name || 'ข้อความแชทสั่งซื้อ' }}
              </span>
              <span
                class="shrink-0 rounded bg-emerald-100 px-1.5 py-0.5 text-[10px] font-bold text-emerald-800"
              >
                {{ sourceChannel }}
              </span>
            </div>
            <button
              @click="isEditingRawChat = !isEditingRawChat"
              class="inline-flex items-center gap-1 rounded-lg border border-slate-200 bg-white px-2 py-1 text-[11px] font-medium text-slate-600 hover:bg-slate-50"
            >
              <Pencil class="h-3 w-3" />
              {{ isEditingRawChat ? 'เสร็จสิ้น' : 'แก้ไขข้อความ' }}
            </button>
          </div>

          <!-- Chat Bubble Area -->
          <div class="flex-1 space-y-4 overflow-y-auto p-4">
            <div class="flex items-start gap-2.5">
              <div
                class="flex h-8 w-8 shrink-0 items-center justify-center rounded-full bg-emerald-500 text-xs font-bold text-white"
              >
                {{ getInitial(activeInboxMessage?.sender_name || 'ลูกค้า') }}
              </div>
              <div class="min-w-0 flex-1 rounded-2xl rounded-tl-xs border border-slate-200 bg-white p-3.5 shadow-2xs">
                <div v-if="isEditingRawChat" class="space-y-2">
                  <textarea
                    v-model="rawChatInput"
                    rows="7"
                    class="w-full rounded-xl border border-slate-200 bg-slate-50 p-2.5 text-xs leading-relaxed text-slate-800 focus:border-indigo-500 focus:bg-white focus:outline-none"
                  ></textarea>
                  <button
                    @click="isEditingRawChat = false; handleParseChat()"
                    class="inline-flex items-center gap-1 rounded-lg bg-indigo-600 px-3 py-1.5 text-xs font-semibold text-white hover:bg-indigo-700"
                  >
                    <Sparkles class="h-3 w-3" />
                    อัปเดตใบสั่งซื้อ
                  </button>
                </div>
                <p v-else class="whitespace-pre-line text-xs leading-relaxed text-slate-800">{{ rawChatInput }}</p>
              </div>
            </div>

            <!-- AI Status Pill in Chat -->
            <div v-if="draftOrder" class="flex justify-center">
              <div class="inline-flex items-center gap-1.5 rounded-full border border-indigo-100 bg-indigo-50/80 px-3 py-1 text-[11px] font-medium text-indigo-700">
                <Sparkles class="h-3 w-3" />
                AI ดึงรายการสินค้า {{ draftOrder.items.length }} รายการเข้าใบสั่งซื้อทางขวาแล้ว
              </div>
            </div>

            <div v-if="parseError" class="rounded-lg bg-rose-50 p-2.5 text-xs text-rose-600">
              {{ parseError }}
            </div>
          </div>

          <!-- Bottom Chat Input Bar (Clean 1-line chat bar to add message to stream) -->
          <form @submit.prevent="handleSendFollowUp" class="border-t border-slate-200 bg-white p-3">
            <div class="flex items-center gap-2">
              <input
                v-model="followUpText"
                type="text"
                placeholder="พิมพ์สั่งของเพิ่มในแชทนี้ (เช่น เอาปลั๊กพ่วง 2 อัน)..."
                class="h-9 flex-1 rounded-xl border border-slate-200 bg-slate-50 px-3 text-xs text-slate-800 placeholder-slate-400 focus:border-indigo-500 focus:bg-white focus:outline-none"
              />
              <button
                type="submit"
                :disabled="isParsing || !followUpText.trim()"
                class="inline-flex h-9 shrink-0 items-center gap-1.5 rounded-xl bg-indigo-600 px-3.5 text-xs font-semibold text-white hover:bg-indigo-700 disabled:opacity-40"
              >
                <Send class="h-3.5 w-3.5" />
                ส่ง
              </button>
            </div>
          </form>
        </section>

        <!-- PANE 3 (Right 5 cols): Clean Order Sheet (Shopify / Page365 Receipt Style) -->
        <section class="flex flex-col bg-white lg:col-span-5">
          <!-- Order Sheet Header -->
          <div class="flex h-12 items-center justify-between border-b border-slate-100 px-5">
            <div class="flex items-center gap-2">
              <h2 class="text-sm font-bold text-slate-900">ใบสั่งซื้อ</h2>
              <span
                v-if="activeInboxMessage?.status === 'PROCESSED'"
                class="rounded-full bg-emerald-50 px-2 py-0.5 font-mono text-[11px] font-semibold text-emerald-700"
              >
                {{ activeInboxMessage.order_number }}
              </span>
            </div>

            <div v-if="draftOrder">
              <span
                v-if="draftOrder.has_stock_warnings"
                class="inline-flex items-center gap-1 rounded-full bg-amber-50 px-2.5 py-0.5 text-xs font-semibold text-amber-800"
              >
                <AlertTriangle class="h-3.5 w-3.5 text-amber-600" />
                สต็อกไม่พอ
              </span>
              <span
                v-else
                class="inline-flex items-center gap-1 rounded-full bg-emerald-50 px-2.5 py-0.5 text-xs font-semibold text-emerald-700"
              >
                <CheckCircle2 class="h-3.5 w-3.5 text-emerald-600" />
                พร้อมส่ง
              </span>
            </div>
          </div>

          <div v-if="draftOrder" class="flex flex-1 flex-col justify-between p-5">
            <div class="space-y-5">
              <!-- 1. Customer Summary Card (Read-only by default, toggle edit!) -->
              <div class="rounded-xl border border-slate-200 bg-slate-50/60 p-3.5">
                <div class="flex items-start justify-between gap-2">
                  <div class="min-w-0 flex-1">
                    <div class="flex flex-wrap items-center gap-x-2 gap-y-0.5">
                      <span class="text-xs font-bold text-slate-900">{{ draftOrder.customer_name }}</span>
                      <span v-if="draftOrder.customer_company" class="text-xs text-slate-600">
                        • {{ draftOrder.customer_company }}
                      </span>
                      <span v-if="draftOrder.customer_phone" class="font-mono text-xs text-slate-500">
                        ({{ draftOrder.customer_phone }})
                      </span>
                    </div>
                    <p class="mt-1 text-xs text-slate-500">
                      {{ draftOrder.shipping_address || 'ไม่ระบุที่อยู่จัดส่ง' }}
                    </p>
                    <div v-if="draftOrder.needs_tax_invoice || draftOrder.tax_id" class="mt-1 text-[11px] text-indigo-600 font-medium">
                      ออกใบกำกับภาษี • เลขผู้เสียภาษี {{ draftOrder.tax_id || '-' }}
                    </div>
                  </div>
                  <button
                    @click="isEditingCustomer = !isEditingCustomer"
                    class="inline-flex shrink-0 items-center gap-1 rounded-lg border border-slate-200 bg-white px-2 py-1 text-[11px] font-medium text-slate-600 hover:bg-slate-100"
                  >
                    <Pencil class="h-3 w-3" />
                    {{ isEditingCustomer ? 'เสร็จสิ้น' : 'แก้ไข' }}
                  </button>
                </div>

                <!-- Collapsible Customer Edit Form -->
                <div v-if="isEditingCustomer" class="mt-3 grid grid-cols-1 gap-2.5 border-t border-slate-200 pt-3 sm:grid-cols-2">
                  <div>
                    <label class="text-[11px] text-slate-500">ผู้ติดต่อ</label>
                    <input
                      v-model="draftOrder.customer_name"
                      type="text"
                      class="mt-0.5 w-full rounded-lg border border-slate-200 bg-white px-2.5 py-1 text-xs text-slate-900"
                    />
                  </div>
                  <div>
                    <label class="text-[11px] text-slate-500">บริษัท / ร้านค้า</label>
                    <input
                      v-model="draftOrder.customer_company"
                      type="text"
                      class="mt-0.5 w-full rounded-lg border border-slate-200 bg-white px-2.5 py-1 text-xs text-slate-900"
                    />
                  </div>
                  <div>
                    <label class="text-[11px] text-slate-500">เบอร์โทร</label>
                    <input
                      v-model="draftOrder.customer_phone"
                      type="text"
                      class="mt-0.5 w-full rounded-lg border border-slate-200 bg-white px-2.5 py-1 text-xs text-slate-900"
                    />
                  </div>
                  <div>
                    <label class="text-[11px] text-slate-500">เลขผู้เสียภาษี</label>
                    <input
                      v-model="draftOrder.tax_id"
                      type="text"
                      class="mt-0.5 w-full rounded-lg border border-slate-200 bg-white px-2.5 py-1 font-mono text-xs text-slate-900"
                    />
                  </div>
                  <div class="sm:col-span-2">
                    <label class="text-[11px] text-slate-500">ที่อยู่จัดส่ง</label>
                    <input
                      v-model="draftOrder.shipping_address"
                      type="text"
                      class="mt-0.5 w-full rounded-lg border border-slate-200 bg-white px-2.5 py-1 text-xs text-slate-900"
                    />
                  </div>
                </div>
              </div>

              <!-- 2. Clean Receipt Line Items (No cluttered dropdowns!) -->
              <div>
                <div class="mb-2 flex items-center justify-between">
                  <span class="text-xs font-bold text-slate-700">
                    รายการสินค้า ({{ draftOrder.items.length }})
                  </span>
                  <button
                    @click="showAddItemPicker = !showAddItemPicker"
                    class="inline-flex items-center gap-1 text-xs font-semibold text-indigo-600 hover:text-indigo-700"
                  >
                    <Plus class="h-3.5 w-3.5" />
                    เพิ่มสินค้า
                  </button>
                </div>

                <!-- Custom Searchable Product Picker Card (Replaces ugly native <select>) -->
                <div
                  v-if="showAddItemPicker"
                  class="mb-3 overflow-hidden rounded-xl border border-slate-200 bg-white shadow-sm"
                >
                  <div class="flex items-center gap-2 border-b border-slate-100 bg-slate-50/70 px-3 py-2">
                    <Search class="h-3.5 w-3.5 shrink-0 text-slate-400" />
                    <input
                      v-model="pickerSearch"
                      type="text"
                      placeholder="ค้นหาชื่อสินค้า หรือรหัส SKU..."
                      class="w-full bg-transparent text-xs text-slate-900 placeholder-slate-400 focus:outline-none"
                    />
                    <button
                      @click="showAddItemPicker = false"
                      class="rounded p-0.5 text-slate-400 hover:bg-slate-200/60 hover:text-slate-600"
                    >
                      <X class="h-3.5 w-3.5" />
                    </button>
                  </div>

                  <div class="max-h-56 divide-y divide-slate-100 overflow-y-auto">
                    <button
                      v-for="p in pickerFilteredProducts"
                      :key="p.id"
                      @click="selectProductFromPicker(p)"
                      class="flex w-full items-center justify-between gap-3 px-3 py-2.5 text-left transition hover:bg-indigo-50/60"
                    >
                      <div class="min-w-0 flex-1">
                        <div class="truncate text-xs font-semibold text-slate-900">{{ p.name }}</div>
                        <div class="mt-0.5 flex items-center gap-2 text-[11px]">
                          <span class="font-mono text-slate-400">{{ p.sku }}</span>
                          <span>•</span>
                          <span :class="p.stock > 0 ? 'text-emerald-600 font-medium' : 'text-rose-500 font-medium'">
                            {{ p.stock > 0 ? `คงเหลือ ${p.stock} ${p.unit}` : 'สินค้าหมด' }}
                          </span>
                        </div>
                      </div>
                      <div class="flex shrink-0 items-center gap-2">
                        <span class="font-mono text-xs font-bold text-slate-800">
                          ฿{{ formatCurrency(p.unit_price) }}
                        </span>
                        <span class="rounded-md bg-indigo-50 px-2 py-1 text-[11px] font-semibold text-indigo-600">
                          + เลือก
                        </span>
                      </div>
                    </button>
                  </div>
                </div>

                <div
                  v-if="draftOrder.unmatched_items && draftOrder.unmatched_items.length > 0"
                  class="mb-3 rounded-xl border border-amber-200 bg-amber-50/70 p-3 text-xs"
                >
                  <div class="font-semibold text-amber-900">
                    ไม่พบสินค้านี้ในคลัง ({{ draftOrder.unmatched_items.join(', ') }})
                  </div>
                  <p class="mt-0.5 text-[11px] text-amber-700">
                    เลือกเทียบกับสินค้าที่มีอยู่ หรือเพิ่มเป็นสินค้าใหม่เข้าคลัง:
                  </p>
                  <div class="mt-2 flex flex-wrap gap-2">
                    <button
                      @click="showAddItemPicker = true"
                      class="rounded-lg border border-amber-300 bg-white px-2.5 py-1 text-[11px] font-semibold text-amber-900 hover:bg-amber-100"
                    >
                      เลือกสินค้าที่มีในคลัง
                    </button>
                    <button
                      @click="openQuickCreateFromUnmatched(draftOrder.unmatched_items[0])"
                      class="rounded-lg bg-amber-600 px-2.5 py-1 text-[11px] font-semibold text-white hover:bg-amber-700"
                    >
                      + เพิ่ม "{{ draftOrder.unmatched_items[0] }}" เข้าคลังสินค้า
                    </button>
                  </div>

                  <!-- Quick Create Product Inline Form -->
                  <div
                    v-if="showQuickCreateProduct"
                    class="mt-3 space-y-2 border-t border-amber-200 pt-2.5"
                  >
                    <div class="grid grid-cols-1 gap-2 sm:grid-cols-3">
                      <input
                        v-model="newProdName"
                        type="text"
                        placeholder="ชื่อสินค้า"
                        class="rounded-lg border border-slate-200 bg-white px-2.5 py-1.5 text-xs text-slate-900 sm:col-span-2"
                      />
                      <input
                        v-model.number="newProdPrice"
                        type="number"
                        min="1"
                        placeholder="ราคา (฿)"
                        class="rounded-lg border border-slate-200 bg-white px-2.5 py-1.5 font-mono text-xs text-slate-900"
                      />
                    </div>
                    <div class="flex items-center justify-end gap-2">
                      <button
                        @click="showQuickCreateProduct = false"
                        class="text-xs text-slate-500 hover:text-slate-700"
                      >
                        ยกเลิก
                      </button>
                      <button
                        @click="handleCreateProduct"
                        :disabled="isCreatingProd"
                        class="rounded-lg bg-indigo-600 px-3 py-1.5 text-xs font-semibold text-white hover:bg-indigo-700"
                      >
                        {{ isCreatingProd ? 'กำลังบันทึก...' : 'บันทึกเข้าคลัง & ดึงลงบิล' }}
                      </button>
                    </div>
                  </div>
                </div>

                <div
                  v-if="draftOrder.items.length === 0"
                  class="rounded-xl border border-dashed border-slate-200 py-8 text-center text-xs text-slate-400"
                >
                  ยังไม่มีรายการสินค้าที่ตรงกับในคลัง
                </div>

                <div v-else class="divide-y divide-slate-100 rounded-xl border border-slate-200">
                  <div
                    v-for="(item, idx) in draftOrder.items"
                    :key="idx"
                    :class="['p-3', item.stock_status !== 'IN_STOCK' ? 'bg-amber-50/50' : 'bg-white']"
                  >
                    <div class="flex items-start justify-between gap-3">
                      <div class="min-w-0 flex-1">
                        <div class="text-xs font-semibold text-slate-900 leading-snug">
                          {{ item.matched_product.name }}
                        </div>
                        <div class="mt-0.5 flex flex-wrap items-center gap-2 text-[11px] text-slate-500">
                          <span class="font-mono text-slate-400">{{ item.matched_product.sku }}</span>
                          <span>•</span>
                          <span>฿{{ formatCurrency(item.matched_product.unit_price) }} / {{ item.matched_product.unit }}</span>
                          <span>•</span>
                          <span
                            :class="
                              item.stock_status === 'IN_STOCK'
                                ? 'text-emerald-600 font-medium'
                                : 'text-amber-700 font-semibold'
                            "
                          >
                            คงเหลือ {{ item.available_stock }} {{ item.matched_product.unit }}
                          </span>
                        </div>
                      </div>

                      <!-- Stepper + Line Total + Delete -->
                      <div class="flex shrink-0 items-center gap-2.5">
                        <div class="flex items-center rounded-lg border border-slate-200 bg-white">
                          <button
                            @click="stepItemQty(item, -1)"
                            class="px-2 py-1 text-slate-500 hover:bg-slate-50 hover:text-slate-900"
                          >
                            <Minus class="h-3 w-3" />
                          </button>
                          <span class="min-w-[28px] text-center font-mono text-xs font-bold text-slate-900">
                            {{ item.requested_qty }}
                          </span>
                          <button
                            @click="stepItemQty(item, 1)"
                            class="px-2 py-1 text-slate-500 hover:bg-slate-50 hover:text-slate-900"
                          >
                            <Plus class="h-3 w-3" />
                          </button>
                        </div>

                        <div class="w-20 text-right font-mono text-xs font-bold text-slate-900">
                          ฿{{ formatCurrency(item.line_total) }}
                        </div>

                        <button
                          @click="removeDraftItem(idx)"
                          class="text-slate-300 hover:text-rose-500"
                          title="ลบรายการ"
                        >
                          <Trash2 class="h-3.5 w-3.5" />
                        </button>
                      </div>
                    </div>

                    <!-- Out of stock resolution bar -->
                    <div
                      v-if="item.stock_status !== 'IN_STOCK'"
                      class="mt-2 flex flex-wrap items-center gap-2 border-t border-amber-200/60 pt-2 text-[11px]"
                    >
                      <button
                        v-if="item.available_stock > 0"
                        @click="adjustQtyToAvailable(item)"
                        class="rounded-md border border-amber-300 bg-white px-2 py-1 font-medium text-amber-900 hover:bg-amber-100"
                      >
                        ปรับจำนวนเป็น {{ item.available_stock }} {{ item.matched_product.unit }}
                      </button>
                      <button
                        v-if="item.substitute_product"
                        @click="swapWithSubstitute(item)"
                        class="inline-flex items-center gap-1 rounded-md bg-amber-600 px-2.5 py-1 font-semibold text-white hover:bg-amber-700"
                      >
                        <ArrowRightLeft class="h-3 w-3" />
                        สลับเป็นรุ่นทดแทน ({{ item.substitute_product.name }})
                      </button>
                      <button
                        @click="activeTab = 'inventory'; inventorySubTab = 'products'; openRestockForm(item.matched_product)"
                        class="rounded-md border border-slate-200 bg-white px-2 py-1 font-medium text-slate-700 hover:bg-slate-50"
                      >
                        ไปหน้าคลังสินค้าเพื่อรับของเข้า →
                      </button>
                    </div>
                  </div>
                </div>
              </div>
            </div>

            <!-- 3. Bottom Totals & Primary Actions -->
            <div class="mt-6 border-t border-slate-100 pt-4">
              <div class="space-y-1 text-xs">
                <div class="flex justify-between text-slate-500">
                  <span>ยอดก่อนภาษี</span>
                  <span class="font-mono text-slate-800">฿{{ formatCurrency(draftOrder.sub_total) }}</span>
                </div>
                <div class="flex justify-between text-slate-500">
                  <span>ภาษีมูลค่าเพิ่ม (VAT 7%)</span>
                  <span class="font-mono text-slate-800">฿{{ formatCurrency(draftOrder.vat_amount) }}</span>
                </div>
                <div class="flex justify-between pt-1.5 text-sm font-bold text-slate-900">
                  <span>ยอดสุทธิ</span>
                  <span class="font-mono text-lg text-indigo-600">฿{{ formatCurrency(draftOrder.grand_total) }}</span>
                </div>
              </div>

              <div v-if="confirmError" class="mt-3 rounded-lg bg-rose-50 p-2.5 text-xs text-rose-700">
                {{ confirmError }}
              </div>

              <div class="mt-4 flex gap-2">
                <button
                  @click="handleCopyDraftForLine"
                  :disabled="draftOrder.items.length === 0"
                  class="inline-flex items-center justify-center gap-1.5 rounded-xl border border-slate-200 bg-white px-3.5 py-2.5 text-xs font-semibold text-slate-700 hover:bg-slate-50 disabled:opacity-50"
                >
                  <Copy class="h-3.5 w-3.5 text-slate-500" />
                  {{ copiedDraftLine ? 'คัดลอกแล้ว' : 'คัดลอกส่ง LINE' }}
                </button>

                <button
                  @click="handleConfirmOrder"
                  :disabled="isConfirming || draftOrder.has_stock_warnings || draftOrder.items.length === 0"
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
        </section>
      </div>

      <!-- ==================== TAB 2: INVENTORY (WITH SUB-TAB SWITCHER) ==================== -->
      <div v-if="activeTab === 'inventory'" class="space-y-4">
        <!-- Segmented Sub-Tab Toggle (Products vs Stock Ledger) -->
        <div class="flex items-center justify-between">
          <div class="inline-flex rounded-xl border border-slate-200 bg-white p-1">
            <button
              @click="inventorySubTab = 'products'"
              :class="[
                'flex items-center gap-1.5 rounded-lg px-3.5 py-1.5 text-xs font-semibold transition',
                inventorySubTab === 'products'
                  ? 'bg-indigo-600 text-white'
                  : 'text-slate-600 hover:text-slate-900',
              ]"
            >
              <Layers class="h-3.5 w-3.5" />
              <span>รายการสินค้า ({{ products.length }})</span>
            </button>
            <button
              @click="inventorySubTab = 'movements'"
              :class="[
                'flex items-center gap-1.5 rounded-lg px-3.5 py-1.5 text-xs font-semibold transition',
                inventorySubTab === 'movements'
                  ? 'bg-indigo-600 text-white'
                  : 'text-slate-600 hover:text-slate-900',
              ]"
            >
              <ArrowRightLeft class="h-3.5 w-3.5" />
              <span>ประวัติความเคลื่อนไหวสต็อก</span>
            </button>
          </div>
        </div>

        <!-- SUB-TAB A: PRODUCT CATALOG -->
        <div v-if="inventorySubTab === 'products'" class="rounded-xl border border-slate-200 bg-white p-4 sm:p-5">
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

              <button
                @click="showQuickCreateProduct = !showQuickCreateProduct"
                class="inline-flex items-center gap-1 rounded-lg bg-indigo-600 px-3 py-1.5 text-xs font-semibold text-white hover:bg-indigo-700"
              >
                <Plus class="h-3.5 w-3.5" />
                เพิ่มสินค้าใหม่
              </button>

              <button
                @click="exportProductsToCsv(filteredProducts)"
                class="inline-flex items-center gap-1 rounded-lg border border-slate-200 bg-white px-2.5 py-1.5 text-xs font-medium text-slate-700 hover:bg-slate-50"
              >
                <Download class="h-3.5 w-3.5" />
                CSV
              </button>
            </div>
          </div>

          <!-- New Product Form inside Inventory Tab -->
          <div
            v-if="showQuickCreateProduct"
            class="mb-4 rounded-xl border border-indigo-100 bg-indigo-50/50 p-3.5"
          >
            <div class="mb-2.5 flex items-center justify-between text-xs font-bold text-slate-800">
              <span>เพิ่มสินค้าใหม่เข้าคลัง</span>
              <button @click="showQuickCreateProduct = false" class="text-slate-400 hover:text-slate-600">
                <X class="h-4 w-4" />
              </button>
            </div>
            <div class="grid grid-cols-1 gap-2.5 sm:grid-cols-5">
              <input
                v-model="newProdName"
                type="text"
                placeholder="ชื่อสินค้า (เช่น แผ่นรองเมาส์)"
                class="rounded-lg border border-slate-200 bg-white px-3 py-1.5 text-xs text-slate-900 sm:col-span-2"
              />
              <input
                v-model="newProdAliases"
                type="text"
                placeholder="คำเรียกในแชท (เช่น รองเม้า,แผ่นรอง)"
                class="rounded-lg border border-slate-200 bg-white px-3 py-1.5 text-xs text-slate-900"
              />
              <input
                v-model.number="newProdPrice"
                type="number"
                min="1"
                placeholder="ราคา (฿)"
                class="rounded-lg border border-slate-200 bg-white px-3 py-1.5 font-mono text-xs text-slate-900"
              />
              <div class="flex gap-2">
                <input
                  v-model.number="newProdStock"
                  type="number"
                  min="0"
                  placeholder="สต็อก"
                  class="w-20 rounded-lg border border-slate-200 bg-white px-2.5 py-1.5 font-mono text-xs text-slate-900"
                />
                <button
                  @click="handleCreateProduct"
                  :disabled="isCreatingProd || !newProdName.trim()"
                  class="flex-1 rounded-lg bg-indigo-600 px-3 py-1.5 text-xs font-semibold text-white hover:bg-indigo-700 disabled:opacity-50"
                >
                  บันทึก
                </button>
              </div>
            </div>
          </div>

          <div class="mb-3 flex flex-wrap gap-1.5">
            <button
              v-for="cat in categories"
              :key="cat"
              @click="selectedCategory = cat"
              :class="[
                'rounded-lg px-2.5 py-1 text-xs font-medium transition',
                selectedCategory === cat
                  ? 'bg-indigo-600 text-white'
                  : 'bg-slate-100 text-slate-600 hover:bg-slate-200/70',
              ]"
            >
              {{ cat === 'ALL' ? 'ทั้งหมด' : cat }}
            </button>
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
                    <div
                      v-if="activeRestockProductId === prod.id"
                      class="inline-flex items-center justify-end gap-1.5"
                    >
                      <input
                        v-model.number="restockQty"
                        type="number"
                        min="1"
                        placeholder="จำนวน"
                        class="w-16 rounded-lg border border-indigo-300 bg-white px-2 py-1 text-right font-mono text-xs text-slate-900 focus:border-indigo-500 focus:outline-none"
                      />
                      <input
                        v-model="restockNote"
                        type="text"
                        placeholder="หมายเหตุ (เช่น ล็อตใหม่)"
                        class="hidden w-28 rounded-lg border border-slate-200 bg-white px-2 py-1 text-xs text-slate-900 focus:border-indigo-500 focus:outline-none sm:inline-block"
                      />
                      <button
                        @click="handleSubmitRestock(prod)"
                        :disabled="restockingId === prod.id || !restockQty || restockQty < 1"
                        class="rounded-lg bg-indigo-600 px-2.5 py-1 text-xs font-semibold text-white hover:bg-indigo-700 disabled:opacity-50"
                      >
                        บันทึก
                      </button>
                      <button
                        @click="activeRestockProductId = null"
                        class="rounded-lg border border-slate-200 bg-white px-2 py-1 text-xs text-slate-500 hover:bg-slate-50"
                      >
                        ยกเลิก
                      </button>
                    </div>
                    <button
                      v-else
                      @click="openRestockForm(prod)"
                      class="rounded-lg border border-slate-200 bg-white px-2.5 py-1 text-xs font-medium text-slate-700 hover:bg-slate-50"
                    >
                      เติมสต็อก
                    </button>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>

        <!-- SUB-TAB B: STOCK MOVEMENTS LEDGER -->
        <div v-if="inventorySubTab === 'movements'" class="rounded-xl border border-slate-200 bg-white p-4 sm:p-5">
          <div class="mb-4 flex items-center justify-between gap-2">
            <div>
              <h2 class="text-sm font-bold text-slate-900">ประวัติความเคลื่อนไหวสต็อก</h2>
              <p class="text-xs text-slate-500">รายการตัดสต็อกจากการยืนยันบิล, เติมสต็อก, และคืนสต็อกเมื่อยกเลิกบิล</p>
            </div>
          </div>

          <div
            v-if="!stats?.recent_movements || stats.recent_movements.length === 0"
            class="rounded-lg bg-slate-50 p-6 text-center text-xs text-slate-400"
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
          <h2 class="text-sm font-bold text-slate-900">รายการคำสั่งซื้อ ({{ orders.length }})</h2>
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
          ยังไม่มีรายการคำสั่งซื้อ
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

      <!-- ==================== TAB 4: DASHBOARD / OVERVIEW (ภาพรวม) ==================== -->
      <div v-if="activeTab === 'dashboard'" class="space-y-4">
        <!-- KPI Summary Cards -->
        <div class="grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-4">
          <div class="rounded-xl border border-slate-200 bg-white p-4">
            <div class="text-xs font-medium text-slate-500">ยอดขายสุทธิ (รวม VAT)</div>
            <div class="mt-1.5 font-mono text-2xl font-bold text-slate-900">
              ฿{{ formatCurrency(stats?.total_revenue || 0) }}
            </div>
            <div class="mt-1 text-[11px] text-emerald-600">คำนวณเฉพาะบิลที่ยืนยันแล้ว</div>
          </div>

          <div class="rounded-xl border border-slate-200 bg-white p-4">
            <div class="text-xs font-medium text-slate-500">คำสั่งซื้อที่ยืนยันแล้ว</div>
            <div class="mt-1.5 font-mono text-2xl font-bold text-slate-900">
              {{ stats?.total_orders || 0 }}
              <span class="text-sm font-normal text-slate-500">บิล</span>
            </div>
            <div class="mt-1 text-[11px] text-slate-500">
              แชทรอตรวจสอบ: <span class="font-semibold text-indigo-600">{{ pendingInboxCount }} รายการ</span>
            </div>
          </div>

          <div class="rounded-xl border border-slate-200 bg-white p-4">
            <div class="text-xs font-medium text-slate-500">สินค้าต้องเติมสต็อก</div>
            <div class="mt-1.5 font-mono text-2xl font-bold text-amber-600">
              {{ (stats?.low_stock_count || 0) + (stats?.out_of_stock_count || 0) }}
              <span class="text-sm font-normal text-slate-500">รายการ</span>
            </div>
            <div class="mt-1 text-[11px] text-slate-500">
              หมดสต็อก {{ stats?.out_of_stock_count || 0 }} • ใกล้หมด {{ stats?.low_stock_count || 0 }}
            </div>
          </div>

          <div class="rounded-xl border border-slate-200 bg-white p-4">
            <div class="text-xs font-medium text-slate-500">เวลาที่ประหยัดได้จาก AI</div>
            <div class="mt-1.5 font-mono text-2xl font-bold text-indigo-600">
              ~{{ stats?.estimated_saved_mins || 0 }}
              <span class="text-sm font-normal text-slate-500">นาที</span>
            </div>
            <div class="mt-1 text-[11px] text-slate-500">
              ความเร็วสกัดเฉลี่ย {{ stats?.avg_extraction_ms || 12 }} ms/ออเดอร์
            </div>
          </div>
        </div>

        <!-- Two-Column Overview: Low Stock Alerts & Recent Confirmed Orders -->
        <div class="grid grid-cols-1 gap-4 lg:grid-cols-2">
          <!-- Low Stock Alert Card -->
          <div class="rounded-xl border border-slate-200 bg-white p-4 sm:p-5">
            <div class="mb-3 flex items-center justify-between">
              <h3 class="text-sm font-bold text-slate-900">สินค้าใกล้หมด / หมดสต็อก</h3>
              <button
                @click="activeTab = 'inventory'; inventorySubTab = 'products'"
                class="text-xs font-semibold text-indigo-600 hover:underline"
              >
                จัดการคลังสินค้า →
              </button>
            </div>

            <div
              v-if="products.filter((p) => p.stock <= p.min_stock).length === 0"
              class="rounded-lg bg-emerald-50 p-6 text-center text-xs font-medium text-emerald-700"
            >
              สต็อกสินค้าทุกรายการอยู่ในเกณฑ์ปกติ
            </div>
            <div v-else class="divide-y divide-slate-100 rounded-xl border border-slate-200">
              <div
                v-for="prod in products.filter((p) => p.stock <= p.min_stock)"
                :key="prod.id"
                class="flex items-center justify-between gap-3 p-3 text-xs"
              >
                <div class="min-w-0">
                  <div class="truncate font-semibold text-slate-900">{{ prod.name }}</div>
                  <div class="font-mono text-[11px] text-slate-400">{{ prod.sku }} • ขั้นต่ำ {{ prod.min_stock }} {{ prod.unit }}</div>
                </div>
                <div class="flex shrink-0 items-center gap-2">
                  <span
                    :class="[
                      'rounded-full px-2.5 py-0.5 font-mono text-[11px] font-bold',
                      prod.stock === 0 ? 'bg-rose-100 text-rose-700' : 'bg-amber-100 text-amber-800',
                    ]"
                  >
                    {{ prod.stock === 0 ? 'หมดสต็อก' : `เหลือ ${prod.stock} ${prod.unit}` }}
                  </span>
                </div>
              </div>
            </div>
          </div>

          <!-- Recent Orders Card -->
          <div class="rounded-xl border border-slate-200 bg-white p-4 sm:p-5">
            <div class="mb-3 flex items-center justify-between">
              <h3 class="text-sm font-bold text-slate-900">คำสั่งซื้อล่าสุด</h3>
              <button
                @click="activeTab = 'orders'"
                class="text-xs font-semibold text-indigo-600 hover:underline"
              >
                ดูทั้งหมด ({{ orders.length }}) →
              </button>
            </div>

            <div
              v-if="orders.length === 0"
              class="rounded-lg bg-slate-50 p-6 text-center text-xs text-slate-400"
            >
              ยังไม่มีคำสั่งซื้อ
            </div>
            <div v-else class="divide-y divide-slate-100 rounded-xl border border-slate-200">
              <div
                v-for="ord in orders.slice(0, 5)"
                :key="ord.id"
                class="flex items-center justify-between gap-3 p-3 text-xs"
              >
                <div class="min-w-0">
                  <div class="flex items-center gap-2">
                    <span class="font-mono font-bold text-indigo-600">{{ ord.order_number }}</span>
                    <span class="truncate font-medium text-slate-800">{{ ord.customer_name }}</span>
                  </div>
                  <div class="text-[11px] text-slate-400">{{ formatDate(ord.created_at) }}</div>
                </div>
                <div class="flex shrink-0 items-center gap-2">
                  <span class="font-mono font-bold text-slate-900">฿{{ formatCurrency(ord.grand_total) }}</span>
                  <button
                    @click="selectedInvoiceOrder = ord"
                    class="rounded-lg border border-slate-200 px-2 py-1 text-[11px] font-medium text-slate-700 hover:bg-slate-50"
                  >
                    ดูบิล
                  </button>
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- System Concurrency Stress-Test Section -->
        <div class="rounded-xl border border-slate-200 bg-white p-4 sm:p-5">
          <div class="flex items-center justify-between gap-2">
            <div>
              <h3 class="text-sm font-bold text-slate-900">ทดสอบการตัดสต็อกพร้อมกัน (Atomic Stock Reservation Test)</h3>
              <p class="text-xs text-slate-500">จำลองเหตุการณ์พนักงานหลายแชทยืนยันบิลแย่งสินค้าชิ้นสุดท้ายพร้อมกันในระดับเสี้ยววินาที</p>
            </div>
            <button
              @click="showSimulator = !showSimulator"
              class="rounded-lg border border-slate-200 bg-white px-3 py-1.5 text-xs font-semibold text-slate-700 hover:bg-slate-50"
            >
              {{ showSimulator ? 'ซ่อนตัวจำลอง' : 'เปิดการทดสอบ' }}
            </button>
          </div>
          <div v-if="showSimulator" class="mt-4">
            <ConcurrencySimulator :products="products" @refresh="loadAllData" />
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
