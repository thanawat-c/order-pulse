<script setup lang="ts">
import { ref, watch } from 'vue'
import {
  AlertTriangle,
  CheckCircle2,
  ShieldAlert,
  ShieldCheck,
  XCircle,
  ArrowRightLeft,
  Plus,
  Minus,
  Trash2,
  Search,
  Receipt,
  RotateCcw,
  Copy,
  Send,
  Pencil,
  ChevronLeft,
  ChevronRight,
} from 'lucide-vue-next'
import { useOrderPulse } from '../composables/useOrderPulse'

const {
  mobilePane,
  canCancelOrders,
  canManageInventory,
  canConfirmPayment,
  canCreateOrders,
  inboxMessages,
  activeInboxId,
  isEditingCustomer,
  showAddItemPicker,
  rawChatInput,
  followUpText,
  isParsing,
  isConfirming,
  parseError,
  confirmError,
  draftOrder,
  copiedDraftLine,
  pickerSearch,
  mappingUnmatchedText,
  selectedPaymentMethod,
  openMapUnmatchedPicker,
  pickerFilteredProducts,
  openCreateProductModal,
  activeInboxMessage,
  activeProcessedOrder,
  displayCustomerName,
  hasRealCompany,
  hasRealPhone,
  pendingInboxCount,
  formatCurrency,
  formatDate,
  getInitial,
  handleCopyDraftForLine,
  selectInboxMessage,
  handleSendFollowUp,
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
} = useOrderPulse()

// Phase 2: Human-in-the-Loop (HITL) explicit approval gate before deducting stock
const hitlApproved = ref(false)
watch(
  () => [draftOrder.value, activeInboxId.value],
  () => {
    hitlApproved.value = false
  }
)
</script>

