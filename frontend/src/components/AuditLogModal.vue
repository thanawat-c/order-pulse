<script setup lang="ts">
import { ref, computed, watch, onMounted } from 'vue'
import {
  X,
  Search,
  Download,
  RotateCcw,
  ShieldAlert,
  User,
  Package,
  ShoppingCart,
  CreditCard,
  KeyRound,
  MessageSquare,
  FileText,
  Clock,
  Layers,
} from 'lucide-vue-next'
import type { AuditLog } from '../types/order'
import { api } from '../services/api'
import { exportAuditLogsToCsv } from '../utils/export'

const props = defineProps<{
  open: boolean
}>()

const emit = defineEmits<{
  (e: 'close'): void
}>()

const logs = ref<AuditLog[]>([])
const isLoading = ref(false)
const searchQuery = ref('')
const selectedType = ref<string>('ALL')
const totalCount = ref(0)

const filterCategories = [
  { key: 'ALL', label: 'ทั้งหมด' },
  { key: 'ORDER', label: 'คำสั่งซื้อ', icon: ShoppingCart },
  { key: 'INVENTORY', label: 'คลังสินค้า & สต็อก', icon: Package },
  { key: 'PRODUCT', label: 'สินค้า', icon: Layers },
  { key: 'USER', label: 'ผู้ใช้งาน', icon: User },
  { key: 'AUTH', label: 'การเข้าสู่ระบบ', icon: KeyRound },
  { key: 'CHAT', label: 'งานแชท', icon: MessageSquare },
]

async function loadAuditLogs() {
  isLoading.value = true
  try {
    const res = await api.getAuditLogs({
      entity_type: selectedType.value === 'ALL' ? undefined : selectedType.value,
      search: searchQuery.value.trim() || undefined,
      limit: 100,
    })
    logs.value = res.logs || []
    totalCount.value = res.total || 0
  } catch (err) {
    console.error('Failed to load audit logs:', err)
  } finally {
    isLoading.value = false
  }
}

watch(
  () => props.open,
  (isOpen) => {
    if (isOpen) {
      loadAuditLogs()
    }
  }
)

watch([selectedType], () => {
  if (props.open) {
    loadAuditLogs()
  }
})

let searchDebounce: any = null
function handleSearchInput() {
  clearTimeout(searchDebounce)
  searchDebounce = setTimeout(() => {
    loadAuditLogs()
  }, 300)
}

function handleExportCsv() {
  if (logs.value.length === 0) return
  exportAuditLogsToCsv(logs.value)
}

function formatDate(isoStr: string): string {
  if (!isoStr) return '-'
  const d = new Date(isoStr)
  return new Intl.DateTimeFormat('th-TH', {
    day: '2-digit',
    month: '2-digit',
    year: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
    second: '2-digit',
  }).format(d)
}

function getActionBadge(action: string) {
  switch (action) {
    case 'CONFIRM_ORDER':
      return { label: 'ออกบิลคำสั่งซื้อ', class: 'bg-emerald-50 text-emerald-800 border-emerald-200/70' }
    case 'CANCEL_ORDER':
      return { label: 'ยกเลิกคำสั่งซื้อ', class: 'bg-rose-50 text-rose-700 border-rose-200/70' }
    case 'CONFIRM_PAYMENT':
      return { label: 'ยืนยันรับเงิน', class: 'bg-emerald-50 text-emerald-800 border-emerald-200/70' }
    case 'RESTOCK_INVENTORY':
      return { label: 'รับสต็อกเข้าคลัง', class: 'bg-slate-100 text-slate-800 border-slate-200' }
    case 'CREATE_PRODUCT':
      return { label: 'เพิ่มสินค้าใหม่', class: 'bg-slate-100 text-slate-800 border-slate-200' }
    case 'UPDATE_PRODUCT':
      return { label: 'แก้ไขสินค้า', class: 'bg-slate-100 text-slate-700 border-slate-200' }
    case 'CREATE_USER':
      return { label: 'สร้างบัญชีผู้ใช้', class: 'bg-slate-100 text-slate-800 border-slate-200' }
    case 'DELETE_USER':
      return { label: 'ลบบัญชีผู้ใช้', class: 'bg-rose-50 text-rose-700 border-rose-200/70' }
    case 'UPDATE_USER_ROLE':
      return { label: 'เปลี่ยนบทบาท', class: 'bg-slate-100 text-slate-800 border-slate-200' }
    case 'UPDATE_PERMISSION':
      return { label: 'ปรับสิทธิ์ระบบ', class: 'bg-slate-100 text-slate-800 border-slate-200' }
    case 'LOGIN':
      return { label: 'เข้าสู่ระบบ', class: 'bg-slate-50 text-slate-600 border-slate-200' }
    case 'CLOSE_CHAT':
      return { label: 'ปิดงานแชท', class: 'bg-slate-50 text-slate-600 border-slate-200' }
    case 'REOPEN_CHAT':
      return { label: 'เปิดแชทใหม่', class: 'bg-slate-100 text-slate-700 border-slate-200' }
    default:
      return { label: action, class: 'bg-slate-50 text-slate-700 border-slate-200' }
  }
}

