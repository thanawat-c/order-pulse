<script setup lang="ts">
import { ref, watch } from 'vue'
import { X, Package } from 'lucide-vue-next'
import type { Product } from '../types/order'

const props = defineProps<{
  open: boolean
  product?: Product | null
  initialName?: string
  initialAliases?: string
  loading?: boolean
}>()

const emit = defineEmits<{
  (e: 'close'): void
  (
    e: 'submit',
    payload: {
      id?: number
      sku: string
      name: string
      category: string
      unit: string
      unit_price: number
      stock: number
      min_stock: number
      aliases: string
    }
  ): void
}>()

const sku = ref('')
const name = ref('')
const category = ref('Office & Paper')
const unit = ref('ชิ้น')
const unitPrice = ref<number>(150)
const stock = ref<number>(20)
const minStock = ref<number>(5)
const aliases = ref('')

const categoryOptions = [
  'Office & Paper',
  'Network & IT',
  'Facility & Cleaning',
  'POS & Hardware',
  'General Supplies',
]

const unitOptions = ['ชิ้น', 'กล่อง', 'แพ็ค', 'เส้น', 'แกลลอน', 'ตลับ', 'เครื่อง', 'รีม']

watch(
  () => [props.open, props.product, props.initialName, props.initialAliases],
  () => {
    if (!props.open) return
    if (props.product) {
      sku.value = props.product.sku
      name.value = props.product.name
      category.value = props.product.category || 'General Supplies'
      unit.value = props.product.unit || 'ชิ้น'
      unitPrice.value = props.product.unit_price
      stock.value = props.product.stock
      minStock.value = props.product.min_stock || 5
      aliases.value = props.product.aliases || ''
    } else {
      sku.value = ''
      name.value = props.initialName || ''
      category.value = 'General Supplies'
      unit.value = 'ชิ้น'
      unitPrice.value = 150
      stock.value = 20
      minStock.value = 5
      aliases.value = props.initialAliases || ''
    }
  },
  { immediate: true }
)

function handleSubmit() {
  if (!name.value.trim()) return
  emit('submit', {
    id: props.product?.id,
    sku: sku.value.trim(),
    name: name.value.trim(),
    category: category.value.trim() || 'General Supplies',
    unit: unit.value.trim() || 'ชิ้น',
    unit_price: Number(unitPrice.value) || 100,
    stock: Number(stock.value) || 0,
    min_stock: Number(minStock.value) || 5,
    aliases: aliases.value.trim(),
  })
}
</script>

