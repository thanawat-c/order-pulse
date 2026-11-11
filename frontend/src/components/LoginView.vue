<script setup lang="ts">
import { ref } from 'vue'
import { Sparkles, Lock, Mail, Eye, EyeOff, ShieldCheck } from 'lucide-vue-next'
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
  <div class="flex min-h-screen items-center justify-center bg-slate-100/80 px-4 py-8">
    <div class="w-full max-w-sm rounded-2xl border border-slate-200 bg-white p-6 shadow-sm sm:p-7">
      <!-- Brand Header -->
      <div class="mb-6 text-center">
        <div class="mx-auto mb-3 flex h-11 w-11 items-center justify-center rounded-xl bg-indigo-600 text-white shadow-xs">
          <Sparkles class="h-5 w-5" />
        </div>
        <h1 class="text-lg font-bold text-slate-900">เข้าสู่ระบบ OrderPulse</h1>
        <p class="mt-1 text-xs text-slate-500">ระบบจัดการแชทสั่งซื้อและตัดสต็อกคลังสินค้า B2B</p>
      </div>

      <form @submit.prevent="handleSubmit" class="space-y-4">
        <div>
          <label class="block text-xs font-semibold text-slate-700">อีเมลพนักงาน</label>
          <div class="relative mt-1">
            <Mail class="absolute left-3 top-2.5 h-4 w-4 text-slate-400" />
            <input
              v-model="email"
              type="email"
              autocomplete="username"
              placeholder="admin@orderpulse.co.th"
              class="w-full rounded-xl border border-slate-200 bg-slate-50/60 py-2 pl-9 pr-3 text-sm text-slate-900 focus:border-indigo-500 focus:bg-white focus:outline-none"
            />
          </div>
        </div>

        <div>
          <label class="block text-xs font-semibold text-slate-700">รหัสผ่าน</label>
          <div class="relative mt-1">
            <Lock class="absolute left-3 top-2.5 h-4 w-4 text-slate-400" />
            <input
              v-model="password"
              :type="showPassword ? 'text' : 'password'"
              autocomplete="current-password"
              placeholder="••••••••"
              class="w-full rounded-xl border border-slate-200 bg-slate-50/60 py-2 pl-9 pr-9 text-sm text-slate-900 focus:border-indigo-500 focus:bg-white focus:outline-none"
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

        <div v-if="errorMsg" class="rounded-xl bg-rose-50 px-3 py-2 text-xs font-medium text-rose-600">
          {{ errorMsg }}
        </div>

        <button
          type="submit"
          :disabled="isLoading"
          class="flex w-full items-center justify-center gap-2 rounded-xl bg-indigo-600 py-2.5 text-sm font-semibold text-white transition hover:bg-indigo-700 disabled:opacity-50"
        >
          {{ isLoading ? 'กำลังตรวจสอบ...' : 'เข้าสู่ระบบ' }}
        </button>
      </form>

      <!-- Demo Account Helper -->
      <div class="mt-5 rounded-xl border border-slate-100 bg-slate-50 p-3 text-xs">
        <div class="flex items-center justify-between">
          <span class="font-semibold text-slate-700">บัญชีผู้ดูแลระบบ (Demo)</span>
          <button
            type="button"
            @click="fillDemoCredentials"
            class="text-[11px] font-semibold text-indigo-600 hover:underline"
          >
            กรอกอัตโนมัติ
          </button>
        </div>
        <div class="mt-1 font-mono text-[11px] text-slate-500">
          Email: admin@orderpulse.co.th<br />
          Pass: OrderPulse@2026
        </div>
      </div>

      <div class="mt-4 flex items-center justify-center gap-1.5 text-[11px] text-slate-400">
        <ShieldCheck class="h-3.5 w-3.5 text-emerald-600" />
        <span>ป้องกันด้วย Bcrypt + JWT HS256 & Brute-Force Protection</span>
      </div>
    </div>
  </div>
</template>
