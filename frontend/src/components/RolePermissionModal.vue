<script setup lang="ts">
import { ref, watch } from 'vue'
import { X, ShieldCheck, Users, Check, AlertCircle, Save, Plus, Trash2, UserPlus, Lock, Mail, User, ClipboardList } from 'lucide-vue-next'
import { api } from '../services/api'
import type { RolePermission, AuthUser } from '../types/order'
import CustomSelect, { type SelectOption } from './ui/CustomSelect.vue'
import ConfirmDialog from './ui/ConfirmDialog.vue'

const roleOptions: SelectOption[] = [
  { value: 'SUPERADMIN', label: 'Superadmin', description: 'เจ้าของระบบ / สิทธิ์สูงสุดทุกฟังก์ชัน' },
  { value: 'ADMIN', label: 'Admin', description: 'ผู้จัดการฝ่ายขาย / จัดการคำสั่งซื้อและสต็อก' },
  { value: 'STAFF', label: 'Staff', description: 'พนักงานขาย / รับออเดอร์ (ล็อกปุ่มยกเลิกบิล)' },
  { value: 'VIEWER', label: 'Viewer', description: 'ผู้ชมข้อมูลทั่วไป' },
]

const props = defineProps<{
  open: boolean
  currentUser: AuthUser | null
}>()

const emit = defineEmits<{
  (e: 'close'): void
  (e: 'permissions-updated'): void
  (e: 'open-audit-log'): void
}>()

const activeTab = ref<'users' | 'permissions'>('users')
const loading = ref(false)
const savingRole = ref<string | null>(null)
const successMsg = ref('')
const errorMsg = ref('')

const permissions = ref<RolePermission[]>([])
const users = ref<AuthUser[]>([])

// Create User Modal State
const showCreateModal = ref(false)
const newFullName = ref('')
const newEmail = ref('')
const newPassword = ref('')
const newRole = ref('STAFF')
const isCreatingUser = ref(false)
const createUserError = ref('')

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
    errorMsg.value = err.message || 'ไม่สามารถโหลดข้อมูลได้'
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

function getInitials(name: string): string {
  if (!name) return 'U'
  const parts = name.trim().split(/\s+/)
  if (parts.length >= 2) {
    return (parts[0][0] + parts[1][0]).toUpperCase()
  }
  return name.slice(0, 2).toUpperCase()
}

function getRoleBadgeClass(role: string): string {
  switch (role) {
    case 'SUPERADMIN':
      return 'bg-slate-900 text-white border-slate-900 font-semibold'
    case 'ADMIN':
      return 'bg-slate-100 text-slate-800 border-slate-300 font-medium'
    case 'STAFF':
      return 'bg-slate-50 text-slate-700 border-slate-200'
    default:
      return 'bg-slate-50 text-slate-600 border-slate-200'
  }
}

function getRoleLabel(role: string): string {
  switch (role) {
    case 'SUPERADMIN':
      return 'Superadmin'
    case 'ADMIN':
      return 'Admin / ผู้จัดการ'
    case 'STAFF':
      return 'Staff / พนักงาน'
    case 'VIEWER':
      return 'Viewer / ผู้ชม'
    default:
      return role
  }
}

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
    successMsg.value = `บันทึกการตั้งค่าสิทธิ์สำหรับ ${perm.role_name} เรียบร้อยแล้ว`
    emit('permissions-updated')
  } catch (err: any) {
    errorMsg.value = err.message || 'เกิดข้อผิดพลาดในการบันทึกสิทธิ์'
  } finally {
    savingRole.value = null
  }
}

async function handleChangeUserRole(user: AuthUser, newRoleVal: string) {
  if (user.role === newRoleVal) return
  successMsg.value = ''
  errorMsg.value = ''
  try {
    await api.updateUserRole(user.id, newRoleVal)
    user.role = newRoleVal
    successMsg.value = `อัปเดตบทบาทของ ${user.full_name || user.email} เป็น ${getRoleLabel(newRoleVal)} เรียบร้อยแล้ว`
    emit('permissions-updated')
  } catch (err: any) {
    errorMsg.value = err.message || 'ไม่สามารถเปลี่ยนบทบาทผู้ใช้ได้'
  }
}

