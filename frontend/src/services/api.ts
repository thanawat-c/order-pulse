import type {
  ChatMessage,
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
    stock: number
    aliases?: string
  }): Promise<Product> {
    const res = await request<{ product: Product }>('/products', {
      method: 'POST',
      body: JSON.stringify(payload),
    })
    return res.product
  },

  async restockProduct(productId: number, addQuantity: number, reason = 'Manual Restock'): Promise<Product> {
    const res = await request<{ product: Product }>(`/products/${productId}/stock`, {
      method: 'PATCH',
      body: JSON.stringify({ add_quantity: addQuantity, reason }),
    })
    return res.product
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

  resetDemoData(): Promise<{ message: string }> {
    return request<{ message: string }>('/products/reset-demo', {
      method: 'POST',
    })
  },

  async getInboxMessages(): Promise<ChatMessage[]> {
    const res = await request<{ messages: ChatMessage[] }>('/inbox')
    return res.messages || []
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
