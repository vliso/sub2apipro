<template>
  <!-- Admin Custom HTML / URL Home Override Compatibility -->
  <div v-if="hasHomeContent" class="min-h-screen">
    <iframe
      v-if="isHomeContentUrl && safeHomeIframeUrl"
      :src="safeHomeIframeUrl"
      sandbox="allow-scripts allow-forms allow-popups"
      referrerpolicy="no-referrer"
      class="h-screen w-full border-0"
      allowfullscreen
    />
    <div v-else-if="!isHomeContentUrl" v-html="sanitizedHomeContent" />
  </div>

  <!-- Standard VSVE Minimalist Architectural Home Page -->
  <PortalLayout v-else>
    <!-- Section 1: First-Screen Fold — Pure Black Hero Card + Standalone Bottom Ecosystem Marquee -->
    <section
      class="flex flex-col justify-between gap-5 px-4 pb-8 pt-6 sm:px-8 sm:pb-10 sm:pt-8 lg:min-h-[calc(100vh-4rem)] lg:px-10 lg:pb-10 lg:pt-8"
    >
      <!-- Restored Pure Black Rounded Hero Card -->
      <div
        data-jelly-surface
        class="relative flex flex-1 flex-col justify-between overflow-hidden rounded-2xl border border-[#27272a] bg-[#09090b] px-6 py-10 text-[#fafafa] sm:px-10 sm:py-12 lg:px-14 lg:py-14"
      >
        <!-- React Bits Line Spiral WebGL2 ambient tunnel background (refined translucency, zero layout change) -->
        <VsveLineSpiral
          :colors="['#f2f5ff', '#9ec5ff', '#3a72ff']"
          :lines="5"
          :layers="3"
          :speed="0.8"
          :spin="0.18"
          :glow="0.58"
          :brightness="0.92"
          :fade="0.16"
          :opacity="0.45"
          :mouse-interaction="true"
          :mouse-strength="0.85"
          :click-burst="true"
        />
        <!-- Subtle left-weighted readability scrim so white TrueFocus headline & subtitle stay razor-crisp -->
        <div
          aria-hidden="true"
          class="pointer-events-none absolute inset-0"
          style="
            background: linear-gradient(
              95deg,
              rgba(9, 9, 11, 0.52) 0%,
              rgba(9, 9, 11, 0.22) 52%,
              rgba(9, 9, 11, 0.04) 100%
            );
          "
        />

        <div class="relative z-10 max-w-3xl">
          <!-- Minimalist Pill Badge -->
          <div
            class="inline-flex items-center gap-2 rounded-full border border-[#27272a] bg-[#18181b] px-3 py-1 text-xs font-medium text-[#d4d4d8]"
          >
            <span class="h-1.5 w-1.5 rounded-full bg-[#fafafa]" />
            <span>{{ t('portal.hero.badge') }}</span>
          </div>

          <!-- True Focus Monochrome Headline (ReactBits TrueFocus) -->
          <h1
            class="mt-5 text-3xl font-semibold tracking-tight text-white sm:text-4xl lg:text-[44px] lg:leading-[1.2]"
          >
            <VsveTrueFocus
              :segments="heroTitleSegments"
              :blur-amount="4"
              :animation-duration="0.45"
              :pause-between-animations="1.4"
              border-color="#fafafa"
              glow-color="rgba(250, 250, 250, 0.32)"
            />
          </h1>

          <!-- Tech Text Blueprint Subtitle (ReactBits TechText) -->
          <div class="mt-4 max-w-2xl break-words">
            <VsveTechText
              :text="appStore.cachedPublicSettings?.site_subtitle?.trim() || t('portal.hero.subtitle')"
              :highlights="heroSubtitleHighlights"
              :reach="95"
              :specks="12"
            />
          </div>

          <!-- Primary Action + Copyable Gateway Base URL -->
          <div class="mt-8 flex flex-wrap items-center gap-3">
            <button
              type="button"
              class="vsve-star-btn vsve-star-btn--on-dark"
              @click="handleGetApiKey"
            >
              <span class="vsve-star-inner h-10 px-5 text-sm font-semibold">
                <span>{{ t('portal.hero.getApiKey') }}</span>
                <span aria-hidden="true">&rarr;</span>
              </span>
            </button>

            <!-- One-click Copyable Endpoint Pill -->
            <button
              type="button"
              :title="t('portal.hero.copyEndpoint')"
              class="vsve-ghost-pill group inline-flex h-10 max-w-full items-center gap-2 rounded-full border border-[#27272a] bg-[#121215] px-4 text-xs text-[#a1a1aa] hover:border-[#3f3f46] hover:text-white"
              @click="copyText(openaiBaseUrl)"
            >
              <span class="shrink-0 text-[11px] uppercase tracking-wider text-[#71717a]">
                {{ t('portal.hero.endpointLabel') }}
              </span>
              <span class="vsve-mono-num truncate font-mono text-xs text-[#e4e4e7]">
                {{ openaiBaseUrl }}
              </span>
              <Icon
                :name="copiedTarget === openaiBaseUrl ? 'check' : 'copy'"
                size="xs"
                class="shrink-0 text-[#71717a] transition-colors group-hover:text-white"
              />
            </button>
          </div>
        </div>

        <!-- Restored Monochrome Ecosystem Strip inside Hero -->
        <div class="relative z-10 mt-10 border-t border-[#1f1f23] pt-6">
          <div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
            <span class="text-[11px] font-medium uppercase tracking-wider text-[#71717a]">
              {{ t('portal.hero.ecosystemLabel') }}
            </span>
            <div class="flex flex-wrap items-center gap-x-5 gap-y-2 text-xs font-medium text-[#a1a1aa]">
              <span v-for="vendor in ecosystemVendors" :key="vendor" class="tracking-tight">
                {{ vendor }}
              </span>
            </div>
          </div>
        </div>
      </div>

      <!-- Standalone Pure-Black Seamless Left-Scrolling Ecosystem Bar (sits cleanly above viewport bottom with breathing room) -->
      <div data-jelly-surface class="shrink-0">
        <VsveEcosystemMarquee />
      </div>
    </section>

    <!-- Section 2: 4-Tab Gateway Capability & Multi-Language SDK Showcase -->
    <section
      data-jelly-reveal
      data-jelly-surface
      class="relative border-t border-gray-200/75 px-4 py-12 dark:border-dark-800/80 sm:px-8 lg:px-10"
    >
      <div class="flex flex-col justify-between gap-4 sm:flex-row sm:items-end">
        <div>
          <p class="text-xs font-semibold uppercase tracking-wider text-gray-400 dark:text-dark-400">
            {{ t('portal.showcase.sectionLabel') }}
          </p>
          <h2 class="mt-1.5 text-2xl font-semibold tracking-tight text-gray-900 dark:text-white">
            {{ t('portal.showcase.sectionTitle') }}
          </h2>
        </div>

        <!-- 4 Capability Tabs -->
        <div
          class="inline-flex flex-wrap rounded-xl border border-gray-200 bg-gray-50 p-1 dark:border-dark-800 dark:bg-dark-900"
        >
          <button
            v-for="tab in capabilityTabs"
            :key="tab.id"
            type="button"
            class="rounded-lg px-3 py-1.5 text-xs font-medium transition-colors"
            :class="
              activeCapabilityTab === tab.id
                ? 'bg-white text-gray-900 shadow-sm dark:bg-dark-800 dark:text-white'
                : 'text-gray-500 hover:text-gray-900 dark:text-dark-400 dark:hover:text-white'
            "
            @click="activeCapabilityTab = tab.id"
          >
            {{ tab.label }}
          </button>
        </div>
      </div>

      <Transition name="vsve-tab-fade" mode="out-in">
      <!-- Tab 1: Quick Integration Multi-Language Code Viewer -->
      <div v-if="activeCapabilityTab === 'quickstart'" key="quickstart" class="mt-6">
        <div class="overflow-hidden rounded-xl border border-gray-200 bg-[#09090b] text-[#fafafa] dark:border-dark-700">
          <div class="flex flex-wrap items-center justify-between gap-2 border-b border-[#1f1f23] px-4 py-2.5">
            <div class="flex items-center gap-1">
              <button
                v-for="snippet in sdkSnippets"
                :key="snippet.id"
                type="button"
                class="rounded-md px-2.5 py-1 font-mono text-xs transition-colors"
                :class="
                  activeSnippetId === snippet.id
                    ? 'bg-[#27272a] text-white'
                    : 'text-[#a1a1aa] hover:text-white'
                "
                @click="activeSnippetId = snippet.id"
              >
                {{ snippet.label }}
              </button>
            </div>
            <button
              type="button"
              class="inline-flex items-center gap-1.5 rounded-md border border-[#27272a] bg-[#18181b] px-2.5 py-1 text-xs text-[#d4d4d8] transition-colors hover:border-[#3f3f46] hover:text-white"
              @click="copyText(currentSnippetCode)"
            >
              <Icon :name="copiedTarget === currentSnippetCode ? 'check' : 'copy'" size="xs" />
              <span>
                {{
                  copiedTarget === currentSnippetCode
                    ? t('common.copied')
                    : t('portal.showcase.copyCode')
                }}
              </span>
            </button>
          </div>
          <PortalCode
            class="p-5"
            :code="currentSnippetCode"
            typewriter
            cursor-style="bar"
            :snippet-key="activeSnippetId"
          />
        </div>
        <p class="mt-2.5 text-xs text-gray-500 dark:text-dark-400">
          {{ t('portal.showcase.codeHint') }}
        </p>
      </div>

      <!-- Tab 2: Metering & Billing Cards -->
      <div
        v-else-if="activeCapabilityTab === 'billing'"
        key="billing"
        class="mt-6 grid grid-cols-1 gap-4 md:grid-cols-3"
      >
        <div
          v-for="card in billingCards"
          :key="card.title"
          class="rounded-xl border border-gray-200 bg-white p-5 dark:border-dark-800 dark:bg-dark-900"
        >
          <span class="font-mono text-xs text-gray-400 dark:text-dark-500">{{ card.index }}</span>
          <h3 class="mt-2 text-sm font-semibold text-gray-900 dark:text-white">
            {{ card.title }}
          </h3>
          <p class="mt-2 text-xs leading-relaxed text-gray-500 dark:text-dark-400">
            {{ card.desc }}
          </p>
        </div>
      </div>

      <!-- Tab 3: High-Availability Routing Cards -->
      <div
        v-else-if="activeCapabilityTab === 'routing'"
        key="routing"
        class="mt-6 grid grid-cols-1 gap-4 md:grid-cols-3"
      >
        <div
          v-for="card in routingCards"
          :key="card.title"
          class="rounded-xl border border-gray-200 bg-white p-5 dark:border-dark-800 dark:bg-dark-900"
        >
          <span class="font-mono text-xs text-gray-400 dark:text-dark-500">{{ card.index }}</span>
          <h3 class="mt-2 text-sm font-semibold text-gray-900 dark:text-white">
            {{ card.title }}
          </h3>
          <p class="mt-2 text-xs leading-relaxed text-gray-500 dark:text-dark-400">
            {{ card.desc }}
          </p>
        </div>
      </div>

      <!-- Tab 4: Architectural Comparison Table -->
      <div
        v-else
        key="comparison"
        class="mt-6 overflow-hidden rounded-xl border border-gray-200 dark:border-dark-800"
      >
        <table class="w-full border-collapse text-left text-xs sm:text-sm">
          <thead>
            <tr class="border-b border-gray-200 bg-gray-50 dark:border-dark-800 dark:bg-dark-900">
              <th class="px-4 py-3 font-semibold text-gray-700 dark:text-dark-200">
                {{ t('home.comparison.headers.feature') }}
              </th>
              <th class="px-4 py-3 font-medium text-gray-500 dark:text-dark-400">
                {{ t('home.comparison.headers.official') }}
              </th>
              <th class="px-4 py-3 font-semibold text-gray-900 dark:text-white">
                {{ siteName }}
              </th>
            </tr>
          </thead>
          <tbody class="divide-y divide-gray-100 dark:divide-dark-800">
            <tr v-for="row in comparisonRows" :key="row.feature">
              <td class="px-4 py-3 font-medium text-gray-800 dark:text-dark-200">
                {{ row.feature }}
              </td>
              <td class="px-4 py-3 text-gray-500 dark:text-dark-400">
                {{ row.official }}
              </td>
              <td class="px-4 py-3 font-medium text-gray-900 dark:text-white">
                {{ row.us }}
              </td>
            </tr>
          </tbody>
        </table>
      </div>
      </Transition>
    </section>

    <!-- Section 3: Live Model Rates Preview (backed by real /api/v1/model-plaza) -->
    <section
      v-if="modelPlazaEnabled"
      data-jelly-reveal
      data-jelly-surface
      class="relative border-t border-gray-200/75 px-4 py-12 dark:border-dark-800/80 sm:px-8 lg:px-10"
    >
      <div class="flex flex-col justify-between gap-4 sm:flex-row sm:items-end">
        <div>
          <p class="text-xs font-semibold uppercase tracking-wider text-gray-400 dark:text-dark-400">
            {{ t('portal.pricingPreview.sectionLabel') }}
          </p>
          <h2 class="mt-1.5 text-2xl font-semibold tracking-tight text-gray-900 dark:text-white">
            {{ t('portal.pricingPreview.sectionTitle') }}
          </h2>
          <p class="mt-1 text-xs text-gray-500 dark:text-dark-400">
            {{ t('portal.pricingPreview.sectionSubtitle') }}
          </p>
        </div>

        <button
          type="button"
          class="inline-flex h-9 shrink-0 items-center gap-1.5 self-start rounded-full border border-gray-200 bg-white px-4 text-xs font-medium text-gray-900 transition-colors hover:border-gray-400 hover:bg-gray-50 dark:border-dark-700 dark:bg-dark-900 dark:text-white dark:hover:border-dark-500 sm:self-auto"
          @click="handleExploreModels"
        >
          <span>{{ t('portal.pricingPreview.viewAllModels') }}</span>
          <span aria-hidden="true">&rarr;</span>
        </button>
      </div>

      <!-- Loading Skeleton -->
      <div v-if="plazaLoading" class="mt-6 grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3">
        <div
          v-for="idx in 6"
          :key="idx"
          class="h-44 animate-pulse rounded-xl border border-gray-200 bg-gray-50 dark:border-dark-800 dark:bg-dark-900"
        />
      </div>

      <!-- Live Model Cards (Official Brand Color SVG + Model Plaza Visual Language) -->
      <div
        v-else-if="previewModels.length > 0"
        class="mt-6 grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3"
      >
        <div
          v-for="entry in previewModels"
          :key="entry.key"
          class="group flex cursor-pointer flex-col justify-between rounded-xl border border-gray-200/90 bg-white p-4 transition-all duration-200 hover:-translate-y-0.5 hover:border-gray-300 hover:shadow-md hover:shadow-gray-950/[0.04] dark:border-dark-800 dark:bg-dark-900 dark:hover:border-dark-600"
          @click="handleOpenModelDetail(entry.name)"
        >
          <!-- Header: Product mark + Model Name + Discount / Multiplier Badge -->
          <div class="flex items-start gap-3">
            <div
              class="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-elevated)]"
            >
              <ModelVendorIcon :model="entry.name" :vendor="entry.vendor" size="lg" />
            </div>

            <div class="min-w-0 flex-1">
              <div class="flex items-center gap-1.5">
                <span class="truncate font-mono text-[13px] font-semibold tracking-tight text-gray-950 dark:text-white">
                  {{ entry.name }}
                </span>
                <button
                  type="button"
                  class="shrink-0 rounded p-0.5 text-gray-400 transition-colors hover:bg-gray-100 hover:text-gray-900 dark:hover:bg-dark-800 dark:hover:text-white"
                  @click.stop="copyText(entry.name)"
                >
                  <Icon :name="copiedTarget === entry.name ? 'check' : 'copy'" size="xs" />
                </button>
              </div>
              <div class="mt-1 flex flex-wrap items-center gap-1.5">
                <span class="text-[11px] font-medium text-gray-500 dark:text-dark-400">
                  {{ entry.vendorLabel }}
                </span>
                <span class="text-gray-300 dark:text-dark-700">&middot;</span>
                <span class="vsve-mono-num rounded bg-gray-100 px-1.5 py-0.5 font-mono text-[10px] font-semibold text-gray-700 dark:bg-dark-800 dark:text-dark-200">
                  {{ entry.rateLabel }}
                </span>
                <span
                  v-if="entry.savingsPercent != null && entry.savingsPercent > 0"
                  class="vsve-mono-num rounded bg-emerald-500/10 px-1.5 py-0.5 font-mono text-[10px] font-semibold text-emerald-700 dark:bg-emerald-400/15 dark:text-emerald-300"
                >
                  -{{ entry.savingsPercent }}%
                </span>
              </div>
            </div>
          </div>

          <!-- Pricing Well (uniform min-height across all 6 cards) -->
          <div class="mt-4 flex min-h-[76px] flex-col justify-center rounded-lg border border-gray-100 bg-gray-50/85 px-3 py-2.5 dark:border-dark-800 dark:bg-dark-800/60">
            <template v-if="entry.isPerCall">
              <div class="flex items-baseline justify-between">
                <span class="text-[11px] text-gray-500 dark:text-dark-400">
                  {{ t('portal.pricingPreview.perCallLabel') }}
                </span>
                <span class="vsve-mono-num font-mono text-sm font-semibold text-gray-950 dark:text-white">
                  {{ entry.perCallPrice }}
                </span>
              </div>
            </template>
            <template v-else>
              <div class="grid grid-cols-3 gap-2">
                <div>
                  <span class="block text-[10px] text-gray-400 dark:text-dark-500">
                    {{ t('portal.pricingPreview.inputPerMillion') }}
                  </span>
                  <span class="vsve-mono-num mt-0.5 block font-mono text-[13px] font-semibold text-gray-950 dark:text-white">
                    {{ entry.inputPrice }}
                  </span>
                  <span
                    v-if="entry.officialInputPrice && entry.officialInputPrice !== entry.inputPrice"
                    class="vsve-mono-num block font-mono text-[10px] text-gray-400 line-through dark:text-dark-500"
                  >
                    {{ entry.officialInputPrice }}
                  </span>
                </div>
                <div>
                  <span class="block text-[10px] text-gray-400 dark:text-dark-500">
                    {{ t('portal.pricingPreview.outputPerMillion') }}
                  </span>
                  <span class="vsve-mono-num mt-0.5 block font-mono text-[13px] font-semibold text-gray-950 dark:text-white">
                    {{ entry.outputPrice }}
                  </span>
                  <span
                    v-if="entry.officialOutputPrice && entry.officialOutputPrice !== entry.outputPrice"
                    class="vsve-mono-num block font-mono text-[10px] text-gray-400 line-through dark:text-dark-500"
                  >
                    {{ entry.officialOutputPrice }}
                  </span>
                </div>
                <div>
                  <span class="block text-[10px] text-gray-400 dark:text-dark-500">
                    {{ t('portal.pricingPage.cacheReadShort') }}
                  </span>
                  <span class="vsve-mono-num mt-0.5 block font-mono text-[13px] font-medium text-gray-700 dark:text-dark-200">
                    {{ entry.cacheReadPrice }}
                  </span>
                </div>
              </div>
            </template>
          </div>

          <!-- Footer: Channel Group + Detail Cue -->
          <div class="mt-3 flex items-center justify-between text-[11px] text-gray-400 dark:text-dark-500">
            <span class="truncate font-mono">{{ entry.groupName }}</span>
            <span class="shrink-0 font-medium text-gray-500 transition-colors group-hover:text-gray-950 dark:text-dark-400 dark:group-hover:text-white">
              {{ t('portal.pricingPage.details') }} &rarr;
            </span>
          </div>
        </div>
      </div>

      <!-- Empty / Auth-Protected Fallback -->
      <div
        v-else
        class="mt-6 rounded-xl border border-gray-200/80 px-6 py-8 text-center text-xs text-gray-500 dark:border-dark-800 dark:text-dark-400"
      >
        {{
          modelPlazaRequiresAuth && !isAuthenticated
            ? t('portal.pricingPage.loginRequiredDesc')
            : t('portal.pricingPreview.emptyHint')
        }}
      </div>
    </section>

    <!-- Section 4: Developer FAQ Accordion -->
    <section
      data-jelly-reveal
      data-jelly-surface
      class="relative border-t border-gray-200/75 px-4 py-12 dark:border-dark-800/80 sm:px-8 lg:px-10"
    >
      <div>
        <p class="text-xs font-semibold uppercase tracking-wider text-gray-400 dark:text-dark-400">
          {{ t('portal.faq.sectionLabel') }}
        </p>
        <h2 class="mt-1.5 text-2xl font-semibold tracking-tight text-gray-900 dark:text-white">
          {{ t('portal.faq.sectionTitle') }}
        </h2>
      </div>

      <div class="mt-6 divide-y divide-gray-200 rounded-xl border border-gray-200 dark:divide-dark-800 dark:border-dark-800">
        <div v-for="(item, idx) in faqItems" :key="idx">
          <button
            type="button"
            class="flex w-full items-center justify-between gap-4 px-5 py-4 text-left text-sm font-medium text-gray-900 transition-colors hover:bg-gray-50/70 dark:text-white dark:hover:bg-dark-900"
            @click="openFaqIndex = openFaqIndex === idx ? -1 : idx"
          >
            <span>{{ item.q }}</span>
            <span class="shrink-0 font-mono text-base text-gray-400 dark:text-dark-400">
              {{ openFaqIndex === idx ? '−' : '+' }}
            </span>
          </button>
          <div
            v-if="openFaqIndex === idx"
            class="px-5 pb-4 text-xs leading-relaxed text-gray-500 dark:text-dark-400 sm:text-sm"
          >
            {{ item.a }}
          </div>
        </div>
      </div>
    </section>

    <!-- Section 5: Bottom Monochrome Dark CTA Banner -->
    <section
      data-jelly-reveal
      data-jelly-surface
      class="border-t border-gray-200/75 px-4 py-12 dark:border-dark-800/80 sm:px-8 lg:px-10"
    >
      <div
        class="flex flex-col items-start justify-between gap-6 rounded-2xl border border-[#27272a] bg-[#09090b] px-6 py-8 text-white sm:flex-row sm:items-center sm:px-10"
      >
        <div>
          <h2 class="text-xl font-semibold tracking-tight text-white">
            {{ t('portal.bottomCta.title') }}
          </h2>
          <p class="mt-1.5 text-xs text-[#a1a1aa] sm:text-sm">
            {{ t('portal.bottomCta.subtitle') }}
          </p>
        </div>
        <div class="flex flex-wrap items-center gap-3">
          <router-link
            to="/quickstart"
            class="vsve-ghost-pill inline-flex h-10 items-center justify-center rounded-full border border-[#27272a] bg-[#18181b] px-4 text-xs font-medium text-[#e4e4e7] hover:border-[#3f3f46] hover:bg-[#27272a]"
          >
            {{ t('portal.bottomCta.secondary') }}
          </router-link>
          <button
            type="button"
            class="vsve-star-btn vsve-star-btn--on-dark"
            @click="handleBottomPrimary"
          >
            <span class="vsve-star-inner h-10 px-5 text-xs font-semibold">
              <span>
                {{
                  isAuthenticated
                    ? t('portal.bottomCta.primaryLoggedIn')
                    : t('portal.bottomCta.primaryLoggedOut')
                }}
              </span>
              <span aria-hidden="true">&rarr;</span>
            </span>
          </button>
        </div>
      </div>
    </section>
  </PortalLayout>