async function handleCreateUser() {
  createUserError.value = ''
  if (!newFullName.value.trim() || !newEmail.value.trim() || !newPassword.value.trim()) {
    createUserError.value = 'กรุณากรอกข้อมูลให้ครบถ้วนทุกช่อง'
    return
  }
  if (newPassword.value.length < 6) {
    createUserError.value = 'รหัสผ่านต้องมีความยาวอย่างน้อย 6 ตัวอักษร'
    return
  }

  isCreatingUser.value = true
  try {
    const newUser = await api.createUser({
      full_name: newFullName.value.trim(),
      email: newEmail.value.trim(),
      password: newPassword.value.trim(),
      role: newRole.value,
    })
    users.value.push(newUser)
    showCreateModal.value = false
    newFullName.value = ''
    newEmail.value = ''
    newPassword.value = ''
    newRole.value = 'STAFF'
    successMsg.value = `เพิ่มผู้ใช้งาน "${newUser.full_name}" เข้าสู่ระบบเรียบร้อยแล้ว`
    emit('permissions-updated')
  } catch (err: any) {
    createUserError.value = err.message || 'ไม่สามารถเพิ่มผู้ใช้งานได้'
  } finally {
    isCreatingUser.value = false
  }
}

const userToDelete = ref<AuthUser | null>(null)
const isDeletingUser = ref(false)

function promptDeleteUser(user: AuthUser) {
  userToDelete.value = user
}

async function confirmDeleteUser() {
  if (!userToDelete.value) return
  isDeletingUser.value = true
  successMsg.value = ''
  errorMsg.value = ''
  try {
    const user = userToDelete.value
    await api.deleteUser(user.id)
    users.value = users.value.filter((u) => u.id !== user.id)
    successMsg.value = `ลบบัญชี "${user.full_name || user.email}" เรียบร้อยแล้ว`
    emit('permissions-updated')
    userToDelete.value = null
  } catch (err: any) {
    errorMsg.value = err.message || 'ไม่สามารถลบผู้ใช้งานได้'
  } finally {
    isDeletingUser.value = false
  }
}
</script>

