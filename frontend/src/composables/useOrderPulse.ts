import { ref, computed, watch } from 'vue'
import { api, getStoredUser, getStoredToken, setOnUnauthorized } from '../services/api'
import {
  buildLineDraftSummary,
  exportOrdersToCsv,
  exportProductsToCsv,
  exportStockMovementsToCsv,
} from '../utils/export'
import type {
  AuthUser,
  ChatMessage,
  DashboardStats,
  Order,
  ParseOrderResult,
  ParsedOrderItem,
  Product,
  StockMovement,
} from '../types/order'
import type { SelectOption } from '../components/ui/CustomSelect.vue'

function createOrderPulseStore() {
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
      if (filter === 'OUT' && m.change_qty >= 0) return false
      if (filter === 'IN' && (m.change_qty <= 0 || m.doc_type === 'RESTOCK_REVERSAL' || m.reason.includes('คืนสต็อก'))) return false
      if (filter === 'RESTORE' && !(m.doc_type === 'RESTOCK_REVERSAL' || m.reason.includes('คืนสต็อก') || m.reason.includes('ยกเลิก'))) return false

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
        }
      }
    }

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

  function handleConfirmOrder() {
    if (!canCreateOrders.value) {
      confirmError.value = 'บทบาทของคุณไม่มีสิทธิ์ออกบิลคำสั่งซื้อ (โหมดดูข้อมูลอย่างเดียว)'
      return
    }
    if (!draftOrder.value || draftOrder.value.items.length === 0) return

    const itemCount = draftOrder.value.items.length
    const totalFormatted = draftOrder.value.grand_total.toLocaleString('th-TH', {
      minimumFractionDigits: 2,
      maximumFractionDigits: 2,
    })
    const customerLabel = draftOrder.value.customer_name || 'ลูกค้า'
    const warningNote =
      draftOrder.value.guardrail?.warnings && draftOrder.value.guardrail.warnings.length > 0
        ? `\n\nหมายเหตุจากระบบตรวจสอบ: ${draftOrder.value.guardrail.warnings.join(' · ')}`
        : ''

    confirmDialog.value = {
      open: true,
      title: 'ยืนยันการออกใบสั่งซื้อและตัดสต็อก',
      message: `ยืนยันออกบิลให้ ${customerLabel} จำนวน ${itemCount} รายการ ยอดสุทธิ ฿${totalFormatted} (รวม VAT 7%) และตัดสต็อกออกจากคลังทันที?${warningNote}`,
      confirmLabel: 'ยืนยัน & ตัดสต็อก',
      isCancelOrder: false,
      onConfirm: async () => {
        confirmDialog.value.open = false
        await executeConfirmOrder()
      },
    }
  }

  async function executeConfirmOrder() {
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

      if (newTop && prevTopId !== undefined && newTop.id !== prevTopId) {
        inboxMessages.value = latest
        selectInboxMessage(newTop)
        successBanner.value = `มีข้อความสั่งซื้อใหม่จาก ${newTop.sender_name}`
        return
      }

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
    }
  }

  async function initSession() {
    setOnUnauthorized(() => {
      currentUser.value = null
    })
    if (currentUser.value) {
      await loadAllData()
      await handleParseChat()
    }
    if (inboxPollTimer) clearInterval(inboxPollTimer)
    inboxPollTimer = setInterval(pollLiveInbox, 3000)
  }

  function stopPolling() {
    if (inboxPollTimer) {
      clearInterval(inboxPollTimer)
      inboxPollTimer = null
    }
  }

  return {
    exportOrdersToCsv,
    exportProductsToCsv,
    exportStockMovementsToCsv,
    initSession,
    stopPolling,
    cancelReasonOptions,
    currentUser,
    activeTab,
    mobilePane,
    inventorySubTab,
    showRoleModal,
    showAuditLogModal,
    userMenuOpen,
    getUserInitials,
    getRoleLabel,
    canCancelOrders,
    canManageInventory,
    canConfirmPayment,
    canExportData,
    canCreateOrders,
    stats,
    products,
    orders,
    inboxMessages,
    activeInboxId,
    loadingInit,
    isEditingCustomer,
    showAddItemPicker,
    searchQuery,
    selectedCategory,
    orderSearchQuery,
    orderStatusFilter,
    restockTargetProduct,
    isSubmittingRestock,
    showProductModal,
    editingProduct,
    initialModalProdName,
    initialModalProdAliases,
    isSavingProduct,
    rawChatInput,
    followUpText,
    isEditingRawChat,
    sourceChannel,
    isParsing,
    isConfirming,
    parseError,
    confirmError,
    successBanner,
    errorBanner,
    cancelOrderReason,
    customCancelReason,
    confirmDialog,
    draftOrder,
    currentIdempotencyKey,
    selectedInvoiceOrder,
    copiedDraftLine,
    pickerSearch,
    mappingUnmatchedText,
    movementSearchQuery,
    movementTypeFilter,
    selectedPaymentMethod,
    getProductUnit,
    formatMovementReason,
    getMovementBadge,
    openOrderFromReference,
    exportMovementsCsv,
    filteredMovements,
    cleanUnmatchedKeyword,
    openMapUnmatchedPicker,
    pickerFilteredProducts,
    openCreateProductModal,
    openEditProductModal,
    handleSaveProduct,
    openRestockModal,
    handleConfirmRestock,
    activeInboxMessage,
    activeProcessedOrder,
    displayCustomerName,
    hasRealCompany,
    hasRealPhone,
    pendingInboxCount,
    categories,
    filteredProducts,
    filteredOrders,
    topSellingProducts,
    paymentBreakdown,
    urgentActionItems,
    handleQuickRestock,
    generateIdempotencyKey,
    formatCurrency,
    formatDate,
    getInitial,
    handleCopyDraftForLine,
    loadAllData,
    selectInboxMessage,
    handleSendFollowUp,
    saveEditedRawChat,
    handleParseChat,
    recalculateDraftTotals,
    stepItemQty,
    swapWithSubstitute,
    adjustQtyToAvailable,
    removeDraftItem,
    dismissUnmatchedItem,
    handleCancelInboxChat,
    handleReopenInboxChat,
    openProcessedChatOrder,
    selectProductFromPicker,
    handleConfirmOrder,
    handleCancelOrder,
    handleConfirmPayment,
    handleLoginSuccess,
    handleLogout,
    inboxPollTimer,
    pollLiveInbox,
  }
}

let storeInstance: ReturnType<typeof createOrderPulseStore> | null = null

export function useOrderPulse() {
  if (!storeInstance) {
    storeInstance = createOrderPulseStore()
  }
  return storeInstance
}
