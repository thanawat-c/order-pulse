<script setup lang="ts">
import { ref, computed, watch, onMounted, onUnmounted } from 'vue'
import {
  PackageCheck,
  AlertTriangle,
  CheckCircle2,
  XCircle,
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
  PackagePlus,
  ChevronDown,
  ChevronLeft,
  ChevronRight,
  Settings,
  Users,
  ArrowRight,
  CircleDollarSign,
  Wallet,
  CreditCard,
  Boxes,
  Flame,
  TrendingUp,
  Zap,
  FileText,
  ClipboardList,
} from 'lucide-vue-next'
import { api, getStoredUser, getStoredToken, setOnUnauthorized } from './services/api'
import {
  buildLineDraftSummary,
  exportOrdersToCsv,
  exportProductsToCsv,
  exportStockMovementsToCsv,
} from './utils/export'
import type {
  AuthUser,
  ChatMessage,
  DashboardStats,
  Order,
  ParseOrderResult,
  ParsedOrderItem,
  Product,
  StockMovement,
} from './types/order'
import InvoiceModal from './components/InvoiceModal.vue'
import LoginView from './components/LoginView.vue'
import RestockModal from './components/RestockModal.vue'
import ProductFormModal from './components/ProductFormModal.vue'
import RolePermissionModal from './components/RolePermissionModal.vue'
import AuditLogModal from './components/AuditLogModal.vue'
import CustomSelect, { type SelectOption } from './components/ui/CustomSelect.vue'
import ConfirmDialog from './components/ui/ConfirmDialog.vue'
import { ShieldCheck, UserCheck } from 'lucide-vue-next'

const cancelReasonOptions: SelectOption[] = [
  { value: 'ลูกค้าร้องขอยกเลิกคำสั่งซื้อ', label: 'ลูกค้าร้องขอยกเลิกคำสั่งซื้อ' },
  { value: 'สินค้าหมดสต็อกกะทันหัน', label: 'สินค้าหมดสต็อกกะทันหัน' },
  { value: 'ข้อมูลที่อยู่จัดส่งหรือเบอร์ติดต่อไม่ถูกต้อง', label: 'ข้อมูลที่อยู่จัดส่งหรือเบอร์ติดต่อไม่ถูกต้อง' },
  { value: 'ลูกค้าเปลี่ยนใจสั่งซื้อรายการอื่น', label: 'ลูกค้าเปลี่ยนใจสั่งซื้อรายการอื่น' },
  { value: 'custom', label: 'ระบุเหตุผลอื่นๆ...' },
]

const currentUser = ref<AuthUser | null>(getStoredToken() ? getStoredUser() : null)
const activeTab = ref<'workbench' | 'orders' | 'inventory' | 'dashboard'>('workbench')
const mobilePane = ref<'inbox' | 'chat' | 'order'>('order')
const inventorySubTab = ref<'products' | 'movements'>('products')
const showRoleModal = ref(false)
const showAuditLogModal = ref(false)
const userMenuOpen = ref(false)

function getUserInitials(name?: string): string {
  if (!name) return 'U'
  const parts = name.trim().split(/\s+/)
  if (parts.length >= 2) {
    return (parts[0][0] + parts[1][0]).toUpperCase()
  }
  return name.slice(0, 2).toUpperCase()
}

function getRoleLabel(role?: string): string {
  switch (role) {
    case 'SUPERADMIN':
      return 'Superadmin'
    case 'ADMIN':
      return 'Admin'
    case 'STAFF':
      return 'Staff'
    case 'VIEWER':
      return 'Viewer'
    default:
      return role || 'Staff'
  }
}

const canCancelOrders = computed(() => {
  if (!currentUser.value) return false
  if (currentUser.value.role === 'SUPERADMIN') return true
  return currentUser.value.permissions?.can_cancel_orders === true
})

const canManageInventory = computed(() => {
  if (!currentUser.value) return false
  if (currentUser.value.role === 'SUPERADMIN') return true
  return currentUser.value.permissions?.can_manage_inventory === true
})

const canConfirmPayment = computed(() => {
  if (!currentUser.value) return false
  if (currentUser.value.role === 'SUPERADMIN') return true
  return currentUser.value.permissions?.can_confirm_payment === true
})

const canExportData = computed(() => {
  if (!currentUser.value) return false
  if (currentUser.value.role === 'SUPERADMIN') return true
  return currentUser.value.permissions?.can_export_data === true
})

const canCreateOrders = computed(() => {
  if (!currentUser.value) return false
  return currentUser.value.role !== 'VIEWER'
})

const stats = ref<DashboardStats | null>(null)
const products = ref<Product[]>([])
const orders = ref<Order[]>([])
const inboxMessages = ref<ChatMessage[]>([])
const activeInboxId = ref<number | undefined>(undefined)
const loadingInit = ref(false)

const isEditingCustomer = ref(false)
const showAddItemPicker = ref(false)

const searchQuery = ref('')
const selectedCategory = ref('ALL')
const orderSearchQuery = ref('')
const orderStatusFilter = ref<'ALL' | 'CONFIRMED' | 'CANCELLED'>('ALL')

// Modal states for Restocking and Product Create/Edit
const restockTargetProduct = ref<Product | null>(null)
const isSubmittingRestock = ref(false)

const showProductModal = ref(false)
const editingProduct = ref<Product | null>(null)
const initialModalProdName = ref('')
const initialModalProdAliases = ref('')
const isSavingProduct = ref(false)

const rawChatInput = ref('')
const followUpText = ref('')
const isEditingRawChat = ref(false)
const sourceChannel = ref('LINE OA')
const isParsing = ref(false)
const isConfirming = ref(false)
const parseError = ref('')
const confirmError = ref('')
const successBanner = ref('')
const errorBanner = ref('')

watch(successBanner, (val) => {
  if (val) {
    setTimeout(() => {
      if (successBanner.value === val) {
        successBanner.value = ''
      }
    }, 4500)
  }
})

// Confirmation dialog state for destructive actions
const cancelOrderReason = ref('ลูกค้าร้องขอยกเลิกคำสั่งซื้อ')
const customCancelReason = ref('')
const confirmDialog = ref<{
  open: boolean
  isCancelOrder?: boolean
  title: string
  message: string
  confirmLabel: string
  onConfirm: () => Promise<void> | void
}>({
  open: false,
  isCancelOrder: false,
  title: '',
  message: '',
  confirmLabel: 'ยืนยัน',
  onConfirm: () => {},
})

const draftOrder = ref<ParseOrderResult | null>(null)
const currentIdempotencyKey = ref('')
const selectedInvoiceOrder = ref<Order | null>(null)
const copiedDraftLine = ref(false)
const pickerSearch = ref('')
const mappingUnmatchedText = ref('')
const movementSearchQuery = ref('')
const movementTypeFilter = ref<'ALL' | 'OUT' | 'IN' | 'RESTORE'>('ALL')
const selectedPaymentMethod = ref<'TRANSFER' | 'CREDIT_30D' | 'COD'>('TRANSFER')

function getProductUnit(sku?: string, name?: string): string {
  const prod = products.value.find((p) => (sku && p.sku === sku) || (name && p.name === name))
  return prod?.unit || 'ชิ้น'
}

function formatMovementReason(reason?: string): string {
  if (!reason) return '-'
  if (reason === 'Order Confirmed' || reason.toLowerCase() === 'order confirmed') {
    return 'ตัดสต็อกจากการยืนยันคำสั่งซื้อ'
  }
  return reason
}

function getMovementBadge(mov: StockMovement) {
  if (mov.change_qty < 0 || mov.doc_type === 'ORDER_DEDUCTION') {
    return {
      label: 'ตัดสต็อก (ขาย)',
      class: 'bg-rose-50 text-rose-700 border-rose-200',
    }
  }
  if (mov.doc_type === 'RESTOCK_REVERSAL' || mov.reason.includes('คืนสต็อก') || mov.reason.includes('ยกเลิก')) {
    return {
      label: 'คืนสต็อก',
      class: 'bg-blue-50 text-blue-700 border-blue-200',
    }
  }
  if (mov.doc_type === 'INITIAL_INVENTORY') {
    return {
      label: 'สต็อกตั้งต้น',
      class: 'bg-slate-100 text-slate-700 border-slate-200',
    }
  }
  return {
    label: 'รับเข้าคลัง',
    class: 'bg-emerald-50 text-emerald-700 border-emerald-200',
  }
}

function openOrderFromReference(orderNumber: string) {
  const ord = orders.value.find((o) => o.order_number === orderNumber)
  if (ord) {
    selectedInvoiceOrder.value = ord
  } else {
    activeTab.value = 'orders'
    orderSearchQuery.value = orderNumber
  }
}

function exportMovementsCsv() {
  exportStockMovementsToCsv(filteredMovements.value, (sku, name) => getProductUnit(sku, name))
}

const filteredMovements = computed(() => {
  const list = stats.value?.recent_movements || []
  const q = movementSearchQuery.value.trim().toLowerCase()
  const filter = movementTypeFilter.value

  return list.filter((m) => {
    // Type Filter
    if (filter === 'OUT' && m.change_qty >= 0) return false
    if (filter === 'IN' && (m.change_qty <= 0 || m.doc_type === 'RESTOCK_REVERSAL' || m.reason.includes('คืนสต็อก'))) return false
    if (filter === 'RESTORE' && !(m.doc_type === 'RESTOCK_REVERSAL' || m.reason.includes('คืนสต็อก') || m.reason.includes('ยกเลิก'))) return false

    // Search Query
    if (!q) return true
    return (
      m.product_name.toLowerCase().includes(q) ||
      (m.sku && m.sku.toLowerCase().includes(q)) ||
      (m.reason && m.reason.toLowerCase().includes(q)) ||
      (m.reference_id && m.reference_id.toLowerCase().includes(q)) ||
      (m.inspector && m.inspector.toLowerCase().includes(q))
    )
  })
})

function cleanUnmatchedKeyword(rawPhrase: string): string {
  return rawPhrase
    .replace(/^(อยากได้|เอา|สั่ง|ขอ|รับ|เพิ่ม)\s*/i, '')
    .replace(/\s*\d+\s*(อัน|ชิ้น|กล่อง|แพ็ค|แพค|รีม|ม้วน|เส้น|ตัว|ตลับ|ชุด|แกลลอน|ขวด|ใบ|แผ่น|ลัง|ห่อ)?\s*(ด้วยครับ|ด้วยค่ะ|ครับ|ค่ะ)?$/i, '')
    .trim()
}

function openMapUnmatchedPicker(rawPhrase: string) {
  mappingUnmatchedText.value = rawPhrase
  pickerSearch.value = ''
  showAddItemPicker.value = true
}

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

function openCreateProductModal(rawPhrase = '') {
  if (!canManageInventory.value) {
    errorBanner.value = 'บทบาทของคุณไม่มีสิทธิ์เพิ่มสินค้าใหม่ กรุณาติดต่อผู้จัดการหรือ Superadmin'
    return
  }
  editingProduct.value = null
  if (rawPhrase) {
    const cleaned = cleanUnmatchedKeyword(rawPhrase)
    initialModalProdName.value = cleaned || rawPhrase
    initialModalProdAliases.value = cleaned || rawPhrase
  } else {
    initialModalProdName.value = ''
    initialModalProdAliases.value = ''
  }
  showProductModal.value = true
}

function openEditProductModal(prod: Product) {
  if (!canManageInventory.value) {
    errorBanner.value = 'บทบาทของคุณไม่มีสิทธิ์แก้ไขข้อมูลสินค้า กรุณาติดต่อผู้จัดการหรือ Superadmin'
    return
  }
  editingProduct.value = prod
  initialModalProdName.value = ''
  initialModalProdAliases.value = ''
  showProductModal.value = true
}

async function handleSaveProduct(payload: any) {
  isSavingProduct.value = true
  try {
    if (payload.id) {
      await api.updateProduct(payload.id, {
        sku: payload.sku,
        name: payload.name,
        category: payload.category,
        unit: payload.unit,
        unit_price: payload.unit_price,
        cost_price: payload.cost_price,
        min_stock: payload.min_stock,
        barcode: payload.barcode,
        supplier: payload.supplier,
        substitute_sku: payload.substitute_sku,
        aliases: payload.aliases,
        description: payload.description,
      })
      successBanner.value = `อัปเดตข้อมูลสินค้า "${payload.name}" เรียบร้อยแล้ว`
    } else {
      await api.createProduct({
        sku: payload.sku,
        name: payload.name,
        category: payload.category,
        unit: payload.unit,
        unit_price: payload.unit_price,
        cost_price: payload.cost_price,
        stock: payload.stock,
        min_stock: payload.min_stock,
        barcode: payload.barcode,
        supplier: payload.supplier,
        substitute_sku: payload.substitute_sku,
        aliases: payload.aliases,
        description: payload.description,
      })
      successBanner.value = `เพิ่มสินค้าใหม่ "${payload.name}" เข้าคลังเรียบร้อยแล้ว`
    }
    showProductModal.value = false
    await loadAllData()
    if (rawChatInput.value.trim()) {
      await handleParseChat()
    }
  } catch (err: any) {
    errorBanner.value = err.message || 'ไม่สามารถบันทึกข้อมูลสินค้าได้'
  } finally {
    isSavingProduct.value = false
  }
}

function openRestockModal(prod: Product) {
  if (!canManageInventory.value) {
    errorBanner.value = 'บทบาทของคุณไม่มีสิทธิ์รับสต็อกสินค้า กรุณาติดต่อผู้จัดการหรือ Superadmin'
    return
  }
  restockTargetProduct.value = prod
}

async function handleConfirmRestock(payload: any) {
  isSubmittingRestock.value = true
  try {
    await api.restockProduct(payload.product.id, {
      quantity: payload.quantity,
      cost_price: payload.cost_price,
      supplier: payload.supplier,
      po_number: payload.po_number,
      batch_no: payload.batch_no,
      inspector: payload.inspector,
      reason: payload.reason,
    })
    restockTargetProduct.value = null
    await loadAllData()
    if (draftOrder.value) {
      recalculateDraftTotals()
    }
    successBanner.value = `รับสินค้าเข้าคลัง "${payload.product.name}" เพิ่ม +${payload.quantity} ${payload.product.unit} (PO: ${payload.po_number || '-'}) เรียบร้อยแล้ว`
  } catch (err: any) {
    errorBanner.value = err.message || 'เกิดข้อผิดพลาดในการรับสต็อก'
  } finally {
    isSubmittingRestock.value = false
  }
}

const activeInboxMessage = computed(() =>
  inboxMessages.value.find((m) => m.id === activeInboxId.value)
)

const activeProcessedOrder = computed(() => {
  const ordNum = activeInboxMessage.value?.order_number
  if (!ordNum) return null
  return orders.value.find((o) => o.order_number === ordNum) || null
})

const displayCustomerName = computed(() => {
  const raw = draftOrder.value?.customer_name || ''
  if (!raw || raw.includes('ลูกค้าสั่งซื้อผ่านแชท')) {
    return activeInboxMessage.value?.sender_name || 'ลูกค้า'
  }
  return raw
})

const hasRealCompany = computed(() => {
  const comp = draftOrder.value?.customer_company?.trim()
  return !!comp && comp !== 'ไม่ระบุชื่อบริษัท' && comp !== '-'
})

const hasRealPhone = computed(() => {
  const ph = draftOrder.value?.customer_phone?.trim()
  return !!ph && ph !== '-'
})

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

const filteredOrders = computed(() => {
  return orders.value.filter((o) => {
    const matchStatus =
      orderStatusFilter.value === 'ALL' || o.status === orderStatusFilter.value
    const q = orderSearchQuery.value.trim().toLowerCase()
    if (!q) return matchStatus
    return (
      matchStatus &&
      (o.order_number.toLowerCase().includes(q) ||
        o.customer_name.toLowerCase().includes(q) ||
        (o.customer_company && o.customer_company.toLowerCase().includes(q)) ||
        (o.customer_phone && o.customer_phone.toLowerCase().includes(q)))
    )
  })
})

interface TopSellerItem {
  sku: string
  name: string
  category: string
  quantity: number
  unit: string
  revenue: number
  percent: number
}

const topSellingProducts = computed<TopSellerItem[]>(() => {
  const map = new Map<string, { sku: string; name: string; category: string; quantity: number; unit: string; revenue: number }>()

  const activeOrders = orders.value.filter((o) => o.status !== 'CANCELLED')
  for (const ord of activeOrders) {
    if (!ord.items) continue
    for (const item of ord.items) {
      const key = item.sku || item.product_name
      const existing = map.get(key)
      if (existing) {
        existing.quantity += item.quantity
        existing.revenue += item.line_total
      } else {
        const matchedP = products.value.find((p) => p.sku === item.sku || p.name === item.product_name)
        map.set(key, {
          sku: item.sku || (matchedP?.sku || '-'),
          name: item.product_name,
          category: matchedP?.category || 'ทั่วไป',
          quantity: item.quantity,
          unit: item.unit || 'ชิ้น',
          revenue: item.line_total,
        })
      }
    }
  }

  const list = Array.from(map.values()).sort((a, b) => b.quantity - a.quantity).slice(0, 5)
  const maxQty = list.length > 0 ? Math.max(...list.map((i) => i.quantity)) : 1

  return list.map((item) => ({
    ...item,
    percent: Math.min(100, Math.round((item.quantity / maxQty) * 100)),
  }))
})

