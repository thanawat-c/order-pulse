<script setup lang="ts">
import { ref, watch, computed } from 'vue'
import { X, Package, Barcode, Truck, ArrowRightLeft, DollarSign, Tag, Info } from 'lucide-vue-next'
import type { Product } from '../types/order'

const props = defineProps<{
  open: boolean
  product?: Product | null
  initialName?: string
  initialAliases?: string
  loading?: boolean
  allProducts?: Product[]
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
      cost_price: number
      stock: number
      min_stock: number
      barcode: string
      supplier: string
      substitute_sku: string
      aliases: string
      description: string
    }
  ): void
}>()

const sku = ref('')
const name = ref('')
const category = ref('Office & Paper')
const unit = ref('ชิ้น')
const unitPrice = ref<number>(150)
const costPrice = ref<number>(100)
const stock = ref<number>(20)
const minStock = ref<number>(5)
const barcode = ref('')
const supplier = ref('')
const substituteSku = ref('')
const aliases = ref('')
const description = ref('')

const categoryOptions = [
  'Office & Paper',
  'Network & IT',
  'Facility & Cleaning',
  'POS & Hardware',
  'General Supplies',
]

const unitOptions = ['ชิ้น', 'กล่อง', 'แพ็ค', 'เส้น', 'แกลลอน', 'ตลับ', 'เครื่อง', 'รีม', 'ม้วน', 'ถุง']

const availableSubstitutes = computed(() => {
  if (!props.allProducts) return []
  return props.allProducts.filter((p) => !props.product || p.id !== props.product.id)
})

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
      costPrice.value = props.product.cost_price || 0
      stock.value = props.product.stock
      minStock.value = props.product.min_stock || 5
      barcode.value = props.product.barcode || ''
      supplier.value = props.product.supplier || ''
      substituteSku.value = props.product.substitute_sku || ''
      aliases.value = props.product.aliases || ''
      description.value = props.product.description || ''
    } else {
      sku.value = ''
      name.value = props.initialName || ''
      category.value = 'General Supplies'
      unit.value = 'ชิ้น'
      unitPrice.value = 150
      costPrice.value = 100
      stock.value = 20
      minStock.value = 5
      barcode.value = ''
      supplier.value = ''
      substituteSku.value = ''
      aliases.value = props.initialAliases || ''
      description.value = ''
    }
  },
  { immediate: true }
)

const profitMargin = computed(() => {
  const price = Number(unitPrice.value) || 0
  const cost = Number(costPrice.value) || 0
  if (price <= 0) return 0
  return Math.round(((price - cost) / price) * 100)
})

function handleSubmit() {
  if (!name.value.trim()) return
  emit('submit', {
    id: props.product?.id,
    sku: sku.value.trim(),
    name: name.value.trim(),
    category: category.value.trim() || 'General Supplies',
    unit: unit.value.trim() || 'ชิ้น',
    unit_price: Number(unitPrice.value) || 100,
    cost_price: Number(costPrice.value) || 0,
    stock: Number(stock.value) || 0,
    min_stock: Number(minStock.value) || 5,
    barcode: barcode.value.trim(),
    supplier: supplier.value.trim(),
    substitute_sku: substituteSku.value.trim(),
    aliases: aliases.value.trim(),
    description: description.value.trim(),
  })
}
</script>

