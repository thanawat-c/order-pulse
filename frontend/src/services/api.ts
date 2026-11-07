import type {
  ConfirmOrderPayload,
  DashboardStats,
  Order,
  ParseOrderResult,
  Product,
} from '../types/order'

const API_BASE = import.meta.env.VITE_API_BASE_URL || '/api/v1'

async function request<T>(path: string, options?: RequestInit): Promise<T> {
  const res = await fetch(`${API_BASE}${path}`, {
    headers: {
      'Content-Type': 'application/json',
      ...(options?.headers || {}),
    },
    ...options,
  })
  const data = await res.json().catch(() => ({}))
  if (!res.ok) {
    throw new Error(data.error || `HTTP error ${res.status}`)
  }
  return data as T
}

export const api = {
  getStats(): Promise<DashboardStats> {
    return request<DashboardStats>('/stats')
  },

  async getProducts(search = '', category = ''): Promise<Product[]> {
    const params = new URLSearchParams()
    if (search) params.set('search', search)
    if (category && category !== 'ALL') params.set('category', category)
    const q = params.toString() ? `?${params.toString()}` : ''
    const res = await request<{ products: Product[] }>(`/products${q}`)
    return res.products
  },

  async restockProduct(productId: number, addQuantity: number, reason = 'Manual Restock'): Promise<Product> {
    const res = await request<{ product: Product }>(`/products/${productId}/stock`, {
      method: 'PATCH',
      body: JSON.stringify({ add_quantity: addQuantity, reason }),
    })
    return res.product
  },

  parseChatOrder(rawChatText: string): Promise<ParseOrderResult> {
    return request<ParseOrderResult>('/orders/parse', {
      method: 'POST',
      body: JSON.stringify({ raw_chat_text: rawChatText }),
    })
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
    return res.orders
  },

  resetDemoData(): Promise<{ message: string }> {
    return request<{ message: string }>('/products/reset-demo', {
      method: 'POST',
    })
  },
}