<template>
  <div
    v-if="open"
    class="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/40 p-3 sm:p-4 backdrop-blur-xs"
    @click.self="emit('close')"
  >
    <div class="flex max-h-[90vh] w-full max-w-2xl flex-col overflow-hidden rounded-2xl border border-slate-200 bg-white shadow-xl">
      <!-- Header -->
      <div class="flex items-center justify-between border-b border-slate-100 bg-slate-50/60 px-4 py-3 sm:px-6 sm:py-4">
        <div>
          <h3 class="text-base font-bold text-slate-900">การจัดการทีมและสิทธิ์การใช้งาน</h3>
          <p class="text-xs text-slate-500">จัดการรายชื่อผู้ใช้งานและกำหนดสิทธิ์การทำงานของแต่ละบทบาท</p>
        </div>
        <button
          @click="emit('close')"
          class="flex h-8 w-8 items-center justify-center rounded-lg text-slate-400 hover:bg-slate-100 hover:text-slate-700"
        >
          <X class="h-4 w-4" />
        </button>
      </div>

      <!-- Navigation Tabs -->
      <div class="flex flex-col gap-2 border-b border-slate-200 bg-white px-4 pt-2 sm:flex-row sm:items-center sm:justify-between sm:px-6 sm:pt-0">
        <div class="flex overflow-x-auto">
          <button
            type="button"
            @click="activeTab = 'users'"
            :class="[
              'flex shrink-0 items-center gap-2 border-b-2 py-3 text-xs font-semibold transition',
              activeTab === 'users'
                ? 'border-slate-900 text-slate-900'
                : 'border-transparent text-slate-500 hover:text-slate-900',
            ]"
          >
            <Users class="h-4 w-4" />
            รายชื่อผู้ใช้งาน ({{ users.length }})
          </button>
          <button
            type="button"
            @click="activeTab = 'permissions'"
            :class="[
              'ml-4 sm:ml-6 flex shrink-0 items-center gap-2 border-b-2 py-3 text-xs font-semibold transition',
              activeTab === 'permissions'
                ? 'border-slate-900 text-slate-900'
                : 'border-transparent text-slate-500 hover:text-slate-900',
            ]"
          >
            <ShieldCheck class="h-4 w-4" />
            กำหนดสิทธิ์ (Role Matrix)
          </button>
        </div>

        <div class="flex items-center gap-2 mb-2 sm:mb-0 w-full sm:w-auto">
          <button
            type="button"
            @click="emit('open-audit-log')"
            class="flex-1 sm:flex-none inline-flex items-center justify-center gap-1.5 rounded-lg border border-slate-200 bg-white px-3 py-1.5 text-xs font-semibold text-slate-700 transition hover:bg-slate-50"
            title="ตรวจสอบบันทึกกิจกรรมย้อนหลังของผู้ใช้งานทุกคน"
          >
            <ClipboardList class="h-3.5 w-3.5 text-slate-500" />
            <span>Audit Log</span>
          </button>

          <!-- Add User Action (Only on Users Tab) -->
          <button
            v-if="activeTab === 'users' && currentUser?.role === 'SUPERADMIN'"
            type="button"
            @click="showCreateModal = true"
            class="flex-1 sm:flex-none inline-flex items-center justify-center gap-1.5 rounded-lg bg-slate-900 px-3 py-1.5 text-xs font-semibold text-white transition hover:bg-slate-800"
          >
            <Plus class="h-3.5 w-3.5" />
            เพิ่มผู้ใช้งานใหม่
          </button>
        </div>
      </div>

      <!-- Notification Alerts -->
      <div v-if="successMsg" class="mx-4 sm:mx-6 mt-3 sm:mt-4 flex items-center gap-2 rounded-lg bg-emerald-50 px-3 py-2 text-xs font-medium text-emerald-700">
        <Check class="h-4 w-4 shrink-0" />
        {{ successMsg }}
      </div>
      <div v-if="errorMsg" class="mx-4 sm:mx-6 mt-3 sm:mt-4 flex items-center gap-2 rounded-lg bg-rose-50 px-3 py-2 text-xs font-medium text-rose-700">
        <AlertCircle class="h-4 w-4 shrink-0" />
        {{ errorMsg }}
      </div>

      <!-- Body Content -->
      <div class="flex-1 overflow-y-auto p-4 sm:p-6">
        <div v-if="loading" class="flex h-48 items-center justify-center">
          <span class="h-6 w-6 animate-spin rounded-full border-2 border-slate-900 border-t-transparent"></span>
        </div>

        <!-- TAB 1: Users List & Management -->
        <div v-else-if="activeTab === 'users'" class="space-y-2.5">
          <div
            v-for="u in users"
            :key="u.id"
            class="flex flex-col gap-2.5 sm:flex-row sm:items-center sm:justify-between rounded-xl border border-slate-200/80 bg-white p-3.5 transition hover:border-slate-300"
          >
            <div class="flex items-center gap-3 min-w-0">
              <div class="flex h-9 w-9 shrink-0 items-center justify-center rounded-full bg-slate-100 text-xs font-bold text-slate-700 border border-slate-200">
                {{ getInitials(u.full_name || u.email) }}
              </div>
              <div class="min-w-0 flex-1">
                <div class="flex items-center gap-2">
                  <span class="truncate text-sm font-semibold text-slate-900">{{ u.full_name || 'ไม่ระบุชื่อ' }}</span>
                  <span v-if="u.id === currentUser?.id" class="shrink-0 rounded bg-slate-100 px-1.5 py-0.2 text-[10px] font-semibold text-slate-600">
                    บัญชีของคุณ
                  </span>
                </div>
                <div class="truncate text-xs text-slate-500">{{ u.email }}</div>
              </div>
            </div>

            <div class="flex items-center justify-between sm:justify-end gap-2.5 pt-2 sm:pt-0 border-t sm:border-t-0 border-slate-100">
              <!-- Role Selector (SuperAdmin can change, others see badge) -->
              <div v-if="currentUser?.role === 'SUPERADMIN' && u.id !== currentUser?.id" class="flex-1 sm:w-40 sm:flex-initial">
                <CustomSelect
                  :model-value="u.role"
                  :options="roleOptions"
                  size="sm"
                  @update:model-value="handleChangeUserRole(u, String($event))"
                />
              </div>
              <span
                v-else
                :class="['rounded-md border px-2 py-0.5 text-xs font-medium', getRoleBadgeClass(u.role)]"
              >
                {{ getRoleLabel(u.role) }}
              </span>

              <!-- Delete User Button (Cannot delete self) -->
              <button
                v-if="currentUser?.role === 'SUPERADMIN' && u.id !== currentUser?.id"
                type="button"
                @click="promptDeleteUser(u)"
                title="ลบผู้ใช้งาน"
                class="flex h-7 w-7 shrink-0 items-center justify-center rounded-lg text-slate-400 transition hover:bg-rose-50 hover:text-rose-600"
              >
                <Trash2 class="h-3.5 w-3.5" />
              </button>
            </div>
          </div>
        </div>

        <!-- TAB 2: Role Permissions Matrix -->
        <div v-else class="space-y-4">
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
                      'rounded-md border px-2 py-0.5 text-xs font-semibold',
                      getRoleBadgeClass(perm.role)
                    ]"
                  >
                    {{ perm.role }}
                  </span>
                  <h4 class="text-sm font-bold text-slate-900">{{ perm.role_name }}</h4>
                </div>
                <p class="mt-1 text-xs text-slate-500">{{ perm.description }}</p>
              </div>

              <button
                v-if="perm.role !== 'SUPERADMIN' && currentUser?.role === 'SUPERADMIN'"
                type="button"
                :disabled="savingRole === perm.role"
                @click="handleSavePermission(perm)"
                class="flex items-center gap-1.5 rounded-lg bg-slate-900 px-3 py-1.5 text-xs font-semibold text-white transition hover:bg-slate-800 disabled:opacity-50"
              >
                <Save class="h-3.5 w-3.5" />
                {{ savingRole === perm.role ? 'กำลังบันทึก...' : 'บันทึกสิทธิ์' }}
              </button>
              <span v-else-if="perm.role === 'SUPERADMIN'" class="text-[11px] font-medium text-slate-700 bg-slate-100 border border-slate-200 px-2.5 py-1 rounded-md">
                สิทธิ์สูงสุดทุกฟังก์ชัน
              </span>
            </div>

            <!-- Permission Toggles -->
            <div class="mt-4 grid grid-cols-1 sm:grid-cols-2 gap-2.5 text-xs">
              <!-- Cancel Orders -->
              <label
                :class="[
                  'flex items-center justify-between rounded-lg border p-3 transition',
                  perm.can_cancel_orders ? 'border-rose-200 bg-rose-50/30' : 'border-slate-200 bg-slate-50/50',
                  perm.role === 'SUPERADMIN' || currentUser?.role !== 'SUPERADMIN' ? 'cursor-not-allowed opacity-80' : 'cursor-pointer'
                ]"
              >
                <div>
                  <span class="font-semibold text-slate-800">ยกเลิกคำสั่งซื้อ & คืนสต็อก</span>
                  <p class="text-[11px] text-slate-500">อนุญาตให้กดยกเลิกบิล</p>
                </div>
                <input
                  type="checkbox"
                  v-model="perm.can_cancel_orders"
                  :disabled="perm.role === 'SUPERADMIN' || currentUser?.role !== 'SUPERADMIN'"
                  class="h-4 w-4 rounded border-slate-300 text-rose-600 focus:ring-rose-500"
                />
              </label>

              <!-- Manage Inventory -->
              <label
                :class="[
                  'flex items-center justify-between rounded-lg border p-3 transition',
                  perm.can_manage_inventory ? 'border-blue-200 bg-blue-50/30' : 'border-slate-200 bg-slate-50/50',
                  perm.role === 'SUPERADMIN' || currentUser?.role !== 'SUPERADMIN' ? 'cursor-not-allowed opacity-80' : 'cursor-pointer'
                ]"
              >
                <div>
                  <span class="font-semibold text-slate-800">จัดการคลัง & รับสต็อก</span>
                  <p class="text-[11px] text-slate-500">รับสินค้าเข้าคลัง / เพิ่มสินค้า</p>
                </div>
                <input
                  type="checkbox"
                  v-model="perm.can_manage_inventory"
                  :disabled="perm.role === 'SUPERADMIN' || currentUser?.role !== 'SUPERADMIN'"
                  class="h-4 w-4 rounded border-slate-300 text-blue-600 focus:ring-blue-500"
                />
              </label>

              <!-- Confirm Payment -->
              <label
                :class="[
                  'flex items-center justify-between rounded-lg border p-3 transition',
                  perm.can_confirm_payment ? 'border-emerald-200 bg-emerald-50/30' : 'border-slate-200 bg-slate-50/50',
                  perm.role === 'SUPERADMIN' || currentUser?.role !== 'SUPERADMIN' ? 'cursor-not-allowed opacity-80' : 'cursor-pointer'
                ]"
              >
                <div>
                  <span class="font-semibold text-slate-800">ยืนยันรับชำระเงิน</span>
                  <p class="text-[11px] text-slate-500">อนุมัติการรับเงิน / ตรวจสลิป</p>
                </div>
                <input
                  type="checkbox"
                  v-model="perm.can_confirm_payment"
                  :disabled="perm.role === 'SUPERADMIN' || currentUser?.role !== 'SUPERADMIN'"
                  class="h-4 w-4 rounded border-slate-300 text-emerald-600 focus:ring-emerald-500"
                />
              </label>

              <!-- Export Data -->
              <label
                :class="[
                  'flex items-center justify-between rounded-lg border p-3 transition',
                  perm.can_export_data ? 'border-amber-200 bg-amber-50/30' : 'border-slate-200 bg-slate-50/50',
                  perm.role === 'SUPERADMIN' || currentUser?.role !== 'SUPERADMIN' ? 'cursor-not-allowed opacity-80' : 'cursor-pointer'
                ]"
              >
                <div>
                  <span class="font-semibold text-slate-800">ส่งออกข้อมูล Excel / CSV</span>
                  <p class="text-[11px] text-slate-500">ดาวน์โหลดรายงานข้อมูล</p>
                </div>
                <input
                  type="checkbox"
                  v-model="perm.can_export_data"
                  :disabled="perm.role === 'SUPERADMIN' || currentUser?.role !== 'SUPERADMIN'"
                  class="h-4 w-4 rounded border-slate-300 text-amber-600 focus:ring-amber-500"
                />
              </label>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Nested Modal: Create New User (SuperAdmin Only) -->
    <div
      v-if="showCreateModal"
      class="fixed inset-0 z-60 flex items-center justify-center bg-slate-900/50 p-4"
      @click.self="showCreateModal = false"
    >
      <div class="w-full max-w-md rounded-2xl border border-slate-200 bg-white p-6 shadow-2xl">
        <div class="mb-5 flex items-center justify-between border-b border-slate-100 pb-3">
          <div class="flex items-center gap-2.5">
            <div class="flex h-8 w-8 items-center justify-center rounded-lg bg-slate-900 text-white">
              <UserPlus class="h-4 w-4" />
            </div>
            <div>
              <h4 class="text-sm font-bold text-slate-900">เพิ่มผู้ใช้งานใหม่</h4>
              <p class="text-[11px] text-slate-500">สร้างบัญชีสำหรับเจ้าหน้าที่หรือทีมงานภายใน</p>
            </div>
          </div>
          <button @click="showCreateModal = false" class="text-slate-400 hover:text-slate-600">
            <X class="h-4 w-4" />
          </button>
        </div>

        <form @submit.prevent="handleCreateUser" class="space-y-3.5">
          <div>
            <label class="mb-1 block text-xs font-semibold text-slate-700">ชื่อ - นามสกุล</label>
            <div class="relative">
              <User class="absolute left-3 top-2.5 h-4 w-4 text-slate-400" />
              <input
                v-model="newFullName"
                type="text"
                required
                placeholder="เช่น สมศักดิ์ ขยันยิ่ง"
                class="w-full rounded-lg border border-slate-300 bg-white py-2 pl-9 pr-3 text-sm text-slate-900 focus:border-slate-900 focus:outline-none"
              />
            </div>
          </div>

          <div>
            <label class="mb-1 block text-xs font-semibold text-slate-700">อีเมลสำหรับทำงาน</label>
            <div class="relative">
              <Mail class="absolute left-3 top-2.5 h-4 w-4 text-slate-400" />
              <input
                v-model="newEmail"
                type="email"
                required
                placeholder="staff@company.co.th"
                class="w-full rounded-lg border border-slate-300 bg-white py-2 pl-9 pr-3 text-sm text-slate-900 focus:border-slate-900 focus:outline-none"
              />
            </div>
          </div>

          <div>
            <label class="mb-1 block text-xs font-semibold text-slate-700">รหัสผ่านเริ่มต้น</label>
            <div class="relative">
              <Lock class="absolute left-3 top-2.5 h-4 w-4 text-slate-400" />
              <input
                v-model="newPassword"
                type="password"
                required
                placeholder="อย่างน้อย 6 ตัวอักษร"
                class="w-full rounded-lg border border-slate-300 bg-white py-2 pl-9 pr-3 text-sm text-slate-900 focus:border-slate-900 focus:outline-none"
              />
            </div>
          </div>

          <div>
            <label class="mb-1 block text-xs font-semibold text-slate-700">บทบาท / ตำแหน่ง</label>
            <CustomSelect
              v-model="newRole"
              :options="roleOptions"
            />
          </div>

          <div v-if="createUserError" class="rounded-lg bg-rose-50 px-3 py-2 text-xs font-medium text-rose-600">
            {{ createUserError }}
          </div>

          <div class="flex items-center justify-end gap-2 pt-3">
            <button
              type="button"
              @click="showCreateModal = false"
              class="rounded-lg border border-slate-200 px-3.5 py-2 text-xs font-semibold text-slate-700 hover:bg-slate-50"
            >
              ยกเลิก
            </button>
            <button
              type="submit"
              :disabled="isCreatingUser"
              class="flex items-center gap-1.5 rounded-lg bg-slate-900 px-4 py-2 text-xs font-semibold text-white hover:bg-slate-800 disabled:opacity-50"
            >
              <template v-if="isCreatingUser">
                <span class="inline-block h-3.5 w-3.5 animate-spin rounded-full border-2 border-white border-t-transparent"></span>
                กำลังสร้าง...
              </template>
              <template v-else>
                <UserPlus class="h-3.5 w-3.5" />
                สร้างบัญชีผู้ใช้
              </template>
            </button>
          </div>
        </form>
      </div>
    </div>

    <!-- Confirm Delete User Dialog (Custom UI Component) -->
    <ConfirmDialog
      :open="!!userToDelete"
      title="ยืนยันการลบบัญชีผู้ใช้งาน"
      :message="`ต้องการลบบัญชีผู้ใช้ '${userToDelete?.full_name || userToDelete?.email}' ใช่หรือไม่? บัญชีนี้จะไม่สามารถเข้าสู่ระบบหรือเข้าถึงข้อมูลคำสั่งซื้อและสต็อกสินค้าได้อีกต่อไป`"
      confirm-label="ยืนยันลบบัญชี"
      cancel-label="ยกเลิก"
      variant="danger"
      :loading="isDeletingUser"
      @confirm="confirmDeleteUser"
      @cancel="userToDelete = null"
      @close="userToDelete = null"
    />
  </div>
</template>