<template>
  <div
    v-if="open"
    class="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/50 p-4 backdrop-blur-xs"
    @click.self="emit('close')"
  >
    <div class="flex max-h-[90vh] w-full max-w-xl flex-col overflow-hidden rounded-2xl border border-slate-200 bg-white shadow-2xl">
      <!-- Header -->
      <div class="flex items-center justify-between border-b border-slate-100 bg-slate-50/50 px-6 py-4">
        <div class="flex items-center gap-3">
          <div class="flex h-10 w-10 items-center justify-center rounded-xl bg-slate-900 text-white shadow-xs">
            <Package class="h-5 w-5" />
          </div>
          <div>
            <h3 class="text-base font-bold text-slate-900">
              {{ product ? 'แก้ไขข้อมูลสินค้า' : 'เพิ่มสินค้าใหม่เข้าคลัง (B2B)' }}
            </h3>
            <p class="text-xs text-slate-500">กำหนดราคาทุน ราคาขาย บาร์โค้ด และสินค้าทดแทนอัตโนมัติ</p>
          </div>
        </div>
        <button
          @click="emit('close')"
          class="flex h-8 w-8 items-center justify-center rounded-lg text-slate-400 hover:bg-slate-100 hover:text-slate-700"
        >
          <X class="h-4 w-4" />
        </button>
      </div>

      <!-- Form Body -->
      <form @submit.prevent="handleSubmit" class="flex-1 overflow-y-auto p-6 space-y-4">
        <!-- Name & SKU -->
        <div class="grid grid-cols-1 gap-3 sm:grid-cols-3">
          <div class="sm:col-span-2">
            <label class="mb-1 block text-xs font-semibold text-slate-700">ชื่อสินค้า <span class="text-rose-500">*</span></label>
            <input
              v-model="name"
              type="text"
              required
              placeholder="เช่น กระดาษถ่ายเอกสาร Double A A4 80g"
              class="w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm text-slate-900 focus:border-blue-600 focus:ring-1 focus:ring-blue-600 focus:outline-none"
            />
          </div>
          <div>
            <label class="mb-1 block text-xs font-semibold text-slate-700">รหัส SKU</label>
            <input
              v-model="sku"
              type="text"
              placeholder="เว้นว่างเพื่อสร้างอัตโนมัติ"
              class="w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm text-slate-900 uppercase placeholder:normal-case focus:border-blue-600 focus:ring-1 focus:ring-blue-600 focus:outline-none"
            />
          </div>
        </div>

        <!-- Category Pills -->
        <div>
          <label class="mb-1.5 block text-xs font-semibold text-slate-700">หมวดหมู่สินค้า</label>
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

        <!-- Price, Cost Price, Profit Margin -->
        <div class="grid grid-cols-1 gap-3 sm:grid-cols-3">
          <div>
            <label class="mb-1 block text-xs font-semibold text-slate-700">
              ราคาขายปลีก/ส่ง (฿) <span class="text-rose-500">*</span>
            </label>
            <input
              v-model.number="unitPrice"
              type="number"
              min="1"
              step="0.01"
              required
              class="w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm font-semibold tabular-nums text-slate-900 focus:border-blue-600 focus:ring-1 focus:ring-blue-600 focus:outline-none"
            />
          </div>

          <div>
            <label class="mb-1 block text-xs font-semibold text-slate-700">
              ราคาทุนเฉลี่ย (฿)
            </label>
            <input
              v-model.number="costPrice"
              type="number"
              min="0"
              step="0.01"
              class="w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm font-semibold tabular-nums text-slate-900 focus:border-blue-600 focus:ring-1 focus:ring-blue-600 focus:outline-none"
            />
          </div>

          <div>
            <label class="mb-1 block text-xs font-semibold text-slate-700">
              อัตรากำไร (Margin)
            </label>
            <div class="flex h-[38px] items-center rounded-lg border border-slate-200 bg-slate-50 px-3 text-xs font-bold"
                 :class="profitMargin >= 20 ? 'text-emerald-700' : profitMargin >= 0 ? 'text-amber-700' : 'text-rose-700'">
              {{ profitMargin }}% กำไรขั้นต้น
            </div>
          </div>
        </div>

        <!-- Unit, Stock, Min Stock -->
        <div class="grid grid-cols-1 gap-3 sm:grid-cols-3">
          <div>
            <label class="mb-1 block text-xs font-semibold text-slate-700">หน่วยนับ</label>
            <input
              v-model="unit"
              type="text"
              list="unit-suggestions"
              placeholder="ชิ้น / กล่อง / รีม"
              class="w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm text-slate-900 focus:border-blue-600 focus:outline-none"
            />
            <datalist id="unit-suggestions">
              <option v-for="u in unitOptions" :key="u" :value="u" />
            </datalist>
          </div>

          <div v-if="!product">
            <label class="mb-1 block text-xs font-semibold text-slate-700">สต็อกเริ่มต้น</label>
            <input
              v-model.number="stock"
              type="number"
              min="0"
              class="w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm font-semibold tabular-nums text-slate-900 focus:border-blue-600 focus:outline-none"
            />
          </div>

          <div>
            <label class="mb-1 block text-xs font-semibold text-slate-700">จุดแจ้งเตือนขั้นต่ำ</label>
            <input
              v-model.number="minStock"
              type="number"
              min="0"
              class="w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm font-semibold tabular-nums text-slate-900 focus:border-blue-600 focus:outline-none"
            />
          </div>
        </div>

        <!-- Barcode & Supplier -->
        <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
          <div>
            <label class="mb-1 flex items-center gap-1 text-xs font-semibold text-slate-700">
              <Barcode class="h-3.5 w-3.5 text-slate-400" />
              บาร์โค้ด (Barcode / EAN-13)
            </label>
            <input
              v-model="barcode"
              type="text"
              placeholder="8851234567890"
              class="w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-xs text-slate-900 focus:border-blue-600 focus:outline-none"
            />
          </div>

          <div>
            <label class="mb-1 flex items-center gap-1 text-xs font-semibold text-slate-700">
              <Truck class="h-3.5 w-3.5 text-slate-400" />
              ผู้จัดจำหน่ายหลัก (Supplier)
            </label>
            <input
              v-model="supplier"
              type="text"
              placeholder="เช่น บจก. ซีพี ออลล์ / บมจ. บีเจซี"
              class="w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-xs text-slate-900 focus:border-blue-600 focus:outline-none"
            />
          </div>
        </div>

        <!-- Substitute SKU (When out of stock) -->
        <div>
          <label class="mb-1 flex items-center gap-1 text-xs font-semibold text-slate-700">
            <ArrowRightLeft class="h-3.5 w-3.5 text-indigo-500" />
            สินค้าทดแทนแนะนำ (เมื่อสินค้าชิ้นนี้หมดสต็อก)
          </label>
          <select
            v-model="substituteSku"
            class="w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-xs text-slate-900 focus:border-blue-600 focus:outline-none"
          >
            <option value="">-- ไม่ระบุสินค้าทดแทน --</option>
            <option v-for="sub in availableSubstitutes" :key="sub.id" :value="sub.sku">
              {{ sub.sku }} : {{ sub.name }} (คงเหลือ: {{ sub.stock }} {{ sub.unit }})
            </option>
          </select>
          <p class="mt-1 text-[11px] text-slate-500">
            เมื่อลูกค้าสั่งสินค้านี้แต่ของในคลังหมด บอท AI จะแนะนำสินค้านี้เป็นตัวเลือกแรกทันที
          </p>
        </div>

        <!-- Aliases for Chat Extraction -->
        <div>
          <label class="mb-1 block text-xs font-semibold text-slate-700">
            คำเรียกในแชท (คั่นด้วยเครื่องหมายจุลภาค ,)
          </label>
          <input
            v-model="aliases"
            type="text"
            placeholder="เช่น กระดาษ a4, a4 80g, ดับเบิ้ลเอ"
            class="w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-xs text-slate-900 focus:border-blue-600 focus:outline-none"
          />
        </div>

        <!-- Description -->
        <div>
          <label class="mb-1 block text-xs font-semibold text-slate-700">
            รายละเอียด / สเปกสินค้า
          </label>
          <textarea
            v-model="description"
            rows="2"
            placeholder="เช่น ขนาด 210 x 297 มม. ความหนา 80 แกรม บรรจุ 500 แผ่น/รีม"
            class="w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-xs text-slate-900 focus:border-blue-600 focus:outline-none"
          ></textarea>
        </div>

        <!-- Actions -->
        <div class="flex items-center justify-end gap-2 border-t border-slate-100 pt-4">
          <button
            type="button"
            @click="emit('close')"
            class="rounded-lg border border-slate-300 px-4 py-2 text-xs font-semibold text-slate-700 hover:bg-slate-50"
          >
            ยกเลิก
          </button>
          <button
            type="submit"
            :disabled="loading || !name.trim()"
            class="flex items-center gap-2 rounded-lg bg-slate-900 px-5 py-2 text-xs font-semibold text-white shadow-xs hover:bg-slate-800 disabled:opacity-50"
          >
            <template v-if="loading">
              <span class="inline-block h-3.5 w-3.5 animate-spin rounded-full border-2 border-white border-t-transparent"></span>
              กำลังบันทึก...
            </template>
            <template v-else>
              <Package class="h-4 w-4" />
              {{ product ? 'บันทึกการแก้ไข' : 'เพิ่มสินค้าเข้าคลัง' }}
            </template>
          </button>
        </div>
      </form>
    </div>
  </div>
</template>
