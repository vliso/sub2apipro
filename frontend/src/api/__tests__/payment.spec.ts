import { beforeEach, describe, expect, expectTypeOf, it, vi } from 'vitest'

const { get, post } = vi.hoisted(() => ({
  get: vi.fn(),
  post: vi.fn(),
}))

vi.mock('@/api/client', () => ({
  apiClient: {
    get,
    post,
  },
}))

import { paymentAPI } from '@/api/payment'

describe('payment api', () => {
  beforeEach(() => {
    get.mockReset()
    post.mockReset()
    get.mockResolvedValue({ data: {} })
    post.mockResolvedValue({ data: {} })
  })

  it('keeps legacy public out_trade_no verification for upgrade compatibility', async () => {
    const { data } = await paymentAPI.verifyOrderPublic('legacy-order-no')
    expectTypeOf(data).toHaveProperty('paid')
    expectTypeOf(data).not.toHaveProperty('order_type')

    expect(post).toHaveBeenCalledWith('/payment/public/orders/verify', {
      out_trade_no: 'legacy-order-no',
    })
  })

  it('keeps signed public resume-token resolve endpoint', async () => {
    const { data } = await paymentAPI.resolveOrderPublicByResumeToken('resume-token-123')
    expectTypeOf(data.order_type).toEqualTypeOf<'balance' | 'subscription'>()
    expectTypeOf(data.currency).toEqualTypeOf<string>()
    expectTypeOf(data.refund_requested_by).toEqualTypeOf<string | undefined>()
    expectTypeOf(data).not.toHaveProperty('user_id')
    expectTypeOf(data).not.toHaveProperty('paid')

    expect(post).toHaveBeenCalledWith('/payment/public/orders/resolve', {
      resume_token: 'resume-token-123',
    })
  })
})
