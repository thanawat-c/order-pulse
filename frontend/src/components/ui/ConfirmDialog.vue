<script setup lang="ts">
import { onMounted, onUnmounted } from 'vue'
import { AlertTriangle, Trash2, Info, X } from 'lucide-vue-next'

const props = withDefaults(
  defineProps<{
    open: boolean
    title: string
    message: string
    confirmLabel?: string
    cancelLabel?: string
    variant?: 'danger' | 'warning' | 'info'
    loading?: boolean
  }>(),
  {
    confirmLabel: 'ยืนยัน',
    cancelLabel: 'ยกเลิก',
    variant: 'danger',
    loading: false,
  }
)

const emit = defineEmits<{
  (e: 'confirm'): void
  (e: 'cancel'): void
  (e: 'close'): void
}>()

function handleKeyDown(e: KeyboardEvent) {
  if (e.key === 'Escape' && props.open) {
    emit('close')
  }
}

onMounted(() => {
  document.addEventListener('keydown', handleKeyDown)
})

onUnmounted(() => {
  document.removeEventListener('keydown', handleKeyDown)
})
</script>

<template>
  <div
    v-if="open"
    class="fixed inset-0 z-70 flex items-center justify-center bg-slate-900/50 p-4 backdrop-blur-xs animate-in fade-in duration-150"
    @click.self="emit('close')"
  >
    <div
      class="w-full max-w-sm rounded-2xl border border-slate-200 bg-white p-6 shadow-2xl animate-in zoom-in-95 duration-150"
      @click.stop
    >
      <div class="flex items-start justify-between gap-3">
        <div
          :class="[
            'flex h-10 w-10 shrink-0 items-center justify-center rounded-xl border',
            variant === 'danger'
              ? 'border-rose-100 bg-rose-50 text-rose-600'
              : variant === 'warning'
              ? 'border-amber-100 bg-amber-50 text-amber-600'
              : 'border-blue-100 bg-blue-50 text-blue-600'
          ]"
        >
          <Trash2 v-if="variant === 'danger'" class="h-5 w-5" />
          <AlertTriangle v-else-if="variant === 'warning'" class="h-5 w-5" />
          <Info v-else class="h-5 w-5" />
        </div>

        <button
          @click="emit('close')"
          class="flex h-7 w-7 items-center justify-center rounded-lg text-slate-400 hover:bg-slate-100 hover:text-slate-600"
        >
          <X class="h-4 w-4" />
        </button>
      </div>

      <div class="mt-4">
        <h3 class="text-base font-bold text-slate-900">{{ title }}</h3>
        <p class="mt-1.5 text-xs leading-relaxed text-slate-600">
          {{ message }}
        </p>
      </div>

      <slot></slot>

      <div class="mt-6 flex items-center justify-end gap-2 border-t border-slate-100 pt-4">
        <button
          type="button"
          @click="emit('cancel')"
          class="rounded-lg border border-slate-200 bg-white px-4 py-2 text-xs font-semibold text-slate-700 transition hover:bg-slate-50"
        >
          {{ cancelLabel }}
        </button>
        <button
          type="button"
          :disabled="loading"
          @click="emit('confirm')"
          :class="[
            'flex items-center gap-1.5 rounded-lg px-4 py-2 text-xs font-semibold text-white shadow-xs transition disabled:opacity-50',
            variant === 'danger'
              ? 'bg-rose-600 hover:bg-rose-700'
              : variant === 'warning'
              ? 'bg-amber-600 hover:bg-amber-700'
              : 'bg-slate-900 hover:bg-slate-800'
          ]"
        >
          <template v-if="loading">
            <span class="inline-block h-3.5 w-3.5 animate-spin rounded-full border-2 border-white border-t-transparent"></span>
            กำลังดำเนินการ...
          </template>
          <template v-else>
            {{ confirmLabel }}
          </template>
        </button>
      </div>
    </div>
  </div>
</template>

