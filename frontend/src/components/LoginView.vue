<script setup lang="ts">
import { ref } from 'vue'
import { PackageCheck, Lock, Mail, Eye, EyeOff, Shield } from 'lucide-vue-next'
import { api } from '../services/api'
import type { AuthUser } from '../types/order'

const emit = defineEmits<{
  (e: 'login-success', user: AuthUser): void
}>()

const email = ref('')
const password = ref('')
const showPassword = ref(false)
const isLoading = ref(false)
const errorMsg = ref('')

async function handleSubmit() {
  errorMsg.value = ''

  if (!email.value.trim() || !password.value) {
    errorMsg.value = 'กรุณากรอกอีเมลและรหัสผ่าน'
    return
  }

  isLoading.value = true
  try {
    const res = await api.login(email.value.trim(), password.value)
    emit('login-success', res.user)
  } catch (err: any) {
    errorMsg.value = err.message || 'อีเมลหรือรหัสผ่านไม่ถูกต้อง กรุณาลองใหม่อีกครั้ง'
  } finally {
    isLoading.value = false
  }
}
</script>

<template>
  <div class="flex min-h-screen items-center justify-center bg-slate-50 px-4 py-8">
    <div class="w-full max-w-sm rounded-2xl border border-slate-200 bg-white p-8 shadow-xs">
      <!-- Brand Header -->
      <div class="mb-7 text-center">
        <div class="mx-auto mb-3 flex h-11 w-11 items-center justify-center rounded-xl bg-slate-900 text-white shadow-xs">
          <PackageCheck class="h-6 w-6" />
        </div>
        <h1 class="text-xl font-bold tracking-tight text-slate-900">OrderPulse</h1>
        <p class="mt-1 text-xs text-slate-500">ระบบจัดการคำสั่งซื้อและคลังสินค้า (Back-Office)</p>
      </div>

      <form @submit.prevent="handleSubmit" class="space-y-4">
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
              required
              class="w-full rounded-lg border border-slate-300 bg-white py-2 pl-9 pr-3 text-sm text-slate-900 placeholder:text-slate-400 focus:border-slate-900 focus:ring-1 focus:ring-slate-900 focus:outline-none"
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
              required
              class="w-full rounded-lg border border-slate-300 bg-white py-2 pl-9 pr-9 text-sm text-slate-900 placeholder:text-slate-400 focus:border-slate-900 focus:ring-1 focus:ring-slate-900 focus:outline-none"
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
            กำลังเข้าสู่ระบบ...
          </template>
          <template v-else>
            เข้าสู่ระบบ
          </template>
        </button>
      </form>

      <!-- System Notice -->
      <div class="mt-6 flex items-center justify-center gap-1.5 border-t border-slate-100 pt-4 text-[11px] text-slate-400">
        <Shield class="h-3 w-3" />
        <span>ระบบสำหรับเจ้าหน้าที่และพนักงานภายในบริษัทเท่านั้น</span>
      </div>
    </div>
  </div>
</template>
