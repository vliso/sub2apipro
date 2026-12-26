<template>
  <div class="space-y-4">
    <!-- Quick amounts -->
    <div>
      <div class="mb-2.5 flex items-center justify-between gap-2">
        <label class="text-xs font-semibold uppercase tracking-wider text-gray-900 dark:text-white">
          {{ t('payment.quickAmounts') }}
        </label>
        <span class="font-mono text-[11px] text-gray-400 dark:text-dark-400">
          {{ currencyCode }}
        </span>
      </div>

      <div class="grid grid-cols-2 gap-2.5 sm:grid-cols-4">
        <button
          v-for="amt in filteredAmounts"
          :key="amt"
          type="button"
          :class="[
            'group relative flex min-h-[68px] flex-col items-start justify-between rounded-xl border px-3.5 py-2.5 text-left transition-all',
            modelValue === amt
              ? 'border-gray-950 bg-gray-50 shadow-[inset_0_0_0_1px_#09090b] dark:border-white dark:bg-dark-800 dark:shadow-[inset_0_0_0_1px_#ffffff]'
              : quoteFor(amt).percent > 0
                ? 'border-emerald-300/80 bg-white hover:border-gray-400 dark:border-emerald-500/35 dark:bg-dark-900 dark:hover:border-dark-500'
                : 'border-gray-200 bg-white hover:border-gray-400 dark:border-dark-700 dark:bg-dark-900 dark:hover:border-dark-500',
          ]"
          :data-testid="`quick-amount-${amt}`"
          @click="selectAmount(amt)"
        >
          <!-- Bonus / Discount Pill -->
          <span
            v-if="quoteFor(amt).percent > 0"
            class="pointer-events-none absolute -top-2 right-2.5 z-10 inline-flex items-center rounded-full bg-emerald-600 px-2 py-0.5 font-mono text-[10px] font-semibold leading-none text-white shadow-xs dark:bg-emerald-500 dark:text-gray-950"
            data-testid="quick-amount-bonus-badge"
          >
            {{ badgeText(amt) }}
          </span>

          <span class="vsve-mono-num font-mono text-lg font-semibold tracking-tight text-gray-950 dark:text-white">
            {{ currencySymbol }}{{ amt }}
          </span>

          <span
            v-if="showSecondLine"
            :class="[
              'vsve-mono-num mt-1 block truncate font-mono text-[11px] leading-tight',
              quoteFor(amt).percent > 0
                ? 'font-medium text-emerald-700 dark:text-emerald-300'
                : 'text-gray-400 dark:text-dark-400',
            ]"
            data-testid="quick-amount-credited"
          >
            {{ secondLine(amt) }}
          </span>
          <span
            v-else
            class="mt-1 block text-[11px] leading-tight text-gray-400 dark:text-dark-500"
          >
            {{ modelValue === amt ? '✓' : '·' }} {{ currencyCode }}
          </span>
        </button>
      </div>
    </div>

    <!-- Custom Amount Input -->
    <div>
      <label class="mb-1.5 block text-xs font-medium text-gray-500 dark:text-dark-400">
        {{ t('payment.customAmount') }}
      </label>
      <div class="relative">
        <span class="pointer-events-none absolute left-3.5 top-1/2 -translate-y-1/2 font-mono text-sm font-medium text-gray-400 dark:text-dark-400">
          {{ currencySymbol }}
        </span>
        <input
          type="text"
          inputmode="decimal"
          :value="customText"
          :placeholder="placeholderText"
          class="input h-10 w-full rounded-xl pl-8 pr-4 font-mono text-sm"
          @input="handleInput"
        />
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import type { RechargeBonusTier } from '@/types/payment'
import { formatRechargeBonusNumber, quoteRechargeBonus, type RechargeBonusMode } from '@/utils/rechargeBonus'
import { currencySymbol as symbolFor, formatPaymentAmount, normalizePaymentCurrency, paymentCurrencyFractionDigits } from './currency'

