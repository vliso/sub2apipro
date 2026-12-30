<template>
  <Teleport to="body">
    <Transition name="vsve-drawer">
      <div
        v-if="model"
        class="fixed inset-0 z-[90] flex justify-end"
        role="dialog"
        aria-modal="true"
        :aria-label="model.name"
      >
        <!-- Backdrop -->
        <div
          class="fixed inset-0 bg-black/45 backdrop-blur-[2px] transition-opacity"
          @click="$emit('close')"
        />

        <!-- Right Slide-Over Sheet -->
        <div
          class="vsve-drawer-panel relative z-10 flex h-dvh w-full max-w-full flex-col border-l border-gray-200 bg-white shadow-2xl dark:border-dark-800 dark:bg-dark-950 sm:max-w-2xl lg:max-w-3xl xl:max-w-4xl"
        >
          <!-- Drawer Header -->
          <div class="shrink-0 border-b border-gray-200 px-5 py-4 dark:border-dark-800 sm:px-6">
            <div class="flex items-start justify-between gap-4">
              <div class="flex min-w-0 items-start gap-3">
                <div
                  class="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-elevated)] sm:h-12 sm:w-12"
                >
                  <ModelVendorIcon :vendor="model.vendor" :model="model.name" size="detail" />
                </div>
                <div class="min-w-0">
                  <div class="flex min-w-0 items-center gap-2">
                    <h2 class="line-clamp-2 min-w-0 font-mono text-base font-semibold text-gray-900 [overflow-wrap:anywhere] dark:text-white sm:text-lg" :title="model.name">
                      {{ model.name }}
                    </h2>
                    <button
                      type="button"
                      class="inline-flex h-6 w-6 shrink-0 items-center justify-center rounded-md border border-gray-200 bg-gray-50 text-gray-500 transition-colors hover:border-gray-300 hover:text-gray-900 dark:border-dark-700 dark:bg-dark-900 dark:text-dark-400 dark:hover:text-white"
                      :title="copiedName ? t('portal.pricingPage.copiedModel') : t('portal.pricingPage.copyModel')"
                      @click="copyModelName"
                    >
                      <Icon
                        :name="copiedName ? 'check' : 'copy'"
                        size="xs"
                        :class="copiedName ? 'text-emerald-600 dark:text-emerald-400' : ''"
                      />
                    </button>
                  </div>
                  <p class="mt-0.5 text-xs text-gray-500 dark:text-dark-400">
                    {{ model.vendorLabel }} · {{ billingSummary }}
                    <span v-if="model.description"> · {{ model.description }}</span>
                  </p>
                </div>
              </div>

              <button
                type="button"
                class="inline-flex h-8 w-8 shrink-0 items-center justify-center rounded-lg border border-transparent text-gray-400 transition-colors hover:border-gray-200 hover:bg-gray-50 hover:text-gray-900 dark:hover:border-dark-700 dark:hover:bg-dark-900 dark:hover:text-white"
                :aria-label="t('common.close')"
                @click="$emit('close')"
              >
                <Icon name="x" size="sm" />
              </button>
            </div>

            <!-- Top-Level Segmented Tabs + Unit Switch -->
            <div class="mt-4 flex flex-wrap items-center justify-between gap-3">
              <div
                class="inline-flex rounded-xl border border-gray-200 bg-gray-50 p-1 dark:border-dark-800 dark:bg-dark-900"
              >
                <button
                  type="button"
                  class="inline-flex items-center gap-1.5 rounded-lg px-3.5 py-1.5 text-xs font-medium transition-colors"
                  :class="
                    activeTab === 'overview'
                      ? 'bg-white text-gray-900 shadow-sm dark:bg-dark-800 dark:text-white'
                      : 'text-gray-500 hover:text-gray-900 dark:text-dark-400 dark:hover:text-white'
                  "
                  @click="activeTab = 'overview'"
                >
                  <Icon name="dollar" size="xs" />
                  <span>{{ t('portal.pricingPage.drawer.tabOverview') }}</span>
                </button>
                <button
                  type="button"
                  class="inline-flex items-center gap-1.5 rounded-lg px-3.5 py-1.5 text-xs font-medium transition-colors"
                  :class="
                    activeTab === 'api'
                      ? 'bg-white text-gray-900 shadow-sm dark:bg-dark-800 dark:text-white'
                      : 'text-gray-500 hover:text-gray-900 dark:text-dark-400 dark:hover:text-white'
                  "
                  @click="activeTab = 'api'"
                >
                  <Icon name="terminal" size="xs" />
                  <span>{{ t('portal.pricingPage.drawer.tabApi') }}</span>
                </button>
              </div>

              <div class="flex items-center gap-2">
                <div
                  v-if="activeTab === 'overview' && !primaryOffer.isPerCall"
                  class="inline-flex h-7 items-center rounded-lg border border-gray-200 bg-gray-50 p-0.5 dark:border-dark-800 dark:bg-dark-900"
                >
                  <button
                    type="button"
                    class="vsve-mono-num rounded-md px-2 py-0.5 font-mono text-[11px] font-medium transition-colors"
                    :class="
                      drawerUnit === '1m'
                        ? 'bg-white text-gray-900 shadow-sm dark:bg-dark-800 dark:text-white'
                        : 'text-gray-500 dark:text-dark-400'
                    "
                    @click="drawerUnit = '1m'"
                  >
                    /1M
                  </button>
                  <button
                    type="button"
                    class="vsve-mono-num rounded-md px-2 py-0.5 font-mono text-[11px] font-medium transition-colors"
                    :class="
                      drawerUnit === '1k'
                        ? 'bg-white text-gray-900 shadow-sm dark:bg-dark-800 dark:text-white'
                        : 'text-gray-500 dark:text-dark-400'
                    "
                    @click="drawerUnit = '1k'"
                  >
                    /1K
                  </button>
                </div>

                <router-link
                  to="/status"
                  class="inline-flex h-7 items-center gap-1 rounded-lg border border-gray-200 bg-white px-2.5 text-[11px] font-medium text-gray-600 transition-colors hover:border-gray-300 hover:text-gray-900 dark:border-dark-700 dark:bg-dark-900 dark:text-dark-300 dark:hover:text-white"
                  @click="$emit('close')"
                >
                  <span class="h-1.5 w-1.5 rounded-full bg-emerald-500" />
                  <span>{{ t('portal.nav.status') }}</span>
                </router-link>
              </div>
            </div>
          </div>

          <!-- Drawer Body -->
          <div class="flex-1 overflow-y-auto px-5 py-5 sm:px-6">
            <!-- TAB 1: OVERVIEW & PRICING -->
            <div v-if="activeTab === 'overview'" class="space-y-6">
              <!-- 3-Stat Real KPI Strip -->
              <div
                class="grid grid-cols-3 divide-x divide-gray-200 rounded-xl border border-gray-200 bg-gray-50/70 dark:divide-dark-800 dark:border-dark-800 dark:bg-dark-900/70"
              >
                <div class="px-4 py-3">
                  <span class="block text-[11px] text-gray-500 dark:text-dark-400">
                    {{ primaryOffer.isPerCall ? t('portal.pricingPreview.perCallLabel') : t('portal.pricingPage.drawer.bestInput') }}
                  </span>
                  <span class="vsve-mono-num mt-1 block font-mono text-base font-semibold text-gray-900 dark:text-white">
                    {{
                      primaryOffer.isPerCall
                        ? formatUsdPrice(primaryOffer.paidPerRequest, drawerUnit, true)
                        : formatUsdPrice(primaryOffer.paidInput, drawerUnit)
                    }}
                  </span>
                  <span class="text-[10px] text-gray-400 dark:text-dark-500">
                    {{ primaryOffer.isPerCall ? t('portal.pricingPage.perCallUnit') : unitText }}
                  </span>
                </div>
                <div class="px-4 py-3">
                  <span class="block text-[11px] text-gray-500 dark:text-dark-400">
                    {{ t('portal.pricingPage.drawer.bestOutput') }}
                  </span>
                  <span class="vsve-mono-num mt-1 block font-mono text-base font-semibold text-gray-900 dark:text-white">
                    {{ primaryOffer.isPerCall ? '—' : formatUsdPrice(primaryOffer.paidOutput, drawerUnit) }}
                  </span>
                  <span class="text-[10px] text-gray-400 dark:text-dark-500">
                    {{ primaryOffer.isPerCall ? '—' : unitText }}
                  </span>
                </div>
                <div class="px-4 py-3">
                  <span class="block text-[11px] text-gray-500 dark:text-dark-400">
                    {{ t('portal.pricingPage.drawer.availableGroups') }}
                  </span>
                  <span class="vsve-mono-num mt-1 block font-mono text-base font-semibold text-gray-900 dark:text-white">
                    {{ model.offers.length }}
                  </span>
                  <span class="vsve-mono-num text-[10px] text-gray-400 dark:text-dark-500">
                    {{ t('portal.pricingPage.drawer.fromRate', { rate: formatRateMultiplier(primaryOffer.effectiveRate) }) }}
                  </span>
                </div>
              </div>

              <!-- Base & Cache Pricing Cards -->
              <section class="space-y-3">
                <div class="flex items-center justify-between">
                  <h3 class="text-xs font-semibold uppercase tracking-wider text-gray-900 dark:text-white">
                    {{ t('portal.pricingPage.drawer.basePricingTitle') }}
                  </h3>
                  <span class="text-[11px] text-gray-400 dark:text-dark-500">
                    {{ primaryOffer.groupName }} · {{ formatRateMultiplier(primaryOffer.effectiveRate) }}
                  </span>
                </div>

                <div v-if="!primaryOffer.isPerCall" class="grid grid-cols-1 gap-3 sm:grid-cols-2">
                  <div class="rounded-xl border border-gray-200 bg-white p-3.5 dark:border-dark-800 dark:bg-dark-900">
                    <span class="text-xs text-gray-500 dark:text-dark-400">{{ t('portal.pricingPage.colInput') }}</span>
                    <div class="mt-1 flex items-baseline gap-2">
                      <span class="vsve-mono-num font-mono text-lg font-semibold text-gray-900 dark:text-white">
                        {{ formatUsdPrice(primaryOffer.paidInput, drawerUnit) }}
                      </span>
                      <span class="font-mono text-[11px] text-gray-400">{{ unitText }}</span>
                    </div>
                    <p
                      v-if="primaryOffer.officialInput != null"
                      class="vsve-mono-num mt-1 font-mono text-[11px] text-gray-400 dark:text-dark-500"
                    >
                      {{ t('portal.pricingPage.priceModeOfficial') }}: {{ formatUsdPrice(primaryOffer.officialInput, drawerUnit) }}
                    </p>
                  </div>

                  <div class="rounded-xl border border-gray-200 bg-white p-3.5 dark:border-dark-800 dark:bg-dark-900">
                    <span class="text-xs text-gray-500 dark:text-dark-400">{{ t('portal.pricingPage.colOutput') }}</span>
                    <div class="mt-1 flex items-baseline gap-2">
                      <span class="vsve-mono-num font-mono text-lg font-semibold text-gray-900 dark:text-white">
                        {{ formatUsdPrice(primaryOffer.paidOutput, drawerUnit) }}
                      </span>
                      <span class="font-mono text-[11px] text-gray-400">{{ unitText }}</span>
                    </div>
                    <p
                      v-if="primaryOffer.officialOutput != null"
                      class="vsve-mono-num mt-1 font-mono text-[11px] text-gray-400 dark:text-dark-500"
                    >
                      {{ t('portal.pricingPage.priceModeOfficial') }}: {{ formatUsdPrice(primaryOffer.officialOutput, drawerUnit) }}
                    </p>
                  </div>
                </div>

                <!-- Cache Breakdown Box -->
                <div
                  v-if="hasCachePricing"
                  class="grid grid-cols-1 divide-y divide-gray-100 rounded-xl border border-gray-200 bg-white dark:divide-dark-800 dark:border-dark-800 dark:bg-dark-900 sm:grid-cols-3 sm:divide-x sm:divide-y-0"
                >
                  <div class="px-3.5 py-2.5">
                    <span class="block text-[11px] text-gray-500 dark:text-dark-400">
                      {{ t('portal.pricingPage.colCacheRead') }}
                    </span>
                    <span class="vsve-mono-num mt-0.5 block font-mono text-sm font-semibold text-gray-900 dark:text-white">
                      {{ formatUsdPrice(primaryOffer.paidCacheRead, drawerUnit) }}
                    </span>
                  </div>
                  <div class="px-3.5 py-2.5">
                    <span class="block text-[11px] text-gray-500 dark:text-dark-400">
                      {{ t('portal.pricingPage.drawer.cacheWrite5m') }}
                    </span>
                    <span class="vsve-mono-num mt-0.5 block font-mono text-sm font-semibold text-gray-900 dark:text-white">
                      {{ formatUsdPrice(primaryOffer.paidCacheWrite, drawerUnit) }}
                    </span>
                  </div>
                  <div class="px-3.5 py-2.5">
                    <span class="block text-[11px] text-gray-500 dark:text-dark-400">
                      {{ t('portal.pricingPage.drawer.cacheWrite1h') }}
                    </span>
                    <span class="vsve-mono-num mt-0.5 block font-mono text-sm font-semibold text-gray-900 dark:text-white">
                      {{ formatUsdPrice(primaryOffer.paidCacheWrite1h, drawerUnit) }}
                    </span>
                  </div>
                </div>

                <!-- Time Pricing / Peak Rate Notice (only if configured) -->
                <div
                  v-if="hasTimeOrPeakNotice"
                  class="rounded-xl border border-amber-200 bg-amber-50/70 px-3.5 py-2.5 text-xs text-amber-900 dark:border-amber-500/30 dark:bg-amber-500/10 dark:text-amber-200"
                >
                  <div class="font-medium">{{ t('portal.pricingPage.drawer.timePricingTitle') }}</div>
                  <ul class="mt-1 space-y-0.5 text-[11px] opacity-90">
                    <li v-if="primaryOffer.peakRateEnabled && primaryOffer.peakRateMultiplier !== 1">
                      {{
                        t('portal.pricingPage.peakWindowBadge', {
                          start: primaryOffer.peakStart,
                          end: primaryOffer.peakEnd,
                          rate: formatRateMultiplier(primaryOffer.peakRateMultiplier),
                        })
                      }}
                    </li>
                    <li v-for="(p, idx) in primaryOffer.timePricing?.periods ?? []" :key="idx">
                      {{ p.start_time }} – {{ p.end_time }} ({{ primaryOffer.timePricing?.timezone }}):
                      {{ formatRateMultiplier(p.multiplier) }}
                    </li>
                  </ul>
                </div>
              </section>

              <!-- Tiered Long-Context Table (if intervals present) -->
              <section v-if="primaryOffer.intervals.length > 0" class="space-y-2.5">
                <div class="flex items-center justify-between">
                  <h3 class="text-xs font-semibold uppercase tracking-wider text-gray-900 dark:text-white">
                    {{ t('portal.pricingPage.drawer.tierTableTitle') }}
                  </h3>
                  <span v-if="primaryOffer.longContextBasis" class="text-[11px] text-gray-500 dark:text-dark-400">
                    {{
                      primaryOffer.longContextBasis === 'marginal'
                        ? t('portal.pricingPage.drawer.basisMarginal')
                        : t('portal.pricingPage.drawer.basisWhole')
                    }}
                  </span>
                </div>
                <div class="overflow-x-auto rounded-xl border border-gray-200 dark:border-dark-800">
                  <table class="min-w-full divide-y divide-gray-200 text-left text-xs dark:divide-dark-800">
                    <thead class="bg-gray-50 text-[11px] font-medium text-gray-500 dark:bg-dark-900 dark:text-dark-400">
                      <tr>
                        <th class="px-3 py-2">{{ t('portal.pricingPage.drawer.colTier') }}</th>
                        <th class="px-3 py-2 text-right">{{ t('portal.pricingPage.colInput') }}</th>
                        <th class="px-3 py-2 text-right">{{ t('portal.pricingPage.colOutput') }}</th>
                        <th class="px-3 py-2 text-right">{{ t('portal.pricingPage.colCacheRead') }}</th>
                        <th class="px-3 py-2 text-right">{{ t('portal.pricingPage.drawer.cacheWrite5m') }}</th>
                      </tr>
                    </thead>
                    <tbody class="divide-y divide-gray-100 bg-white dark:divide-dark-800 dark:bg-dark-950">
                      <tr v-for="row in primaryOffer.intervals" :key="row.key">
                        <td class="whitespace-nowrap px-3 py-2 font-mono text-[11px] text-gray-700 dark:text-dark-200">
                          {{ row.rangeLabel }}
                        </td>
                        <td class="vsve-mono-num whitespace-nowrap px-3 py-2 text-right font-mono font-medium text-gray-900 dark:text-white">
                          {{ formatUsdPrice(row.paidInput, drawerUnit) }}
                        </td>
                        <td class="vsve-mono-num whitespace-nowrap px-3 py-2 text-right font-mono font-medium text-gray-900 dark:text-white">
                          {{ formatUsdPrice(row.paidOutput, drawerUnit) }}
                        </td>
                        <td class="vsve-mono-num whitespace-nowrap px-3 py-2 text-right font-mono text-gray-600 dark:text-dark-300">
                          {{ formatUsdPrice(row.paidCacheRead, drawerUnit) }}
                        </td>
                        <td class="vsve-mono-num whitespace-nowrap px-3 py-2 text-right font-mono text-gray-600 dark:text-dark-300">
                          {{ formatUsdPrice(row.paidCacheWrite, drawerUnit) }}
                        </td>
                      </tr>
                    </tbody>
                  </table>
                </div>
              </section>

              <!-- Per-Group Pricing Comparison Cards -->
              <section class="space-y-3">
                <div class="flex items-center justify-between">
                  <h3 class="text-xs font-semibold uppercase tracking-wider text-gray-900 dark:text-white">
                    {{ t('portal.pricingPage.drawer.groupPricingTitle') }}
                  </h3>
                  <span class="text-[11px] text-gray-400 dark:text-dark-500">
                    {{ primaryOffer.isPerCall ? t('portal.pricingPage.perCallUnit') : unitText }}
                  </span>
                </div>

                <div class="space-y-3">
                  <div
                    v-for="offer in model.offers"
                    :key="offer.key"
                    class="overflow-hidden rounded-xl border border-gray-200 bg-white dark:border-dark-800 dark:bg-dark-900"
                  >
                    <div
                      class="flex flex-wrap items-center justify-between gap-2 border-b border-gray-100 bg-gray-50/70 px-3.5 py-2.5 dark:border-dark-800 dark:bg-dark-950/60"
                    >
                      <div class="flex flex-wrap items-center gap-2">
                        <span class="text-xs font-semibold text-gray-900 dark:text-white">
                          {{ offer.groupName }}
                        </span>
                        <span
                          class="vsve-mono-num rounded border border-gray-300 bg-white px-1.5 py-0.5 font-mono text-[10px] font-semibold text-gray-800 dark:border-dark-600 dark:bg-dark-800 dark:text-white"
                        >
                          {{ formatRateMultiplier(offer.effectiveRate) }}
                        </span>
                        <span
                          v-if="offer.isUserRate"
                          class="rounded bg-gray-900 px-1.5 py-0.5 text-[10px] font-medium text-white dark:bg-white dark:text-gray-950"
                        >
                          {{ t('portal.pricingPage.userRateBadge') }}
                        </span>
                        <span
                          v-if="offer.isExclusive"
                          class="rounded border border-gray-300 px-1.5 py-0.5 text-[10px] text-gray-600 dark:border-dark-600 dark:text-dark-300"
                        >
                          {{ t('modelPlaza.badges.exclusive') }}
                        </span>
                        <span
                          v-if="offer.subscriptionType === 'subscription'"
                          class="rounded border border-gray-300 px-1.5 py-0.5 text-[10px] text-gray-600 dark:border-dark-600 dark:text-dark-300"
                        >
                          {{ t('modelPlaza.badges.subscription') }}
                        </span>
                      </div>
                      <span class="font-mono text-[10px] text-gray-400 dark:text-dark-500">
                        {{ offer.platform }}
                      </span>
                    </div>

                    <div class="overflow-x-auto">
                      <table class="min-w-full text-left text-xs">
                        <thead class="text-[10px] text-gray-400 dark:text-dark-500">
                          <tr>
                            <th class="px-3.5 py-2 font-medium">{{ t('portal.pricingPage.colInput') }}</th>
                            <th class="px-3.5 py-2 font-medium">{{ t('portal.pricingPage.colOutput') }}</th>
                            <th class="px-3.5 py-2 font-medium">{{ t('portal.pricingPage.colCacheRead') }}</th>
                            <th class="px-3.5 py-2 font-medium">{{ t('portal.pricingPage.drawer.cacheWrite5m') }}</th>
                            <th class="px-3.5 py-2 font-medium">{{ t('portal.pricingPage.drawer.cacheWrite1h') }}</th>
                          </tr>
                        </thead>
                        <tbody class="border-t border-gray-100 dark:border-dark-800">
                          <tr>
                            <td class="vsve-mono-num whitespace-nowrap px-3.5 py-2.5 font-mono font-semibold text-gray-900 dark:text-white">
                              {{
                                offer.isPerCall
                                  ? formatUsdPrice(offer.paidPerRequest, drawerUnit, true)
                                  : formatUsdPrice(offer.paidInput, drawerUnit)
                              }}
                            </td>
                            <td class="vsve-mono-num whitespace-nowrap px-3.5 py-2.5 font-mono font-semibold text-gray-900 dark:text-white">
                              {{ offer.isPerCall ? '—' : formatUsdPrice(offer.paidOutput, drawerUnit) }}
                            </td>
                            <td class="vsve-mono-num whitespace-nowrap px-3.5 py-2.5 font-mono text-gray-600 dark:text-dark-300">
                              {{ offer.isPerCall ? '—' : formatUsdPrice(offer.paidCacheRead, drawerUnit) }}
                            </td>
                            <td class="vsve-mono-num whitespace-nowrap px-3.5 py-2.5 font-mono text-gray-600 dark:text-dark-300">
                              {{ offer.isPerCall ? '—' : formatUsdPrice(offer.paidCacheWrite, drawerUnit) }}
                            </td>
                            <td class="vsve-mono-num whitespace-nowrap px-3.5 py-2.5 font-mono text-gray-600 dark:text-dark-300">
                              {{ offer.isPerCall ? '—' : formatUsdPrice(offer.paidCacheWrite1h, drawerUnit) }}
                            </td>
                          </tr>
                        </tbody>
                      </table>
                    </div>
                  </div>
                </div>
              </section>

              <!-- Model Metadata -->
              <section class="space-y-3 rounded-xl border border-gray-200 bg-gray-50/60 p-4 dark:border-dark-800 dark:bg-dark-900/50">
                <h3 class="text-xs font-semibold uppercase tracking-wider text-gray-900 dark:text-white">
                  {{ t('portal.pricingPage.drawer.metadataTitle') }}
                </h3>
                <dl class="space-y-2.5 text-xs">
                  <div class="flex flex-wrap items-center gap-2">
                    <dt class="w-20 shrink-0 text-gray-500 dark:text-dark-400">
                      {{ t('portal.pricingPage.vendorLabel') }}
                    </dt>
                    <dd class="inline-flex items-center gap-1.5 font-medium text-gray-900 dark:text-white">
                      <ModelVendorIcon :vendor="model.vendor" size="xs" />
                      <span>{{ model.vendorLabel }}</span>
                    </dd>
                  </div>
                  <div class="flex flex-wrap items-start gap-2">
                    <dt class="w-20 shrink-0 pt-0.5 text-gray-500 dark:text-dark-400">
                      {{ t('portal.pricingPage.endpointLabel') }}
                    </dt>
                    <dd class="flex flex-wrap gap-1.5">
                      <span
                        v-for="ep in model.endpoints"
                        :key="ep"
                        class="rounded-md border border-gray-200 bg-white px-2 py-0.5 text-[11px] font-medium text-gray-700 dark:border-dark-700 dark:bg-dark-800 dark:text-dark-200"
                      >
                        {{ t(`portal.pricingPage.endpoints.${ep}`) }}
                      </span>
                    </dd>
                  </div>
                  <div v-if="model.tags.length > 0" class="flex flex-wrap items-start gap-2">
                    <dt class="w-20 shrink-0 pt-0.5 text-gray-500 dark:text-dark-400">
                      {{ t('portal.pricingPage.tagLabel') }}
                    </dt>
                    <dd class="flex flex-wrap gap-1.5">
                      <span
                        v-for="tag in model.tags"
                        :key="tag"
                        class="rounded-md border border-gray-200 bg-white px-2 py-0.5 text-[11px] font-medium text-gray-700 dark:border-dark-700 dark:bg-dark-800 dark:text-dark-200"
                      >
                        {{ t(`portal.pricingPage.tags.${tag}`) }}
                      </span>
                    </dd>
                  </div>
                </dl>
              </section>
            </div>

            <!-- TAB 2: API QUICKSTART -->
            <div v-else class="space-y-6">
              <!-- Code Example Box -->
              <section class="space-y-3">
                <div class="flex flex-wrap items-center justify-between gap-2">
                  <h3 class="text-xs font-semibold uppercase tracking-wider text-gray-900 dark:text-white">
                    {{ t('portal.pricingPage.drawer.codeTitle') }}
                  </h3>

                  <!-- Protocol Pills -->
                  <div class="flex flex-wrap items-center gap-1">
                    <button
                      v-for="proto in protocolTabs"
                      :key="proto"
                      type="button"
                      class="rounded-lg border px-2.5 py-1 text-[11px] font-medium transition-colors"
                      :class="
                        selectedProtocol === proto
                          ? 'border-gray-900 bg-gray-900 text-white dark:border-white dark:bg-white dark:text-gray-950'
                          : 'border-gray-200 bg-white text-gray-600 hover:border-gray-300 dark:border-dark-700 dark:bg-dark-900 dark:text-dark-300'
                      "
                      @click="selectedProtocol = proto"
                    >
                      {{ t(`portal.pricingPage.endpoints.${proto}`) }}
                    </button>
                  </div>
                </div>

                <!-- Language Bar + Line-Numbered Dark Code Block -->
                <div class="overflow-hidden rounded-xl border border-gray-800 bg-[#09090b] text-gray-100">
                  <div class="flex items-center justify-between border-b border-white/10 px-3.5 py-2">
                    <div class="flex items-center gap-1">
                      <button
                        v-for="lang in languageTabs"
                        :key="lang.value"
                        type="button"
                        class="rounded-md px-2.5 py-1 font-mono text-[11px] font-medium transition-colors"
                        :class="
                          selectedLang === lang.value
                            ? 'bg-white/15 text-white'
                            : 'text-gray-400 hover:text-white'
                        "
                        @click="selectedLang = lang.value"
                      >
                        {{ lang.label }}
                      </button>
                    </div>

                    <button
                      type="button"
                      class="inline-flex items-center gap-1.5 rounded-md border border-white/15 bg-white/5 px-2.5 py-1 text-[11px] font-medium text-gray-200 transition-colors hover:bg-white/15"
                      @click="copyCode"
                    >
                      <Icon
                        :name="copiedCode ? 'check' : 'copy'"
                        size="xs"
                        :class="copiedCode ? 'text-emerald-400' : ''"
                      />
                      <span>
                        {{
                          copiedCode
                            ? t('portal.pricingPage.drawer.copiedCode')
                            : t('portal.pricingPage.drawer.copyCode')
                        }}
                      </span>
                    </button>
                  </div>

                  <div class="overflow-x-auto p-4 font-mono text-xs leading-relaxed">
                    <div
                      v-for="(line, idx) in codeLines"
                      :key="idx"
                      class="flex gap-4"
                    >
                      <span class="w-6 shrink-0 select-none text-right text-gray-600">{{ idx + 1 }}</span>
                      <span class="whitespace-pre text-gray-100">{{ line || ' ' }}</span>
                    </div>
                  </div>
                </div>
              </section>

              <!-- Authentication Callout -->
              <section
                class="flex flex-col justify-between gap-3 rounded-xl border border-gray-200 bg-gray-50/80 p-4 dark:border-dark-800 dark:bg-dark-900 sm:flex-row sm:items-center"
              >
                <div class="space-y-1">
                  <h3 class="text-xs font-semibold text-gray-900 dark:text-white">
                    {{ t('portal.pricingPage.drawer.authTitle') }}
                  </h3>
                  <p class="text-xs leading-relaxed text-gray-500 dark:text-dark-400">
                    {{ t('portal.pricingPage.drawer.authDesc') }}
                  </p>
                </div>
                <button
                  type="button"
                  class="inline-flex h-8 shrink-0 items-center justify-center gap-1.5 rounded-lg bg-gray-900 px-3.5 text-xs font-medium text-white transition-colors hover:bg-gray-800 dark:bg-white dark:text-gray-950 dark:hover:bg-gray-200"
                  @click="goToKeys"
                >
                  <Icon name="key" size="xs" />
                  <span>{{ t('portal.pricingPage.drawer.manageKeys') }}</span>
                </button>
              </section>

              <!-- Supported Common Parameters -->
              <section class="space-y-2.5">
                <h3 class="text-xs font-semibold uppercase tracking-wider text-gray-900 dark:text-white">
                  {{ t('portal.pricingPage.drawer.paramsTitle') }}
                </h3>
                <div class="overflow-x-auto rounded-xl border border-gray-200 dark:border-dark-800">
                  <table class="min-w-full divide-y divide-gray-200 text-left text-xs dark:divide-dark-800">
                    <thead class="bg-gray-50 text-[11px] font-medium text-gray-500 dark:bg-dark-900 dark:text-dark-400">
                      <tr>
                        <th class="px-3.5 py-2">{{ t('portal.pricingPage.drawer.paramName') }}</th>
                        <th class="px-3.5 py-2">{{ t('portal.pricingPage.drawer.paramType') }}</th>
                        <th class="px-3.5 py-2">{{ t('portal.pricingPage.drawer.paramDefault') }}</th>
                        <th class="px-3.5 py-2">{{ t('portal.pricingPage.drawer.paramDesc') }}</th>
                      </tr>
                    </thead>
                    <tbody class="divide-y divide-gray-100 bg-white dark:divide-dark-800 dark:bg-dark-950">
                      <tr v-for="param in commonParams" :key="param.name">
                        <td class="whitespace-nowrap px-3.5 py-2 font-mono font-medium text-gray-900 dark:text-white">
                          {{ param.name }}
                        </td>
                        <td class="whitespace-nowrap px-3.5 py-2">
                          <span class="rounded bg-gray-100 px-1.5 py-0.5 font-mono text-[10px] text-gray-600 dark:bg-dark-800 dark:text-dark-300">
                            {{ param.type }}
                          </span>
                        </td>
                        <td class="whitespace-nowrap px-3.5 py-2 font-mono text-[11px] text-gray-500 dark:text-dark-400">
                          {{ param.range }}
                        </td>
                        <td class="px-3.5 py-2 text-gray-600 dark:text-dark-300">
                          {{ t(`portal.pricingPage.drawer.params.${param.name}`) }}
                        </td>
                      </tr>
                    </tbody>
                  </table>
                </div>
              </section>
            </div>
          </div>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import ModelVendorIcon from '@/components/icons/ModelVendorIcon.vue'
