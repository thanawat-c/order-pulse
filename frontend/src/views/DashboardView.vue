<script setup lang="ts">
import {
  AlertTriangle,
  Plus,
  MessageSquareText,
  Receipt,
  Download,
  PackagePlus,
  ArrowRight,
  CircleDollarSign,
  Wallet,
  Boxes,
  Flame,
  TrendingUp,
} from 'lucide-vue-next'
import { useOrderPulse } from '../composables/useOrderPulse'

const {
  activeTab,
  mobilePane,
  inventorySubTab,
  canManageInventory,
  canExportData,
  stats,
  products,
  orders,
  errorBanner,
  selectedInvoiceOrder,
  openCreateProductModal,
  openRestockModal,
  topSellingProducts,
  paymentBreakdown,
  urgentActionItems,
  handleQuickRestock,
  formatCurrency,
  formatDate,
  exportOrdersToCsv,
} = useOrderPulse()
</script>

<template>
            <div class="space-y-4">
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

                <div class="grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-4">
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

                <div class="grid grid-cols-1 gap-4 lg:grid-cols-2">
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

                <div class="grid grid-cols-1 gap-4 lg:grid-cols-2">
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

                                <div class="mt-2 h-1.5 w-full rounded-full bg-slate-200/70 overflow-hidden">
                  <div
                    class="h-full rounded-full bg-gradient-to-r from-blue-500 to-indigo-600 transition-all duration-300"
                    :style="{ width: item.percent + '%' }"
                  ></div>
                </div>
              </div>
            </div>
          </div>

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
</template>
