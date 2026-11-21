import type { AuditLog, Order, ParseOrderResult, Product, StockMovement } from '../types/order'

function formatMoney(val: number): string {
  return new Intl.NumberFormat('th-TH', {
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  }).format(val || 0)
}

export function buildLineDraftSummary(draft: ParseOrderResult): string {
  const lines: string[] = [
    `[สรุปรายการสั่งซื้อ - OrderPulse]`,
    `ลูกค้า: ${draft.customer_name}${draft.customer_company ? ` (${draft.customer_company})` : ''}`,
    `────────────────────`,
  ]

  draft.items.forEach((item, idx) => {
    const statusText =
      item.stock_status === 'IN_STOCK'
        ? 'พร้อมส่ง'
        : `สต็อกมี ${item.available_stock} ${item.matched_product.unit}`
    lines.push(
      `${idx + 1}. ${item.matched_product.name} (${item.matched_product.sku})`,
      `   จำนวน: ${item.requested_qty} ${item.matched_product.unit} × ฿${formatMoney(item.matched_product.unit_price)} = ฿${formatMoney(item.line_total)} [${statusText}]`
    )
  })

  lines.push(
    `────────────────────`,
    `ยอดรวมก่อนภาษี: ฿${formatMoney(draft.sub_total)}`,
    `ภาษีมูลค่าเพิ่ม (VAT 7%): ฿${formatMoney(draft.vat_amount)}`,
    `ยอดชำระสุทธิ: ฿${formatMoney(draft.grand_total)} บาท`,
    `────────────────────`,
    `สถานที่จัดส่ง: ${draft.shipping_address || 'ตามที่อยู่ในระบบ'}`,
    draft.needs_tax_invoice ? `ใบกำกับภาษี: ${draft.tax_id || 'แจ้งเลขผู้เสียภาษีเพิ่มเติม'}` : '',
    `กรุณาตรวจสอบความถูกต้องของรายการและพิมพ์ "ยืนยัน" เพื่อทำการล็อกสต็อกสินค้าครับ`
  )

  return lines.filter(Boolean).join('\n')
}

export function buildLineOrderSummary(order: Order): string {
  const lines: string[] = [
    order.status === 'CANCELLED'
      ? `[แจ้งเตือน] ยกเลิกใบสั่งซื้อและคืนสต็อกแล้ว`
      : `[ใบยืนยันคำสั่งซื้อ] บันทึกและล็อกสต็อกเรียบร้อยแล้ว`,
    `เลขที่เอกสาร: ${order.order_number}`,
    `ลูกค้า: ${order.customer_name}${order.customer_company ? ` (${order.customer_company})` : ''}`,
    `────────────────────`,
  ]

  order.items.forEach((item, idx) => {
    lines.push(
      `${idx + 1}. ${item.product_name} (${item.sku})`,
      `   ${item.quantity} ${item.unit} × ฿${formatMoney(item.unit_price)} = ฿${formatMoney(item.line_total)}`
    )
  })

  lines.push(
    `────────────────────`,
    `รวมมูลค่าสินค้า: ฿${formatMoney(order.sub_total)}`,
    `VAT 7%: ฿${formatMoney(order.vat_amount)}`,
    `ยอดสุทธิ: ฿${formatMoney(order.grand_total)} บาท`,
    `────────────────────`,
    `สถานที่จัดส่ง: ${order.shipping_address || 'ตามที่อยู่ในระบบ'}`,
    order.tax_id ? `เลขประจำตัวผู้เสียภาษี: ${order.tax_id}` : '',
    order.notes ? `หมายเหตุ: ${order.notes}` : ''
  )

  return lines.filter(Boolean).join('\n')
}

