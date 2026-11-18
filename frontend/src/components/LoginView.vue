<script setup lang="ts">
import { ref } from 'vue'
import { PackageCheck, Lock, Mail, User, Eye, EyeOff, UserPlus, LogIn } from 'lucide-vue-next'
import { api } from '../services/api'
import type { AuthUser } from '../types/order'

const emit = defineEmits<{
  (e: 'login-success', user: AuthUser): void
}>()

const isRegister = ref(false)
const fullName = ref('')
const email = ref('')
const selectedRole = ref('SUPERADMIN')
const password = ref('')
const confirmPassword = ref('')
const showPassword = ref(false)
const isLoading = ref(false)
const errorMsg = ref('')
const successMsg = ref('')

function toggleMode(registerMode: boolean) {
  isRegister.value = registerMode
  errorMsg.value = ''
  successMsg.value = ''
}

async function handleSubmit() {
  errorMsg.value = ''
  successMsg.value = ''

  if (isRegister.value) {
    if (!fullName.value.trim()) {
      errorMsg.value = 'กรุณากรอกชื่อ-นามสกุล'
      return
    }
    if (!email.value.trim()) {
      errorMsg.value = 'กรุณากรอกอีเมล'
      return
    }
    if (!password.value || password.value.length < 6) {
      errorMsg.value = 'รหัสผ่านต้องมีความยาวอย่างน้อย 6 ตัวอักษร'
      return
    }
    if (password.value !== confirmPassword.value) {
      errorMsg.value = 'รหัสผ่านและยืนยันรหัสผ่านไม่ตรงกัน'
      return
    }

    isLoading.value = true
    try {
      const res = await api.register(fullName.value.trim(), email.value.trim(), password.value, selectedRole.value)
      emit('login-success', res.user)
    } catch (err: any) {
      errorMsg.value = err.message || 'ไม่สามารถลงทะเบียนได้ กรุณาลองใหม่อีกครั้ง'
    } finally {
      isLoading.value = false
    }
  } else {
    if (!email.value.trim() || !password.value) {
      errorMsg.value = 'กรุณากรอกอีเมลและรหัสผ่าน'
      return
    }

    isLoading.value = true
    try {
      const res = await api.login(email.value.trim(), password.value)
      emit('login-success', res.user)
    } catch (err: any) {
      errorMsg.value = err.message || 'ไม่สามารถเข้าสู่ระบบได้ กรุณาตรวจสอบอีเมลหรือรหัสผ่าน'
    } finally {
      isLoading.value = false
    }
  }
}
</script>