const paymentBreakdown = computed(() => {
  const activeOrders = orders.value.filter((o) => o.status !== 'CANCELLED')
  let paid = 0
  let slip = 0
  let credit = 0
  let unpaid = 0

  for (const ord of activeOrders) {
    if (ord.payment_status === 'PAID') {
      paid += ord.grand_total
    } else if (ord.payment_status === 'SLIP_UPLOADED') {
      slip += ord.grand_total
    } else if (ord.payment_status === 'CREDIT') {
      credit += ord.grand_total
    } else {
      unpaid += ord.grand_total
    }
  }

  const total = paid + slip + credit + unpaid
  return {
    paid,
    slip,
    credit,
    unpaid,
    total,
    paidPercent: total > 0 ? Math.round((paid / total) * 100) : 0,
    slipPercent: total > 0 ? Math.round((slip / total) * 100) : 0,
    creditPercent: total > 0 ? Math.round((credit / total) * 100) : 0,
    unpaidPercent: total > 0 ? Math.round((unpaid / total) * 100) : 0,
  }
})

const urgentActionItems = computed(() => {
  const pendingChats = inboxMessages.value.filter((m) => m.status === 'PENDING').length
  const outOfStock = products.value.filter((p) => p.stock === 0).length
  const pendingSlips = orders.value.filter((o) => o.status !== 'CANCELLED' && o.payment_status === 'SLIP_UPLOADED').length
  const lowStock = products.value.filter((p) => p.stock > 0 && p.stock <= p.min_stock).length
  return {
    pendingChats,
    outOfStock,
    pendingSlips,
    lowStock,
    hasUrgent: pendingChats > 0 || outOfStock > 0 || pendingSlips > 0,
  }
})

function handleQuickRestock() {
  if (!canManageInventory.value) {
    errorBanner.value = 'บทบาทของคุณไม่มีสิทธิ์รับสต็อกสินค้า กรุณาติดต่อผู้จัดการหรือ Superadmin'
    return
  }
  const target = products.value.find((p) => p.stock <= p.min_stock) || products.value[0]
  if (target) {
    openRestockModal(target)
  } else {
    activeTab.value = 'inventory'
    inventorySubTab.value = 'products'
  }
}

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
  if (activeInboxMessage.value?.line_user_id && activeInboxId.value) {
    try {
      await api.notifyDraftToLine(activeInboxId.value)
      copiedDraftLine.value = true
      successBanner.value = `ส่งสรุปรายการสั่งซื้อเข้า LINE ของ ${activeInboxMessage.value.sender_name} เรียบร้อยแล้ว`
      setTimeout(() => {
        copiedDraftLine.value = false
      }, 2000)
      return
    } catch {
      // Fallback to clipboard copy
    }
  }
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
    if (inboxData.length > 0 && !activeInboxId.value) {
      const firstPending = inboxData.find((m) => m.status === 'PENDING') || inboxData[0]
      activeInboxId.value = firstPending.id
      rawChatInput.value = firstPending.raw_text
      sourceChannel.value = firstPending.channel
    }

    try {
      const meRes = await api.getCurrentUser()
      if (meRes?.user) {
        currentUser.value = { ...meRes.user, permissions: meRes.permissions }
        localStorage.setItem('orderpulse_user', JSON.stringify(currentUser.value))
      }
    } catch {
      // silently skip if background check fails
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
  mobilePane.value = 'order'
  handleParseChat()
}

async function handleSendFollowUp() {
  const added = followUpText.value.trim()
  if (!added) return
  rawChatInput.value = rawChatInput.value.trim()
    ? `${rawChatInput.value.trim()}\n- ${added}`
    : added
  followUpText.value = ''
  if (activeInboxId.value) {
    try {
      const updated = await api.updateInboxMessage(activeInboxId.value, rawChatInput.value)
      const idx = inboxMessages.value.findIndex((m) => m.id === activeInboxId.value)
      if (idx !== -1) inboxMessages.value[idx] = updated
    } catch {
      // ignore if demo message not found
    }
  }
  await handleParseChat()
}