<template>
  <div
    v-if="open"
    class="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/40 p-4 backdrop-blur-xs"
    @click.self="emit('close')"
  >
    <div class="w-full max-w-lg overflow-hidden rounded-xl border border-slate-200 bg-white shadow-xl">
      <!-- Header -->
      <div class="flex items-center justify-between border-b border-slate-100 px-5 py-4">
        <div class="flex items-center gap-2.5">
          <div class="flex h-8 w-8 items-center justify-center rounded-lg bg-slate-100 text-slate-700">
            <Package class="h-4 w-4" />
          </div>
          <h3 class="text-base font-bold text-slate-900">
            {{ product ? 'แก้ไขข้อมูลสินค้า' : 'เพิ่มสินค้าใหม่เข้าคลัง' }}
          </h3>
        </div>
        <button
          @click="emit('close')"
          class="flex h-8 w-8 items-center justify-center rounded-lg text-slate-400 hover:bg-slate-100 hover:text-slate-700"
        >
          <X class="h-4 w-4" />
        </button>
      </div>

      <!-- Form Body -->
      <form @submit.prevent="handleSubmit" class="space-y-4 p-5">
        <div class="grid grid-cols-1 gap-4 sm:grid-cols-3">
          <div class="sm:col-span-2">
            <label class="mb-1.5 block text-sm font-medium text-slate-700">ชื่อสินค้า *</label>
            <input
              v-model="name"
              type="text"
              required
              placeholder="เช่น กระดาษถ่ายเอกสาร A4 80 แกรม"
              class="w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm text-slate-900 focus:border-blue-600 focus:outline-none"
            />
          </div>
          <div>
            <label class="mb-1.5 block text-sm font-medium text-slate-700">รหัส SKU</label>
            <input
              v-model="sku"
              type="text"
              placeholder="เว้นว่างเพื่อสร้างอัตโนมัติ"
              class="w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm text-slate-900 uppercase placeholder:normal-case focus:border-blue-600 focus:outline-none"
            />
          </div>
        </div>

        <!-- Category Pills -->
        <div>
          <label class="mb-1.5 block text-sm font-medium text-slate-700">หมวดหมู่สินค้า</label>
          <div class="flex flex-wrap gap-1.5">
            <button
              v-for="cat in categoryOptions"
              :key="cat"
              type="button"
              @click="category = cat"
              :class="[
                'rounded-lg border px-2.5 py-1 text-xs font-medium transition',
                category === cat
                  ? 'border-slate-900 bg-slate-900 text-white'
                  : 'border-slate-200 bg-white text-slate-600 hover:bg-slate-50',
              ]"
            >
              {{ cat }}
            </button>
          </div>
        </div>

        <!-- Price, Unit, Stock, Min Stock -->
        <div class="grid grid-cols-2 gap-3 sm:grid-cols-4">
          <div>
            <label class="mb-1.5 block text-sm font-medium text-slate-700">ราคา/หน่วย (฿) *</label>
            <input
              v-model.number="unitPrice"
              type="number"
              min="1"
              step="0.01"
              required
              class="w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm font-semibold tabular-nums text-slate-900 focus:border-blue-600 focus:outline-none"
            />
          </div>
          <div>
            <label class="mb-1.5 block text-sm font-medium text-slate-700">หน่วยนับ</label>
            <input
              v-model="unit"
              type="text"
              list="unit-suggestions"
              placeholder="ชิ้น / กล่อง"
              class="w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm text-slate-900 focus:border-blue-600 focus:outline-none"
            />
            <datalist id="unit-suggestions">
              <option v-for="u in unitOptions" :key="u" :value="u" />
            </datalist>
          </div>
          <div v-if="!product">
            <label class="mb-1.5 block text-sm font-medium text-slate-700">สต็อกเริ่มต้น</label>
            <input
              v-model.number="stock"
              type="number"
              min="0"
              class="w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm font-semibold tabular-nums text-slate-900 focus:border-blue-600 focus:outline-none"
            />
          </div>
          <div>
            <label class="mb-1.5 block text-sm font-medium text-slate-700">แจ้งเตือนขั้นต่ำ</label>
            <input
              v-model.number="minStock"
              type="number"
              min="0"
              class="w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm font-semibold tabular-nums text-slate-900 focus:border-blue-600 focus:outline-none"
            />
          </div>
        </div>

        <!-- Aliases for Chat Extraction -->
        <div>
          <label class="mb-1 block text-sm font-medium text-slate-700">
            คำเรียกในแชท (คั่นด้วยเครื่องหมายจุลภาค ,)
          </label>
          <p class="mb-1.5 text-xs text-slate-500">
            ช่วยให้ระบบจับคู่สินค้าได้แม่นยำเมื่อลูกค้าพิมพ์คำย่อหรือภาษาพูดใน LINE
          </p>
          <input
            v-model="aliases"
            type="text"
            placeholder="เช่น สายแลน, cat6, สายอินเทอร์เน็ต"
            class="w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm text-slate-900 focus:border-blue-600 focus:outline-none"
          />
        </div>

        <!-- Footer -->
        <div class="flex items-center justify-end gap-2 border-t border-slate-100 pt-4">
          <button
            type="button"
            @click="emit('close')"
            class="rounded-lg border border-slate-200 bg-white px-4 py-2 text-sm font-medium text-slate-700 hover:bg-slate-50"
          >
            ยกเลิก
          </button>
          <button
            type="submit"
            :disabled="loading || !name.trim()"
            class="rounded-lg bg-slate-900 px-4 py-2 text-sm font-semibold text-white hover:bg-slate-800 disabled:opacity-50"
          >
            {{ loading ? 'กำลังบันทึก...' : product ? 'บันทึกการแก้ไข' : 'เพิ่มสินค้าเข้าคลัง' }}
          </button>
        </div>
      </form>
    </div>
  </div>
</template>