const props = withDefaults(defineProps<{
  amounts?: number[]
  modelValue: number | null
  min?: number
  max?: number
  /** 充值优惠阶梯（按 min_amount 升序）；为空时不显示价签与第二行 */
  bonusTiers?: RechargeBonusTier[]
  /** 阶梯模式：bonus 赠金 / discount 折扣 */
  bonusMode?: RechargeBonusMode
  /** 充值倍率（1 支付币种 = multiplier USD），用于计算到账金额 */
  multiplier?: number
  /** 支付币种（折扣模式第二行实付金额的币种与精度） */
  currency?: string
}>(), {
  amounts: () => [10, 20, 50, 100, 200, 500, 1000, 2000],
  min: 0,
  max: 0,
  bonusTiers: () => [],
  bonusMode: 'bonus',
  multiplier: 1,
  currency: undefined,
})

const emit = defineEmits<{
  'update:modelValue': [value: number | null]
}>()

const { t } = useI18n()

const customText = ref('')

const currencyCode = computed(() => normalizePaymentCurrency(props.currency || 'USD'))
const currencySymbol = computed(() => symbolFor(currencyCode.value))
const currencyDigits = computed(() => paymentCurrencyFractionDigits(currencyCode.value))
const amountPattern = computed(() => currencyDigits.value === 0
  ? /^\d*$/
  : new RegExp(`^\\d*(\\.\\d{0,${currencyDigits.value}})?$`))

// 0 = no limit
const filteredAmounts = computed(() =>
  props.amounts.filter((a) => amountPattern.value.test(String(a)) && (props.min <= 0 || a >= props.min) && (props.max <= 0 || a <= props.max))
)

const showSecondLine = computed(() => props.bonusTiers.length > 0)

function quoteFor(amt: number) {
  return quoteRechargeBonus(props.bonusTiers, amt, {
    multiplier: props.multiplier,
    mode: props.bonusMode,
    currencyDigits: currencyDigits.value,
  })
}

function badgeText(amt: number): string {
  const percent = formatRechargeBonusNumber(quoteFor(amt).percent)
  return props.bonusMode === 'discount' ? `${percent}% OFF` : `+${percent}%`
}

function secondLine(amt: number): string {
  const quote = quoteFor(amt)
  if (props.bonusMode === 'discount') {
    return t('payment.rechargeBonus.payShort', { amount: formatPaymentAmount(quote.payBase, currencyCode.value) })
  }
  return t('payment.rechargeBonus.creditedShort', { amount: '$' + quote.credited.toFixed(2) })
}

const placeholderText = computed(() => {
  if (props.min > 0 && props.max > 0) return `${props.min} - ${props.max}`
  if (props.min > 0) return `≥ ${props.min}`
  if (props.max > 0) return `≤ ${props.max}`
  return t('payment.enterAmount')
})

watch(
  () => props.modelValue,
  (val) => {
    if (val === null || val === undefined) {
      if (customText.value !== '' && customText.value !== '.' && customText.value !== '0') {
        customText.value = ''
      }
      return
    }
    const parsed = parseFloat(customText.value)
    if (Number.isNaN(parsed) || parsed !== val) {
      customText.value = String(val)
    }
  },
  { immediate: true }
)

watch(currencyDigits, () => {
  if (amountPattern.value.test(customText.value)) return
  const current = props.modelValue == null ? '' : String(props.modelValue)
  if (amountPattern.value.test(current)) {
    customText.value = current
    return
  }
  customText.value = ''
  emit('update:modelValue', null)
})

function selectAmount(amt: number) {
  customText.value = String(amt)
  emit('update:modelValue', amt)
}

function handleInput(e: Event) {
  const input = e.target as HTMLInputElement
  const val = input.value
  const intPart = val.split('.')[0] || ''
  const parsedNum = val === '' || val === '.' ? 0 : Number(val)
  if (
    !amountPattern.value.test(val) ||
    intPart.length > 12 ||
    (val !== '.' && (!Number.isFinite(parsedNum) || Math.trunc(parsedNum) > Number.MAX_SAFE_INTEGER))
  ) {
    input.value = customText.value
    return
  }
  customText.value = val
  if (val === '') {
    emit('update:modelValue', null)
    return
  }
  const num = parseFloat(val)
  if (!isNaN(num) && num > 0) {
    emit('update:modelValue', num)
  } else {
    emit('update:modelValue', null)
  }
}

watch(
  () => props.modelValue,
  (val) => {
    if (val === null) {
      customText.value = ''
    } else if (parseFloat(customText.value) !== val) {
      customText.value = String(val)
    }
  },
  { immediate: true }
)
</script>
