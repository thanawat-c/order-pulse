<script setup lang="ts">
import { onMounted, onUnmounted } from 'vue'
import {
  PackageCheck,
  AlertTriangle,
  CheckCircle2,
  MessageSquareText,
  Layers,
  Receipt,
  LogOut,
  BarChart3,
  ChevronDown,
  Users,
  ClipboardList,
} from 'lucide-vue-next'
import { useOrderPulse } from './composables/useOrderPulse'
import WorkbenchView from './views/WorkbenchView.vue'
import InventoryView from './views/InventoryView.vue'
import OrdersView from './views/OrdersView.vue'
import DashboardView from './views/DashboardView.vue'
import InvoiceModal from './components/InvoiceModal.vue'
import LoginView from './components/LoginView.vue'
import RestockModal from './components/RestockModal.vue'
import ProductFormModal from './components/ProductFormModal.vue'
import RolePermissionModal from './components/RolePermissionModal.vue'
import AuditLogModal from './components/AuditLogModal.vue'
import CustomSelect from './components/ui/CustomSelect.vue'
import ConfirmDialog from './components/ui/ConfirmDialog.vue'

const {
  initSession,
  stopPolling,
  cancelReasonOptions,
  currentUser,
  activeTab,
  showRoleModal,
  showAuditLogModal,
  userMenuOpen,
  getUserInitials,
  getRoleLabel,
  canCancelOrders,
  canConfirmPayment,
  stats,
  products,
  orders,
  restockTargetProduct,
  isSubmittingRestock,
  showProductModal,
  editingProduct,
  initialModalProdName,
  initialModalProdAliases,
  isSavingProduct,
  successBanner,
  errorBanner,
  cancelOrderReason,
  customCancelReason,
  confirmDialog,
  selectedInvoiceOrder,
  handleSaveProduct,
  handleConfirmRestock,
  pendingInboxCount,
  loadAllData,
  handleCancelOrder,
  handleConfirmPayment,
  handleLoginSuccess,
  handleLogout,
} = useOrderPulse()

onMounted(() => {
  initSession()
})

onUnmounted(() => {
  stopPolling()
})
</script>

<template>
  <LoginView v-if="!currentUser" @login-success="handleLoginSuccess" />

  <div v-else class="min-h-screen bg-slate-100 text-slate-900">
        <header class="sticky top-0 z-30 border-b border-slate-200 bg-white">
      <div class="mx-auto flex h-14 max-w-7xl items-center justify-between gap-3 px-4 sm:px-6">
        <div class="flex items-center gap-6">
          <div class="flex items-center gap-2.5">
            <div class="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg bg-slate-900 text-white">
              <PackageCheck class="h-4 w-4" />
            </div>
            <span class="text-base font-bold tracking-tight text-slate-900">OrderPulse</span>
          </div>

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

            <WorkbenchView v-if="activeTab === 'workbench'" />
            <InventoryView v-if="activeTab === 'inventory'" />
            <OrdersView v-if="activeTab === 'orders'" />
            <DashboardView v-if="activeTab === 'dashboard'" />
    </main>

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
