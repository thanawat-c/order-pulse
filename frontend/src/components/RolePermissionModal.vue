<script setup lang="ts">
import { ref, watch, onMounted } from 'vue'
import { X, ShieldCheck, Users, Check, AlertCircle, Save } from 'lucide-vue-next'
import { api } from '../services/api'
import type { RolePermission, AuthUser } from '../types/order'

const props = defineProps<{
  open: boolean
}>()

const emit = defineEmits<{
  (e: 'close'): void
  (e: 'permissions-updated'): void
}>()

const activeTab = ref<'permissions' | 'users'>('permissions')
const loading = ref(false)
const savingRole = ref<string | null>(null)
const successMsg = ref('')
const errorMsg = ref('')

const permissions = ref<RolePermission[]>([])
const users = ref<AuthUser[]>([])

async function loadData() {
  loading.value = true
  successMsg.value = ''
  errorMsg.value = ''
  try {
    const [perms, userList] = await Promise.all([
      api.getRolePermissions(),
      api.getUsers(),
    ])
    permissions.value = perms
    users.value = userList
  } catch (err: any) {
    errorMsg.value = err.message || 'ไม่สามารถโหลดข้อมูลสิทธิ์ได้'
  } finally {
    loading.value = false
  }
}

watch(
  () => props.open,
  (val) => {
    if (val) {
      loadData()
    }
  }
)

async function handleSavePermission(perm: RolePermission) {
  savingRole.value = perm.role
  successMsg.value = ''
  errorMsg.value = ''
  try {
    await api.updateRolePermission(perm.role, {
      can_cancel_orders: perm.can_cancel_orders,
      can_manage_inventory: perm.can_manage_inventory,
      can_confirm_payment: perm.can_confirm_payment,
      can_export_data: perm.can_export_data,
    })
    successMsg.value = `บันทึกสิทธิ์สำหรับบทบาท ${perm.role_name} เรียบร้อยแล้ว`
    emit('permissions-updated')
  } catch (err: any) {
    errorMsg.value = err.message || 'เกิดข้อผิดพลาดในการบันทึกสิทธิ์'
  } finally {
    savingRole.value = null
  }
}

async function handleChangeUserRole(user: AuthUser, newRole: string) {
  if (user.role === newRole) return
  successMsg.value = ''
  errorMsg.value = ''
  try {
    await api.updateUserRole(user.id, newRole)
    user.role = newRole
    successMsg.value = `อัปเดตบทบาทของ ${user.full_name || user.email} เป็น ${newRole} แล้ว`
    emit('permissions-updated')
  } catch (err: any) {
    errorMsg.value = err.message || 'ไม่สามารถเปลี่ยนบทบาทผู้ใช้ได้'
  }
}
</script>