import { useAuthStore } from '@/stores/auth'
import { useAuthModal } from '@/composables/useAuthModal'
import {
  formatRateMultiplier,
  formatUsdPrice,
  generateApiSnippet,
  getActiveOffer,
  type AggregatedModelItem,
  type CodeLanguage,
  type EndpointType,
  type TokenUnit,
} from './catalogUtils'

const props = defineProps<{
  model: AggregatedModelItem | null
  selectedGroupId: number | 'all'
  tokenUnit: TokenUnit
}>()

const emit = defineEmits<{
  close: []
}>()

const { t } = useI18n()
const router = useRouter()
const authStore = useAuthStore()
const { openAuthModal } = useAuthModal()

const activeTab = ref<'overview' | 'api'>('overview')
const drawerUnit = ref<TokenUnit>(props.tokenUnit)
const selectedProtocol = ref<EndpointType>('openai_chat')
const selectedLang = ref<CodeLanguage>('curl')
const copiedName = ref(false)
const copiedCode = ref(false)

const languageTabs: Array<{ value: CodeLanguage; label: string }> = [
  { value: 'curl', label: 'cURL' },
  { value: 'python', label: 'Python' },
  { value: 'typescript', label: 'TypeScript' },
  { value: 'javascript', label: 'JavaScript' },
]

