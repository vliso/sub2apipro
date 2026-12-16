<template>
  <div ref="containerRef" class="relative">
    <button
      type="button"
      class="inline-flex h-8 items-center gap-1.5 rounded-full bg-gray-100/90 px-2.5 text-xs font-medium text-gray-800 transition-colors hover:bg-gray-200/80 dark:bg-dark-800 dark:text-dark-100 dark:hover:bg-dark-700"
      :aria-expanded="open"
      aria-haspopup="listbox"
      :title="triggerTitle"
      @click="toggle"
    >
      <span class="font-mono text-[12px] leading-none text-gray-600 dark:text-dark-300">
        {{ activeOption.symbol }}
      </span>
      <span class="font-mono text-[12px] font-semibold tracking-tight leading-none">
        {{ activeOption.code }}
      </span>
    </button>

    <transition name="dropdown">
      <div
        v-if="open"
        role="listbox"
        :aria-label="triggerTitle"
        class="vsve-glass-popover absolute right-0 z-[70] mt-2 w-52 overflow-hidden rounded-2xl border border-gray-200/85 py-1.5 shadow-xl shadow-black/10 dark:border-dark-700/90 dark:shadow-black/45"
      >
        <div class="max-h-[min(440px,60dvh)] overflow-y-auto px-1.5">
          <button
            v-for="item in currencies"
            :key="item.code"
            type="button"
            role="option"
            :aria-selected="item.code === activeCurrency"
            class="flex w-full items-center justify-between gap-3 rounded-xl px-3 py-2 text-left text-[13px] transition-colors"
            :class="
              item.code === activeCurrency
                ? 'bg-gray-100/90 font-semibold text-gray-950 dark:bg-dark-800 dark:text-white'
                : 'font-normal text-gray-700 hover:bg-gray-50 dark:text-dark-200 dark:hover:bg-dark-800/70'
            "
            @click="selectCurrency(item.code)"
          >
            <span class="truncate">{{ isZh ? item.nameZh : item.nameEn }}</span>
            <span
              class="shrink-0 font-mono text-[12px] tracking-tight"
              :class="
                item.code === activeCurrency
                  ? 'font-semibold text-gray-950 dark:text-white'
                  : 'text-gray-400 dark:text-dark-400'
              "
            >
              {{ item.symbol }}&nbsp;{{ item.code }}
            </span>
          </button>
        </div>
        <p class="px-4 py-2 text-xs text-gray-500">
          {{ isZh ? '人民币按站点设置，其他外币参考汇率' : 'CNY set by site. Other FX rates' }}
          {{ rateDate || (isZh ? '（离线估算）' : '(offline estimate)') }}
        </p>
      </div>
    </transition>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { rateDate, useSiteCurrency, type SiteCurrencyCode } from '@/composables/useSiteCurrency'

const { locale } = useI18n()
const { currencies, activeCurrency, activeOption, setUserCurrency } = useSiteCurrency()

const open = ref(false)
const containerRef = ref<HTMLElement | null>(null)

const isZh = computed(() => String(locale.value || '').toLowerCase().startsWith('zh'))
const triggerTitle = computed(() =>
  isZh.value ? '切换显示货币（底层按美元记账）' : 'Switch display currency (settled in USD)'
)

function toggle(): void {
  open.value = !open.value
}

function selectCurrency(code: SiteCurrencyCode): void {
  setUserCurrency(code)
  open.value = false
}

function handleOutsideClick(event: MouseEvent): void {
  if (!open.value) return
  const target = event.target as Node | null
  if (containerRef.value && target && !containerRef.value.contains(target)) {
    open.value = false
  }
}

function handleKeydown(event: KeyboardEvent): void {
  if (event.key === 'Escape' && open.value) {
    open.value = false
  }
}

onMounted(() => {
  document.addEventListener('mousedown', handleOutsideClick)
  document.addEventListener('keydown', handleKeydown)
})

onBeforeUnmount(() => {
  document.removeEventListener('mousedown', handleOutsideClick)
  document.removeEventListener('keydown', handleKeydown)
})
</script>