<template>
  <div
    v-if="open"
    class="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/50 p-4 backdrop-blur-xs"
    @click.self="emit('close')"
  >
    <div class="flex max-h-[90vh] w-full max-w-2xl flex-col overflow-hidden rounded-2xl border border-slate-200 bg-white shadow-2xl">
      <!-- Header -->
      <div class="flex items-center justify-between border-b border-slate-100 bg-slate-50/50 px-6 py-4">
        <div class="flex items-center gap-3">
          <div class="flex h-10 w-10 items-center justify-center rounded-xl bg-purple-600 text-white shadow-xs">
            <ShieldCheck class="h-5 w-5" />
          </div>
          <div>
            <h3 class="text-base font-bold text-slate-900">กำหนดสิทธิ์และบทบาทผู้ใช้งาน (RBAC)</h3>
            <p class="text-xs text-slate-500">Superadmin สามารถเปิด-ปิดสิทธิ์การทำงานของแต่ละบทบาทได้แบบ Real-time</p>
          </div>
        </div>
        <button
          @click="emit('close')"
          class="flex h-8 w-8 items-center justify-center rounded-lg text-slate-400 hover:bg-slate-100 hover:text-slate-700"
        >
          <X class="h-4 w-4" />
        </button>
      </div>

      <!-- Navigation Tabs -->
      <div class="flex border-b border-slate-200 bg-white px-6">
        <button
          type="button"
          @click="activeTab = 'permissions'"
          :class="[
            'flex items-center gap-2 border-b-2 py-3 text-xs font-semibold transition',
            activeTab === 'permissions'
              ? 'border-purple-600 text-purple-600'
              : 'border-transparent text-slate-500 hover:text-slate-900',
          ]"
        >
          <ShieldCheck class="h-4 w-4" />
          ตารางสิทธิ์บทบาท (Role Permissions)
        </button>
        <button
          type="button"
          @click="activeTab = 'users'"
          :class="[
            'ml-6 flex items-center gap-2 border-b-2 py-3 text-xs font-semibold transition',
            activeTab === 'users'
              ? 'border-purple-600 text-purple-600'
              : 'border-transparent text-slate-500 hover:text-slate-900',
          ]"
        >
          <Users class="h-4 w-4" />
          จัดการบทบาทพนักงาน ({{ users.length }} คน)
        </button>
      </div>

      <!-- Notification Alerts -->
      <div v-if="successMsg" class="mx-6 mt-4 flex items-center gap-2 rounded-lg bg-emerald-50 px-3 py-2 text-xs font-medium text-emerald-700">
        <Check class="h-4 w-4 shrink-0" />
        {{ successMsg }}
      </div>
      <div v-if="errorMsg" class="mx-6 mt-4 flex items-center gap-2 rounded-lg bg-rose-50 px-3 py-2 text-xs font-medium text-rose-700">
        <AlertCircle class="h-4 w-4 shrink-0" />
        {{ errorMsg }}
      </div>

      <!-- Body Content -->
      <div class="flex-1 overflow-y-auto p-6">
        <div v-if="loading" class="flex h-48 items-center justify-center">
          <span class="h-6 w-6 animate-spin rounded-full border-2 border-purple-600 border-t-transparent"></span>
        </div>

        <!-- TAB 1: Role Permissions Matrix -->
        <div v-else-if="activeTab === 'permissions'" class="space-y-4">
          <div
            v-for="perm in permissions"
            :key="perm.role"
            class="rounded-xl border border-slate-200 bg-white p-5 transition hover:border-slate-300"
          >
            <div class="flex flex-wrap items-center justify-between gap-2 border-b border-slate-100 pb-3">
              <div>
                <div class="flex items-center gap-2">
                  <span
                    :class="[
                      'rounded-md px-2 py-0.5 text-xs font-bold uppercase tracking-wider',
                      perm.role === 'SUPERADMIN' ? 'bg-purple-100 text-purple-800' :
                      perm.role === 'ADMIN' ? 'bg-blue-100 text-blue-800' :
                      perm.role === 'STAFF' ? 'bg-emerald-100 text-emerald-800' : 'bg-slate-100 text-slate-700'
                    ]"
                  >
                    {{ perm.role }}
                  </span>
                  <h4 class="text-sm font-bold text-slate-900">{{ perm.role_name }}</h4>
                </div>
                <p class="mt-1 text-xs text-slate-500">{{ perm.description }}</p>
              </div>

              <button
                v-if="perm.role !== 'SUPERADMIN'"
                type="button"
                :disabled="savingRole === perm.role"
                @click="handleSavePermission(perm)"
                class="flex items-center gap-1.5 rounded-lg bg-slate-900 px-3 py-1.5 text-xs font-semibold text-white transition hover:bg-slate-800 disabled:opacity-50"
              >
                <Save class="h-3.5 w-3.5" />
                {{ savingRole === perm.role ? 'กำลังบันทึก...' : 'บันทึกสิทธิ์' }}
              </button>
              <span v-else class="text-[11px] font-semibold text-purple-700 bg-purple-50 px-2 py-1 rounded">
                มีสิทธิ์สูงสุดทุกฟังก์ชัน
              </span>
            </div>

            <!-- Permission Toggles -->
            <div class="mt-4 grid grid-cols-1 sm:grid-cols-2 gap-3 text-xs">
              <!-- Cancel Orders -->
              <label
                :class="[
                  'flex items-center justify-between rounded-lg border p-3 cursor-pointer transition',
                  perm.can_cancel_orders ? 'border-rose-200 bg-rose-50/30' : 'border-slate-200 bg-slate-50/50',
                  perm.role === 'SUPERADMIN' ? 'cursor-not-allowed opacity-80' : ''
                ]"
              >
                <div>
                  <span class="font-semibold text-slate-900">ยกเลิกคำสั่งซื้อ & คืนสต็อก</span>
                  <p class="text-[11px] text-slate-500">อนุญาตให้กดยกเลิกบิลคำสั่งซื้อ</p>
                </div>
                <input
                  type="checkbox"
                  v-model="perm.can_cancel_orders"
                  :disabled="perm.role === 'SUPERADMIN'"
                  class="h-4 w-4 rounded border-slate-300 text-rose-600 focus:ring-rose-500"
                />
              </label>

              <!-- Manage Inventory -->
              <label
                :class="[
                  'flex items-center justify-between rounded-lg border p-3 cursor-pointer transition',
                  perm.can_manage_inventory ? 'border-blue-200 bg-blue-50/30' : 'border-slate-200 bg-slate-50/50',
                  perm.role === 'SUPERADMIN' ? 'cursor-not-allowed opacity-80' : ''
                ]"
              >
                <div>
                  <span class="font-semibold text-slate-900">จัดการคลัง & ปรับสต็อก</span>
                  <p class="text-[11px] text-slate-500">รับสินค้าเข้าคลัง / เพิ่มสินค้าใหม่</p>
                </div>
                <input
                  type="checkbox"
                  v-model="perm.can_manage_inventory"
                  :disabled="perm.role === 'SUPERADMIN'"
                  class="h-4 w-4 rounded border-slate-300 text-blue-600 focus:ring-blue-500"
                />
              </label>

              <!-- Confirm Payment -->
              <label
                :class="[
                  'flex items-center justify-between rounded-lg border p-3 cursor-pointer transition',
                  perm.can_confirm_payment ? 'border-emerald-200 bg-emerald-50/30' : 'border-slate-200 bg-slate-50/50',
                  perm.role === 'SUPERADMIN' ? 'cursor-not-allowed opacity-80' : ''
                ]"
              >
                <div>
                  <span class="font-semibold text-slate-900">ยืนยันรับชำระเงิน</span>
                  <p class="text-[11px] text-slate-500">กดอนุมัติสลิปโอนเงิน / รับเงิน</p>
                </div>
                <input
                  type="checkbox"
                  v-model="perm.can_confirm_payment"
                  :disabled="perm.role === 'SUPERADMIN'"
                  class="h-4 w-4 rounded border-slate-300 text-emerald-600 focus:ring-emerald-500"
                />
              </label>

              <!-- Export Data -->
              <label
                :class="[
                  'flex items-center justify-between rounded-lg border p-3 cursor-pointer transition',
                  perm.can_export_data ? 'border-amber-200 bg-amber-50/30' : 'border-slate-200 bg-slate-50/50',
                  perm.role === 'SUPERADMIN' ? 'cursor-not-allowed opacity-80' : ''
                ]"
              >
                <div>
                  <span class="font-semibold text-slate-900">ส่งออกข้อมูล Excel / CSV</span>
                  <p class="text-[11px] text-slate-500">ดาวน์โหลดรายงานคำสั่งซื้อและสต็อก</p>
                </div>
                <input
                  type="checkbox"
                  v-model="perm.can_export_data"
                  :disabled="perm.role === 'SUPERADMIN'"
                  class="h-4 w-4 rounded border-slate-300 text-amber-600 focus:ring-amber-500"
                />
              </label>
            </div>
          </div>
        </div>

        <!-- TAB 2: Users List & Role Assignment -->
        <div v-else class="space-y-3">
          <div
            v-for="u in users"
            :key="u.id"
            class="flex items-center justify-between rounded-xl border border-slate-200 bg-white p-4"
          >
            <div>
              <div class="text-sm font-bold text-slate-900">{{ u.full_name || 'ไม่ระบุชื่อ' }}</div>
              <div class="text-xs text-slate-500">{{ u.email }}</div>
            </div>

            <div class="flex items-center gap-2">
              <select
                :value="u.role"
                @change="handleChangeUserRole(u, ($event.target as HTMLSelectElement).value)"
                class="rounded-lg border border-slate-300 bg-white px-2.5 py-1.5 text-xs font-semibold text-slate-800 focus:border-purple-600 focus:outline-none"
              >
                <option value="SUPERADMIN">👑 SUPERADMIN</option>
                <option value="ADMIN">🛡️ ADMIN</option>
                <option value="STAFF">👤 STAFF</option>
                <option value="VIEWER">👁️ VIEWER</option>
              </select>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

