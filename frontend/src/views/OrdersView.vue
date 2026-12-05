<script setup lang="ts">
import {
  Search,
  Download,
} from 'lucide-vue-next'
import { useOrderPulse } from '../composables/useOrderPulse'

const {
  canCancelOrders,
  canConfirmPayment,
  orderSearchQuery,
  orderStatusFilter,
  selectedInvoiceOrder,
  filteredOrders,
  formatCurrency,
  formatDate,
  handleCancelOrder,
  handleConfirmPayment,
  exportOrdersToCsv,
} = useOrderPulse()
</script>

<template>
            <div class="rounded-xl border border-slate-200 bg-white p-4 sm:p-5">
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
                    <div class="space-y-3 md:hidden">
            <div
              v-for="ord in filteredOrders"
              :key="'m-ord-' + ord.id"
              class="rounded-xl border border-slate-200 bg-white p-4 space-y-3 shadow-2xs"
            >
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

</template>
