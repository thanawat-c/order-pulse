import type {
  AuditLog,
  AuthUser,
  ChatMessage,
  ConfirmOrderPayload,
  DashboardStats,
  Order,
  ParseOrderResult,
  Product,
  RestockInput,
  RolePermission,
} from '../types/order'

const API_BASE = (import.meta as any).env?.VITE_API_BASE_URL || '/api/v1'
const TOKEN_KEY = 'orderpulse_jwt'
const USER_KEY = 'orderpulse_user'

let unauthorizedHandler: (() => void) | null = null

export function setOnUnauthorized(cb: () => void) {
  unauthorizedHandler = cb
}

export function getStoredToken(): string | null {
  return localStorage.getItem(TOKEN_KEY)
}

export function getStoredUser(): AuthUser | null {
  const raw = localStorage.getItem(USER_KEY)
  if (!raw) return null
  try {
    return JSON.parse(raw) as AuthUser
  } catch {
    return null
  }
}

export function clearStoredAuth() {
  localStorage.removeItem(TOKEN_KEY)
  localStorage.removeItem(USER_KEY)
}

async function request<T>(path: string, options?: RequestInit): Promise<T> {
  const token = getStoredToken()
  const headers: Record<string, string> = {
    'Content-Type': 'application/json',
    ...((options?.headers as Record<string, string>) || {}),
  }
  if (token) {
    headers['Authorization'] = `Bearer ${token}`
  }

  const res = await fetch(`${API_BASE}${path}`, {
    ...options,
    headers,
  })
  const data = await res.json().catch(() => ({}))
  if (res.status === 401 && path !== '/auth/login') {
    clearStoredAuth()
    if (unauthorizedHandler) unauthorizedHandler()
  }
  if (!res.ok) {
    throw new Error(data.error || `HTTP error ${res.status}`)
  }
  return data as T
}

