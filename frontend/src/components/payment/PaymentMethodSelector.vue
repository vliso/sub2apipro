<template>
  <div>
    <label class="mb-2.5 block text-xs font-semibold uppercase tracking-wider text-gray-900 dark:text-white">
      {{ t('payment.paymentMethod') }}
    </label>
    <div
      data-testid="payment-method-grid"
      class="grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-3"
    >
      <button
        v-for="method in sortedMethods"
        :key="optionKey(method)"
        type="button"
        :title="methodLabel(method)"
        :disabled="!method.available"
        :class="[
          'relative flex min-h-[64px] min-w-0 items-center justify-between gap-3 rounded-xl border px-4 py-3 text-left transition-all',
          !method.available
            ? 'cursor-not-allowed border-gray-200 bg-gray-50 opacity-50 dark:border-dark-800 dark:bg-dark-900/50'
            : selected === optionKey(method)
              ? 'border-gray-950 bg-gray-50 shadow-[inset_0_0_0_1px_#09090b] dark:border-white dark:bg-dark-800 dark:shadow-[inset_0_0_0_1px_#ffffff]'
              : 'border-gray-200 bg-white text-gray-700 hover:border-gray-400 dark:border-dark-700 dark:bg-dark-900 dark:text-dark-200 dark:hover:border-dark-500',
        ]"
        @click="method.available && emit('select', optionKey(method))"
      >
        <span class="flex min-w-0 items-center gap-3">
          <span
            class="flex h-9 w-9 shrink-0 items-center justify-center rounded-lg border border-gray-200/80 bg-white p-1.5 dark:border-dark-700 dark:bg-dark-950"
          >
            <img :src="methodIcon(method.type)" :alt="methodLabel(method)" class="h-full w-full object-contain" />
          </span>
          <span class="flex min-w-0 flex-col leading-tight">
            <span data-testid="payment-method-label" class="truncate text-sm font-semibold text-gray-900 dark:text-white">
              {{ methodLabel(method) }}
            </span>
            <span
              v-if="method.fee_rate > 0"
              class="mt-0.5 font-mono text-[11px] text-gray-500 dark:text-dark-400"
            >
              {{ t('payment.fee') }} {{ method.fee_rate }}%
            </span>
            <span
              v-else
              class="mt-0.5 text-[11px] text-gray-400 dark:text-dark-500"
            >
              0% {{ t('payment.fee') }}
            </span>
          </span>
        </span>

        <!-- Selection Indicator Circle -->
        <span
          class="flex h-4 w-4 shrink-0 items-center justify-center rounded-full border transition-colors"
          :class="
            selected === optionKey(method)
              ? 'border-gray-950 bg-gray-950 text-white dark:border-white dark:bg-white dark:text-gray-950'
              : 'border-gray-300 dark:border-dark-600'
          "
        >
          <svg v-if="selected === optionKey(method)" class="h-2.5 w-2.5" viewBox="0 0 12 12" fill="none" stroke="currentColor" stroke-width="2">
            <path stroke-linecap="round" stroke-linejoin="round" d="M2.5 6.5 5 9l4.5-6" />
          </svg>
        </span>
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { METHOD_ORDER, isBuiltInAlipayMethod, isBuiltInWxpayMethod } from './providerConfig'
import alipayIcon from '@/assets/icons/alipay.svg'
import wxpayIcon from '@/assets/icons/wxpay.svg'
import qqpayIcon from '@/assets/icons/qqpay.svg'
import stripeIcon from '@/assets/icons/stripe.svg'
import airwallexIcon from '@/assets/icons/airwallex.svg'
import paymentIcon from '@/assets/icons/payment.svg'

export interface PaymentMethodOption {
  key?: string
  provider_instance_id?: number
  type: string
  display_name?: string
  fee_rate: number
  available: boolean
}

const props = withDefaults(defineProps<{
  methods: PaymentMethodOption[]
  selected: string
  preserveOrder?: boolean
}>(), {
  preserveOrder: false,
})

const emit = defineEmits<{
  select: [key: string]
}>()

const { t } = useI18n()

const METHOD_ICONS: Record<string, string> = {
  alipay: alipayIcon,
  wxpay: wxpayIcon,
  qqpay: qqpayIcon,
  qq: qqpayIcon,
  stripe: stripeIcon,
  airwallex: airwallexIcon,
  credit_card: paymentIcon,
}

function optionKey(method: PaymentMethodOption): string {
  return method.key || method.type
}

const sortedMethods = computed(() => {
  if (props.preserveOrder || props.methods.some(m => Boolean(m.key || m.provider_instance_id))) {
    return [...props.methods]
  }
  const order: readonly string[] = METHOD_ORDER
  return [...props.methods].sort((a, b) => {
    const ai = order.indexOf(a.type)
    const bi = order.indexOf(b.type)
    return (ai === -1 ? 999 : ai) - (bi === -1 ? 999 : bi)
  })
})

function methodIcon(type: string): string {
  if (isBuiltInAlipayMethod(type)) return METHOD_ICONS.alipay
  if (isBuiltInWxpayMethod(type)) return METHOD_ICONS.wxpay
  if (type === 'qqpay' || type === 'qq') return METHOD_ICONS.qqpay
  if (type === 'airwallex') return METHOD_ICONS.airwallex
  return METHOD_ICONS[type] || paymentIcon
}

function methodLabel(method: PaymentMethodOption): string {
  return method.display_name || t(`payment.methods.${method.type}`, method.type)
}
</script>