const commonParams = [
  { name: 'model', type: 'string', range: 'required' },
  { name: 'messages', type: 'array', range: 'required' },
  { name: 'temperature', type: 'number', range: '0 – 2 (1.0)' },
  { name: 'max_tokens', type: 'integer', range: 'model limit' },
  { name: 'stream', type: 'boolean', range: 'false' },
  { name: 'top_p', type: 'number', range: '0 – 1 (1.0)' },
  { name: 'tools', type: 'array', range: 'optional' },
] as const

const primaryOffer = computed(() => {
  if (!props.model) {
    throw new Error('Drawer rendered without model')
  }
  return getActiveOffer(props.model, props.selectedGroupId)
})

const protocolTabs = computed<EndpointType[]>(() => {
  if (!props.model) return ['openai_chat']
  const list = [...props.model.endpoints]
  if (!list.includes('openai_chat')) list.push('openai_chat')
  return list
})

const unitText = computed(() => (drawerUnit.value === '1k' ? '/ 1K Tokens' : '/ 1M Tokens'))

const billingSummary = computed(() => {
  if (!props.model) return ''
  const o = primaryOffer.value
  if (o.isImage) return t('portal.pricingPage.billing.image')
  if (o.isPerCall) return t('portal.pricingPage.billing.per_request')
  if (o.intervals.length > 1) return t('portal.pricingPage.billing.tiered')
  return t('portal.pricingPage.billing.token')
})

