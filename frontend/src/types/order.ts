export interface Product {
  id: number
  sku: string
  name: string
  category: string
  unit: string
  unit_price: number
  cost_price?: number
  stock: number
  min_stock: number
  barcode?: string
  supplier?: string
  substitute_sku?: string
  aliases: string
  description: string
  updated_at: string
}

export interface ParsedOrderItem {
  original_text: string
  requested_qty: number
  matched_product: Product
  match_confidence: number
  match_reason: string
  stock_status: 'IN_STOCK' | 'INSUFFICIENT_STOCK' | 'OUT_OF_STOCK'
  available_stock: number
  line_total: number
  substitute_product?: Product
}

export interface ToolCallTrace {
  tool_name: string
  args: Record<string, unknown>
  success: boolean
  summary: string
  duration_ms: number
}

export interface GuardrailReport {
  status: 'PASS' | 'WARN' | 'BLOCKED'
  blocked: boolean
  flags?: string[]
  warnings?: string[]
  requires_hitl: boolean
}

export interface ParseOrderResult {
  customer_name: string
  customer_company: string
  customer_phone: string
  shipping_address: string
  tax_id: string
  needs_tax_invoice: boolean
  notes: string
  items: ParsedOrderItem[]
  unmatched_items?: string[]
  sub_total: number
  vat_amount: number
  grand_total: number
  extraction_engine: string
  extraction_latency_ms: number
  has_stock_warnings: boolean
  overall_confidence: number
  agent_turns?: number
  tool_calls?: ToolCallTrace[]
  guardrail?: GuardrailReport
}

export interface OrderItem {
  id: number
  order_id: number
  product_id: number
  sku: string
  product_name: string
  unit: string
  quantity: number
  unit_price: number
  line_total: number
  original_raw_text: string
  match_confidence: number
}

export interface Order {
  id: number
  order_number: string
  idempotency_key: string
  customer_name: string
  customer_company: string
  customer_phone: string
  shipping_address: string
  tax_id: string
  needs_tax_invoice: boolean
  source_channel: string
  raw_chat_text: string
  extraction_engine: string
  extraction_latency_ms: number
  sub_total: number
  vat_amount: number
  grand_total: number
  status: string
  payment_status?: 'UNPAID' | 'SLIP_UPLOADED' | 'PAID' | 'CREDIT' | string
  payment_method?: 'TRANSFER' | 'CREDIT_30D' | 'COD' | string
  payment_ref?: string
  paid_at?: string | null
  notes: string
  items: OrderItem[]
  created_at: string
}

export interface StockMovement {
  id: number
  product_id: number
  sku: string
  product_name: string
  change_qty: number
  balance_after: number
  cost_price?: number
  supplier?: string
  batch_no?: string
  inspector?: string
  doc_type?: string
  reason: string
  reference_id: string
  created_at: string
}

export interface RolePermission {
  role: string
  role_name: string
  description: string
  can_cancel_orders: boolean
  can_manage_inventory: boolean
  can_confirm_payment: boolean
  can_export_data: boolean
  updated_at?: string
}

export interface RestockInput {
  quantity: number
  cost_price?: number
  supplier?: string
  po_number?: string
  batch_no?: string
  inspector?: string
  reason?: string
}

export interface DashboardStats {
  total_orders: number
  total_revenue: number
  total_products: number
  low_stock_count: number
  out_of_stock_count: number
  avg_confidence: number
  avg_latency_ms: number
  estimated_minutes_saved: number
  recent_movements: StockMovement[]
}

export interface ConfirmOrderPayload {
  idempotency_key: string
  inbox_message_id?: number
  customer_name: string
  customer_company: string
  customer_phone: string
  shipping_address: string
  tax_id: string
  needs_tax_invoice: boolean
  source_channel: string
  raw_chat_text: string
  extraction_engine: string
  extraction_latency_ms: number
  payment_method?: string
  notes: string
  items: {
    product_id: number
    quantity: number
    original_raw_text: string
    match_confidence: number
  }[]
}

export interface ChatMessage {
  id: number
  sender_name: string
  line_user_id?: string
  channel: string
  raw_text: string
  status: 'PENDING' | 'PROCESSED' | 'CANCELLED'
  order_number: string
  created_at: string
}

export interface AuthUser {
  id: number
  email: string
  full_name: string
  role: string
  permissions?: RolePermission
}

export interface AuditLog {
  id: number
  user_id: number
  user_name: string
  user_email: string
  user_role: string
  action: string
  action_name: string
  entity_type: string
  entity_id: string
  details: string
  ip_address: string
  created_at: string
}