function downloadCsvFile(filename: string, headers: string[], rows: (string | number)[][]) {
  const escapeCell = (val: string | number) => {
    const str = String(val ?? '').replace(/"/g, '""')
    return `"${str}"`
  }

  const csvContent = [
    headers.map(escapeCell).join(','),
    ...rows.map((r) => r.map(escapeCell).join(',')),
  ].join('\r\n')

  // Prepend UTF-8 BOM so Microsoft Excel renders Thai characters properly
  const blob = new Blob(['\uFEFF' + csvContent], { type: 'text/csv;charset=utf-8;' })
  const url = URL.createObjectURL(blob)
  const link = document.createElement('a')
  link.href = url
  link.setAttribute('download', filename)
  document.body.appendChild(link)
  link.click()
  document.body.removeChild(link)
  URL.revokeObjectURL(url)
}

export function exportProductsToCsv(products: Product[]) {
  const headers = [
    'SKU',
    'ชื่อสินค้า',
    'หมวดหมู่',
    'หน่วยนับ',
    'ราคาต่อหน่วย (THB)',
    'สต็อกคงเหลือ',
    'เกณฑ์สต็อกขั้นต่ำ',
    'คำพ้องในแชท (Aliases)',
  ]
  const rows = products.map((p) => [
    p.sku,
    p.name,
    p.category,
    p.unit,
    p.unit_price.toFixed(2),
    p.stock,
    p.min_stock,
    p.aliases,
  ])
  downloadCsvFile(`orderpulse-inventory-${new Date().toISOString().slice(0, 10)}.csv`, headers, rows)
}

export function exportOrdersToCsv(orders: Order[]) {
  const headers = [
    'เลขที่ใบสั่งซื้อ',
    'สถานะคำสั่งซื้อ',
    'สถานะชำระเงิน',
    'วันที่สร้าง',
    'ช่องทาง',
    'ชื่อลูกค้า',
    'บริษัท/ร้านค้า',
    'เบอร์โทร',
    'เลขผู้เสียภาษี',
    'ยอดก่อนภาษี (THB)',
    'VAT 7% (THB)',
    'ยอดสุทธิ (THB)',
    'จำนวนรายการสินค้า',
    'Idempotency Key',
  ]
  const rows = orders.map((o) => [
    o.order_number,
    o.status === 'CONFIRMED' ? 'ยืนยันแล้ว' : o.status === 'CANCELLED' ? 'ยกเลิกแล้ว' : o.status,
    o.payment_status === 'PAID'
      ? 'ชำระเงินแล้ว'
      : o.payment_status === 'SLIP_UPLOADED'
      ? 'แจ้งโอนแล้ว (รอตรวจสลิป)'
      : o.payment_status === 'CREDIT'
      ? 'เครดิต 30 วัน'
      : 'รอชำระเงิน',
    o.created_at,
    o.source_channel,
    o.customer_name,
    o.customer_company || '-',
    o.customer_phone || '-',
    o.tax_id || '-',
    o.sub_total.toFixed(2),
    o.vat_amount.toFixed(2),
    o.grand_total.toFixed(2),
    o.items?.length || 0,
    o.idempotency_key,
  ])
  downloadCsvFile(`orderpulse-orders-${new Date().toISOString().slice(0, 10)}.csv`, headers, rows)
}

export function exportStockMovementsToCsv(
  movements: StockMovement[],
  getUnit?: (sku?: string, name?: string) => string
) {
  const headers = [
    'วัน-เวลา',
    'รหัส SKU',
    'ชื่อสินค้า',
    'ประเภทรายการ',
    'จำนวนที่เปลี่ยน',
    'หน่วยนับ',
    'คงเหลือหลังปรับ',
    'เลขอ้างอิง',
    'รายการ/หมายเหตุ',
    'ผู้ดำเนินการ',
  ]
  const formatDocType = (docType?: string, changeQty?: number) => {
    if (docType === 'ORDER_DEDUCTION') return 'ตัดสต็อก (ขาย)'
    if (docType === 'RESTOCK_REVERSAL') return 'คืนสต็อก'
    if (docType === 'INITIAL_INVENTORY') return 'สต็อกตั้งต้น'
    if (docType === 'GOODS_RECEIPT') return 'รับเข้าคลัง'
    return (changeQty || 0) < 0 ? 'ตัดสต็อก (ขาย)' : 'รับเข้าคลัง'
  }

  const formatReason = (reason?: string) => {
    if (!reason) return '-'
    if (reason === 'Order Confirmed' || reason.toLowerCase() === 'order confirmed') {
      return 'ตัดสต็อกจากการยืนยันคำสั่งซื้อ'
    }
    return reason
  }

  const rows = movements.map((m) => [
    m.created_at,
    m.sku || '-',
    m.product_name,
    formatDocType(m.doc_type, m.change_qty),
    m.change_qty,
    getUnit ? getUnit(m.sku, m.product_name) : 'ชิ้น',
    m.balance_after,
    m.reference_id || '-',
    formatReason(m.reason),
    m.inspector || '-',
  ])
  downloadCsvFile(`orderpulse-stock-movements-${new Date().toISOString().slice(0, 10)}.csv`, headers, rows)
}

export function exportAuditLogsToCsv(logs: AuditLog[]) {
  const headers = [
    'วัน-เวลา',
    'ผู้ดำเนินการ',
    'อีเมลผู้ใช้',
    'บทบาท/สิทธิ์',
    'กิจกรรม',
    'หมวดหมู่',
    'รหัส/เลขอ้างอิง',
    'รายละเอียดการทำงาน',
    'IP Address',
  ]
  const rows = logs.map((l) => [
    l.created_at,
    l.user_name,
    l.user_email,
    l.user_role,
    l.action_name,
    l.entity_type,
    l.entity_id || '-',
    l.details,
    l.ip_address || '-',
  ])
  downloadCsvFile(`orderpulse-audit-logs-${new Date().toISOString().slice(0, 10)}.csv`, headers, rows)
}