</template>

<script setup lang="ts">
import PortalCode from '@/components/portal/PortalCode.vue'
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { sanitizeSafeHtml } from '@/utils/safeMarkdown'
import { sanitizeUrl } from '@/utils/url'
import PortalLayout from '@/components/layout/PortalLayout.vue'
import VsveTrueFocus from '@/components/portal/VsveTrueFocus.vue'
import VsveTechText from '@/components/portal/VsveTechText.vue'
import VsveLineSpiral from '@/components/common/VsveLineSpiral.vue'
import VsveEcosystemMarquee from '@/components/portal/VsveEcosystemMarquee.vue'
import Icon from '@/components/icons/Icon.vue'
import ModelVendorIcon from '@/components/icons/ModelVendorIcon.vue'
import {
  buildAggregatedCatalog,
  formatRateMultiplier,
  formatUsdPrice as formatCatalogPrice,
  type ModelVendorId,
} from '@/components/modelPlaza/catalogUtils'
import { buildGatewayUrl } from '@/api/url'
import { getModelPlaza, type ModelPlazaResponse } from '@/api/modelPlaza'
import { useAuthModal } from '@/composables/useAuthModal'
import { useAppStore, useAuthStore } from '@/stores'

const router = useRouter()
const { t, locale } = useI18n()
const appStore = useAppStore()
const authStore = useAuthStore()
const { openAuthModal } = useAuthModal()