async function saveEditedRawChat() {
  isEditingRawChat.value = false
  if (activeInboxId.value && rawChatInput.value.trim()) {
    try {
      const updated = await api.updateInboxMessage(activeInboxId.value, rawChatInput.value)
      const idx = inboxMessages.value.findIndex((m) => m.id === activeInboxId.value)
      if (idx !== -1) inboxMessages.value[idx] = updated
    } catch {
      // ignore if demo message not found
    }
  }
  await handleParseChat()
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

function dismissUnmatchedItem(index = 0) {
  if (!draftOrder.value || !draftOrder.value.unmatched_items) return
  draftOrder.value.unmatched_items.splice(index, 1)
}

function handleCancelInboxChat() {
  if (!activeInboxId.value) return
  const currentMsg = activeInboxMessage.value
  confirmDialog.value = {
    open: true,
    title: 'ยืนยันปิดงานแชท (ลูกค้าไม่รับสินค้า)',
    message: `ต้องการปิดงานแชทของ "${currentMsg?.sender_name || 'ลูกค้า'}" โดยไม่ออกบิลและไม่ตัดสต็อกใช่หรือไม่?`,
    confirmLabel: 'ยืนยันปิดแชท (ไม่ออกบิล)',
    onConfirm: async () => {
      confirmDialog.value.open = false
      if (!activeInboxId.value) return
      try {
        await api.cancelInboxMessage(activeInboxId.value)
        await loadAllData()
        const nextPending = inboxMessages.value.find((m) => m.status === 'PENDING')
        if (nextPending) {
          selectInboxMessage(nextPending)
        }
        successBanner.value = `ปิดงานแชทของ "${currentMsg?.sender_name || 'ลูกค้า'}" เรียบร้อยแล้ว (ไม่ออกบิล)`
      } catch (err: any) {
        errorBanner.value = err.message || 'ไม่สามารถปิดงานแชทได้'
      }
    },
  }
}

async function handleReopenInboxChat() {
  if (!canCreateOrders.value) {
    errorBanner.value = 'บทบาทของคุณไม่มีสิทธิ์เปิดแชทกลับมาออกบิลใหม่ (โหมดดูข้อมูลอย่างเดียว)'
    return
  }
  if (!activeInboxId.value) return
  try {
    await api.reopenInboxMessage(activeInboxId.value)
    await loadAllData()
    await handleParseChat()
    successBanner.value = 'เปิดงานแชทกลับมาเป็นสถานะรอออกบิลแล้ว'
  } catch (err: any) {
    errorBanner.value = err.message || 'ไม่สามารถเปิดแชทกลับมาได้'
  }
}

function openProcessedChatOrder() {
  if (!activeInboxMessage.value?.order_number) return
  const matchedOrd = orders.value.find(
    (o) => o.order_number === activeInboxMessage.value?.order_number
  )
  if (matchedOrd) {
    selectedInvoiceOrder.value = matchedOrd
  } else {
    activeTab.value = 'orders'
  }
}

async function selectProductFromPicker(prod: Product) {
  if (!draftOrder.value) return

  // Case 1: Admin clicked "เทียบสินค้าเดิม" on an unmatched phrase -> save alias to product & re-parse in the SAME order!
  if (mappingUnmatchedText.value) {
    const rawPhrase = mappingUnmatchedText.value
    const keyword = cleanUnmatchedKeyword(rawPhrase) || rawPhrase.trim()
    mappingUnmatchedText.value = ''
    pickerSearch.value = ''
    showAddItemPicker.value = false

    const existingAliases = prod.aliases
      ? prod.aliases.split(',').map((s) => s.trim()).filter(Boolean)
      : []
    if (keyword && !existingAliases.some((a) => a.toLowerCase() === keyword.toLowerCase())) {
      existingAliases.push(keyword)
      try {
        await api.updateProduct(prod.id, {
          sku: prod.sku,
          name: prod.name,
          category: prod.category,
          unit: prod.unit,
          unit_price: prod.unit_price,
          min_stock: prod.min_stock,
          aliases: existingAliases.join(', '),
        })
        await loadAllData()
        await handleParseChat()
        successBanner.value = `ผูกคำค้น "${keyword}" เข้ากับ "${prod.name}" ในบิลนี้เรียบร้อยแล้ว`
        return
      } catch {
        // Fallback to manual add in current order if update fails
      }
    }
  }

  // Case 2: Normal "+ เพิ่มสินค้า" into current order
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
  if (!canCreateOrders.value) {
    confirmError.value = 'บทบาทของคุณไม่มีสิทธิ์ออกบิลคำสั่งซื้อ (โหมดดูข้อมูลอย่างเดียว)'
    return
  }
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
      payment_method: selectedPaymentMethod.value,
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

function handleCancelOrder(orderId: number) {
  if (!canCancelOrders.value) {
    errorBanner.value = 'บทบาทของคุณไม่มีสิทธิ์ยกเลิกบิลคำสั่งซื้อ กรุณาติดต่อผู้จัดการหรือ Superadmin'
    return
  }
  const targetOrd = orders.value.find((o) => o.id === orderId)
  cancelOrderReason.value = 'ลูกค้าร้องขอยกเลิกคำสั่งซื้อ'
  customCancelReason.value = ''
  confirmDialog.value = {
    open: true,
    isCancelOrder: true,
    title: 'ยืนยันการยกเลิกคำสั่งซื้อ',
    message: `ต้องการยกเลิกใบสั่งซื้อ ${targetOrd?.order_number || ''} และคืนสต็อกสินค้าทั้งหมดกลับเข้าคลังใช่หรือไม่? ระบบจะส่งข้อความแจ้งเตือนพร้อมเหตุผลเข้า LINE ลูกค้าอัตโนมัติ`,
    confirmLabel: 'ยืนยันยกเลิกบิล & คืนสต็อก',
    onConfirm: async () => {
      confirmDialog.value.open = false
      try {
        const finalReason =
          cancelOrderReason.value === 'custom'
            ? customCancelReason.value.trim() || 'ลูกค้าร้องขอยกเลิกคำสั่งซื้อ'
            : cancelOrderReason.value
        const cancelled = await api.cancelOrder(orderId, finalReason)
        await loadAllData()
        if (draftOrder.value) {
          recalculateDraftTotals()
        }
        if (selectedInvoiceOrder.value && selectedInvoiceOrder.value.id === orderId) {
          selectedInvoiceOrder.value = cancelled
        }
        successBanner.value = `ยกเลิกบิล ${cancelled.order_number} เรียบร้อยแล้ว (แจ้งลูกค้าผ่าน LINE แล้ว)`
      } catch (err: any) {
        errorBanner.value = err.message || 'ไม่สามารถยกเลิกบิลได้'
      }
    },
  }
}

async function handleConfirmPayment(orderId: number) {
  if (!canConfirmPayment.value) {
    errorBanner.value = 'บทบาทของคุณไม่มีสิทธิ์อนุมัติยืนยันการรับชำระเงิน กรุณาติดต่อผู้จัดการหรือ Superadmin'
    return
  }
  try {
    const updated = await api.updateOrderPayment(orderId, { payment_status: 'PAID' })
    await loadAllData()
    if (selectedInvoiceOrder.value && selectedInvoiceOrder.value.id === orderId) {
      selectedInvoiceOrder.value = updated
    }
    successBanner.value = `ยืนยันการรับชำระเงินบิล ${updated.order_number} และแจ้งใบเสร็จทาง LINE แล้ว`
  } catch (err: any) {
    errorBanner.value = err.message || 'ไม่สามารถอัปเดตสถานะการชำระเงินได้'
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

let inboxPollTimer: ReturnType<typeof setInterval> | null = null

async function pollLiveInbox() {
  if (!currentUser.value || isEditingRawChat.value || isParsing.value || isConfirming.value) return
  try {
    const latest = await api.getInboxMessages()
    const prevTopId = inboxMessages.value[0]?.id
    const newTop = latest[0]

    // 1. Check if a brand-new message arrived from LINE Webhook
    if (newTop && prevTopId !== undefined && newTop.id !== prevTopId) {
      inboxMessages.value = latest
      selectInboxMessage(newTop)
      successBanner.value = `มีข้อความสั่งซื้อใหม่จาก ${newTop.sender_name}`
      return
    }

    // 2. Check if the currently active chat had follow-up LINE text appended or was cancelled by the customer on LINE
    if (activeInboxId.value) {
      const updatedActive = latest.find((m) => m.id === activeInboxId.value)
      const currentActive = inboxMessages.value.find((m) => m.id === activeInboxId.value)
      if (updatedActive && currentActive) {
        if (updatedActive.raw_text !== currentActive.raw_text) {
          inboxMessages.value = latest
          rawChatInput.value = updatedActive.raw_text
          await handleParseChat()
          successBanner.value = `อัปเดตข้อความเพิ่มเติมจาก ${updatedActive.sender_name} ในบิลนี้แล้ว`
          return
        }
        if (updatedActive.status !== currentActive.status && updatedActive.status === 'CANCELLED') {
          await loadAllData()
          if (draftOrder.value) recalculateDraftTotals()
          successBanner.value = `${updatedActive.sender_name} แจ้งยกเลิกคำสั่งซื้อผ่าน LINE OA แล้ว`
          return
        }
        if (updatedActive.status !== currentActive.status && updatedActive.status === 'PROCESSED') {
          await loadAllData()
          if (draftOrder.value) recalculateDraftTotals()
          successBanner.value = `${updatedActive.sender_name} กดยืนยันคำสั่งซื้อผ่าน LINE OA แล้ว (${updatedActive.order_number})`
          return
        }
        if (updatedActive.status !== currentActive.status && updatedActive.status === 'PROCESSED') {
          await loadAllData()
          if (draftOrder.value) recalculateDraftTotals()
          successBanner.value = `${updatedActive.sender_name} กดยืนยันรายการทาง LINE แล้ว (ออกบิล ${updatedActive.order_number} และส่งช่องทางชำระเงินให้ลูกค้าแล้ว)`
          return
        }
      }
    }

    inboxMessages.value = latest

    // 3. Also check if any order had a slip uploaded via LINE
    const latestOrders = await api.getOrders()
    for (const newOrd of latestOrders) {
      const prevOrd = orders.value.find((o) => o.id === newOrd.id)
      if (prevOrd && prevOrd.payment_status !== newOrd.payment_status && newOrd.payment_status === 'SLIP_UPLOADED') {
        orders.value = latestOrders
        successBanner.value = `ลูกค้าแจ้งโอนเงิน/ส่งสลิปสำหรับบิล ${newOrd.order_number} ทาง LINE แล้ว`
        return
      }
    }
    orders.value = latestOrders
  } catch {
    // ignore transient poll errors
  }
}

onMounted(async () => {
  setOnUnauthorized(() => {
    currentUser.value = null
  })
  if (currentUser.value) {
    await loadAllData()
    await handleParseChat()
  }
  inboxPollTimer = setInterval(pollLiveInbox, 3000)
})

onUnmounted(() => {
  if (inboxPollTimer) clearInterval(inboxPollTimer)
})
</script>

<template>
  <LoginView v-if="!currentUser" @login-success="handleLoginSuccess" />

  <div v-else class="min-h-screen bg-slate-100 text-slate-900">
    <!-- Top App Bar (Clean Enterprise B2B Header, 100% Responsive) -->
    <header class="sticky top-0 z-30 border-b border-slate-200 bg-white">
      <div class="mx-auto flex h-14 max-w-7xl items-center justify-between gap-3 px-4 sm:px-6">
        <div class="flex items-center gap-6">
          <div class="flex items-center gap-2.5">
            <div class="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg bg-slate-900 text-white">
              <PackageCheck class="h-4 w-4" />
            </div>
            <span class="text-base font-bold tracking-tight text-slate-900">OrderPulse</span>
          </div>

          <!-- Desktop Navigation -->
          <nav class="hidden items-center gap-1 md:flex">
            <button
              @click="activeTab = 'workbench'"
              :class="[
                'flex items-center gap-1.5 rounded-lg px-3 py-1.5 text-sm font-medium transition',
                activeTab === 'workbench'
                  ? 'bg-slate-900 text-white'
                  : 'text-slate-600 hover:bg-slate-100 hover:text-slate-900',
              ]"
            >
              <MessageSquareText class="h-4 w-4" />
              <span>แชท & ออกบิล</span>
              <span
                v-if="pendingInboxCount > 0"
                :class="[
                  'rounded-full px-1.5 py-0.2 text-xs font-semibold tabular-nums',
                  activeTab === 'workbench' ? 'bg-white/20 text-white' : 'bg-blue-100 text-blue-800',
                ]"
              >
                {{ pendingInboxCount }}
              </span>
            </button>
            <button
              @click="activeTab = 'orders'"
              :class="[
                'flex items-center gap-1.5 rounded-lg px-3 py-1.5 text-sm font-medium transition',
                activeTab === 'orders'
                  ? 'bg-slate-900 text-white'
                  : 'text-slate-600 hover:bg-slate-100 hover:text-slate-900',
              ]"
            >
              <Receipt class="h-4 w-4" />
              <span>คำสั่งซื้อ</span>
            </button>
            <button
              @click="activeTab = 'inventory'"
              :class="[
                'flex items-center gap-1.5 rounded-lg px-3 py-1.5 text-sm font-medium transition',
                activeTab === 'inventory'
                  ? 'bg-slate-900 text-white'
                  : 'text-slate-600 hover:bg-slate-100 hover:text-slate-900',
              ]"
            >
              <Layers class="h-4 w-4" />
              <span>คลังสินค้า</span>
              <span
                v-if="stats && stats.low_stock_count + stats.out_of_stock_count > 0"
                class="rounded-full bg-amber-100 px-1.5 py-0.2 text-xs font-semibold tabular-nums text-amber-800"
              >
                {{ stats.low_stock_count + stats.out_of_stock_count }}
              </span>
            </button>
            <button
              @click="activeTab = 'dashboard'"
              :class="[
                'flex items-center gap-1.5 rounded-lg px-3 py-1.5 text-sm font-medium transition',
                activeTab === 'dashboard'
                  ? 'bg-slate-900 text-white'
                  : 'text-slate-600 hover:bg-slate-100 hover:text-slate-900',
              ]"
            >
              <BarChart3 class="h-4 w-4" />
              <span>ภาพรวม</span>
            </button>
          </nav>
        </div>

        <!-- User Profile Dropdown Menu (Clean Enterprise Style) -->
        <div class="relative">
          <button
            @click="userMenuOpen = !userMenuOpen"
            class="flex items-center gap-2 rounded-xl border border-slate-200 bg-white py-1.5 pl-2 pr-2.5 text-xs font-medium text-slate-800 transition hover:bg-slate-50 focus:outline-none"
          >
            <div class="flex h-6 w-6 items-center justify-center rounded-lg bg-slate-900 text-[11px] font-bold text-white">
              {{ getUserInitials(currentUser.full_name || currentUser.email) }}
            </div>
            <span class="max-w-[120px] truncate font-semibold sm:max-w-[160px]">
              {{ currentUser.full_name || currentUser.email }}
            </span>
            <span
              :class="[
                'rounded px-1.5 py-0.5 text-[10px] font-semibold border',
                currentUser.role === 'SUPERADMIN' ? 'bg-slate-900 text-white border-slate-900' :
                currentUser.role === 'ADMIN' ? 'bg-slate-100 text-slate-800 border-slate-300' :
                'bg-slate-50 text-slate-700 border-slate-200'
              ]"
            >
              {{ getRoleLabel(currentUser.role) }}
            </span>
            <ChevronDown class="h-3.5 w-3.5 text-slate-400 transition-transform" :class="{ 'rotate-180': userMenuOpen }" />
          </button>

          <!-- Dropdown Popover -->
          <div
            v-if="userMenuOpen"
            class="absolute right-0 top-full mt-1.5 w-60 rounded-xl border border-slate-200 bg-white p-1.5 shadow-lg z-50 animate-in fade-in zoom-in-95 duration-100"
            @click="userMenuOpen = false"
          >
            <div class="border-b border-slate-100 px-3 py-2 text-xs">
              <div class="font-semibold text-slate-900 truncate">{{ currentUser.full_name || 'ผู้ใช้งาน' }}</div>
              <div class="text-[11px] text-slate-500 truncate">{{ currentUser.email }}</div>
            </div>

            <div class="py-1 space-y-0.5">
              <button
                v-if="currentUser.role === 'SUPERADMIN'"
                @click="showRoleModal = true"
                class="flex w-full items-center gap-2.5 rounded-lg px-3 py-2 text-xs font-medium text-slate-700 hover:bg-slate-100 transition text-left"
              >
                <Users class="h-4 w-4 shrink-0 text-slate-500" />
                <span class="whitespace-nowrap">จัดการทีมและสิทธิ์</span>
              </button>

              <button
                v-if="currentUser.role === 'SUPERADMIN' || currentUser.role === 'ADMIN'"
                @click="showAuditLogModal = true"
                class="flex w-full items-center gap-2.5 rounded-lg px-3 py-2 text-xs font-medium text-slate-700 hover:bg-slate-100 transition text-left"
              >
                <ClipboardList class="h-4 w-4 shrink-0 text-slate-500" />
                <span class="whitespace-nowrap">ประวัติกิจกรรม (Audit Log)</span>
              </button>

              <button
                @click="handleLogout"
                class="flex w-full items-center gap-2.5 rounded-lg px-3 py-2 text-xs font-medium text-rose-600 hover:bg-rose-50 transition text-left"
              >
                <LogOut class="h-4 w-4 shrink-0" />
                <span class="whitespace-nowrap">ออกจากระบบ</span>
              </button>
            </div>
          </div>
        </div>
      </div>

      <!-- Mobile Navigation Strip (< 768px) -->
      <nav class="grid grid-cols-4 border-t border-slate-100 bg-white px-2 py-1.5 md:hidden">
        <button
          @click="activeTab = 'workbench'"
          :class="[
            'flex items-center justify-center gap-1 rounded-lg py-1.5 text-xs font-medium',
            activeTab === 'workbench' ? 'bg-slate-900 text-white' : 'text-slate-600',
          ]"
        >
          <MessageSquareText class="h-3.5 w-3.5" />
          <span>แชท</span>
          <span
            v-if="pendingInboxCount > 0"
            class="rounded-full bg-blue-100 px-1.5 text-[10px] font-bold text-blue-800"
          >
            {{ pendingInboxCount }}
          </span>
        </button>
        <button
          @click="activeTab = 'orders'"
          :class="[
            'flex items-center justify-center gap-1 rounded-lg py-1.5 text-xs font-medium',
            activeTab === 'orders' ? 'bg-slate-900 text-white' : 'text-slate-600',
          ]"
        >
          <Receipt class="h-3.5 w-3.5" />
          <span>คำสั่งซื้อ</span>
        </button>
        <button
          @click="activeTab = 'inventory'"
          :class="[
            'flex items-center justify-center gap-1 rounded-lg py-1.5 text-xs font-medium',
            activeTab === 'inventory' ? 'bg-slate-900 text-white' : 'text-slate-600',
          ]"
        >
          <Layers class="h-3.5 w-3.5" />
          <span>คลังสินค้า</span>
        </button>
        <button
          @click="activeTab = 'dashboard'"
          :class="[
            'flex items-center justify-center gap-1 rounded-lg py-1.5 text-xs font-medium',
            activeTab === 'dashboard' ? 'bg-slate-900 text-white' : 'text-slate-600',
          ]"
        >
          <BarChart3 class="h-3.5 w-3.5" />
          <span>ภาพรวม</span>
        </button>
      </nav>
    </header>

    <main class="mx-auto max-w-7xl px-4 py-4 sm:px-6">
      <!-- Notification Banners -->
      <div
        v-if="successBanner"
        class="mb-4 flex items-center justify-between rounded-xl border border-emerald-200 bg-emerald-50 px-4 py-2.5 text-sm font-medium text-emerald-800"
      >
        <div class="flex items-center gap-2">
          <CheckCircle2 class="h-4 w-4 shrink-0 text-emerald-600" />
          <span>{{ successBanner }}</span>
        </div>
        <button @click="successBanner = ''" class="text-xs font-semibold text-emerald-700 hover:underline">
          ปิด
        </button>
      </div>

      <div
        v-if="errorBanner"
        class="mb-4 flex items-center justify-between rounded-xl border border-rose-200 bg-rose-50 px-4 py-2.5 text-sm font-medium text-rose-800"
      >
        <div class="flex items-center gap-2">
          <AlertTriangle class="h-4 w-4 shrink-0 text-rose-600" />
          <span>{{ errorBanner }}</span>
        </div>
        <button @click="errorBanner = ''" class="text-xs font-semibold text-rose-700 hover:underline">
          ปิด
        </button>
      </div>

      <!-- ==================== TAB 1: 3-PANE CHAT COMMERCE DESK ==================== -->
      <div v-if="activeTab === 'workbench'" class="space-y-3">
        <!-- Mobile / Tablet Pane Switcher (< 1024px) -->
        <div class="grid grid-cols-3 gap-1 rounded-xl border border-slate-200 bg-white p-1 lg:hidden">
          <button
            @click="mobilePane = 'inbox'"
            :class="[
              'rounded-lg py-2 text-xs font-semibold transition',
              mobilePane === 'inbox' ? 'bg-slate-900 text-white' : 'text-slate-600 hover:bg-slate-50',
            ]"
          >
            1. คิวแชท ({{ inboxMessages.length }})
          </button>
          <button
            @click="mobilePane = 'chat'"
            :class="[
              'rounded-lg py-2 text-xs font-semibold transition',
              mobilePane === 'chat' ? 'bg-slate-900 text-white' : 'text-slate-600 hover:bg-slate-50',
            ]"
          >
            2. ข้อความแชท
          </button>
          <button
            @click="mobilePane = 'order'"
            :class="[
              'rounded-lg py-2 text-xs font-semibold transition',
              mobilePane === 'order' ? 'bg-slate-900 text-white' : 'text-slate-600 hover:bg-slate-50',
            ]"
          >
            3. ใบสั่งซื้อ ({{ draftOrder?.items.length || 0 }})
          </button>
        </div>

        <div
          class="grid min-h-[calc(100vh-8.5rem)] grid-cols-1 overflow-hidden rounded-xl border border-slate-200 bg-white shadow-2xs lg:grid-cols-12"
        >
        <!-- PANE 1 (Left 3 cols): Customer Chat List -->
        <aside
          :class="[
            'flex-col border-slate-200 bg-white lg:col-span-3 lg:flex lg:border-r',
            mobilePane === 'inbox' ? 'flex' : 'hidden',
          ]"
        >
          <div class="flex h-12 items-center justify-between border-b border-slate-100 px-4">
            <div class="flex items-center gap-2">
              <span class="text-xs font-semibold text-slate-700">
                คิวแชทลูกค้า ({{ inboxMessages.length }})
              </span>
              <span
                v-if="pendingInboxCount > 0"
                class="rounded-full bg-blue-100 px-2 py-0.5 text-[11px] font-bold text-blue-800"
              >
                {{ pendingInboxCount }} รอเปิดบิล
              </span>
            </div>
          </div>

          <!-- Clean Inbox List -->
          <div class="flex-1 divide-y divide-slate-100 overflow-y-auto">
            <button
              v-for="msg in inboxMessages"
              :key="msg.id"
              @click="selectInboxMessage(msg)"
              :class="[
                'flex w-full items-start gap-3 px-4 py-3.5 text-left transition',
                activeInboxId === msg.id ? 'bg-slate-100/90' : 'hover:bg-slate-50',
              ]"
            >
              <div
                class="flex h-9 w-9 shrink-0 items-center justify-center rounded-full border border-slate-200 bg-slate-100 text-xs font-bold text-slate-700"
              >
                {{ getInitial(msg.sender_name) }}
              </div>
              <div class="min-w-0 flex-1">
                <div class="flex items-center justify-between gap-1">
                  <span class="truncate text-sm font-semibold text-slate-900">{{ msg.sender_name }}</span>
                  <span
                    v-if="msg.status === 'PROCESSED'"
                    class="shrink-0 rounded bg-emerald-50 px-1.5 py-0.5 text-[11px] font-medium text-emerald-700"
                  >
                    ออกบิลแล้ว
                  </span>
                  <span
                    v-else-if="msg.status === 'CANCELLED'"
                    class="shrink-0 rounded bg-slate-100 px-1.5 py-0.5 text-[11px] font-medium text-slate-500"
                  >
                    ปิดแชทแล้ว
                  </span>
                  <span
                    v-else
                    class="h-2 w-2 shrink-0 rounded-full bg-amber-500"
                    title="รอตรวจสอบ"
                  ></span>
                </div>
                <p class="mt-0.5 truncate text-xs text-slate-500">{{ msg.raw_text }}</p>
                <div class="mt-1 flex items-center gap-1.5 text-[11px] text-slate-400">
                  <span>{{ formatDate(msg.created_at) }}</span>
                </div>
              </div>
            </button>
          </div>
        </aside>

        <!-- PANE 2 (Center 4 cols): Chat Conversation Stream -->
        <section
          :class="[
            'flex-col border-slate-200 bg-slate-50/70 lg:col-span-4 lg:flex lg:border-r',
            mobilePane === 'chat' ? 'flex' : 'hidden',
          ]"
        >
          <!-- Chat Room Header -->
          <div class="flex h-12 items-center justify-between border-b border-slate-200 bg-white px-3 sm:px-4">
            <div class="flex min-w-0 items-center gap-1.5 sm:gap-2">
              <button
                @click="mobilePane = 'inbox'"
                class="lg:hidden flex h-7 items-center gap-0.5 rounded-md border border-slate-200 bg-white px-2 text-[11px] font-semibold text-slate-700 hover:bg-slate-50 transition shrink-0 shadow-2xs"
                title="กลับไปหน้ารายการคิวแชท"
              >
                <ChevronLeft class="h-3.5 w-3.5" />
                <span class="hidden xs:inline">คิวแชท</span>
              </button>
              <span class="truncate text-xs sm:text-sm font-semibold text-slate-900">
                {{ activeInboxMessage?.sender_name || 'ข้อความแชทสั่งซื้อ' }}
              </span>
            </div>
            <div class="flex items-center gap-1.5 sm:gap-2 shrink-0">
              <span
                v-if="activeInboxMessage?.status === 'PROCESSED'"
                class="rounded bg-emerald-50 px-2 py-0.5 text-[11px] sm:text-xs font-semibold text-emerald-700"
              >
                ออกบิลแล้ว
              </span>
              <span
                v-else-if="activeInboxMessage?.status === 'CANCELLED'"
                class="rounded bg-slate-100 px-2 py-0.5 text-[11px] sm:text-xs font-medium text-slate-500"
              >
                ปิดแชทแล้ว
              </span>
              <span
                v-else
                class="rounded bg-amber-50 px-2 py-0.5 text-[11px] sm:text-xs font-medium text-amber-700"
              >
                รอดำเนินการ
              </span>

              <button
                @click="mobilePane = 'order'"
                class="lg:hidden flex h-7 items-center gap-1 rounded-md bg-slate-900 px-2 text-[11px] font-semibold text-white hover:bg-slate-800 transition shrink-0 shadow-2xs"
                title="ดูสรุปใบสั่งซื้อ"
              >
                <span>ใบสั่งซื้อ</span>
                <ChevronRight class="h-3 w-3" />
              </button>
            </div>
          </div>

          <!-- Chat Bubble Area -->
          <div class="flex-1 space-y-4 overflow-y-auto p-4">
            <div class="flex items-start gap-2.5">
              <div
                class="flex h-8 w-8 shrink-0 items-center justify-center rounded-full border border-slate-200 bg-slate-100 text-xs font-bold text-slate-700"
              >
                {{ getInitial(activeInboxMessage?.sender_name || 'ลูกค้า') }}
              </div>
              <div class="min-w-0 flex-1 rounded-xl rounded-tl-xs border border-slate-200 bg-white p-3.5 shadow-2xs">
                <p class="whitespace-pre-line text-sm leading-relaxed text-slate-800">{{ rawChatInput }}</p>
              </div>
            </div>

            <!-- Status Pill in Chat -->
            <div v-if="activeInboxMessage?.status === 'PROCESSED'" class="flex justify-center">
              <div class="inline-flex items-center gap-1.5 rounded-full border border-emerald-200 bg-emerald-50/70 px-3 py-1 text-xs font-medium text-emerald-800">
                <CheckCircle2 class="h-3.5 w-3.5 text-emerald-600" />
                ออกใบสั่งซื้อสำเร็จ: {{ activeInboxMessage.order_number }}
              </div>
            </div>
            <div v-else-if="activeInboxMessage?.status === 'CANCELLED'" class="flex justify-center">
              <div class="inline-flex items-center gap-1.5 rounded-full border border-slate-200 bg-slate-50 px-3 py-1 text-xs font-medium text-slate-500">
                <XCircle class="h-3.5 w-3.5 text-slate-400" />
                รายการแชทนี้ถูกปิด / ไม่ออกบิล
              </div>
            </div>
            <div v-else-if="draftOrder" class="flex justify-center">
              <div class="inline-flex items-center gap-1.5 rounded-full border border-slate-200 bg-white px-3 py-1 text-xs font-medium text-slate-600 shadow-2xs">
                <CheckCircle2 class="h-3.5 w-3.5 text-emerald-600" />
                ตรวจพบรายการสินค้า {{ draftOrder.items.length }} รายการ
              </div>
            </div>

            <div v-if="parseError" class="rounded-lg bg-rose-50 p-3 text-sm text-rose-600">
              {{ parseError }}
            </div>
          </div>

          <!-- Bottom Chat Input Bar -->
          <form @submit.prevent="handleSendFollowUp" class="border-t border-slate-200 bg-white p-3">
            <div class="flex items-center gap-2">
              <input
                v-model="followUpText"
                type="text"
                placeholder="พิมพ์ข้อความตอบกลับลูกค้า หรือบันทึกช่วยจำ..."
                class="h-9 flex-1 rounded-lg border border-slate-300 bg-white px-3 text-sm text-slate-900 placeholder-slate-400 focus:border-blue-600 focus:outline-none"
              />
              <button
                type="submit"
                :disabled="isParsing || !followUpText.trim()"
                class="inline-flex h-9 shrink-0 items-center gap-1.5 rounded-lg bg-slate-900 px-4 text-xs font-semibold text-white hover:bg-slate-800 disabled:opacity-40"
              >
                <Send class="h-3.5 w-3.5" />
                ส่ง
              </button>
            </div>
          </form>
        </section>

        <!-- PANE 3 (Right 5 cols): Clean Order Sheet -->
        <section
          :class="[
            'flex-col bg-white lg:col-span-5 lg:flex',
            mobilePane === 'order' ? 'flex' : 'hidden',
          ]"
        >
          <!-- Order Sheet Header -->
          <div class="flex h-12 items-center justify-between border-b border-slate-100 px-3 sm:px-5">
            <div class="flex items-center gap-1.5 sm:gap-2">
              <button
                @click="mobilePane = 'chat'"
                class="lg:hidden flex h-7 items-center gap-0.5 rounded-md border border-slate-200 bg-white px-2 text-[11px] font-semibold text-slate-700 hover:bg-slate-50 transition shrink-0 shadow-2xs"
                title="กลับไปหน้าข้อความแชท"
              >
                <ChevronLeft class="h-3.5 w-3.5" />
                <span>แชท</span>
              </button>
              <h2 class="text-sm font-bold text-slate-900">ใบสั่งซื้อ</h2>
              <span
                v-if="activeInboxMessage?.status === 'PROCESSED'"
                class="rounded bg-emerald-50 px-2 py-0.5 text-xs font-semibold tabular-nums text-emerald-700"
              >
                {{ activeInboxMessage.order_number }}
              </span>
            </div>

            <div>
              <span
                v-if="activeInboxMessage?.status === 'CANCELLED'"
                class="inline-flex items-center gap-1 rounded-full bg-slate-100 px-2.5 py-0.5 text-xs font-semibold text-slate-600"
              >
                <XCircle class="h-3.5 w-3.5 text-slate-400" />
                ยกเลิกแล้ว
              </span>
              <span
                v-else-if="activeInboxMessage?.status === 'PROCESSED'"
                class="inline-flex items-center gap-1 rounded-full bg-emerald-50 px-2.5 py-0.5 text-xs font-semibold text-emerald-700"
              >
                <CheckCircle2 class="h-3.5 w-3.5 text-emerald-600" />
                ออกบิลแล้ว
              </span>
              <span
                v-else-if="draftOrder?.has_stock_warnings"
                class="inline-flex items-center gap-1 rounded-full bg-amber-50 px-2.5 py-0.5 text-xs font-semibold text-amber-800"
              >
                <AlertTriangle class="h-3.5 w-3.5 text-amber-600" />
                สต็อกไม่พอ
              </span>
              <span
                v-else-if="draftOrder"
                class="inline-flex items-center gap-1 rounded-full bg-emerald-50 px-2.5 py-0.5 text-xs font-semibold text-emerald-700"
              >
                <CheckCircle2 class="h-3.5 w-3.5 text-emerald-600" />
                พร้อมส่ง
              </span>
            </div>
          </div>

          <div v-if="draftOrder" class="flex flex-1 flex-col justify-between p-5">
            <div class="space-y-5">
              <!-- 1. Customer Summary Card -->
              <div class="rounded-lg border border-slate-200 bg-slate-50/70 p-3.5">
                <div class="flex items-start justify-between gap-2">
                  <div class="min-w-0 flex-1">
                    <div class="flex flex-wrap items-center gap-x-2 gap-y-0.5">
                      <span class="text-sm font-semibold text-slate-900">{{ displayCustomerName }}</span>
                      <span v-if="hasRealCompany" class="text-sm text-slate-600">
                        • {{ draftOrder.customer_company }}
                      </span>
                      <span v-if="hasRealPhone" class="text-xs tabular-nums text-slate-500">
                        ({{ draftOrder.customer_phone }})
                      </span>
                    </div>
                    <p class="mt-1 text-xs text-slate-600">
                      {{ draftOrder.shipping_address || 'ไม่ระบุที่อยู่จัดส่ง' }}
                    </p>
                    <div v-if="draftOrder.needs_tax_invoice || draftOrder.tax_id" class="mt-1 text-xs font-medium text-blue-700">
                      ออกใบกำกับภาษี • เลขผู้เสียภาษี {{ draftOrder.tax_id || '-' }}
                    </div>
                  </div>
                  <button
                    v-if="activeInboxMessage?.status === 'PENDING'"
                    @click="isEditingCustomer = !isEditingCustomer"
                    class="inline-flex shrink-0 items-center gap-1 rounded-lg border border-slate-200 bg-white px-2.5 py-1 text-xs font-medium text-slate-600 hover:bg-slate-100"
                  >
                    <Pencil class="h-3 w-3" />
                    {{ isEditingCustomer ? 'เสร็จสิ้น' : 'แก้ไข' }}
                  </button>
                </div>

                <!-- Collapsible Customer Edit Form -->
                <div v-if="isEditingCustomer" class="mt-3 grid grid-cols-1 gap-2.5 border-t border-slate-200 pt-3 sm:grid-cols-2">
                  <div>
                    <label class="text-xs font-medium text-slate-600">ผู้ติดต่อ</label>
                    <input
                      v-model="draftOrder.customer_name"
                      type="text"
                      class="mt-1 w-full rounded-lg border border-slate-300 bg-white px-2.5 py-1.5 text-sm text-slate-900"
                    />
                  </div>
                  <div>
                    <label class="text-xs font-medium text-slate-600">บริษัท / ร้านค้า</label>
                    <input
                      v-model="draftOrder.customer_company"
                      type="text"
                      class="mt-1 w-full rounded-lg border border-slate-300 bg-white px-2.5 py-1.5 text-sm text-slate-900"
                    />
                  </div>
                  <div>
                    <label class="text-xs font-medium text-slate-600">เบอร์โทร</label>
                    <input
                      v-model="draftOrder.customer_phone"
                      type="text"
                      class="mt-1 w-full rounded-lg border border-slate-300 bg-white px-2.5 py-1.5 text-sm text-slate-900"
                    />
                  </div>
                  <div>
                    <label class="text-xs font-medium text-slate-600">เลขผู้เสียภาษี</label>
                    <input
                      v-model="draftOrder.tax_id"
                      type="text"
                      class="mt-1 w-full rounded-lg border border-slate-300 bg-white px-2.5 py-1.5 text-sm tabular-nums text-slate-900"
                    />
                  </div>
                  <div class="sm:col-span-2">
                    <label class="text-xs font-medium text-slate-600">ที่อยู่จัดส่ง</label>
                    <input
                      v-model="draftOrder.shipping_address"
                      type="text"
                      class="mt-1 w-full rounded-lg border border-slate-300 bg-white px-2.5 py-1.5 text-sm text-slate-900"
                    />
                  </div>
                </div>
              </div>

              <!-- 2. Receipt Line Items -->
              <div>
                <div class="mb-2.5 flex items-center justify-between">
                  <span class="text-sm font-semibold text-slate-800">
                    รายการสินค้า ({{ draftOrder.items.length }})
                  </span>
                  <button
                    v-if="activeInboxMessage?.status === 'PENDING'"
                    @click="mappingUnmatchedText = ''; showAddItemPicker = !showAddItemPicker"
                    class="inline-flex items-center gap-1 rounded-lg border border-slate-200 bg-white px-2.5 py-1 text-xs font-semibold text-slate-700 hover:bg-slate-50"
                  >
                    <Plus class="h-3.5 w-3.5" />
                    เพิ่มสินค้า
                  </button>
                </div>

                <!-- Custom Searchable Product Picker Card (Only in PENDING) -->
                <div
                  v-if="activeInboxMessage?.status === 'PENDING' && showAddItemPicker"
                  class="mb-3 overflow-hidden rounded-lg border border-slate-200 bg-white shadow-sm"
                >
                  <div class="flex items-center gap-2 border-b border-slate-100 bg-slate-50 px-3 py-2">
                    <Search class="h-4 w-4 shrink-0 text-slate-400" />
                    <input
                      v-model="pickerSearch"
                      type="text"
                      placeholder="ค้นหาชื่อสินค้า หรือรหัส SKU..."
                      class="w-full bg-transparent text-sm text-slate-900 placeholder-slate-400 focus:outline-none"
                    />
                    <button
                      @click="showAddItemPicker = false"
                      class="rounded p-0.5 text-slate-400 hover:bg-slate-200/60 hover:text-slate-600"
                    >
                      <X class="h-4 w-4" />
                    </button>
                  </div>

                  <div class="max-h-56 divide-y divide-slate-100 overflow-y-auto">
                    <button
                      v-for="p in pickerFilteredProducts"
                      :key="p.id"
                      @click="selectProductFromPicker(p)"
                      class="flex w-full items-center justify-between gap-3 px-3 py-2.5 text-left transition hover:bg-slate-50"
                    >
                      <div class="min-w-0 flex-1">
                        <div class="truncate text-sm font-medium text-slate-900">{{ p.name }}</div>
                        <div class="mt-0.5 flex items-center gap-2 text-xs">
                          <span class="text-slate-400 font-mono">{{ p.sku }}</span>
                          <span>•</span>
                          <span :class="p.stock > 0 ? 'text-emerald-600 font-medium' : 'text-rose-600 font-medium'">
                            {{ p.stock > 0 ? `คงเหลือ ${p.stock} ${p.unit}` : 'สินค้าหมด' }}
                          </span>
                        </div>
                      </div>
                      <div class="flex shrink-0 items-center gap-2">
                        <span class="text-sm font-semibold tabular-nums text-slate-800">
                          ฿{{ formatCurrency(p.unit_price) }}
                        </span>
                        <span class="rounded-md bg-slate-100 px-2 py-1 text-xs font-semibold text-slate-700">
                          + เลือก
                        </span>
                      </div>
                    </button>
                  </div>
                </div>

                <!-- Unmatched Items Banner (Only in PENDING) -->
                <div
                  v-if="activeInboxMessage?.status === 'PENDING' && draftOrder.unmatched_items && draftOrder.unmatched_items.length > 0"
                  class="mb-3 flex flex-wrap items-center justify-between gap-2 rounded-lg border border-amber-200 bg-amber-50/70 px-3 py-2 text-xs"
                >
                  <span class="font-medium text-amber-900">
                    ไม่พบในคลัง: "{{ draftOrder.unmatched_items[0] }}"
                  </span>
                  <div class="flex items-center gap-1.5">
                    <button
                      @click="openMapUnmatchedPicker(draftOrder.unmatched_items[0])"
                      class="rounded border border-amber-300 bg-white px-2 py-1 font-medium text-amber-900 hover:bg-amber-100"
                    >
                      เทียบสินค้าเดิม
                    </button>
                    <button
                      v-if="canManageInventory"
                      @click="openCreateProductModal(draftOrder.unmatched_items[0])"
                      class="rounded bg-slate-900 px-2 py-1 font-medium text-white hover:bg-slate-800"
                    >
                      + เพิ่มสินค้าใหม่
                    </button>
                    <button
                      @click="dismissUnmatchedItem(0)"
                      class="rounded border border-slate-200 bg-white px-2 py-1 font-medium text-slate-600 hover:bg-rose-50 hover:text-rose-600"
                      title="ลูกค้าไม่รับรายการนี้ / ตัดออกจากบิล"
                    >
                      ตัดออก
                    </button>
                  </div>
                </div>

                <div
                  v-if="draftOrder.items.length === 0"
                  class="rounded-lg border border-dashed border-slate-200 py-8 text-center text-sm text-slate-400"
                >
                  ยังไม่มีรายการสินค้าในใบสั่งซื้อ
                </div>

                <div v-else class="divide-y divide-slate-100 rounded-lg border border-slate-200">
                  <div
                    v-for="(item, idx) in draftOrder.items"
                    :key="idx"
                    class="bg-white px-3.5 py-3"
                  >
                    <div class="flex items-start justify-between gap-3">
                      <div class="min-w-0 flex-1">
                        <div class="flex items-center gap-1.5 flex-wrap">
                          <span class="rounded bg-slate-100 px-1.5 py-0.5 text-[10px] font-mono font-medium text-slate-600">
                            {{ item.matched_product.sku }}
                          </span>
                          <span class="text-sm font-medium text-slate-900 leading-snug">
                            {{ item.matched_product.name }}
                          </span>
                        </div>
                        <div class="mt-1 flex flex-wrap items-center gap-x-2 gap-y-1 text-xs text-slate-500">
                          <span class="tabular-nums">฿{{ formatCurrency(item.matched_product.unit_price) }} / {{ item.matched_product.unit }}</span>
                          <span>•</span>
                          <span
                            :class="
                              item.stock_status === 'IN_STOCK'
                                ? 'text-slate-500'
                                : 'text-amber-700 font-semibold'
                            "
                          >
                            {{
                              item.available_stock === 0
                                ? 'สินค้าหมด'
                                : `คงเหลือ ${item.available_stock} ${item.matched_product.unit}`
                            }}
                          </span>

                          <!-- Inline resolution action (only in PENDING state) -->
                          <template v-if="activeInboxMessage?.status === 'PENDING'">
                            <button
                              v-if="item.stock_status !== 'IN_STOCK' && item.available_stock > 0"
                              @click="adjustQtyToAvailable(item)"
                              class="font-semibold text-blue-600 hover:underline"
                            >
                              ปรับเป็น {{ item.available_stock }} {{ item.matched_product.unit }}
                            </button>
                            <button
                              v-if="item.stock_status !== 'IN_STOCK' && item.substitute_product"
                              @click="swapWithSubstitute(item)"
                              :title="item.substitute_product.name"
                              class="inline-flex items-center gap-1 font-semibold text-blue-600 hover:underline"
                            >
                              <ArrowRightLeft class="h-3 w-3" />
                              ใช้รุ่นทดแทน
                            </button>
                            <button
                              v-if="item.stock_status !== 'IN_STOCK'"
                              @click="removeDraftItem(idx)"
                              class="font-semibold text-rose-600 hover:underline"
                            >
                              ตัดรายการออก
                            </button>
                          </template>
                        </div>
                      </div>

                      <!-- Stepper / Readonly Qty + Line Total -->
                      <div class="flex shrink-0 items-center gap-2">
                        <!-- PENDING: Interactive Stepper -->
                        <div v-if="activeInboxMessage?.status === 'PENDING'" class="flex items-center rounded-lg border border-slate-200 bg-white">
                          <button
                            @click="stepItemQty(item, -1)"
                            class="px-2 py-1 text-slate-500 hover:bg-slate-50 hover:text-slate-900"
                          >
                            <Minus class="h-3 w-3" />
                          </button>
                          <span class="min-w-[26px] text-center text-xs font-semibold tabular-nums text-slate-900">
                            {{ item.requested_qty }}
                          </span>
                          <button
                            @click="stepItemQty(item, 1)"
                            class="px-2 py-1 text-slate-500 hover:bg-slate-50 hover:text-slate-900"
                          >
                            <Plus class="h-3 w-3" />
                          </button>
                        </div>

                        <!-- PROCESSED / CANCELLED: Read-only Quantity Pill -->
                        <div v-else class="rounded bg-slate-100 px-2.5 py-1 text-xs font-semibold tabular-nums text-slate-700">
                          x {{ item.requested_qty }} {{ item.matched_product.unit }}
                        </div>

                        <div class="w-20 text-right text-sm font-semibold tabular-nums text-slate-900">
                          ฿{{ formatCurrency(item.line_total) }}
                        </div>

                        <!-- Trash button only in PENDING -->
                        <button
                          v-if="activeInboxMessage?.status === 'PENDING'"
                          @click="removeDraftItem(idx)"
                          class="text-slate-300 hover:text-rose-600"
                          title="ลบรายการ"
                        >
                          <Trash2 class="h-3.5 w-3.5" />
                        </button>
                      </div>
                    </div>
                  </div>
                </div>
              </div>
            </div>

            <!-- 3. Bottom Totals & Primary Actions -->
            <div class="mt-6 border-t border-slate-100 pt-4">
              <!-- Payment Terms Selector (for PENDING orders) -->
              <div v-if="activeInboxMessage?.status === 'PENDING'" class="mb-3 flex items-center justify-between gap-2 text-xs">
                <span class="font-medium text-slate-600">การชำระเงิน:</span>
                <div class="inline-flex rounded-lg border border-slate-200 bg-slate-50 p-0.5">
                  <button
                    type="button"
                    @click="selectedPaymentMethod = 'TRANSFER'"
                    :class="[
                      'rounded-md px-2.5 py-1 font-medium transition',
                      selectedPaymentMethod === 'TRANSFER'
                        ? 'bg-white text-slate-900 shadow-2xs'
                        : 'text-slate-500 hover:text-slate-800',
                    ]"
                  >
                    โอนเงิน
                  </button>
                  <button
                    type="button"
                    @click="selectedPaymentMethod = 'CREDIT_30D'"
                    :class="[
                      'rounded-md px-2.5 py-1 font-medium transition',
                      selectedPaymentMethod === 'CREDIT_30D'
                        ? 'bg-white text-slate-900 shadow-2xs'
                        : 'text-slate-500 hover:text-slate-800',
                    ]"
                  >
                    เครดิต 30 วัน
                  </button>
                  <button
                    type="button"
                    @click="selectedPaymentMethod = 'COD'"
                    :class="[
                      'rounded-md px-2.5 py-1 font-medium transition',
                      selectedPaymentMethod === 'COD'
                        ? 'bg-white text-slate-900 shadow-2xs'
                        : 'text-slate-500 hover:text-slate-800',
                    ]"
                  >
                    ปลายทาง
                  </button>
                </div>
              </div>

              <!-- Payment Status Card (when chat is already PROCESSED into an Order) -->
              <div
                v-if="activeInboxMessage?.status === 'PROCESSED' && activeProcessedOrder"
                class="mb-3 flex flex-wrap items-center justify-between gap-2 rounded-lg border border-slate-200 bg-slate-50 px-3 py-2.5 text-xs"
              >
                <div class="flex items-center gap-2">
                  <span class="font-medium text-slate-600">การชำระเงิน:</span>
                  <span
                    v-if="activeProcessedOrder.payment_status === 'PAID'"
                    class="rounded-full bg-emerald-100 px-2.5 py-0.5 font-semibold text-emerald-800"
                  >
                    ชำระเงินแล้ว
                  </span>
                  <span
                    v-else-if="activeProcessedOrder.payment_status === 'SLIP_UPLOADED'"
                    class="rounded-full bg-blue-50 px-2.5 py-0.5 font-semibold text-blue-700"
                  >
                    แจ้งโอนแล้ว (รอตรวจสลิป)
                  </span>
                  <span
                    v-else-if="activeProcessedOrder.payment_status === 'CREDIT'"
                    class="rounded-full bg-slate-200/80 px-2.5 py-0.5 font-medium text-slate-700"
                  >
                    เครดิต 30 วัน
                  </span>
                  <span
                    v-else
                    class="rounded-full bg-amber-100 px-2.5 py-0.5 font-semibold text-amber-900"
                  >
                    รอโอนชำระเงิน
                  </span>
                </div>

                <button
                  v-if="activeProcessedOrder.status !== 'CANCELLED' && activeProcessedOrder.payment_status !== 'PAID'"
                  type="button"
                  @click="handleConfirmPayment(activeProcessedOrder.id)"
                  class="rounded-lg bg-emerald-600 px-2.5 py-1 font-semibold text-white hover:bg-emerald-700"
                >
                  ยืนยันรับเงินแล้ว
                </button>
              </div>

              <div class="space-y-1.5 text-sm">
                <div class="flex justify-between text-slate-500">
                  <span>ยอดก่อนภาษี</span>
                  <span class="tabular-nums text-slate-800">฿{{ formatCurrency(draftOrder.sub_total) }}</span>
                </div>
                <div class="flex justify-between text-slate-500">
                  <span>ภาษีมูลค่าเพิ่ม (VAT 7%)</span>
                  <span class="tabular-nums text-slate-800">฿{{ formatCurrency(draftOrder.vat_amount) }}</span>
                </div>
                <div class="flex justify-between pt-1.5 text-base font-bold text-slate-900">
                  <span>ยอดสุทธิ</span>
                  <span class="text-lg tabular-nums text-slate-900">฿{{ formatCurrency(draftOrder.grand_total) }}</span>
                </div>
              </div>

              <div v-if="confirmError" class="mt-3 rounded-lg bg-rose-50 p-2.5 text-xs text-rose-700">
                {{ confirmError }}
              </div>

              <!-- Action Buttons with Equal Heights (h-10), Unified Typography & Grid Symmetry -->
              <div class="mt-4 space-y-2">
                <!-- Case 1: PROCESSED (Confirmed Order) -->
                <template v-if="activeInboxMessage?.status === 'PROCESSED'">
                  <button
                    @click="openProcessedChatOrder"
                    class="flex h-10 w-full items-center justify-center gap-2 rounded-lg bg-slate-900 px-4 text-sm font-semibold text-white transition hover:bg-slate-800"
                  >
                    <Receipt class="h-4 w-4" />
                    ดูใบกำกับภาษี ({{ activeInboxMessage.order_number }})
                  </button>

                  <div class="grid grid-cols-2 gap-2">
                    <button
                      @click="handleCopyDraftForLine"
                      class="flex h-10 items-center justify-center gap-1.5 rounded-lg border border-slate-200 bg-white px-3 text-sm font-semibold text-slate-700 transition hover:bg-slate-50"
                    >
                      <Copy class="h-4 w-4 text-slate-500" />
                      {{ copiedDraftLine ? 'คัดลอกสำเร็จ' : 'คัดลอกสรุปบิล' }}
                    </button>

                    <button
                      v-if="activeProcessedOrder && activeProcessedOrder.status !== 'CANCELLED'"
                      @click="handleCancelOrder(activeProcessedOrder.id)"
                      :disabled="!canCancelOrders"
                      :title="!canCancelOrders ? 'ไม่มีสิทธิ์ยกเลิกบิล' : 'ยกเลิกบิลและคืนสต็อกสินค้า'"
                      class="flex h-10 items-center justify-center gap-1.5 rounded-lg border border-rose-200 bg-rose-50/60 px-3 text-sm font-semibold text-rose-700 transition hover:bg-rose-100 disabled:opacity-50"
                    >
                      <X class="h-4 w-4" />
                      ยกเลิกบิล & คืนสต็อก
                    </button>
                  </div>
                </template>

                <!-- Case 2: CANCELLED (Closed / Cancelled Chat) -->
                <template v-else-if="activeInboxMessage?.status === 'CANCELLED'">
                  <button
                    @click="handleReopenInboxChat"
                    :disabled="!canCreateOrders"
                    :title="!canCreateOrders ? 'ไม่มีสิทธิ์เปิดแชทกลับมาออกบิลใหม่ (โหมดดูข้อมูลอย่างเดียว)' : 'เปิดแชทกลับมาออกบิลใหม่'"
                    class="flex h-10 w-full items-center justify-center gap-2 rounded-lg bg-slate-900 px-4 text-sm font-semibold text-white transition hover:bg-slate-800 disabled:cursor-not-allowed disabled:bg-slate-200 disabled:text-slate-400"
                  >
                    <RotateCcw class="h-4 w-4" />
                    {{ !canCreateOrders ? 'ไม่มีสิทธิ์เปิดแชทใหม่' : 'เปิดแชทกลับมาออกบิลใหม่' }}
                  </button>

                  <button
                    @click="handleCopyDraftForLine"
                    class="flex h-10 w-full items-center justify-center gap-1.5 rounded-lg border border-slate-200 bg-white px-3 text-sm font-semibold text-slate-700 transition hover:bg-slate-50"
                  >
                    <Copy class="h-4 w-4 text-slate-500" />
                    {{ copiedDraftLine ? 'คัดลอกสำเร็จ' : 'คัดลอกสรุปรายการ' }}
                  </button>
                </template>

                <!-- Case 3: PENDING (Draft Order) -->
                <template v-else>
                  <button
                    @click="handleConfirmOrder"
                    :disabled="isConfirming || draftOrder.has_stock_warnings || draftOrder.items.length === 0 || !canCreateOrders"
                    class="flex h-10 w-full items-center justify-center gap-2 rounded-lg bg-emerald-600 px-4 text-sm font-semibold text-white transition hover:bg-emerald-700 disabled:cursor-not-allowed disabled:bg-slate-200 disabled:text-slate-400"
                  >
                    <CheckCircle2 class="h-4 w-4" />
                    {{
                      !canCreateOrders
                        ? 'ไม่มีสิทธิ์ออกบิล (โหมดดูข้อมูลอย่างเดียว)'
                        : draftOrder.has_stock_warnings
                          ? 'กรุณาปรับสต็อกก่อนยืนยัน'
                          : isConfirming
                            ? 'กำลังบันทึก...'
                            : 'ยืนยันคำสั่งซื้อ & ตัดสต็อก'
                    }}
                  </button>

                  <div class="grid grid-cols-2 gap-2">
                    <button
                      @click="handleCopyDraftForLine"
                      :disabled="draftOrder.items.length === 0"
                      class="flex h-10 items-center justify-center gap-1.5 rounded-lg border border-slate-200 bg-white px-3 text-sm font-semibold text-slate-700 transition hover:bg-slate-50 disabled:opacity-40"
                    >
                      <Copy class="h-4 w-4 text-slate-500" />
                      {{ copiedDraftLine ? 'คัดลอกสำเร็จ' : 'คัดลอกสรุปส่ง LINE' }}
                    </button>

                    <button
                      @click="handleCancelInboxChat"
                      class="flex h-10 items-center justify-center gap-1.5 rounded-lg border border-slate-200 bg-white px-3 text-sm font-semibold text-slate-600 transition hover:border-rose-200 hover:bg-rose-50 hover:text-rose-600"
                      title="ลูกค้าไม่รับสินค้า / ปิดแชทนี้โดยไม่ออกบิล"
                    >
                      <X class="h-4 w-4" />
                      ลูกค้าไม่รับ / ปิดแชท
                    </button>
                  </div>
                </template>
              </div>
            </div>
          </div>
        </section>
        </div>
      </div>

      <!-- ==================== TAB 2: INVENTORY (WITH SUB-TAB SWITCHER) ==================== -->
      <div v-if="activeTab === 'inventory'" class="space-y-4">
        <!-- Segmented Sub-Tab Toggle (Products vs Stock Ledger) -->
        <div class="flex items-center justify-between">
          <div class="inline-flex w-full sm:w-auto rounded-lg border border-slate-200 bg-white p-1">
            <button
              @click="inventorySubTab = 'products'"
              :class="[
                'flex flex-1 sm:flex-none items-center justify-center gap-1.5 rounded-md px-3 sm:px-3.5 py-1.5 text-xs sm:text-sm font-medium transition',
                inventorySubTab === 'products'
                  ? 'bg-slate-900 text-white'
                  : 'text-slate-600 hover:text-slate-900',
              ]"
            >
              <Layers class="h-4 w-4" />
              <span>รายการสินค้า ({{ products.length }})</span>
            </button>
            <button
              @click="inventorySubTab = 'movements'"
              :class="[
                'flex flex-1 sm:flex-none items-center justify-center gap-1.5 rounded-md px-3 sm:px-3.5 py-1.5 text-xs sm:text-sm font-medium transition',
                inventorySubTab === 'movements'
                  ? 'bg-slate-900 text-white'
                  : 'text-slate-600 hover:text-slate-900',
              ]"
            >
              <ArrowRightLeft class="h-4 w-4" />
              <span>ประวัติ<span class="hidden sm:inline"></span>สต็อก</span>
            </button>
          </div>
        </div>

        <!-- SUB-TAB A: PRODUCT CATALOG -->
        <div v-if="inventorySubTab === 'products'" class="rounded-xl border border-slate-200 bg-white p-4 sm:p-5">
          <div class="mb-4 flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
            <div>
              <h2 class="text-base font-bold text-slate-900">รายการสินค้าในคลัง</h2>
              <p class="text-xs text-slate-500">จัดการข้อมูลสินค้า ราคา หน่วยนับ และการรับสต็อกเข้าคลัง</p>
            </div>

            <div class="flex flex-col sm:flex-row items-stretch sm:items-center gap-2">
              <div class="relative w-full sm:w-56">
                <Search class="absolute left-3 top-2.5 h-4 w-4 text-slate-400" />
                <input
                  v-model="searchQuery"
                  type="text"
                  placeholder="ค้นหาชื่อสินค้า หรือ SKU..."
                  class="w-full rounded-lg border border-slate-300 bg-white py-1.5 pl-9 pr-3 text-sm text-slate-900 focus:border-slate-900 focus:outline-none"
                />
              </div>

              <div class="flex items-center gap-2">
                <button
                  @click="openCreateProductModal()"
                  :disabled="!canManageInventory"
                  :title="!canManageInventory ? 'ไม่มีสิทธิ์เพิ่มสินค้าใหม่ (เฉพาะ Superadmin/Manager)' : 'เพิ่มสินค้าใหม่'"
                  :class="[
                    'flex-1 sm:flex-none inline-flex items-center justify-center gap-1.5 rounded-lg px-3.5 py-2 text-xs font-semibold transition',
                    canManageInventory
                      ? 'bg-slate-900 text-white hover:bg-slate-800'
                      : 'cursor-not-allowed bg-slate-200 text-slate-400 opacity-60'
                  ]"
                >
                  <Plus class="h-4 w-4" />
                  เพิ่มสินค้าใหม่
                </button>

                <button
                  @click="exportProductsToCsv(filteredProducts)"
                  :disabled="!canExportData"
                  :title="!canExportData ? 'ไม่มีสิทธิ์ส่งออกข้อมูล' : 'ส่งออก CSV'"
                  :class="[
                    'flex-1 sm:flex-none inline-flex items-center justify-center gap-1.5 rounded-lg border px-3 py-2 text-xs font-medium transition',
                    canExportData
                      ? 'border-slate-200 bg-white text-slate-700 hover:bg-slate-50'
                      : 'cursor-not-allowed border-slate-200 bg-slate-100 text-slate-400 opacity-60'
                  ]"
                >
                  <Download class="h-3.5 w-3.5" />
                  ส่งออก CSV
                </button>
              </div>
            </div>
          </div>

          <div class="mb-4 flex flex-wrap gap-1.5">
            <button
              v-for="cat in categories"
              :key="cat"
              @click="selectedCategory = cat"
              :class="[
                'rounded-lg px-3 py-1.5 text-xs font-medium transition',
                selectedCategory === cat
                  ? 'bg-slate-900 text-white'
                  : 'bg-slate-100 text-slate-600 hover:bg-slate-200/70',
              ]"
            >
              {{ cat === 'ALL' ? 'ทั้งหมด' : cat }}
            </button>
          </div>

          <div
            v-if="filteredProducts.length === 0"
            class="rounded-lg bg-slate-50 p-8 text-center text-sm text-slate-400"
          >
            ไม่พบสินค้าในหมวดหมู่นี้
          </div>

          <div v-else>
            <!-- Mobile Products Cards (< 768px) -->
            <div class="space-y-3 md:hidden">
              <div
                v-for="prod in filteredProducts"
                :key="'m-prod-' + prod.id"
                class="rounded-xl border border-slate-200 bg-white p-4 space-y-3 shadow-2xs"
              >
                <!-- Top: SKU + Category + Stock Badge -->
                <div class="flex items-start justify-between gap-2">
                  <div class="flex flex-wrap items-center gap-1.5">
                    <span class="rounded bg-slate-100 px-2 py-0.5 text-xs font-semibold text-slate-700">
                      {{ prod.sku }}
                    </span>
                    <span class="text-xs text-slate-500">{{ prod.category }}</span>
                  </div>
                  <span
                    :class="[
                      'inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-semibold tabular-nums shrink-0',
                      prod.stock === 0
                        ? 'bg-rose-50 text-rose-700'
                        : prod.stock <= prod.min_stock
                          ? 'bg-amber-50 text-amber-800'
                          : 'bg-emerald-50 text-emerald-700',
                    ]"
                  >
                    {{ prod.stock === 0 ? 'หมดสต็อก' : `คงเหลือ ${prod.stock} ${prod.unit}` }}
                  </span>
                </div>

                <!-- Product Name & Price -->
                <div class="flex items-baseline justify-between gap-2">
                  <div class="font-medium text-sm text-slate-900 leading-snug">{{ prod.name }}</div>
                  <div class="shrink-0 text-right">
                    <span class="text-sm font-bold tabular-nums text-slate-900">฿{{ formatCurrency(prod.unit_price) }}</span>
                    <span class="text-xs text-slate-500"> / {{ prod.unit }}</span>
                  </div>
                </div>

                <!-- Actions -->
                <div class="border-t border-slate-100 pt-2.5 flex items-center justify-end gap-2">
                  <button
                    @click="openRestockModal(prod)"
                    :disabled="!canManageInventory"
                    :title="!canManageInventory ? 'ไม่มีสิทธิ์รับสต็อกสินค้า (เฉพาะ Superadmin/Manager)' : 'รับสต็อก'"
                    :class="[
                      'flex-1 inline-flex items-center justify-center gap-1 rounded-lg border py-1.5 text-xs font-medium transition',
                      canManageInventory
                        ? 'border-slate-200 bg-white text-slate-700 hover:bg-slate-50'
                        : 'cursor-not-allowed border-slate-200 bg-slate-100 text-slate-400 opacity-60'
                    ]"
                  >
                    <PackagePlus class="h-3.5 w-3.5 text-slate-500" />
                    รับสต็อก
                  </button>
                  <button
                    @click="openEditProductModal(prod)"
                    :disabled="!canManageInventory"
                    :title="!canManageInventory ? 'ไม่มีสิทธิ์แก้ไขข้อมูลสินค้า (เฉพาะ Superadmin/Manager)' : 'แก้ไข'"
                    :class="[
                      'flex-1 inline-flex items-center justify-center gap-1 rounded-lg border py-1.5 text-xs font-medium transition',
                      canManageInventory
                        ? 'border-slate-200 bg-white text-slate-600 hover:bg-slate-50'
                        : 'cursor-not-allowed border-slate-200 bg-slate-100 text-slate-400 opacity-60'
                    ]"
                  >
                    <Pencil class="h-3 w-3 text-slate-400" />
                    แก้ไข
                  </button>
                </div>
              </div>
            </div>

            <!-- Desktop Products Table (>= 768px) -->
            <div class="hidden md:block overflow-x-auto rounded-lg border border-slate-200">
              <table class="w-full min-w-[680px] text-left text-sm">
                <thead class="border-b border-slate-200 bg-slate-50 text-xs font-semibold text-slate-600">
                  <tr>
                    <th class="px-4 py-3">รหัส SKU</th>
                    <th class="px-4 py-3">ชื่อสินค้า</th>
                    <th class="px-4 py-3 text-right">ราคา/หน่วย</th>
                    <th class="px-4 py-3 text-right">คงเหลือ</th>
                    <th class="px-4 py-3 text-right">จัดการ</th>
                  </tr>
                </thead>
                <tbody class="divide-y divide-slate-100">
                  <tr v-for="prod in filteredProducts" :key="prod.id" class="hover:bg-slate-50/70">
                    <td class="whitespace-nowrap px-4 py-3.5">
                      <span class="rounded bg-slate-100 px-2 py-1 text-xs font-semibold text-slate-700">
                        {{ prod.sku }}
                      </span>
                    </td>
                    <td class="px-4 py-3.5">
                      <div class="font-medium text-slate-900">{{ prod.name }}</div>
                      <div class="mt-0.5 text-xs text-slate-500">{{ prod.category }}</div>
                    </td>
                    <td class="whitespace-nowrap px-4 py-3.5 text-right font-medium tabular-nums text-slate-900">
                      ฿{{ formatCurrency(prod.unit_price) }}
                    </td>
                    <td class="whitespace-nowrap px-4 py-3.5 text-right">
                      <span
                        :class="[
                          'inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-semibold tabular-nums',
                          prod.stock === 0
                            ? 'bg-rose-50 text-rose-700'
                            : prod.stock <= prod.min_stock
                              ? 'bg-amber-50 text-amber-800'
                              : 'bg-emerald-50 text-emerald-700',
                        ]"
                      >
                        {{ prod.stock }} {{ prod.unit }}
                      </span>
                    </td>
                    <td class="whitespace-nowrap px-4 py-3.5 text-right">
                      <div class="inline-flex items-center justify-end gap-1.5">
                        <button
                          @click="openRestockModal(prod)"
                          :disabled="!canManageInventory"
                          :title="!canManageInventory ? 'ไม่มีสิทธิ์รับสต็อกสินค้า (เฉพาะ Superadmin/Manager)' : 'รับสต็อก'"
                          :class="[
                            'inline-flex items-center gap-1 rounded-lg border px-2.5 py-1.5 text-xs font-medium transition',
                            canManageInventory
                              ? 'border-slate-200 bg-white text-slate-700 hover:bg-slate-50'
                              : 'cursor-not-allowed border-slate-200 bg-slate-100 text-slate-400 opacity-60'
                          ]"
                        >
                          <PackagePlus class="h-3.5 w-3.5 text-slate-500" />
                          รับสต็อก
                        </button>
                        <button
                          @click="openEditProductModal(prod)"
                          :disabled="!canManageInventory"
                          :title="!canManageInventory ? 'ไม่มีสิทธิ์แก้ไขข้อมูลสินค้า (เฉพาะ Superadmin/Manager)' : 'แก้ไข'"
                          :class="[
                            'inline-flex items-center gap-1 rounded-lg border px-2.5 py-1.5 text-xs font-medium transition',
                            canManageInventory
                              ? 'border-slate-200 bg-white text-slate-600 hover:bg-slate-50'
                              : 'cursor-not-allowed border-slate-200 bg-slate-100 text-slate-400 opacity-60'
                          ]"
                        >
                          <Pencil class="h-3 w-3 text-slate-400" />
                          แก้ไข
                        </button>
                      </div>
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>
        </div>

        <!-- SUB-TAB B: STOCK MOVEMENTS LEDGER -->
        <div v-if="inventorySubTab === 'movements'" class="rounded-xl border border-slate-200 bg-white p-4 sm:p-5">
          <div class="mb-4 flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
            <div>
              <h2 class="text-base font-bold text-slate-900">ประวัติความเคลื่อนไหวสต็อก ({{ filteredMovements.length }})</h2>
              <p class="text-xs text-slate-500">บันทึกประวัติการตัดสต็อกจากการขาย, รับสต็อกเข้าคลัง, และคืนสต็อกจากการยกเลิกบิล (Audit Log)</p>
            </div>

            <div class="flex flex-col sm:flex-row items-stretch sm:items-center gap-2">
              <div class="relative w-full sm:w-64">
                <Search class="absolute left-3 top-2.5 h-4 w-4 text-slate-400" />
                <input
                  v-model="movementSearchQuery"
                  type="text"
                  placeholder="ค้นหาชื่อสินค้า รหัส SKU หรือเลขอ้างอิง..."
                  class="w-full rounded-lg border border-slate-300 bg-white py-1.5 pl-9 pr-3 text-sm text-slate-900 focus:border-slate-900 focus:outline-none"
                />
              </div>
              <button
                v-if="filteredMovements.length > 0"
                @click="exportMovementsCsv"
                :disabled="!canExportData"
                :title="!canExportData ? 'ไม่มีสิทธิ์ส่งออกข้อมูล' : 'ส่งออก CSV'"
                :class="[
                  'inline-flex items-center justify-center gap-1.5 rounded-lg border px-3 py-1.5 text-xs font-semibold shadow-2xs transition',
                  canExportData
                    ? 'border-slate-200 bg-white text-slate-700 hover:bg-slate-50'
                    : 'cursor-not-allowed border-slate-200 bg-slate-100 text-slate-400 opacity-60'
                ]"
              >
                <Download class="h-3.5 w-3.5 text-slate-500" />
                <span>ส่งออก CSV</span>
              </button>
            </div>
          </div>

          <!-- Movement Type Filter Pills -->
          <div class="mb-4 flex flex-wrap gap-1.5">
            <button
              v-for="f in [
                { key: 'ALL', label: 'ทั้งหมด' },
                { key: 'OUT', label: 'ตัดสต็อกขาย (OUT)' },
                { key: 'IN', label: 'รับเข้าคลัง (IN)' },
                { key: 'RESTORE', label: 'คืนสต็อก (RESTORE)' },
              ]"
              :key="f.key"
              @click="movementTypeFilter = f.key as any"
              :class="[
                'rounded-lg px-3 py-1.5 text-xs font-medium transition',
                movementTypeFilter === f.key
                  ? 'bg-slate-900 text-white'
                  : 'bg-slate-100 text-slate-600 hover:bg-slate-200/70',
              ]"
            >
              {{ f.label }}
            </button>
          </div>

          <div
            v-if="filteredMovements.length === 0"
            class="rounded-lg bg-slate-50 p-8 text-center text-sm text-slate-400"
          >
            ไม่พบรายการเคลื่อนไหวสต็อกตามเงื่อนไขที่เลือก
          </div>
          <div v-else>
            <!-- Mobile Movements Cards (< 768px) -->
            <div class="space-y-3 md:hidden">
              <div
                v-for="mov in filteredMovements"
                :key="'m-mov-' + mov.id"
                class="rounded-xl border border-slate-200 bg-white p-4 space-y-2.5 shadow-2xs"
              >
                <!-- Top Row: SKU + Type Badge + Change Qty -->
                <div class="flex items-center justify-between gap-2">
                  <div class="flex items-center gap-1.5">
                    <span v-if="mov.sku" class="rounded bg-slate-100 px-2 py-0.5 font-mono text-[11px] font-bold text-slate-700 border border-slate-200">
                      {{ mov.sku }}
                    </span>
                    <span
                      :class="['rounded-full border px-2 py-0.5 text-[10px] font-semibold', getMovementBadge(mov).class]"
                    >
                      {{ getMovementBadge(mov).label }}
                    </span>
                  </div>
                  <span
                    :class="[
                      'text-sm font-bold tabular-nums shrink-0 px-2.5 py-0.5 rounded-full',
                      mov.change_qty < 0 ? 'bg-rose-50 text-rose-600' : 'bg-emerald-50 text-emerald-700',
                    ]"
                  >
                    {{ mov.change_qty > 0 ? `+${mov.change_qty}` : mov.change_qty }} {{ getProductUnit(mov.sku, mov.product_name) }}
                  </span>
                </div>

                <!-- Product Name -->
                <div class="font-semibold text-sm text-slate-900 leading-snug">{{ mov.product_name }}</div>

                <!-- Reason & Inspector -->
                <div class="text-xs text-slate-600 flex flex-wrap items-center gap-x-2 gap-y-0.5">
                  <span>{{ formatMovementReason(mov.reason) }}</span>
                  <span v-if="mov.inspector" class="text-slate-400">• ตรวจรับโดย: {{ mov.inspector }}</span>
                  <span v-if="mov.batch_no" class="text-slate-400">• Lot: {{ mov.batch_no }}</span>
                </div>

                <!-- Footer: Date + Ref + Balance After -->
                <div class="border-t border-slate-100 pt-2 flex flex-wrap items-center justify-between gap-2 text-xs">
                  <div class="flex items-center gap-1.5 text-slate-500">
                    <span>{{ formatDate(mov.created_at) }}</span>
                    <button
                      v-if="mov.reference_id && mov.reference_id.startsWith('ORD-')"
                      @click="openOrderFromReference(mov.reference_id)"
                      class="inline-flex items-center gap-1 font-semibold text-blue-600 hover:underline"
                    >
                      <FileText class="h-3 w-3" />
                      <span>{{ mov.reference_id }}</span>
                    </button>
                    <span v-else-if="mov.reference_id" class="font-mono text-slate-600">• {{ mov.reference_id }}</span>
                  </div>
                  <div class="font-medium text-slate-700">
                    คงเหลือหลังปรับ: <span class="font-bold text-slate-900">{{ mov.balance_after }} {{ getProductUnit(mov.sku, mov.product_name) }}</span>
                  </div>
                </div>
              </div>
            </div>

            <!-- Desktop Movements Table (>= 768px) -->
            <div class="hidden md:block overflow-x-auto rounded-lg border border-slate-200">
              <table class="w-full min-w-[780px] text-left text-sm">
                <thead class="border-b border-slate-200 bg-slate-50 text-xs font-semibold text-slate-600">
                  <tr>
                    <th class="px-4 py-3">วัน-เวลา</th>
                    <th class="px-4 py-3">สินค้า & รหัส SKU</th>
                    <th class="px-4 py-3">ประเภทรายการ</th>
                    <th class="px-4 py-3">รายการ / หมายเหตุ</th>
                    <th class="px-4 py-3 text-right">จำนวนที่เปลี่ยน</th>
                    <th class="px-4 py-3 text-right">คงเหลือหลังปรับ</th>
                    <th class="px-4 py-3">เลขอ้างอิง</th>
                  </tr>
                </thead>
                <tbody class="divide-y divide-slate-100">
                  <tr v-for="mov in filteredMovements" :key="mov.id" class="hover:bg-slate-50/70">
                    <td class="whitespace-nowrap px-4 py-3 text-xs text-slate-500">{{ formatDate(mov.created_at) }}</td>
                    <td class="px-4 py-3">
                      <div class="flex items-center gap-2">
                        <span v-if="mov.sku" class="rounded bg-slate-100 px-1.5 py-0.5 font-mono text-[11px] font-bold text-slate-700 border border-slate-200 shrink-0">
                          {{ mov.sku }}
                        </span>
                        <span class="font-semibold text-slate-900">{{ mov.product_name }}</span>
                      </div>
                    </td>
                    <td class="whitespace-nowrap px-4 py-3">
                      <span
                        :class="['rounded-full border px-2.5 py-0.5 text-xs font-semibold', getMovementBadge(mov).class]"
                      >
                        {{ getMovementBadge(mov).label }}
                      </span>
                    </td>
                    <td class="px-4 py-3 text-xs text-slate-600">
                      <div>{{ formatMovementReason(mov.reason) }}</div>
                      <div v-if="mov.inspector" class="text-[11px] text-slate-400 mt-0.5">ผู้ตรวจรับ: {{ mov.inspector }}</div>
                      <div v-if="mov.batch_no" class="text-[11px] text-slate-400">Lot: {{ mov.batch_no }}</div>
                    </td>
                    <td
                      :class="[
                        'whitespace-nowrap px-4 py-3 text-right font-bold tabular-nums',
                        mov.change_qty < 0 ? 'text-rose-600' : 'text-emerald-600',
                      ]"
                    >
                      {{ mov.change_qty > 0 ? `+${mov.change_qty}` : mov.change_qty }}
                      <span class="font-normal text-xs text-slate-500">{{ getProductUnit(mov.sku, mov.product_name) }}</span>
                    </td>
                    <td class="whitespace-nowrap px-4 py-3 text-right font-semibold tabular-nums text-slate-900">
                      {{ mov.balance_after }}
                      <span class="font-normal text-xs text-slate-500">{{ getProductUnit(mov.sku, mov.product_name) }}</span>
                    </td>
                    <td class="whitespace-nowrap px-4 py-3 text-xs">
                      <button
                        v-if="mov.reference_id && mov.reference_id.startsWith('ORD-')"
                        @click="openOrderFromReference(mov.reference_id)"
                        class="inline-flex items-center gap-1 rounded-md bg-blue-50 px-2 py-1 font-semibold text-blue-700 hover:bg-blue-100 transition"
                        title="คลิกเพื่อดูเอกสารใบสั่งซื้อ"
                      >
                        <FileText class="h-3 w-3" />
                        <span>{{ mov.reference_id }}</span>
                      </button>
                      <span v-else class="font-mono text-slate-600 font-medium">
                        {{ mov.reference_id || '-' }}
                      </span>
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>
        </div>
      </div>

      <!-- ==================== TAB 3: ORDERS ==================== -->
      <div v-if="activeTab === 'orders'" class="rounded-xl border border-slate-200 bg-white p-4 sm:p-5">
        <div class="mb-4 flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
          <div>
            <h2 class="text-base font-bold text-slate-900">รายการคำสั่งซื้อ ({{ filteredOrders.length }})</h2>
            <p class="text-xs text-slate-500">ตรวจสอบประวัติการสั่งซื้อ พิมพ์ใบกำกับภาษี หรือยกเลิกบิลเพื่อคืนสต็อก</p>
          </div>

          <div class="flex flex-col sm:flex-row items-stretch sm:items-center gap-2">
            <div class="relative w-full sm:w-60">
              <Search class="absolute left-3 top-2.5 h-4 w-4 text-slate-400" />
              <input
                v-model="orderSearchQuery"
                type="text"
                placeholder="ค้นหาเลขที่บิล หรือชื่อลูกค้า..."
                class="w-full rounded-lg border border-slate-300 bg-white py-1.5 pl-9 pr-3 text-sm text-slate-900 focus:border-slate-900 focus:outline-none"
              />
            </div>

            <button
              v-if="filteredOrders.length > 0"
              @click="exportOrdersToCsv(filteredOrders)"
              class="inline-flex items-center justify-center gap-1.5 rounded-lg border border-slate-200 bg-white px-3 py-2 text-xs font-medium text-slate-700 hover:bg-slate-50 transition"
            >
              <Download class="h-3.5 w-3.5" />
              ส่งออก CSV
            </button>
          </div>
        </div>

        <!-- Order Status Filter Pills -->
        <div class="mb-4 flex flex-wrap gap-1.5">
          <button
            v-for="filterOpt in [
              { key: 'ALL', label: 'ทั้งหมด' },
              { key: 'CONFIRMED', label: 'ยืนยันแล้ว' },
              { key: 'CANCELLED', label: 'ยกเลิกแล้ว' },
            ]"
            :key="filterOpt.key"
            @click="orderStatusFilter = filterOpt.key as any"
            :class="[
              'rounded-lg px-3 py-1.5 text-xs font-medium transition',
              orderStatusFilter === filterOpt.key
                ? 'bg-slate-900 text-white'
                : 'bg-slate-100 text-slate-600 hover:bg-slate-200/70',
            ]"
          >
            {{ filterOpt.label }}
          </button>
        </div>

        <div
          v-if="filteredOrders.length === 0"
          class="rounded-lg bg-slate-50 p-8 text-center text-sm text-slate-400"
        >
          ไม่พบรายการคำสั่งซื้อ
        </div>

        <div v-else>
          <!-- Mobile Orders Cards (< 768px) -->
          <div class="space-y-3 md:hidden">
            <div
              v-for="ord in filteredOrders"
              :key="'m-ord-' + ord.id"
              class="rounded-xl border border-slate-200 bg-white p-4 space-y-3 shadow-2xs"
            >
              <!-- Order Header: ID + Badges -->
              <div class="flex items-start justify-between gap-2">
                <div class="min-w-0">
                  <div class="font-bold text-sm text-slate-900 truncate">{{ ord.order_number }}</div>
                  <div class="text-[11px] text-slate-500 mt-0.5">{{ formatDate(ord.created_at) }}</div>
                </div>
                <div class="flex flex-col items-end gap-1 shrink-0">
                  <span
                    v-if="ord.status === 'CANCELLED'"
                    class="rounded-full bg-rose-50 px-2 py-0.5 text-xs font-medium text-rose-600"
                  >
                    ยกเลิกแล้ว
                  </span>
                  <span
                    v-else
                    class="rounded-full bg-emerald-50 px-2 py-0.5 text-xs font-medium text-emerald-700"
                  >
                    ยืนยันแล้ว
                  </span>

                  <span
                    v-if="ord.status !== 'CANCELLED' && ord.payment_status === 'PAID'"
                    class="rounded-full bg-emerald-100 px-2 py-0.5 text-[11px] font-semibold text-emerald-800"
                  >
                    ชำระเงินแล้ว
                  </span>
                  <div v-else-if="ord.status !== 'CANCELLED' && ord.payment_status === 'SLIP_UPLOADED'" class="text-right">
                    <span class="rounded-full bg-blue-50 px-2 py-0.5 text-[11px] font-semibold text-blue-700">
                      แจ้งโอนแล้ว
                    </span>
                  </div>
                  <span
                    v-else-if="ord.status !== 'CANCELLED' && ord.payment_status === 'CREDIT'"
                    class="rounded-full bg-slate-100 px-2 py-0.5 text-[11px] font-medium text-slate-700"
                  >
                    เครดิต 30 วัน
                  </span>
                  <span
                    v-else-if="ord.status !== 'CANCELLED'"
                    class="rounded-full bg-amber-50 px-2 py-0.5 text-[11px] font-medium text-amber-800"
                  >
                    รอชำระเงิน
                  </span>
                </div>
              </div>

              <!-- Customer & Amount Row -->
              <div class="border-t border-slate-100 pt-2.5 flex items-baseline justify-between gap-3">
                <div class="min-w-0 flex-1">
                  <div class="text-xs font-semibold text-slate-900 truncate">{{ ord.customer_name }}</div>
                  <div v-if="ord.customer_company" class="text-[11px] text-slate-500 truncate mt-0.5">{{ ord.customer_company }}</div>
                </div>
                <div class="text-right shrink-0">
                  <div class="text-[11px] text-slate-400">ยอดสุทธิ</div>
                  <div class="text-base font-bold tabular-nums text-slate-900">฿{{ formatCurrency(ord.grand_total) }}</div>
                </div>
              </div>

              <!-- Action Buttons -->
              <div class="border-t border-slate-100 pt-2.5 flex flex-wrap items-center gap-2">
                <button
                  v-if="ord.status !== 'CANCELLED' && ord.payment_status !== 'PAID'"
                  @click="handleConfirmPayment(ord.id)"
                  :disabled="!canConfirmPayment"
                  :title="!canConfirmPayment ? 'ไม่มีสิทธิ์ยืนยันการรับชำระเงิน' : 'ยืนยันรับเงิน'"
                  :class="[
                    'flex-1 min-w-[110px] rounded-lg py-2 text-center text-xs font-semibold transition',
                    canConfirmPayment
                      ? 'bg-emerald-600 text-white hover:bg-emerald-700'
                      : 'cursor-not-allowed bg-slate-200 text-slate-400 opacity-60'
                  ]"
                >
                  ยืนยันรับเงิน
                </button>
                <button
                  v-if="ord.status !== 'CANCELLED'"
                  @click="handleCancelOrder(ord.id)"
                  :disabled="!canCancelOrders"
                  :title="!canCancelOrders ? 'ไม่มีสิทธิ์ยกเลิกบิล (เฉพาะผู้จัดการ/Superadmin)' : 'ยกเลิกบิล'"
                  :class="[
                    'rounded-lg border px-3 py-2 text-xs font-medium transition',
                    canCancelOrders
                      ? 'border-rose-200 bg-rose-50 text-rose-700 hover:bg-rose-100'
                      : 'cursor-not-allowed border-slate-200 bg-slate-100 text-slate-400 opacity-60'
                  ]"
                >
                  ยกเลิกบิล
                </button>
                <button
                  @click="selectedInvoiceOrder = ord"
                  class="flex-1 min-w-[85px] rounded-lg bg-slate-900 py-2 text-center text-xs font-medium text-white hover:bg-slate-800"
                >
                  ดูเอกสาร
                </button>
              </div>
            </div>
          </div>

          <!-- Desktop Orders Table (>= 768px) -->
          <div class="hidden md:block overflow-x-auto rounded-lg border border-slate-200">
            <table class="w-full min-w-[760px] text-left text-sm">
              <thead class="border-b border-slate-200 bg-slate-50 text-xs font-semibold text-slate-600">
                <tr>
                  <th class="px-4 py-3">เลขที่ใบสั่งซื้อ</th>
                  <th class="px-4 py-3">ลูกค้า / บริษัท</th>
                  <th class="px-4 py-3">วัน-เวลา</th>
                  <th class="px-4 py-3">สถานะบิล</th>
                  <th class="px-4 py-3">การชำระเงิน</th>
                  <th class="px-4 py-3 text-right">ยอดสุทธิ</th>
                  <th class="px-4 py-3 text-right">จัดการ</th>
                </tr>
              </thead>
              <tbody class="divide-y divide-slate-100">
                <tr v-for="ord in filteredOrders" :key="ord.id" class="hover:bg-slate-50/70">
                  <td class="whitespace-nowrap px-4 py-3.5 font-semibold text-slate-900">
                    {{ ord.order_number }}
                  </td>
                  <td class="px-4 py-3.5">
                    <div class="font-medium text-slate-900">{{ ord.customer_name }}</div>
                    <div v-if="ord.customer_company" class="text-xs text-slate-500">{{ ord.customer_company }}</div>
                  </td>
                  <td class="whitespace-nowrap px-4 py-3.5 text-xs text-slate-500">
                    {{ formatDate(ord.created_at) }}
                  </td>
                  <td class="whitespace-nowrap px-4 py-3.5">
                    <span
                      v-if="ord.status === 'CANCELLED'"
                      class="rounded-full bg-rose-50 px-2.5 py-0.5 text-xs font-medium text-rose-600"
                    >
                      ยกเลิกแล้ว
                    </span>
                    <span
                      v-else
                      class="rounded-full bg-emerald-50 px-2.5 py-0.5 text-xs font-medium text-emerald-700"
                    >
                      ยืนยันแล้ว
                    </span>
                  </td>
                  <td class="whitespace-nowrap px-4 py-3.5">
                    <span v-if="ord.status === 'CANCELLED'" class="text-xs text-slate-400">-</span>
                    <span
                      v-else-if="ord.payment_status === 'PAID'"
                      class="rounded-full bg-emerald-100 px-2.5 py-0.5 text-xs font-semibold text-emerald-800"
                    >
                      ชำระเงินแล้ว
                    </span>
                    <div v-else-if="ord.payment_status === 'SLIP_UPLOADED'" class="space-y-0.5">
                      <span class="inline-flex rounded-full bg-blue-50 px-2.5 py-0.5 text-xs font-semibold text-blue-700">
                        แจ้งโอนแล้ว (รอตรวจสลิป)
                      </span>
                      <div v-if="ord.payment_ref" class="text-[11px] text-slate-500">{{ ord.payment_ref }}</div>
                    </div>
                    <span
                      v-else-if="ord.payment_status === 'CREDIT'"
                      class="rounded-full bg-slate-100 px-2.5 py-0.5 text-xs font-medium text-slate-700"
                    >
                      เครดิต 30 วัน
                    </span>
                    <span
                      v-else
                      class="rounded-full bg-amber-50 px-2.5 py-0.5 text-xs font-medium text-amber-800"
                    >
                      รอชำระเงิน
                    </span>
                  </td>
                  <td class="whitespace-nowrap px-4 py-3.5 text-right font-semibold tabular-nums text-slate-900">
                    ฿{{ formatCurrency(ord.grand_total) }}
                  </td>
                  <td class="whitespace-nowrap px-4 py-3.5 text-right">
                    <div class="inline-flex items-center justify-end gap-1.5">
                      <button
                        v-if="ord.status !== 'CANCELLED' && ord.payment_status !== 'PAID'"
                        @click="handleConfirmPayment(ord.id)"
                        :disabled="!canConfirmPayment"
                        :title="!canConfirmPayment ? 'ไม่มีสิทธิ์ยืนยันการรับชำระเงิน' : 'ยืนยันรับเงิน'"
                        :class="[
                          'rounded-lg px-2.5 py-1.5 text-xs font-semibold transition',
                          canConfirmPayment
                            ? 'bg-emerald-600 text-white hover:bg-emerald-700'
                            : 'cursor-not-allowed bg-slate-200 text-slate-400 opacity-60'
                        ]"
                      >
                        ยืนยันรับเงิน
                      </button>
                      <button
                        v-if="ord.status !== 'CANCELLED'"
                        @click="handleCancelOrder(ord.id)"
                        :disabled="!canCancelOrders"
                        :title="!canCancelOrders ? 'ไม่มีสิทธิ์ยกเลิกบิล (เฉพาะผู้จัดการ/Superadmin)' : 'ยกเลิกบิล'"
                        :class="[
                          'rounded-lg border px-2.5 py-1.5 text-xs font-medium transition',
                          canCancelOrders
                            ? 'border-rose-200 bg-rose-50 text-rose-700 hover:bg-rose-100'
                            : 'cursor-not-allowed border-slate-200 bg-slate-100 text-slate-400 opacity-60'
                        ]"
                      >
                        ยกเลิกบิล
                      </button>
                      <button
                        @click="selectedInvoiceOrder = ord"
                        class="rounded-lg bg-slate-900 px-3 py-1.5 text-xs font-medium text-white hover:bg-slate-800"
                      >
                        ดูเอกสาร
                      </button>
                    </div>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
      </div>

      <!-- ==================== TAB 4: DASHBOARD / OVERVIEW (ภาพรวม) ==================== -->
      <div v-if="activeTab === 'dashboard'" class="space-y-4">
        <!-- 1. Urgent Action Center Banner (แจ้งเตือนงานค้างด่วน) -->
        <div
          v-if="urgentActionItems.hasUrgent"
          class="flex flex-col gap-3 rounded-xl border border-slate-200 bg-white p-4 shadow-2xs sm:flex-row sm:items-center sm:justify-between"
        >
          <div class="flex items-center gap-3 min-w-0">
            <div class="flex h-9 w-9 shrink-0 items-center justify-center rounded-lg bg-amber-50 text-amber-700 border border-amber-200/80">
              <AlertTriangle class="h-4 w-4" />
            </div>
            <div class="min-w-0">
              <div class="text-xs font-bold text-slate-900">สิ่งที่ต้องจัดการด่วน</div>
              <div class="mt-1 flex flex-wrap items-center gap-1.5 text-xs">
                <span v-if="urgentActionItems.pendingChats > 0" class="rounded bg-slate-100 px-2 py-0.5 text-xs font-semibold text-slate-800 border border-slate-200">
                  {{ urgentActionItems.pendingChats }} แชทลูกค้ารอเปิดบิล
                </span>
                <span v-if="urgentActionItems.outOfStock > 0" class="rounded bg-rose-50 px-2 py-0.5 text-xs font-semibold text-rose-700 border border-rose-200/80">
                  {{ urgentActionItems.outOfStock }} สินค้าหมดสต็อก
                </span>
                <span v-if="urgentActionItems.pendingSlips > 0" class="rounded bg-emerald-50 px-2 py-0.5 text-xs font-semibold text-emerald-800 border border-emerald-200/80">
                  {{ urgentActionItems.pendingSlips }} สลิปรอตรวจรับเงิน
                </span>
              </div>
            </div>
          </div>

          <div class="flex items-center gap-2 shrink-0">
            <button
              v-if="urgentActionItems.pendingChats > 0"
              @click="activeTab = 'workbench'; mobilePane = 'inbox'"
              class="inline-flex items-center gap-1.5 rounded-lg bg-slate-900 px-3.5 py-1.5 text-xs font-semibold text-white shadow-2xs transition hover:bg-slate-800"
            >
              <span>ไปที่คิวแชท</span>
              <ArrowRight class="h-3.5 w-3.5" />
            </button>
            <button
              v-else-if="urgentActionItems.outOfStock > 0 && canManageInventory"
              @click="handleQuickRestock"
              class="inline-flex items-center gap-1.5 rounded-lg bg-slate-900 px-3.5 py-1.5 text-xs font-semibold text-white shadow-2xs transition hover:bg-slate-800"
            >
              <span>เติมสต็อกด่วน</span>
              <ArrowRight class="h-3.5 w-3.5" />
            </button>
          </div>
        </div>

        <!-- 2. Refined KPI Cards (4 Cards with Icons & Context) -->
        <div class="grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-4">
          <!-- Card 1: Revenue -->
          <div class="rounded-xl border border-slate-200 bg-white p-4 shadow-2xs transition hover:border-slate-300">
            <div class="flex items-start justify-between">
              <div>
                <span class="text-xs font-medium text-slate-500">ยอดขายสุทธิสะสม</span>
                <div class="mt-1.5 text-2xl font-bold tabular-nums text-slate-900">
                  ฿{{ formatCurrency(stats?.total_revenue || 0) }}
                </div>
              </div>
              <div class="flex h-9 w-9 items-center justify-center rounded-lg bg-slate-50 text-slate-700 border border-slate-200/80">
                <CircleDollarSign class="h-4 w-4" />
              </div>
            </div>
            <div class="mt-3 flex items-center justify-between border-t border-slate-100 pt-2.5 text-xs">
              <span class="text-slate-500">บิลยืนยันแล้ว:</span>
              <span class="font-semibold text-slate-900">{{ stats?.total_orders || 0 }} บิล</span>
            </div>
          </div>

          <!-- Card 2: Cash Flow / Paid -->
          <div class="rounded-xl border border-slate-200 bg-white p-4 shadow-2xs transition hover:border-slate-300">
            <div class="flex items-start justify-between">
              <div>
                <span class="text-xs font-medium text-slate-500">รับชำระแล้ว (เงินสด/โอน)</span>
                <div class="mt-1.5 text-2xl font-bold tabular-nums text-slate-900">
                  ฿{{ formatCurrency(paymentBreakdown.paid) }}
                </div>
              </div>
              <div class="flex h-9 w-9 items-center justify-center rounded-lg bg-slate-50 text-slate-700 border border-slate-200/80">
                <Wallet class="h-4 w-4" />
              </div>
            </div>
            <div class="mt-3 flex items-center justify-between border-t border-slate-100 pt-2.5 text-xs">
              <span class="text-slate-500">เครดิต 30 วัน:</span>
              <span class="font-semibold text-slate-700">฿{{ formatCurrency(paymentBreakdown.credit) }}</span>
            </div>
          </div>

          <!-- Card 3: Stock Warning -->
          <div class="rounded-xl border border-slate-200 bg-white p-4 shadow-2xs transition hover:border-slate-300">
            <div class="flex items-start justify-between">
              <div>
                <span class="text-xs font-medium text-slate-500">สินค้าต้องเติมสต็อก</span>
                <div class="mt-1.5 text-2xl font-bold tabular-nums text-slate-900">
                  {{ (stats?.low_stock_count || 0) + (stats?.out_of_stock_count || 0) }}
                  <span class="text-sm font-normal text-slate-500">รายการ</span>
                </div>
              </div>
              <div class="flex h-9 w-9 items-center justify-center rounded-lg bg-slate-50 text-slate-700 border border-slate-200/80">
                <AlertTriangle class="h-4 w-4" />
              </div>
            </div>
            <div class="mt-3 flex items-center justify-between border-t border-slate-100 pt-2.5 text-xs">
              <span class="text-slate-500">หมดสต็อก:</span>
              <span class="font-semibold text-rose-700">{{ stats?.out_of_stock_count || 0 }} • ใกล้หมด {{ stats?.low_stock_count || 0 }}</span>
            </div>
          </div>

          <!-- Card 4: Inventory Ready -->
          <div class="rounded-xl border border-slate-200 bg-white p-4 shadow-2xs transition hover:border-slate-300">
            <div class="flex items-start justify-between">
              <div>
                <span class="text-xs font-medium text-slate-500">สินค้าพร้อมขายในคลัง</span>
                <div class="mt-1.5 text-2xl font-bold tabular-nums text-slate-900">
                  {{ products.filter((p) => p.stock > p.min_stock).length }}
                  <span class="text-sm font-normal text-slate-500">/ {{ products.length }} รายการ</span>
                </div>
              </div>
              <div class="flex h-9 w-9 items-center justify-center rounded-lg bg-slate-50 text-slate-700 border border-slate-200/80">
                <Boxes class="h-4 w-4" />
              </div>
            </div>
            <div class="mt-3 flex items-center justify-between border-t border-slate-100 pt-2.5 text-xs">
              <span class="text-slate-500">พร้อมขาย:</span>
              <span class="font-semibold text-emerald-700">
                {{ products.length > 0 ? Math.round((products.filter((p) => p.stock > p.min_stock).length / products.length) * 100) : 0 }}% ของคลัง
              </span>
            </div>
          </div>
        </div>

        <!-- 3. Middle Row: Low Stock Alerts & Recent Confirmed Orders -->
        <div class="grid grid-cols-1 gap-4 lg:grid-cols-2">
          <!-- Low Stock Alert Card -->
          <div class="rounded-2xl border border-slate-200/80 bg-white p-5 shadow-2xs">
            <div class="mb-3 flex items-center justify-between">
              <div class="flex items-center gap-2">
                <AlertTriangle class="h-4 w-4 text-amber-500" />
                <h3 class="text-sm font-bold text-slate-900">สินค้าใกล้หมด / หมดสต็อก</h3>
              </div>
              <button
                @click="activeTab = 'inventory'; inventorySubTab = 'products'"
                class="text-xs font-semibold text-blue-600 hover:underline"
              >
                จัดการคลังสินค้า →
              </button>
            </div>

            <div
              v-if="products.filter((p) => p.stock <= p.min_stock).length === 0"
              class="rounded-xl bg-emerald-50/70 p-6 text-center text-sm font-medium text-emerald-700 border border-emerald-100"
            >
              สต็อกสินค้าทุกรายการอยู่ในเกณฑ์ปกติ พร้อมขายครบถ้วน
            </div>
            <div v-else class="divide-y divide-slate-100 rounded-xl border border-slate-200 overflow-hidden">
              <div
                v-for="prod in products.filter((p) => p.stock <= p.min_stock)"
                :key="prod.id"
                class="flex items-center justify-between gap-3 p-3.5 text-sm transition hover:bg-slate-50/70"
              >
                <div class="min-w-0">
                  <div class="truncate font-semibold text-slate-900">{{ prod.name }}</div>
                  <div class="mt-0.5 text-xs text-slate-500">{{ prod.sku }} • เกณฑ์ขั้นต่ำ {{ prod.min_stock }} {{ prod.unit }}</div>
                </div>
                <div class="flex shrink-0 items-center gap-2">
                  <span
                    :class="[
                      'rounded-full px-2.5 py-0.5 text-xs font-semibold tabular-nums',
                      prod.stock === 0 ? 'bg-rose-50 text-rose-700 border border-rose-200' : 'bg-amber-50 text-amber-800 border border-amber-200',
                    ]"
                  >
                    {{ prod.stock === 0 ? 'หมดสต็อก' : `เหลือ ${prod.stock} ${prod.unit}` }}
                  </span>
                  <button
                    @click="openRestockModal(prod)"
                    :disabled="!canManageInventory"
                    :title="!canManageInventory ? 'ไม่มีสิทธิ์รับสต็อกสินค้า' : 'รับสต็อก'"
                    :class="[
                      'rounded-lg border px-2.5 py-1 text-xs font-semibold shadow-2xs transition',
                      canManageInventory
                        ? 'border-slate-200 bg-white text-slate-700 hover:bg-slate-50'
                        : 'cursor-not-allowed border-slate-200 bg-slate-100 text-slate-400 opacity-60'
                    ]"
                  >
                    รับสต็อก
                  </button>
                </div>
              </div>
            </div>
          </div>

          <!-- Recent Orders Card -->
          <div class="rounded-2xl border border-slate-200/80 bg-white p-5 shadow-2xs">
            <div class="mb-3 flex items-center justify-between">
              <div class="flex items-center gap-2">
                <Receipt class="h-4 w-4 text-slate-500" />
                <h3 class="text-sm font-bold text-slate-900">คำสั่งซื้อล่าสุด</h3>
              </div>
              <button
                @click="activeTab = 'orders'"
                class="text-xs font-semibold text-blue-600 hover:underline"
              >
                ดูทั้งหมด ({{ orders.length }}) →
              </button>
            </div>

            <div
              v-if="orders.length === 0"
              class="rounded-xl bg-slate-50 p-6 text-center text-sm text-slate-400"
            >
              ยังไม่มีคำสั่งซื้อในระบบ
            </div>
            <div v-else class="divide-y divide-slate-100 rounded-xl border border-slate-200 overflow-hidden">
              <div
                v-for="ord in orders.slice(0, 5)"
                :key="ord.id"
                class="flex items-center justify-between gap-3 p-3.5 text-sm transition hover:bg-slate-50/70"
              >
                <div class="min-w-0">
                  <div class="flex items-center gap-2">
                    <span class="font-bold text-slate-900">{{ ord.order_number }}</span>
                    <span
                      v-if="ord.status === 'CANCELLED'"
                      class="rounded bg-rose-50 px-1.5 py-0.5 text-[10px] font-semibold text-rose-600"
                    >
                      ยกเลิกแล้ว
                    </span>
                    <span class="truncate text-xs font-medium text-slate-600">{{ ord.customer_name }}</span>
                  </div>
                  <div class="mt-0.5 text-xs text-slate-400">{{ formatDate(ord.created_at) }}</div>
                </div>
                <div class="flex shrink-0 items-center gap-2.5">
                  <span class="font-bold tabular-nums text-slate-900">฿{{ formatCurrency(ord.grand_total) }}</span>
                  <button
                    @click="selectedInvoiceOrder = ord"
                    class="rounded-lg border border-slate-200 bg-white px-2.5 py-1 text-xs font-medium text-slate-700 hover:bg-slate-50 shadow-2xs"
                  >
                    ดูเอกสาร
                  </button>
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- 4. Bottom Row: Top 5 Best-Sellers & Cash Flow / Quick Actions (Fills the screen with high-value operational insights!) -->
        <div class="grid grid-cols-1 gap-4 lg:grid-cols-2">
          <!-- Top Selling Hero SKUs -->
          <div class="rounded-2xl border border-slate-200/80 bg-white p-5 shadow-2xs">
            <div class="mb-3 flex items-center justify-between">
              <div class="flex items-center gap-2">
                <Flame class="h-4 w-4 text-amber-500" />
                <div>
                  <h3 class="text-sm font-bold text-slate-900">สินค้าขายดีสะสม 5 อันดับแรก (Hero SKUs)</h3>
                  <p class="text-[11px] text-slate-500">คำนวณจากยอดสั่งซื้อของบิลที่ยืนยันแล้วทั้งหมด</p>
                </div>
              </div>
            </div>

            <div v-if="topSellingProducts.length === 0" class="rounded-xl bg-slate-50 p-8 text-center text-xs text-slate-400">
              ยังไม่มีข้อมูลการขายสินค้า
            </div>
            <div v-else class="space-y-3">
              <div
                v-for="(item, idx) in topSellingProducts"
                :key="item.sku"
                class="rounded-xl border border-slate-100 bg-slate-50/50 p-3 transition hover:bg-slate-50 hover:border-slate-200"
              >
                <div class="flex items-center justify-between gap-2">
                  <div class="flex items-center gap-2.5 min-w-0">
                    <span
                      :class="[
                        'flex h-6 w-6 shrink-0 items-center justify-center rounded-md text-xs font-bold',
                        idx === 0 ? 'bg-amber-100 text-amber-800 border border-amber-200' :
                        idx === 1 ? 'bg-slate-200 text-slate-800' :
                        idx === 2 ? 'bg-orange-100 text-orange-800 border border-orange-200' :
                        'bg-slate-100 text-slate-600'
                      ]"
                    >
                      #{{ idx + 1 }}
                    </span>
                    <div class="min-w-0">
                      <div class="truncate text-xs font-bold text-slate-900">{{ item.name }}</div>
                      <div class="text-[11px] text-slate-500">{{ item.sku }} • {{ item.category }}</div>
                    </div>
                  </div>

                  <div class="text-right shrink-0">
                    <div class="text-xs font-bold tabular-nums text-slate-900">{{ item.quantity }} {{ item.unit }}</div>
                    <div class="text-[11px] font-semibold text-emerald-700 tabular-nums">฿{{ formatCurrency(item.revenue) }}</div>
                  </div>
                </div>

                <!-- Relative sales progress bar -->
                <div class="mt-2 h-1.5 w-full rounded-full bg-slate-200/70 overflow-hidden">
                  <div
                    class="h-full rounded-full bg-gradient-to-r from-blue-500 to-indigo-600 transition-all duration-300"
                    :style="{ width: item.percent + '%' }"
                  ></div>
                </div>
              </div>
            </div>
          </div>

          <!-- Cash Flow Breakdown & Quick Actions -->
          <div class="flex flex-col justify-between rounded-2xl border border-slate-200/80 bg-white p-5 shadow-2xs">
            <div>
              <div class="mb-3 flex items-center justify-between">
                <div class="flex items-center gap-2">
                  <TrendingUp class="h-4 w-4 text-emerald-600" />
                  <div>
                    <h3 class="text-sm font-bold text-slate-900">สัดส่วนการชำระเงิน & ลูกหนี้การค้า</h3>
                    <p class="text-[11px] text-slate-500">โครงสร้างกระแสเงินสดจากยอดขายรวม</p>
                  </div>
                </div>
                <span class="text-xs font-bold tabular-nums text-slate-900">
                  รวม ฿{{ formatCurrency(paymentBreakdown.total) }}
                </span>
              </div>

              <!-- Segmented Progress Bar -->
              <div class="h-3 w-full rounded-full bg-slate-100 p-0.5 flex overflow-hidden border border-slate-200/60 mb-4">
                <div
                  v-if="paymentBreakdown.paidPercent > 0"
                  class="bg-emerald-500 rounded-l-full h-full transition-all"
                  :style="{ width: paymentBreakdown.paidPercent + '%' }"
                  title="ชำระแล้ว"
                ></div>
                <div
                  v-if="paymentBreakdown.creditPercent > 0"
                  class="bg-purple-500 h-full transition-all"
                  :style="{ width: paymentBreakdown.creditPercent + '%' }"
                  title="เครดิต 30 วัน"
                ></div>
                <div
                  v-if="paymentBreakdown.slipPercent > 0"
                  class="bg-blue-500 h-full transition-all"
                  :style="{ width: paymentBreakdown.slipPercent + '%' }"
                  title="รอตรวจสลิป"
                ></div>
              </div>

              <!-- Breakdown Grid -->
              <div class="grid grid-cols-2 gap-3 mb-5">
                <div class="rounded-xl border border-emerald-100 bg-emerald-50/40 p-3">
                  <div class="flex items-center gap-1.5 text-xs text-slate-600 font-medium">
                    <span class="h-2.5 w-2.5 rounded-full bg-emerald-500 shrink-0"></span>
                    <span>ชำระเงินแล้ว (Cash)</span>
                  </div>
                  <div class="mt-1 text-base font-bold tabular-nums text-emerald-900">
                    ฿{{ formatCurrency(paymentBreakdown.paid) }}
                  </div>
                  <div class="text-[10px] text-emerald-700">{{ paymentBreakdown.paidPercent }}% ของยอดขาย</div>
                </div>

                <div class="rounded-xl border border-purple-100 bg-purple-50/40 p-3">
                  <div class="flex items-center gap-1.5 text-xs text-slate-600 font-medium">
                    <span class="h-2.5 w-2.5 rounded-full bg-purple-500 shrink-0"></span>
                    <span>เครดิต 30 วัน (Receivables)</span>
                  </div>
                  <div class="mt-1 text-base font-bold tabular-nums text-purple-900">
                    ฿{{ formatCurrency(paymentBreakdown.credit) }}
                  </div>
                  <div class="text-[10px] text-purple-700">{{ paymentBreakdown.creditPercent }}% รอเรียกเก็บ</div>
                </div>
              </div>
            </div>

            <!-- Quick Operational Actions -->
            <div class="border-t border-slate-100 pt-4">
              <div class="mb-2 text-xs font-bold text-slate-700">ทางลัดการทำงานด่วน (Quick Actions)</div>
              <div class="grid grid-cols-2 gap-2 sm:grid-cols-4">
                <button
                  @click="activeTab = 'workbench'; mobilePane = 'inbox'"
                  class="flex flex-col items-center justify-center gap-1 rounded-xl border border-slate-200 bg-white p-2.5 text-center text-xs font-semibold text-slate-700 transition hover:bg-slate-50 hover:border-slate-300"
                >
                  <MessageSquareText class="h-4 w-4 text-blue-600" />
                  <span>เปิดคิวแชท</span>
                </button>
                <button
                  @click="canManageInventory ? openCreateProductModal() : (errorBanner = 'บทบาทของคุณไม่มีสิทธิ์เพิ่มสินค้าใหม่')"
                  :disabled="!canManageInventory"
                  :class="[
                    'flex flex-col items-center justify-center gap-1 rounded-xl border p-2.5 text-center text-xs font-semibold transition',
                    canManageInventory
                      ? 'border-slate-200 bg-white text-slate-700 hover:bg-slate-50 hover:border-slate-300'
                      : 'cursor-not-allowed border-slate-200 bg-slate-50 text-slate-400 opacity-50'
                  ]"
                >
                  <Plus class="h-4 w-4" :class="canManageInventory ? 'text-emerald-600' : 'text-slate-400'" />
                  <span>เพิ่มสินค้าใหม่</span>
                </button>
                <button
                  @click="canManageInventory ? handleQuickRestock() : (errorBanner = 'บทบาทของคุณไม่มีสิทธิ์รับสต็อกเข้าคลัง')"
                  :disabled="!canManageInventory"
                  :class="[
                    'flex flex-col items-center justify-center gap-1 rounded-xl border p-2.5 text-center text-xs font-semibold transition',
                    canManageInventory
                      ? 'border-slate-200 bg-white text-slate-700 hover:bg-slate-50 hover:border-slate-300'
                      : 'cursor-not-allowed border-slate-200 bg-slate-50 text-slate-400 opacity-50'
                  ]"
                >
                  <PackagePlus class="h-4 w-4" :class="canManageInventory ? 'text-amber-600' : 'text-slate-400'" />
                  <span>รับสต็อกเข้าคลัง</span>
                </button>
                <button
                  @click="canExportData ? exportOrdersToCsv(orders) : (errorBanner = 'บทบาทของคุณไม่มีสิทธิ์ส่งออกข้อมูล')"
                  :disabled="!canExportData"
                  :class="[
                    'flex flex-col items-center justify-center gap-1 rounded-xl border p-2.5 text-center text-xs font-semibold transition',
                    canExportData
                      ? 'border-slate-200 bg-white text-slate-700 hover:bg-slate-50 hover:border-slate-300'
                      : 'cursor-not-allowed border-slate-200 bg-slate-50 text-slate-400 opacity-50'
                  ]"
                >
                  <Download class="h-4 w-4" :class="canExportData ? 'text-slate-600' : 'text-slate-400'" />
                  <span>ส่งออก CSV</span>
                </button>
              </div>
            </div>
          </div>
        </div>
      </div>
    </main>

    <!-- Modals -->
    <RestockModal
      :product="restockTargetProduct"
      :current-user="currentUser"
      :loading="isSubmittingRestock"
      @close="restockTargetProduct = null"
      @submit="handleConfirmRestock"
    />

    <ProductFormModal
      :open="showProductModal"
      :product="editingProduct"
      :all-products="products"
      :initial-name="initialModalProdName"
      :initial-aliases="initialModalProdAliases"
      :loading="isSavingProduct"
      @close="showProductModal = false"
      @submit="handleSaveProduct"
    />

    <InvoiceModal
      :order="selectedInvoiceOrder"
      :can-cancel="canCancelOrders"
      :can-confirm-payment="canConfirmPayment"
      @close="selectedInvoiceOrder = null"
      @cancel-order="handleCancelOrder"
      @confirm-payment="handleConfirmPayment"
    />

    <RolePermissionModal
      :open="showRoleModal"
      :current-user="currentUser"
      @close="showRoleModal = false"
      @open-audit-log="showRoleModal = false; showAuditLogModal = true"
      @permissions-updated="loadAllData"
    />

    <AuditLogModal
      :open="showAuditLogModal"
      @close="showAuditLogModal = false"
    />

    <!-- Confirmation Modal for Destructive Actions (Clean UI Component) -->
    <ConfirmDialog
      :open="confirmDialog.open"
      :title="confirmDialog.title"
      :message="confirmDialog.message"
      :confirm-label="confirmDialog.confirmLabel"
      cancel-label="ยกเลิก"
      :variant="confirmDialog.isCancelOrder ? 'danger' : 'warning'"
      @confirm="confirmDialog.onConfirm()"
      @cancel="confirmDialog.open = false"
      @close="confirmDialog.open = false"
    >
      <div v-if="confirmDialog.isCancelOrder" class="mt-4 rounded-xl border border-rose-100 bg-rose-50/50 p-3">
        <label class="block text-xs font-semibold text-slate-700 mb-1.5">
          ระบุเหตุผลการยกเลิก <span class="font-normal text-slate-500">(จะส่งแจ้งเตือนเข้า LINE ลูกค้า):</span>
        </label>
        <CustomSelect
          v-model="cancelOrderReason"
          :options="cancelReasonOptions"
          size="sm"
        />
        <input
          v-if="cancelOrderReason === 'custom'"
          v-model="customCancelReason"
          type="text"
          placeholder="พิมพ์เหตุผลการยกเลิกที่นี่..."
          class="mt-2 w-full rounded-lg border border-slate-300 bg-white px-2.5 py-1.5 text-xs text-slate-800 shadow-xs focus:border-rose-500 focus:outline-hidden"
        />
      </div>
    </ConfirmDialog>
  </div>
</template>
