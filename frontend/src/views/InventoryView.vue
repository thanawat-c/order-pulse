<script setup lang="ts">
import {
  ArrowRightLeft,
  Plus,
  Search,
  Layers,
  Download,
  Pencil,
  PackagePlus,
  FileText,
} from 'lucide-vue-next'
import { useOrderPulse } from '../composables/useOrderPulse'

const {
  inventorySubTab,
  canManageInventory,
  canExportData,
  products,
  searchQuery,
  selectedCategory,
  movementSearchQuery,
  movementTypeFilter,
  getProductUnit,
  formatMovementReason,
  getMovementBadge,
  openOrderFromReference,
  exportMovementsCsv,
  filteredMovements,
  openCreateProductModal,
  openEditProductModal,
  openRestockModal,
  categories,
  filteredProducts,
  formatCurrency,
  formatDate,
  exportProductsToCsv,
} = useOrderPulse()
</script>

<template>
            <div class="space-y-4">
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
                        <div class="space-y-3 md:hidden">
              <div
                v-for="prod in filteredProducts"
                :key="'m-prod-' + prod.id"
                class="rounded-xl border border-slate-200 bg-white p-4 space-y-3 shadow-2xs"
              >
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

                                <div class="flex items-baseline justify-between gap-2">
                  <div class="font-medium text-sm text-slate-900 leading-snug">{{ prod.name }}</div>
                  <div class="shrink-0 text-right">
                    <span class="text-sm font-bold tabular-nums text-slate-900">฿{{ formatCurrency(prod.unit_price) }}</span>
                    <span class="text-xs text-slate-500"> / {{ prod.unit }}</span>
                  </div>
                </div>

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
                    <Pencil class="h-3.5 w-3.5 text-slate-400" />
                    แก้ไข
                  </button>
                </div>
              </div>
            </div>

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
                          <Pencil class="h-3.5 w-3.5 text-slate-400" />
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
                        <div class="space-y-3 md:hidden">
              <div
                v-for="mov in filteredMovements"
                :key="'m-mov-' + mov.id"
                class="rounded-xl border border-slate-200 bg-white p-4 space-y-2.5 shadow-2xs"
              >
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

                                <div class="font-semibold text-sm text-slate-900 leading-snug">{{ mov.product_name }}</div>

                                <div class="text-xs text-slate-600 flex flex-wrap items-center gap-x-2 gap-y-0.5">
                  <span>{{ formatMovementReason(mov.reason) }}</span>
                  <span v-if="mov.inspector" class="text-slate-400">• ตรวจรับโดย: {{ mov.inspector }}</span>
                  <span v-if="mov.batch_no" class="text-slate-400">• Lot: {{ mov.batch_no }}</span>
                </div>

                                <div class="border-t border-slate-100 pt-2 flex flex-wrap items-center justify-between gap-2 text-xs">
                  <div class="flex items-center gap-1.5 text-slate-500">
                    <span>{{ formatDate(mov.created_at) }}</span>
                    <button
                      v-if="mov.reference_id && mov.reference_id.startsWith('ORD-')"
                      @click="openOrderFromReference(mov.reference_id)"
                      class="inline-flex items-center gap-1 font-semibold text-blue-600 hover:underline"
                    >
                      <FileText class="h-3.5 w-3.5" />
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
                        <FileText class="h-3.5 w-3.5" />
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

</template>