<template>
  <div class="flex min-h-screen items-center justify-center bg-slate-100 px-4 py-8">
    <div class="w-full max-w-md rounded-2xl border border-slate-200 bg-white p-7 shadow-sm">
      <!-- Brand Header -->
      <div class="mb-6 flex items-center gap-3">
        <div class="flex h-11 w-11 shrink-0 items-center justify-center rounded-xl bg-slate-900 text-white shadow-xs">
          <PackageCheck class="h-6 w-6" />
        </div>
        <div>
          <h1 class="text-lg font-bold text-slate-900">OrderPulse</h1>
          <p class="text-xs text-slate-500">ระบบจัดการคำสั่งซื้อและคลังสินค้า B2B</p>
        </div>
      </div>

      <!-- Mode Switcher Tabs -->
      <div class="mb-5 flex rounded-lg bg-slate-100 p-1">
        <button
          type="button"
          @click="toggleMode(false)"
          :class="[
            'flex flex-1 items-center justify-center gap-1.5 rounded-md py-1.5 text-xs font-semibold transition',
            !isRegister ? 'bg-white text-slate-900 shadow-xs' : 'text-slate-600 hover:text-slate-900',
          ]"
        >
          <LogIn class="h-3.5 w-3.5" />
          เข้าสู่ระบบ
        </button>
        <button
          type="button"
          @click="toggleMode(true)"
          :class="[
            'flex flex-1 items-center justify-center gap-1.5 rounded-md py-1.5 text-xs font-semibold transition',
            isRegister ? 'bg-white text-slate-900 shadow-xs' : 'text-slate-600 hover:text-slate-900',
          ]"
        >
          <UserPlus class="h-3.5 w-3.5" />
          ลงทะเบียนบัญชีใหม่
        </button>
      </div>

      <form @submit.prevent="handleSubmit" class="space-y-4">
        <!-- Full Name (Register Mode Only) -->
        <div v-if="isRegister">
          <label class="mb-1.5 block text-xs font-semibold text-slate-700">ชื่อ - นามสกุล</label>
          <div class="relative">
            <User class="absolute left-3 top-2.5 h-4 w-4 text-slate-400" />
            <input
              v-model="fullName"
              type="text"
              autocomplete="name"
              placeholder="เช่น คุณสมศักดิ์ ขยันยิ่ง"
              class="w-full rounded-lg border border-slate-300 bg-white py-2 pl-9 pr-3 text-sm text-slate-900 placeholder:text-slate-400 focus:border-blue-600 focus:ring-1 focus:ring-blue-600 focus:outline-none"
            />
          </div>
        </div>

        <!-- Role Selector (Register Mode Only) -->
        <div v-if="isRegister">
          <label class="mb-1.5 block text-xs font-semibold text-slate-700">ตำแหน่ง / บทบาทในระบบ</label>
          <select
            v-model="selectedRole"
            class="w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm text-slate-900 focus:border-blue-600 focus:ring-1 focus:ring-blue-600 focus:outline-none"
          >
            <option value="SUPERADMIN">👑 SUPERADMIN (เจ้าของระบบ / สิทธิ์สูงสุดทุกฟังก์ชัน)</option>
            <option value="ADMIN">🛡️ ADMIN (ผู้จัดการฝ่ายขาย / จัดการคำสั่งซื้อและสต็อก)</option>
            <option value="STAFF">👤 STAFF (พนักงานขาย / รับออเดอร์ ล็อกการยกเลิกบิล)</option>
            <option value="VIEWER">👁️ VIEWER (ผู้ชมข้อมูลทั่วไป)</option>
          </select>
        </div>

        <!-- Work Email -->
        <div>
          <label class="mb-1.5 block text-xs font-semibold text-slate-700">อีเมลผู้ใช้งาน</label>
          <div class="relative">
            <Mail class="absolute left-3 top-2.5 h-4 w-4 text-slate-400" />
            <input
              v-model="email"
              type="email"
              autocomplete="username"
              placeholder="name@company.co.th"
              class="w-full rounded-lg border border-slate-300 bg-white py-2 pl-9 pr-3 text-sm text-slate-900 placeholder:text-slate-400 focus:border-blue-600 focus:ring-1 focus:ring-blue-600 focus:outline-none"
            />
          </div>
        </div>

        <!-- Password -->
        <div>
          <label class="mb-1.5 block text-xs font-semibold text-slate-700">รหัสผ่าน</label>
          <div class="relative">
            <Lock class="absolute left-3 top-2.5 h-4 w-4 text-slate-400" />
            <input
              v-model="password"
              :type="showPassword ? 'text' : 'password'"
              autocomplete="current-password"
              placeholder="••••••••"
              class="w-full rounded-lg border border-slate-300 bg-white py-2 pl-9 pr-9 text-sm text-slate-900 placeholder:text-slate-400 focus:border-blue-600 focus:ring-1 focus:ring-blue-600 focus:outline-none"
            />
            <button
              type="button"
              @click="showPassword = !showPassword"
              class="absolute right-2.5 top-2.5 text-slate-400 hover:text-slate-600"
              tabindex="-1"
            >
              <EyeOff v-if="showPassword" class="h-4 w-4" />
              <Eye v-else class="h-4 w-4" />
            </button>
          </div>
          <p v-if="isRegister" class="mt-1 text-[11px] text-slate-400">อย่างน้อย 6 ตัวอักษร</p>
        </div>

        <!-- Confirm Password (Register Mode Only) -->
        <div v-if="isRegister">
          <label class="mb-1.5 block text-xs font-semibold text-slate-700">ยืนยันรหัสผ่านอีกครั้ง</label>
          <div class="relative">
            <Lock class="absolute left-3 top-2.5 h-4 w-4 text-slate-400" />
            <input
              v-model="confirmPassword"
              :type="showPassword ? 'text' : 'password'"
              autocomplete="new-password"
              placeholder="••••••••"
              class="w-full rounded-lg border border-slate-300 bg-white py-2 pl-9 pr-3 text-sm text-slate-900 placeholder:text-slate-400 focus:border-blue-600 focus:ring-1 focus:ring-blue-600 focus:outline-none"
            />
          </div>
        </div>

        <!-- Error Message -->
        <div v-if="errorMsg" class="rounded-lg bg-rose-50 px-3 py-2 text-xs font-medium text-rose-600">
          {{ errorMsg }}
        </div>

        <!-- Submit Button -->
        <button
          type="submit"
          :disabled="isLoading"
          class="flex w-full items-center justify-center gap-2 rounded-lg bg-slate-900 py-2.5 text-sm font-semibold text-white transition hover:bg-slate-800 disabled:opacity-50"
        >
          <template v-if="isLoading">
            <span class="inline-block h-4 w-4 animate-spin rounded-full border-2 border-white border-t-transparent"></span>
            กำลังดำเนินการ...
          </template>
          <template v-else>
            {{ isRegister ? 'สร้างบัญชีผู้ใช้งาน' : 'เข้าสู่ระบบ' }}
          </template>
        </button>
      </form>

      <!-- Bottom toggle link -->
      <div class="mt-5 text-center text-xs text-slate-500">
        <template v-if="!isRegister">
          ยังไม่มีบัญชีผู้ใช้งาน?
          <button
            type="button"
            @click="toggleMode(true)"
            class="font-semibold text-blue-600 hover:underline ml-1"
          >
            ลงทะเบียนที่นี่
          </button>
        </template>
        <template v-else>
          มีบัญชีผู้ใช้งานอยู่แล้ว?
          <button
            type="button"
            @click="toggleMode(false)"
            class="font-semibold text-blue-600 hover:underline ml-1"
          >
            เข้าสู่ระบบที่นี่
          </button>
        </template>
      </div>
    </div>
  </div>
</template>