const heroTitleSegments = computed<string[]>(() => {
  if (String(locale.value || '').toLowerCase().startsWith('zh')) {
    return ['一个密钥，', '直连全球', '主流大模型']
  }
  return ['One API Key', 'for Every', 'Frontier Model']
})

const heroSubtitleHighlights = [
  'OpenAI',
  'Anthropic',
  'Gemini',
  'Token',
  '低延迟',
  'production',
  'token-level',
]

const siteName = computed(() => appStore.siteName || 'VSVE')
const isAuthenticated = computed(() => authStore.isAuthenticated)

// Admin Custom Home Content compatibility
const homeContent = computed(() => appStore.cachedPublicSettings?.home_content || '')
const hasHomeContent = computed(() => Boolean(homeContent.value.trim()))
const isHomeContentUrl = computed(() => /^https?:\/\//i.test(homeContent.value.trim()))
const safeHomeIframeUrl = computed(() =>
  isHomeContentUrl.value ? sanitizeUrl(homeContent.value) : ''
)
const sanitizedHomeContent = computed(() =>
  hasHomeContent.value && !isHomeContentUrl.value ? sanitizeSafeHtml(homeContent.value) : ''
)

const modelPlazaEnabled = computed(
  () => appStore.cachedPublicSettings?.model_plaza_enabled !== false
)
const modelPlazaRequiresAuth = computed(
  () => appStore.cachedPublicSettings?.model_plaza_require_auth === true
)

const gatewayOrigin = computed(() => buildGatewayUrl('').replace(/\/+$/, ''))
const openaiBaseUrl = computed(() => buildGatewayUrl('/v1'))

const ecosystemVendors = [
  'OpenAI',
  'Anthropic Claude',
  'Google Gemini',
  'DeepSeek',
  'xAI Grok',
  'Qwen',
]

// ==================== Copy Helper ====================

const copiedTarget = ref('')
let copyResetTimer: ReturnType<typeof setTimeout> | null = null

async function copyText(text: string): Promise<void> {
  try {
    await navigator.clipboard.writeText(text)
    copiedTarget.value = text
    appStore.showSuccess(t('common.copiedToClipboard'))
    if (copyResetTimer) clearTimeout(copyResetTimer)
    copyResetTimer = setTimeout(() => {
      copiedTarget.value = ''
    }, 1800)
  } catch {
    appStore.showError(t('common.copyFailed'))
  }
}

// ==================== Capability Showcase Tabs ====================

type CapabilityTabId = 'quickstart' | 'billing' | 'routing' | 'comparison'
const activeCapabilityTab = ref<CapabilityTabId>('quickstart')
const activeSnippetId = ref<'python' | 'node' | 'anthropic' | 'curl'>('python')

const capabilityTabs = computed<Array<{ id: CapabilityTabId; label: string }>>(() => [
  { id: 'quickstart', label: t('portal.showcase.tabs.quickstart') },
  { id: 'billing', label: t('portal.showcase.tabs.billing') },
  { id: 'routing', label: t('portal.showcase.tabs.routing') },
  { id: 'comparison', label: t('portal.showcase.tabs.comparison') },
])

const sdkSnippets = computed(() => [
  {
    id: 'python' as const,
    label: 'Python (OpenAI)',
    code: `from openai import OpenAI

client = OpenAI(
    base_url="${openaiBaseUrl.value}",
    api_key="sk-your-vsve-api-key",
)

resp = client.chat.completions.create(
    model="gpt-4.1",
    messages=[{"role": "user", "content": "Hello from ${siteName.value}"}],
)
print(resp.choices[0].message.content)`,
  },
  {
    id: 'node' as const,
    label: 'Node.js (TS)',
    code: `import OpenAI from 'openai'

const client = new OpenAI({
  baseURL: '${openaiBaseUrl.value}',
  apiKey: process.env.VSVE_API_KEY,
})

const completion = await client.chat.completions.create({
  model: 'claude-sonnet-5-5',
  messages: [{ role: 'user', content: 'Hello from ${siteName.value}' }],
})
console.log(completion.choices[0]?.message?.content)`,
  },
  {
    id: 'anthropic' as const,
    label: 'Anthropic SDK',
    code: `import Anthropic from '@anthropic-ai/sdk'

const anthropic = new Anthropic({
  baseURL: '${gatewayOrigin.value}',
  apiKey: process.env.VSVE_API_KEY,
})

const msg = await anthropic.messages.create({
  model: 'claude-sonnet-5-5',
  max_tokens: 1024,
  messages: [{ role: 'user', content: 'Hello from ${siteName.value}' }],
})
console.log(msg.content)`,
  },
  {
    id: 'curl' as const,
    label: 'cURL',
    code: `curl -sS ${openaiBaseUrl.value}/chat/completions \\
  -H "Content-Type: application/json" \\
  -H "Authorization: Bearer $VSVE_API_KEY" \\
  -d '{
    "model": "gpt-4.1",
    "messages": [{"role": "user", "content": "Ping"}],
    "stream": false
  }'`,
  },
])

const currentSnippetCode = computed(
  () => sdkSnippets.value.find((s) => s.id === activeSnippetId.value)?.code || ''
)

const billingCards = computed(() => [
  {
    index: '01',
    title: t('portal.showcase.billingCards.tokenMeteringTitle'),
    desc: t('portal.showcase.billingCards.tokenMeteringDesc'),
  },
  {
    index: '02',
    title: t('portal.showcase.billingCards.quotaControlTitle'),
    desc: t('portal.showcase.billingCards.quotaControlDesc'),
  },
  {
    index: '03',
    title: t('portal.showcase.billingCards.zeroLockInTitle'),
    desc: t('portal.showcase.billingCards.zeroLockInDesc'),
  },
])

const routingCards = computed(() => [
  {
    index: '01',
    title: t('portal.showcase.routingCards.multiPoolTitle'),
    desc: t('portal.showcase.routingCards.multiPoolDesc'),
  },
  {
    index: '02',
    title: t('portal.showcase.routingCards.failoverTitle'),
    desc: t('portal.showcase.routingCards.failoverDesc'),
  },
  {
    index: '03',
    title: t('portal.showcase.routingCards.stickySessionTitle'),
    desc: t('portal.showcase.routingCards.stickySessionDesc'),
  },
])

const comparisonRows = computed(() => [
  {
    feature: t('home.comparison.items.pricing.feature'),
    official: t('home.comparison.items.pricing.official'),
    us: t('home.comparison.items.pricing.us'),
  },
  {
    feature: t('home.comparison.items.models.feature'),
    official: t('home.comparison.items.models.official'),
    us: t('home.comparison.items.models.us'),
  },
  {
    feature: t('home.comparison.items.management.feature'),
    official: t('home.comparison.items.management.official'),
    us: t('home.comparison.items.management.us'),
  },
  {
    feature: t('home.comparison.items.stability.feature'),
    official: t('home.comparison.items.stability.official'),
    us: t('home.comparison.items.stability.us'),
  },
  {
    feature: t('home.comparison.items.control.feature'),
    official: t('home.comparison.items.control.official'),
    us: t('home.comparison.items.control.us'),
  },
])

// ==================== Live Model Plaza Preview ====================

const plazaData = ref<ModelPlazaResponse | null>(null)
const plazaLoading = ref(false)

interface PreviewModelCard {
  key: string
  name: string
  vendor: ModelVendorId
  vendorLabel: string
  groupName: string
  rateLabel: string
  savingsPercent: number | null
  isPerCall: boolean
  inputPrice: string
  outputPrice: string
  officialInputPrice: string | null
  officialOutputPrice: string | null
  cacheReadPrice: string
  perCallPrice: string
}

const FLAGSHIP_VENDOR_ORDER: ModelVendorId[] = [
  'anthropic',
  'openai',
  'google',
  'deepseek',
  'qwen',
  'zhipu',
  'minimax',
  'kimi',
  'xai',
  'meta',
  'mistral',
]

const previewModels = computed<PreviewModelCard[]>(() => {
  const aggregated = buildAggregatedCatalog(plazaData.value?.groups ?? [])
  if (aggregated.length === 0) return []

  // Prioritize 1 flagship model per distinct vendor first so the 6-card showcase spans major brands in color
  const picked: typeof aggregated = []
  const usedNames = new Set<string>()

  for (const vendor of FLAGSHIP_VENDOR_ORDER) {
    if (picked.length >= 6) break
    const candidates = aggregated.filter((item) => item.vendor === vendor && !usedNames.has(item.name))
    if (candidates.length === 0) continue
    // Prefer flagship chat models with higher output pricing / non-mini variants when multiple exist
    candidates.sort((a, b) => {
      const aFlagship = /sonnet|opus|gpt-5|gpt-4o|2\.5-pro|reasoner|chat|max|pro/i.test(a.name) ? 1 : 0
      const bFlagship = /sonnet|opus|gpt-5|gpt-4o|2\.5-pro|reasoner|chat|max|pro/i.test(b.name) ? 1 : 0
      if (aFlagship !== bFlagship) return bFlagship - aFlagship
      return a.name.localeCompare(b.name)
    })
    picked.push(candidates[0])
    usedNames.add(candidates[0].name)
  }

  for (const item of aggregated) {
    if (picked.length >= 6) break
    if (usedNames.has(item.name)) continue
    picked.push(item)
    usedNames.add(item.name)
  }

  return picked.map((item) => {
    const offer = item.defaultOffer
    const inputPrice = formatCatalogPrice(offer.paidInput, '1m')
    const outputPrice = formatCatalogPrice(offer.paidOutput, '1m')
    const officialInputPrice =
      offer.officialInput != null && offer.paidInput != null && offer.officialInput > offer.paidInput
        ? formatCatalogPrice(offer.officialInput, '1m')
        : null
    const officialOutputPrice =
      offer.officialOutput != null && offer.paidOutput != null && offer.officialOutput > offer.paidOutput
        ? formatCatalogPrice(offer.officialOutput, '1m')
        : null

    return {
      key: `${offer.groupId}:${item.name}`,
      name: item.name,
      vendor: item.vendor,
      vendorLabel: item.vendorLabel,
      groupName: offer.groupName,
      rateLabel: formatRateMultiplier(offer.effectiveRate),
      savingsPercent: item.savingsPercent,
      isPerCall: offer.isPerCall,
      inputPrice,
      outputPrice,
      officialInputPrice,
      officialOutputPrice,
      cacheReadPrice: formatCatalogPrice(offer.paidCacheRead, '1m'),
      perCallPrice: formatCatalogPrice(offer.paidPerRequest, '1m', true),
    }
  })
})

function handleOpenModelDetail(modelName: string): void {
  if (modelPlazaRequiresAuth.value && !isAuthenticated.value) {
    void openAuthModal('login', `/pricing?q=${encodeURIComponent(modelName)}`)
    return
  }
  void router.push({ path: '/pricing', query: { q: modelName } })
}

// ==================== FAQ ====================

const openFaqIndex = ref<number>(0)
const faqItems = computed(() => [
  { q: t('portal.faq.q1'), a: t('portal.faq.a1') },
  { q: t('portal.faq.q2'), a: t('portal.faq.a2') },
  { q: t('portal.faq.q3'), a: t('portal.faq.a3') },
  { q: t('portal.faq.q4'), a: t('portal.faq.a4') },
])

// ==================== Actions ====================

async function handleGetApiKey(): Promise<void> {
  if (isAuthenticated.value) {
    await router.push('/keys')
  } else {
    await openAuthModal('login', '/keys')
  }
}

async function handleExploreModels(): Promise<void> {
  if (modelPlazaRequiresAuth.value && !isAuthenticated.value) {
    await openAuthModal('login', '/pricing')
  } else {
    await router.push('/pricing')
  }
}

async function handleBottomPrimary(): Promise<void> {
  if (isAuthenticated.value) {
    await router.push('/keys')
  } else if (appStore.cachedPublicSettings?.registration_enabled !== false) {
    await openAuthModal('register', '/keys')
  } else {
    await openAuthModal('login', '/keys')
  }
}

onMounted(async () => {
  if (!appStore.publicSettingsLoaded) {
    await appStore.fetchPublicSettings()
  }
  if (
    modelPlazaEnabled.value &&
    !(modelPlazaRequiresAuth.value && !isAuthenticated.value)
  ) {
    plazaLoading.value = true
    try {
      plazaData.value = await getModelPlaza()
    } catch {
      plazaData.value = null
    } finally {
      plazaLoading.value = false
    }
  }
})
</script>