<template>
            <div class="space-y-3">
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

                <section
          :class="[
            'flex-col border-slate-200 bg-slate-50/70 lg:col-span-4 lg:flex lg:border-r',
            mobilePane === 'chat' ? 'flex' : 'hidden',
          ]"
        >
                    <div class="flex h-12 items-center justify-between border-b border-slate-200 bg-white px-3 sm:px-4">
            <div class="flex min-w-0 items-center gap-1.5 sm:gap-2">
              <button
                @click="mobilePane = 'inbox'"
                class="lg:hidden flex h-8 items-center gap-1 rounded-lg border border-slate-200 bg-white px-2.5 text-xs font-semibold text-slate-700 hover:bg-slate-50 transition shrink-0 shadow-2xs"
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
                class="lg:hidden flex h-8 items-center gap-1 rounded-lg bg-slate-900 px-2.5 text-xs font-semibold text-white hover:bg-slate-800 transition shrink-0 shadow-2xs"
                title="ดูสรุปใบสั่งซื้อ"
              >
                <span>ใบสั่งซื้อ</span>
                <ChevronRight class="h-3.5 w-3.5" />
              </button>
            </div>
          </div>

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

                    <form @submit.prevent="handleSendFollowUp" class="border-t border-slate-200 bg-white p-3">
            <div class="flex items-center gap-2">
              <input
                v-model="followUpText"
                type="text"
                placeholder="พิมพ์ข้อความตอบกลับลูกค้า หรือบันทึกช่วยจำ..."
                class="h-9 flex-1 rounded-lg border border-slate-300 bg-white px-3 text-sm text-slate-900 placeholder-slate-400 focus:border-slate-900 focus:ring-1 focus:ring-slate-900 focus:outline-none"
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

                <section
          :class="[
            'flex-col bg-white lg:col-span-5 lg:flex',
            mobilePane === 'order' ? 'flex' : 'hidden',
          ]"
        >
                    <div class="flex h-12 items-center justify-between border-b border-slate-100 px-3 sm:px-5">
            <div class="flex items-center gap-1.5 sm:gap-2">
              <button
                @click="mobilePane = 'chat'"
                class="lg:hidden flex h-8 items-center gap-1 rounded-lg border border-slate-200 bg-white px-2.5 text-xs font-semibold text-slate-700 hover:bg-slate-50 transition shrink-0 shadow-2xs"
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
                    <Pencil class="h-3.5 w-3.5" />
                    {{ isEditingCustomer ? 'เสร็จสิ้น' : 'แก้ไข' }}
                  </button>
                </div>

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
                      class="rounded-lg border border-amber-300 bg-white px-2.5 py-1 text-xs font-semibold text-amber-900 hover:bg-amber-100 transition shadow-2xs"
                    >
                      เทียบสินค้าเดิม
                    </button>
                    <button
                      v-if="canManageInventory"
                      @click="openCreateProductModal(draftOrder.unmatched_items[0])"
                      class="rounded-lg bg-slate-900 px-2.5 py-1 text-xs font-semibold text-white hover:bg-slate-800 transition shadow-2xs"
                    >
                      + เพิ่มสินค้าใหม่
                    </button>
                    <button
                      @click="dismissUnmatchedItem(0)"
                      class="rounded-lg border border-slate-200 bg-white px-2.5 py-1 text-xs font-semibold text-slate-600 hover:bg-rose-50 hover:text-rose-600 transition shadow-2xs"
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
                              <ArrowRightLeft class="h-3.5 w-3.5" />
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

                      <div class="flex shrink-0 items-center gap-2">
                        <div v-if="activeInboxMessage?.status === 'PENDING'" class="flex items-center rounded-lg border border-slate-200 bg-white">
                          <button
                            @click="stepItemQty(item, -1)"
                            class="px-2 py-1 text-slate-500 hover:bg-slate-50 hover:text-slate-900 transition"
                          >
                            <Minus class="h-3.5 w-3.5" />
                          </button>
                          <span class="min-w-[26px] text-center text-xs font-semibold tabular-nums text-slate-900">
                            {{ item.requested_qty }}
                          </span>
                          <button
                            @click="stepItemQty(item, 1)"
                            class="px-2 py-1 text-slate-500 hover:bg-slate-50 hover:text-slate-900 transition"
                          >
                            <Plus class="h-3.5 w-3.5" />
                          </button>
                        </div>

                                                <div v-else class="rounded bg-slate-100 px-2.5 py-1 text-xs font-semibold tabular-nums text-slate-700">
                          x {{ item.requested_qty }} {{ item.matched_product.unit }}
                        </div>

                        <div class="w-20 text-right text-sm font-semibold tabular-nums text-slate-900">
                          ฿{{ formatCurrency(item.line_total) }}
                        </div>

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

                        <div class="mt-6 border-t border-slate-100 pt-4">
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
                  :disabled="!canConfirmPayment"
                  :title="!canConfirmPayment ? 'ไม่มีสิทธิ์ยืนยันการรับเงิน' : 'ยืนยันรับเงินแล้ว'"
                  :class="[
                    'rounded-lg px-2.5 py-1 text-xs font-semibold transition',
                    canConfirmPayment
                      ? 'bg-emerald-600 text-white hover:bg-emerald-700'
                      : 'cursor-not-allowed bg-slate-200 text-slate-400 opacity-60'
                  ]"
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

                            <div class="mt-4 space-y-2">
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

                                <template v-else>
                  <!-- Phase 2: Guardrail Safety Alert Banner -->
                  <div
                    v-if="draftOrder.guardrail?.blocked"
                    class="rounded-lg border border-rose-200 bg-rose-50 px-3 py-2.5 text-xs text-rose-800"
                  >
                    <div class="flex items-center gap-1.5 font-semibold text-rose-700">
                      <ShieldAlert class="h-4 w-4 shrink-0" />
                      <span>Guardrail Blocked ({{ draftOrder.guardrail.flags?.join(', ') }})</span>
                    </div>
                    <ul class="mt-1 list-disc space-y-0.5 pl-4">
                      <li v-for="(w, idx) in draftOrder.guardrail.warnings" :key="idx">{{ w }}</li>
                    </ul>
                  </div>

                  <div
                    v-else-if="draftOrder.guardrail?.warnings && draftOrder.guardrail.warnings.length > 0"
                    class="rounded-lg border border-amber-200 bg-amber-50 px-3 py-2 text-xs text-amber-800"
                  >
                    <div class="flex items-center gap-1.5 font-semibold text-amber-700">
                      <ShieldAlert class="h-4 w-4 shrink-0" />
                      <span>AI Guardrail Warning</span>
                    </div>
                    <ul class="mt-1 list-disc space-y-0.5 pl-4">
                      <li v-for="(w, idx) in draftOrder.guardrail.warnings" :key="idx">{{ w }}</li>
                    </ul>
                  </div>

                  <!-- Phase 2: Human-in-the-Loop (HITL) Confirmation Gate -->
                  <label
                    v-if="draftOrder.items.length > 0 && canCreateOrders && !draftOrder.guardrail?.blocked"
                    class="flex cursor-pointer items-start gap-2 rounded-lg border border-slate-200 bg-slate-50 px-3 py-2 text-xs text-slate-700 transition hover:bg-slate-100"
                  >
                    <input
                      v-model="hitlApproved"
                      type="checkbox"
                      class="mt-0.5 h-4 w-4 rounded border-slate-300 text-emerald-600 focus:ring-emerald-500"
                    />
                    <span class="flex items-center gap-1 leading-snug">
                      <ShieldCheck class="h-3.5 w-3.5 shrink-0 text-emerald-600" />
                      <span>ยืนยันว่าตรวจสอบรายการสินค้า จำนวน และราคาจากคลังแล้ว (Human-in-the-Loop)</span>
                    </span>
                  </label>

                  <button
                    @click="handleConfirmOrder"
                    :disabled="isConfirming || draftOrder.has_stock_warnings || draftOrder.items.length === 0 || !canCreateOrders || draftOrder.guardrail?.blocked || !hitlApproved"
                    class="flex h-10 w-full items-center justify-center gap-2 rounded-lg bg-emerald-600 px-4 text-sm font-semibold text-white transition hover:bg-emerald-700 disabled:cursor-not-allowed disabled:bg-slate-200 disabled:text-slate-400"
                  >
                    <CheckCircle2 class="h-4 w-4" />
                    {{
                      !canCreateOrders
                        ? 'ไม่มีสิทธิ์ออกบิล (โหมดดูข้อมูลอย่างเดียว)'
                        : draftOrder.guardrail?.blocked
                          ? 'ถูกบล็อกโดย Guardrail'
                          : draftOrder.has_stock_warnings
                            ? 'กรุณาปรับสต็อกก่อนยืนยัน'
                            : !hitlApproved && draftOrder.items.length > 0
                              ? 'กรุณาติ๊กยืนยันตรวจสอบ (HITL) ก่อนออกบิล'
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

</template>