export const api = {
  async login(email: string, password: string): Promise<{ token: string; user: AuthUser; permissions?: RolePermission }> {
    const res = await request<{ token: string; user: AuthUser; permissions?: RolePermission }>('/auth/login', {
      method: 'POST',
      body: JSON.stringify({ email, password }),
    })
    const userWithPerms = { ...res.user, permissions: res.permissions }
    localStorage.setItem(TOKEN_KEY, res.token)
    localStorage.setItem(USER_KEY, JSON.stringify(userWithPerms))
    return { ...res, user: userWithPerms }
  },

  logout() {
    clearStoredAuth()
  },

  async getCurrentUser(): Promise<{ user: AuthUser; permissions?: RolePermission }> {
    return request<{ user: AuthUser; permissions?: RolePermission }>('/auth/me')
  },

  async getStats(): Promise<DashboardStats> {
    const res = await request<DashboardStats>('/stats')
    return {
      ...res,
      recent_movements: res.recent_movements || [],
    }
  },

  async getProducts(search = '', category = ''): Promise<Product[]> {
    const params = new URLSearchParams()
    if (search) params.set('search', search)
    if (category && category !== 'ALL') params.set('category', category)
    const q = params.toString() ? `?${params.toString()}` : ''
    const res = await request<{ products: Product[] }>(`/products${q}`)
    return res.products || []
  },

  async createProduct(payload: {
    sku?: string
    name: string
    category?: string
    unit?: string
    unit_price: number
    cost_price?: number
    stock: number
    min_stock?: number
    barcode?: string
    supplier?: string
    substitute_sku?: string
    aliases?: string
    description?: string
  }): Promise<Product> {
    const res = await request<{ product: Product }>('/products', {
      method: 'POST',
      body: JSON.stringify(payload),
    })
    return res.product
  },

  async updateProduct(
    productId: number,
    payload: {
      sku?: string
      name: string
      category?: string
      unit?: string
      unit_price: number
      cost_price?: number
      min_stock?: number
      barcode?: string
      supplier?: string
      substitute_sku?: string
      aliases?: string
      description?: string
    }
  ): Promise<Product> {
    const res = await request<{ product: Product }>(`/products/${productId}`, {
      method: 'PUT',
      body: JSON.stringify(payload),
    })
    return res.product
  },

  async restockProduct(productId: number, input: RestockInput | number, defaultReason = 'Manual Restock'): Promise<Product> {
    const payload = typeof input === 'number'
      ? { add_quantity: input, reason: defaultReason }
      : {
          add_quantity: input.quantity,
          cost_price: input.cost_price,
          supplier: input.supplier,
          po_number: input.po_number,
          batch_no: input.batch_no,
          inspector: input.inspector,
          reason: input.reason || defaultReason,
        }
    const res = await request<{ product: Product }>(`/products/${productId}/stock`, {
      method: 'PATCH',
      body: JSON.stringify(payload),
    })
    return res.product
  },

  async getRolePermissions(): Promise<RolePermission[]> {
    const res = await request<{ permissions: RolePermission[] }>('/permissions')
    return res.permissions || []
  },

  async updateRolePermission(role: string, payload: Partial<RolePermission>): Promise<RolePermission> {
    const res = await request<{ permission: RolePermission }>(`/permissions/${role}`, {
      method: 'PUT',
      body: JSON.stringify(payload),
    })
    return res.permission
  },

  async getUsers(): Promise<AuthUser[]> {
    const res = await request<{ users: AuthUser[] }>('/users')
    return res.users || []
  },

  async updateUserRole(userId: number, role: string): Promise<AuthUser> {
    const res = await request<{ user: AuthUser }>(`/users/${userId}/role`, {
      method: 'PATCH',
      body: JSON.stringify({ role }),
    })
    return res.user
  },

  async createUser(payload: { full_name: string; email: string; password: string; role: string }): Promise<AuthUser> {
    const res = await request<{ user: AuthUser }>('/users', {
      method: 'POST',
      body: JSON.stringify(payload),
    })
    return res.user
  },

  async deleteUser(userId: number): Promise<void> {
    await request(`/users/${userId}`, {
      method: 'DELETE',
    })
  },

  async getAuditLogs(params?: { entity_type?: string; search?: string; limit?: number; offset?: number }): Promise<{ logs: AuditLog[]; total: number }> {
    const query = new URLSearchParams()
    if (params?.entity_type && params.entity_type !== 'ALL') query.set('entity_type', params.entity_type)
    if (params?.search) query.set('search', params.search)
    if (params?.limit) query.set('limit', String(params.limit))
    if (params?.offset) query.set('offset', String(params.offset))
    const qStr = query.toString()
    const url = `/audit-logs${qStr ? '?' + qStr : ''}`
    return request<{ logs: AuditLog[]; total: number }>(url)
  },

  async parseChatOrder(rawChatText: string): Promise<ParseOrderResult> {
    const res = await request<ParseOrderResult>('/orders/parse', {
      method: 'POST',
      body: JSON.stringify({ raw_chat_text: rawChatText }),
    })
    return {
      ...res,
      items: res.items || [],
    }
  },

  confirmOrder(payload: ConfirmOrderPayload): Promise<{ order: Order; idempotent_hit: boolean }> {
    return request<{ order: Order; idempotent_hit: boolean }>('/orders/confirm', {
      method: 'POST',
      headers: {
        'Idempotency-Key': payload.idempotency_key,
      },
      body: JSON.stringify(payload),
    })
  },

  async getOrders(): Promise<Order[]> {
    const res = await request<{ orders: Order[] }>('/orders')
    return (res.orders || []).map((o) => ({
      ...o,
      items: o.items || [],
    }))
  },

  async cancelOrder(orderId: number, reason = 'ยกเลิกบิลและคืนสต็อกโดยแอดมิน'): Promise<Order> {
    const res = await request<{ order: Order }>(`/orders/${orderId}/cancel`, {
      method: 'POST',
      body: JSON.stringify({ reason }),
    })
    return {
      ...res.order,
      items: res.order.items || [],
    }
  },

  async updateOrderPayment(
    orderId: number,
    payload: { payment_status: string; payment_method?: string; payment_ref?: string }
  ): Promise<Order> {
    const res = await request<{ order: Order }>(`/orders/${orderId}/payment`, {
      method: 'PATCH',
      body: JSON.stringify(payload),
    })
    return {
      ...res.order,
      items: res.order.items || [],
    }
  },

  resetDemoData(): Promise<{ message: string }> {
    return request<{ message: string }>('/products/reset-demo', {
      method: 'POST',
    })
  },

  async getInboxMessages(): Promise<ChatMessage[]> {
    const res = await request<{ messages: ChatMessage[] }>('/inbox')
    return res.messages || []
  },

  async updateInboxMessage(id: number, rawText: string): Promise<ChatMessage> {
    const res = await request<{ message: ChatMessage }>(`/inbox/${id}`, {
      method: 'PUT',
      body: JSON.stringify({ raw_text: rawText }),
    })
    return res.message
  },

  async cancelInboxMessage(id: number): Promise<ChatMessage> {
    const res = await request<{ message: ChatMessage }>(`/inbox/${id}/cancel`, {
      method: 'POST',
    })
    return res.message
  },

  async reopenInboxMessage(id: number): Promise<ChatMessage> {
    const res = await request<{ message: ChatMessage }>(`/inbox/${id}/reopen`, {
      method: 'POST',
    })
    return res.message
  },

  async notifyDraftToLine(id: number): Promise<{ message: string }> {
    return request<{ message: string }>(`/inbox/${id}/notify-draft`, {
      method: 'POST',
    })
  },

  async sendWebhookMessage(payload: {
    sender_name?: string
    channel?: string
    text: string
  }): Promise<ChatMessage> {
    const res = await request<{ message: ChatMessage }>('/webhooks/line', {
      method: 'POST',
      body: JSON.stringify(payload),
    })
    return res.message
  },
}