const hasCachePricing = computed(() => {
  if (!props.model || primaryOffer.value.isPerCall) return false
  const o = primaryOffer.value
  return o.paidCacheRead != null || o.paidCacheWrite != null || o.paidCacheWrite1h != null
})

const hasTimeOrPeakNotice = computed(() => {
  if (!props.model) return false
  const o = primaryOffer.value
  return (
    (o.peakRateEnabled && o.peakRateMultiplier !== 1) ||
    (o.timePricing != null && o.timePricing.periods.length > 0)
  )
})

const apiOrigin = computed(() =>
  typeof window !== 'undefined' && window.location?.origin
    ? window.location.origin
    : 'https://api.vsve.ai'
)

const generatedCode = computed(() => {
  if (!props.model) return ''
  return generateApiSnippet(selectedProtocol.value, selectedLang.value, props.model.name, apiOrigin.value)
})

const codeLines = computed(() => generatedCode.value.split('\n'))

watch(
  () => props.tokenUnit,
  (u) => {
    drawerUnit.value = u
  }
)

watch(
  () => props.model,
  (m) => {
    if (m) {
      activeTab.value = 'overview'
      drawerUnit.value = props.tokenUnit
      selectedProtocol.value = m.endpoints[0] ?? 'openai_chat'
      copiedName.value = false
      copiedCode.value = false
      document.body.style.overflow = 'hidden'
      window.addEventListener('keydown', handleEsc)
    } else {
      document.body.style.overflow = ''
      window.removeEventListener('keydown', handleEsc)
    }
  }
)

function handleEsc(e: KeyboardEvent) {
  if (e.key === 'Escape') {
    emit('close')
  }
}

onBeforeUnmount(() => {
  document.body.style.overflow = ''
  window.removeEventListener('keydown', handleEsc)
})

async function copyModelName() {
  if (!props.model) return
  try {
    await navigator.clipboard.writeText(props.model.name)
    copiedName.value = true
    setTimeout(() => {
      copiedName.value = false
    }, 1600)
  } catch {
    // ignore
  }
}

async function copyCode() {
  try {
    await navigator.clipboard.writeText(generatedCode.value)
    copiedCode.value = true
    setTimeout(() => {
      copiedCode.value = false
    }, 1600)
  } catch {
    // ignore
  }
}

function goToKeys() {
  emit('close')
  if (authStore.isAuthenticated) {
    void router.push('/keys')
  } else {
    openAuthModal('login', '/keys')
  }
}
</script>
