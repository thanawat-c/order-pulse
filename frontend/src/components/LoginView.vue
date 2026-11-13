<script setup lang="ts">
import { ref } from 'vue'
import { PackageCheck, Lock, Mail, Eye, EyeOff } from 'lucide-vue-next'
import { api } from '../services/api'
import type { AuthUser } from '../types/order'

const emit = defineEmits<{
  (e: 'login-success', user: AuthUser): void
}>()

const email = ref('admin@orderpulse.co.th')
const password = ref('OrderPulse@2026')
const showPassword = ref(false)
const isLoading = ref(false)
const errorMsg = ref('')

function fillDemoCredentials() {
  email.value = 'admin@orderpulse.co.th'
  password.value = 'OrderPulse@2026'
  errorMsg.value = ''
}

async function handleSubmit() {
  if (!email.value.trim() || !password.value) {
    errorMsg.value = 'กรุณากรอกอีเมลและรหัสผ่าน'
    return
  }
  isLoading.value = true
  errorMsg.value = ''
  try {
    const res = await api.login(email.value.trim(), password.value)
    emit('login-success', res.user)
  } catch (err: any) {
    errorMsg.value = err.message || 'ไม่สามารถเข้าสู่ระบบได้'
  } finally {
    isLoading.value = false
  }
}
</script>

<template>
  <div class="flex min-h-screen items-center justify-center bg-slate-100 px-4 py-8">
    <div class="w-full max-w-md rounded-xl border border-slate-200 bg-white p-7 shadow-xs">
      <!-- Brand Header -->
      <div class="mb-6 flex items-center gap-3">
        <div class="flex h-10 w-10 shrink-0 items-center justify-center rounded-lg bg-slate-900 text-white">
          <PackageCheck class="h-5 w-5" />
        </div>
        <div>
          <h1 class="text-base font-bold text-slate-900">OrderPulse</h1>
          <p class="text-xs text-slate-500">ระบบจัดการคำสั่งซื้อและคลังสินค้า</p>
        </div>
      </div>

      <form @submit.prevent="handleSubmit" class="space-y-4">
        <div>
          <label class="mb-1.5 block text-sm font-medium text-slate-700">อีเมลผู้ใช้งาน</label>
          <div class="relative">
            <Mail class="absolute left-3 top-2.5 h-4 w-4 text-slate-400" />
            <input
              v-model="email"
              type="email"
              autocomplete="username"
              placeholder="name@company.co.th"
              class="w-full rounded-lg border border-slate-300 bg-white py-2 pl-9 pr-3 text-sm text-slate-900 focus:border-blue-600 focus:outline-none"
            />
          </div>
        </div>

        <div>
          <label class="mb-1.5 block text-sm font-medium text-slate-700">รหัสผ่าน</label>
          <div class="relative">
            <Lock class="absolute left-3 top-2.5 h-4 w-4 text-slate-400" />
            <input
              v-model="password"
              :type="showPassword ? 'text' : 'password'"
              autocomplete="current-password"
              placeholder="••••••••"
              class="w-full rounded-lg border border-slate-300 bg-white py-2 pl-9 pr-9 text-sm text-slate-900 focus:border-blue-600 focus:outline-none"
            />
            <button
              type="button"
              @click="showPassword = !showPassword"
              class="absolute right-2.5 top-2.5 text-slate-400 hover:text-slate-600"
            >
              <EyeOff v-if="showPassword" class="h-4 w-4" />
              <Eye v-else class="h-4 w-4" />
            </button>
          </div>
        </div>

        <div v-if="errorMsg" class="rounded-lg bg-rose-50 px-3 py-2 text-sm font-medium text-rose-600">
          {{ errorMsg }}
        </div>

        <button
          type="submit"
          :disabled="isLoading"
          class="flex w-full items-center justify-center rounded-lg bg-slate-900 py-2.5 text-sm font-semibold text-white transition hover:bg-slate-800 disabled:opacity-50"
        >
          {{ isLoading ? 'กำลังเข้าสู่ระบบ...' : 'เข้าสู่ระบบ' }}
        </button>
      </form>

      <!-- Demo Account Helper -->
      <div class="mt-6 flex items-center justify-between border-t border-slate-100 pt-4 text-xs text-slate-500">
        <span>บัญชีทดสอบ: admin@orderpulse.co.th</span>
        <button
          type="button"
          @click="fillDemoCredentials"
          class="font-medium text-blue-600 hover:underline"
        >
          กรอกข้อมูลทดสอบ
        </button>
      </div>
    </div>
  </div>
</template>
