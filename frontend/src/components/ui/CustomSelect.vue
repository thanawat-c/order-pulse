<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { ChevronDown, Check, Search, X } from 'lucide-vue-next'

export interface SelectOption {
  value: string | number
  label: string
  description?: string
  badge?: string
}

const props = withDefaults(
  defineProps<{
    modelValue: string | number
    options: SelectOption[]
    placeholder?: string
    disabled?: boolean
    searchable?: boolean
    size?: 'sm' | 'md'
  }>(),
  {
    placeholder: 'เลือกรายการ...',
    disabled: false,
    searchable: false,
    size: 'md',
  }
)

const emit = defineEmits<{
  (e: 'update:modelValue', value: string | number): void
  (e: 'change', value: string | number): void
}>()

const isOpen = ref(false)
const searchQuery = ref('')
const containerRef = ref<HTMLElement | null>(null)

const selectedOption = computed(() => {
  return props.options.find((opt) => opt.value === props.modelValue)
})

const filteredOptions = computed(() => {
  if (!props.searchable || !searchQuery.value.trim()) {
    return props.options
  }
  const q = searchQuery.value.toLowerCase().trim()
  return props.options.filter(
    (opt) =>
      opt.label.toLowerCase().includes(q) ||
      (opt.description && opt.description.toLowerCase().includes(q))
  )
})

function toggleDropdown() {
  if (props.disabled) return
  isOpen.value = !isOpen.value
  if (isOpen.value) {
    searchQuery.value = ''
  }
}

function selectOption(opt: SelectOption) {
  emit('update:modelValue', opt.value)
  emit('change', opt.value)
  isOpen.value = false
  searchQuery.value = ''
}

function handleClickOutside(event: MouseEvent) {
  if (containerRef.value && !containerRef.value.contains(event.target as Node)) {
    isOpen.value = false
  }
}

function handleKeyDown(event: KeyboardEvent) {
  if (event.key === 'Escape' && isOpen.value) {
    isOpen.value = false
  }
}

onMounted(() => {
  document.addEventListener('click', handleClickOutside)
  document.addEventListener('keydown', handleKeyDown)
})

onUnmounted(() => {
  document.removeEventListener('click', handleClickOutside)
  document.removeEventListener('keydown', handleKeyDown)
})
</script>

<template>
  <div ref="containerRef" class="relative w-full">
    <!-- Trigger Button -->
    <button
      type="button"
      @click="toggleDropdown"
      :disabled="disabled"
      :class="[
        'flex w-full items-center justify-between gap-2 rounded-lg border bg-white text-left transition focus:outline-none',
        size === 'sm' ? 'px-2.5 py-1.5 text-xs' : 'px-3 py-2 text-sm',
        isOpen ? 'border-slate-900 ring-1 ring-slate-900' : 'border-slate-300 hover:border-slate-400',
        disabled ? 'cursor-not-allowed bg-slate-100 text-slate-400 opacity-60' : 'text-slate-900'
      ]"
    >
      <div class="flex min-w-0 flex-1 items-center gap-2">
        <template v-if="selectedOption">
          <span class="truncate font-medium">{{ selectedOption.label }}</span>
          <span
            v-if="selectedOption.badge"
            class="shrink-0 rounded bg-slate-100 px-1.5 py-0.5 text-[10px] font-semibold text-slate-600"
          >
            {{ selectedOption.badge }}
          </span>
        </template>
        <span v-else class="truncate text-slate-400">{{ placeholder }}</span>
      </div>

      <ChevronDown
        :class="[
          'h-4 w-4 shrink-0 text-slate-400 transition-transform duration-150',
          isOpen ? 'rotate-180 text-slate-700' : ''
        ]"
      />
    </button>

    <!-- Floating Dropdown Popover -->
    <div
      v-if="isOpen"
      class="absolute left-0 top-full z-50 mt-1 max-h-60 w-full overflow-hidden rounded-xl border border-slate-200 bg-white shadow-xl animate-in fade-in zoom-in-95 duration-100"
    >
      <!-- Optional Search Bar -->
      <div v-if="searchable" class="border-b border-slate-100 p-2">
        <div class="relative">
          <Search class="absolute left-2.5 top-2.5 h-3.5 w-3.5 text-slate-400" />
          <input
            v-model="searchQuery"
            type="text"
            placeholder="ค้นหา..."
            class="w-full rounded-md border border-slate-200 bg-slate-50 py-1.5 pl-8 pr-2 text-xs text-slate-900 focus:border-slate-900 focus:bg-white focus:outline-none"
            @click.stop
          />
        </div>
      </div>

      <!-- Options List -->
      <div class="max-h-52 overflow-y-auto p-1 space-y-0.5">
        <div
          v-if="filteredOptions.length === 0"
          class="px-3 py-3 text-center text-xs text-slate-400"
        >
          ไม่พบรายการที่ค้นหา
        </div>

        <button
          v-for="opt in filteredOptions"
          :key="opt.value"
          type="button"
          @click="selectOption(opt)"
          :class="[
            'flex w-full items-center justify-between gap-2 rounded-lg px-2.5 py-2 text-left text-xs transition',
            opt.value === modelValue
              ? 'bg-slate-100 font-semibold text-slate-900'
              : 'text-slate-700 hover:bg-slate-50 hover:text-slate-900'
          ]"
        >
          <div class="min-w-0 flex-1">
            <div class="flex items-center gap-1.5">
              <span class="truncate">{{ opt.label }}</span>
              <span
                v-if="opt.badge"
                class="rounded bg-slate-100 px-1 py-0.2 text-[10px] text-slate-600"
              >
                {{ opt.badge }}
              </span>
            </div>
            <p v-if="opt.description" class="mt-0.5 truncate text-[11px] text-slate-400">
              {{ opt.description }}
            </p>
          </div>

          <Check
            v-if="opt.value === modelValue"
            class="h-4 w-4 shrink-0 text-slate-900"
          />
        </button>
      </div>
    </div>
  </div>
</template>