function getRoleBadge(role: string) {
  switch (role) {
    case 'SUPERADMIN':
      return 'bg-slate-900 text-white border-slate-900 font-semibold'
    case 'ADMIN':
    case 'MANAGER':
      return 'bg-slate-100 text-slate-800 border-slate-300 font-medium'
    default:
      return 'bg-slate-50 text-slate-600 border-slate-200'
  }
}

const uniqueUsersCount = computed(() => {
  const s = new Set(logs.value.map((l) => l.user_email))
  return s.size
})

const todayLogsCount = computed(() => {
  const today = new Date().toDateString()
  return logs.value.filter((l) => new Date(l.created_at).toDateString() === today).length
})
</script>

<template>
  <div
    v-if="open"
    class="fixed inset-0 z-50 flex items-center justify-center p-3 sm:p-4 bg-slate-900/60 backdrop-blur-xs"
    @click.self="emit('close')"
  >
    <div
      class="flex max-h-[92vh] w-full max-w-5xl flex-col rounded-2xl bg-white shadow-2xl border border-slate-200 overflow-hidden"
    >
      <!-- Modal Header -->
      <div class="flex items-center justify-between border-b border-slate-100 px-4 py-3 sm:px-6 sm:py-4 bg-white">
        <div class="flex items-center gap-2.5 sm:gap-3 min-w-0">
          <div class="flex h-9 w-9 sm:h-10 sm:w-10 shrink-0 items-center justify-center rounded-xl bg-slate-900 text-white shadow-xs">
            <FileText class="h-4 w-4 sm:h-5 sm:w-5" />
          </div>
          <div class="min-w-0">
            <h2 class="text-sm sm:text-base font-bold text-slate-900 truncate">บันทึกประวัติการใช้งานระบบ (Audit Trail)</h2>
            <p class="text-[11px] sm:text-xs text-slate-500 truncate">
              ตรวจสอบกิจกรรมของผู้ใช้ทุกคนในระบบ ย้อนดูการออกบิล ยกเลิกออเดอร์ รับสต็อก หรือปรับแต่งสิทธิ์
            </p>
          </div>
        </div>

        <button
          type="button"
          @click="emit('close')"
          class="shrink-0 rounded-lg p-1.5 text-slate-400 hover:bg-slate-100 hover:text-slate-700 transition"
        >
          <X class="h-5 w-5" />
        </button>
      </div>

      <!-- Quick Metrics Ribbon (Responsive Stack on Mobile, 3 Cols on Desktop) -->
      <div class="grid grid-cols-1 divide-y sm:divide-y-0 sm:grid-cols-3 sm:divide-x divide-slate-100 border-b border-slate-100 bg-slate-50/70 px-4 py-2 sm:px-6 sm:py-3 text-xs">
        <div class="py-1 sm:py-0 flex items-center justify-between sm:justify-start">
          <span class="text-slate-500">กิจกรรมทั้งหมด:</span>
          <span class="ml-1.5 font-bold tabular-nums text-slate-900">{{ totalCount }} รายการ</span>
        </div>
        <div class="py-1 sm:py-0 flex items-center justify-between sm:justify-center">
          <span class="text-slate-500">ผู้ใช้ที่มีกิจกรรม:</span>
          <span class="ml-1.5 font-bold tabular-nums text-slate-900">{{ uniqueUsersCount }} บัญชี</span>
        </div>
        <div class="py-1 sm:py-0 flex items-center justify-between sm:justify-end">
          <span class="text-slate-500">กิจกรรมวันนี้:</span>
          <span class="ml-1.5 font-bold tabular-nums text-emerald-700">{{ todayLogsCount }} ครั้ง</span>
        </div>
      </div>

      <!-- Search & Filters Toolbar -->
      <div class="border-b border-slate-100 p-4 space-y-3 bg-white">
        <div class="flex flex-col sm:flex-row items-stretch sm:items-center justify-between gap-3">
          <!-- Search Box -->
          <div class="relative flex-1">
            <Search class="absolute left-3 top-2.5 h-4 w-4 text-slate-400" />
            <input
              v-model="searchQuery"
              @input="handleSearchInput"
              type="text"
              placeholder="ค้นหาชื่อผู้ใช้, อีเมล, เลขที่บิล, รหัสสินค้า, หรือรายละเอียดกิจกรรม..."
              class="w-full rounded-lg border border-slate-300 bg-white py-2 pl-9 pr-3 text-xs text-slate-900 placeholder-slate-400 focus:border-slate-900 focus:outline-none"
            />
          </div>

          <!-- Action Buttons -->
          <div class="flex items-center gap-2">
            <button
              type="button"
              @click="loadAuditLogs"
              :disabled="isLoading"
              class="flex-1 sm:flex-none inline-flex h-9 items-center justify-center gap-1.5 rounded-lg border border-slate-200 bg-white px-3 text-xs font-semibold text-slate-700 hover:bg-slate-50 transition disabled:opacity-50"
              title="รีเฟรชข้อมูล"
            >
              <RotateCcw :class="['h-3.5 w-3.5', isLoading ? 'animate-spin' : '']" />
              รีเฟรช
            </button>

            <button
              type="button"
              @click="handleExportCsv"
              :disabled="logs.length === 0"
              class="flex-1 sm:flex-none inline-flex h-9 items-center justify-center gap-1.5 rounded-lg border border-slate-200 bg-white px-3 text-xs font-semibold text-slate-700 hover:bg-slate-50 transition disabled:opacity-50"
            >
              <Download class="h-3.5 w-3.5" />
              ส่งออก CSV
            </button>
          </div>
        </div>

        <!-- Filter Pills (Horizontal scrollable on mobile) -->
        <div class="flex items-center gap-1.5 pt-1 overflow-x-auto pb-1">
          <button
            v-for="cat in filterCategories"
            :key="cat.key"
            type="button"
            @click="selectedType = cat.key"
            :class="[
              'inline-flex shrink-0 items-center gap-1 rounded-lg px-2.5 py-1 text-xs font-medium transition',
              selectedType === cat.key
                ? 'bg-slate-900 text-white'
                : 'bg-slate-100 text-slate-600 hover:bg-slate-200/80',
            ]"
          >
            <component :is="cat.icon" v-if="cat.icon" class="h-3 w-3" />
            {{ cat.label }}
          </button>
        </div>
      </div>

      <!-- Main Logs List / Table -->
      <div class="flex-1 overflow-y-auto p-4 sm:p-6 bg-slate-50/50">
        <!-- Loading State -->
        <div v-if="isLoading && logs.length === 0" class="flex flex-col items-center justify-center py-16 text-slate-400">
          <div class="h-8 w-8 animate-spin rounded-full border-2 border-slate-300 border-t-slate-900"></div>
          <span class="mt-3 text-xs">กำลังโหลดบันทึกกิจกรรม...</span>
        </div>

        <!-- Empty State -->
        <div
          v-else-if="logs.length === 0"
          class="flex flex-col items-center justify-center rounded-xl border border-dashed border-slate-200 bg-white py-16 text-center text-slate-400"
        >
          <Clock class="h-10 w-10 text-slate-300 mb-2" />
          <p class="text-sm font-medium text-slate-600">ยังไม่พบบันทึกกิจกรรมตามเงื่อนไขที่เลือก</p>
          <p class="mt-1 text-xs text-slate-400">เมื่อมีพนักงานออกบิล รับสต็อก หรือปรับสิทธิ์ ข้อมูลจะถูกบันทึกที่นี่อัตโนมัติ</p>
        </div>

        <!-- Desktop Table View (>= 768px) -->
        <div v-else class="hidden md:block overflow-x-auto rounded-xl border border-slate-200 bg-white shadow-2xs">
          <table class="w-full text-left text-xs">
            <thead class="border-b border-slate-100 bg-slate-50/80 font-semibold text-slate-600">
              <tr>
                <th class="px-4 py-3">วัน-เวลา</th>
                <th class="px-4 py-3">ผู้ดำเนินการ</th>
                <th class="px-4 py-3">กิจกรรม</th>
                <th class="px-4 py-3">รายละเอียด & อ้างอิง</th>
                <th class="px-4 py-3 text-right">IP Address</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-slate-100">
              <tr v-for="log in logs" :key="log.id" class="hover:bg-slate-50/70 transition">
                <!-- Timestamp -->
                <td class="whitespace-nowrap px-4 py-3 text-slate-500 tabular-nums font-mono text-[11px]">
                  {{ formatDate(log.created_at) }}
                </td>

                <!-- User -->
                <td class="px-4 py-3">
                  <div class="flex items-center gap-2">
                    <div class="flex h-7 w-7 shrink-0 items-center justify-center rounded-full bg-slate-800 text-[11px] font-bold text-white">
                      {{ (log.user_name || 'U').slice(0, 1).toUpperCase() }}
                    </div>
                    <div class="min-w-0">
                      <div class="font-semibold text-slate-900 truncate">{{ log.user_name }}</div>
                      <div class="text-[10px] text-slate-400 truncate">{{ log.user_email }}</div>
                    </div>
                    <span :class="['ml-1 shrink-0 rounded border px-1.5 py-0.2 text-[10px]', getRoleBadge(log.user_role)]">
                      {{ log.user_role }}
                    </span>
                  </div>
                </td>

                <!-- Action Badge -->
                <td class="whitespace-nowrap px-4 py-3">
                  <span
                    :class="[
                      'inline-flex items-center rounded-md border px-2 py-0.5 text-[11px] font-medium',
                      getActionBadge(log.action).class,
                    ]"
                  >
                    {{ log.action_name || getActionBadge(log.action).label }}
                  </span>
                </td>

                <!-- Details & Entity Reference -->
                <td class="px-4 py-3 text-slate-700 leading-relaxed">
                  <div class="flex items-baseline gap-2 flex-wrap">
                    <span v-if="log.entity_id" class="rounded bg-slate-100 px-1.5 py-0.5 font-mono text-[10px] text-slate-800 font-semibold">
                      {{ log.entity_id }}
                    </span>
                    <span class="text-xs text-slate-700">{{ log.details }}</span>
                  </div>
                </td>

                <!-- IP Address -->
                <td class="whitespace-nowrap px-4 py-3 text-right font-mono text-[11px] text-slate-400">
                  {{ log.ip_address || '-' }}
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <!-- Mobile Card View (< 768px) -->
        <div class="space-y-3 md:hidden">
          <div
            v-for="log in logs"
            :key="'m-log-' + log.id"
            class="rounded-xl border border-slate-200 bg-white p-3.5 space-y-2.5 shadow-2xs text-xs"
          >
            <!-- Card Header: User & Timestamp -->
            <div class="flex items-start justify-between gap-2">
              <div class="flex items-center gap-2 min-w-0">
                <div class="flex h-7 w-7 shrink-0 items-center justify-center rounded-full bg-slate-800 text-[11px] font-bold text-white">
                  {{ (log.user_name || 'U').slice(0, 1).toUpperCase() }}
                </div>
                <div class="min-w-0">
                  <div class="font-semibold text-slate-900 truncate">{{ log.user_name }}</div>
                  <div class="text-[10px] text-slate-400">{{ log.user_email }}</div>
                </div>
              </div>
              <span :class="['shrink-0 rounded border px-1.5 py-0.2 text-[10px]', getRoleBadge(log.user_role)]">
                {{ log.user_role }}
              </span>
            </div>

            <!-- Action & Reference -->
            <div class="flex items-center gap-2 flex-wrap">
              <span
                :class="[
                  'inline-flex items-center rounded-md border px-2 py-0.5 text-[11px] font-medium',
                  getActionBadge(log.action).class,
                ]"
              >
                {{ log.action_name || getActionBadge(log.action).label }}
              </span>
              <span v-if="log.entity_id" class="rounded bg-slate-100 px-1.5 py-0.5 font-mono text-[10px] text-slate-800 font-semibold">
                {{ log.entity_id }}
              </span>
            </div>

            <!-- Details -->
            <div class="border-t border-slate-100 pt-2 text-slate-700 leading-relaxed text-xs">
              {{ log.details }}
            </div>

            <!-- Footer: Timestamp & IP -->
            <div class="flex items-center justify-between border-t border-slate-100 pt-2 text-[10px] text-slate-400 font-mono">
              <span>{{ formatDate(log.created_at) }}</span>
              <span>IP: {{ log.ip_address || '-' }}</span>
            </div>
          </div>
        </div>
      </div>

      <!-- Modal Footer -->
      <div class="flex items-center justify-between border-t border-slate-100 bg-white px-4 py-3 sm:px-6">
        <span class="text-xs text-slate-500">
          แสดง {{ logs.length }} จาก {{ totalCount }} รายการ
        </span>
        <button
          type="button"
          @click="emit('close')"
          class="rounded-lg bg-slate-900 px-4 py-2 text-xs font-semibold text-white hover:bg-slate-800 transition"
        >
          ปิดหน้าต่าง
        </button>
      </div>
    </div>
  </div>
</template>

