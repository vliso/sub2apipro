<template>
  <div class="min-h-screen bg-white text-gray-900 dark:bg-dark-950 dark:text-dark-50">
    <!-- Fixed 64px Frosted-Glass Navigation Bar -->
    <VsveTopNavbar />

    <!-- Clean Seamless Minimalist Canvas -->
    <div class="flex min-h-screen flex-col pt-16">
      <div
        ref="portalFrameRef"
        class="mx-auto w-full flex-1 bg-white dark:bg-dark-950"
        :class="wide ? 'max-w-[1400px]' : 'max-w-[1200px]'"
      >
        <!-- Main View Content -->
        <main class="vsve-portal-enter">
          <slot />
        </main>
      </div>

      <!-- Full-Bleed Obsidian Footer with Luminous Pattern Waves + Smoked Apple Glass -->
      <footer
        class="relative mt-auto w-full border-t border-black/10 bg-[#09090b] text-white dark:border-white/10 dark:bg-[#050507]"
      >
        <!-- Clipped Pattern Waves + Smoked Apple Glass Background Layers -->
        <div aria-hidden="true" class="pointer-events-none absolute inset-0 overflow-hidden">
          <VsvePatternWaves
            pattern="dot"
            wave="silk"
            :spacing="9"
            :mark-size="0.95"
            :depth="0.95"
            :shine="0.95"
            :contrast="1.28"
            :speed="0.34"
            :direction="20"
            :color="isDark ? '#e4e4e7' : '#ffffff'"
            background-color="transparent"
            fade="edges"
            :fade-size="0.32"
            :opacity="isDark ? 0.72 : 0.84"
            :interactive="true"
            :cursor-size="52"
            :cursor-strength="0.65"
          />
          <!-- Smoked Apple Frosted Glass veil + subtle top specular hairline -->
          <div
            class="absolute inset-0 bg-[#09090b]/26 backdrop-blur-[1.5px] dark:bg-[#050507]/36"
            style="box-shadow: inset 0 1px 0 0 rgba(255, 255, 255, 0.12);"
          />
          <div
            class="absolute inset-0 bg-gradient-to-r from-[#09090b]/48 via-[#09090b]/18 to-[#09090b]/36 dark:from-[#050507]/55 dark:via-[#050507]/24 dark:to-[#050507]/42"
          />
        </div>

        <div
          class="relative z-10 mx-auto grid grid-cols-1 gap-8 px-6 py-12 sm:grid-cols-2 lg:grid-cols-5 lg:px-10"
          :class="wide ? 'max-w-[1400px]' : 'max-w-[1200px]'"
        >
              <!-- Brand Column -->
              <div class="lg:col-span-2">
                <router-link to="/" class="inline-flex items-center gap-2.5">
                  <img
                    :src="brandLogoSrc"
                    :alt="siteName"
                    class="h-7 w-7 rounded-md object-contain ring-1 ring-white/15"
                  />
                  <span class="text-sm font-semibold tracking-tight text-white">
                    {{ siteName }}
                  </span>
                </router-link>
                <p class="mt-3 max-w-xs text-xs leading-relaxed text-zinc-300">
                  {{ siteSubtitle || t('portal.footer.tagline') }}
                </p>
                <div class="mt-4 inline-flex items-center gap-2 rounded-full border border-white/15 bg-white/[0.08] px-3 py-1 text-[11px] font-medium text-zinc-100 shadow-[0_2px_12px_rgba(0,0,0,0.25)] backdrop-blur-xl">
                  <span class="h-1.5 w-1.5 rounded-full bg-emerald-400" />
                  <span>{{ t('portal.footer.allOperational') }}</span>
                </div>
              </div>

              <!-- Column 1: Product -->
              <div>
                <h3 class="text-xs font-semibold uppercase tracking-wider text-white">
                  {{ t('portal.footer.colProduct') }}
                </h3>
                <ul class="mt-3.5 space-y-2.5 text-xs text-zinc-300">
                  <li>
                    <router-link to="/" class="transition-colors hover:text-white">
                      {{ t('portal.nav.home') }}
                    </router-link>
                  </li>
                  <li v-if="modelPlazaEnabled">
                    <router-link to="/pricing" class="transition-colors hover:text-white">
                      {{ t('portal.nav.pricing') }}
                    </router-link>
                  </li>
                  <li>
                    <button
                      type="button"
                      class="transition-colors hover:text-white"
                      @click="handleConsoleLink"
                    >
                      {{ t('portal.nav.console') }}
                    </button>
                  </li>
                </ul>
              </div>

              <!-- Column 2: Developers -->
              <div>
                <h3 class="text-xs font-semibold uppercase tracking-wider text-white">
                  {{ t('portal.footer.colDevelopers') }}
                </h3>
                <ul class="mt-3.5 space-y-2.5 text-xs text-zinc-300">
                  <li>
                    <router-link to="/quickstart" class="transition-colors hover:text-white">
                      {{ t('portal.nav.quickstart') }}
                    </router-link>
                  </li>
                  <li>
                    <router-link to="/docs" class="transition-colors hover:text-white">
                      {{ t('portal.footer.apiReference') }}
                    </router-link>
                  </li>
                  <li>
                    <router-link to="/key-usage" class="transition-colors hover:text-white">
                      {{ t('portal.footer.keyUsageQuery') }}
                    </router-link>
                  </li>
                </ul>
              </div>

              <!-- Column 3: Support & Status -->
              <div>
                <h3 class="text-xs font-semibold uppercase tracking-wider text-white">
                  {{ t('portal.footer.colSupport') }}
                </h3>
                <ul class="mt-3.5 space-y-2.5 text-xs text-zinc-300">
                  <li>
                    <router-link to="/status" class="transition-colors hover:text-white">
                      {{ t('portal.nav.status') }}
                    </router-link>
                  </li>
                  <li v-if="docUrl">
                    <a
                      :href="docUrl"
                      target="_blank"
                      rel="noopener noreferrer"
                      class="transition-colors hover:text-white"
                    >
                      {{ t('home.viewDocs') }} &nearr;
                    </a>
                  </li>
                  <li v-if="contactInfo">
                    <span class="break-all text-zinc-300">{{ contactInfo }}</span>
                  </li>
                </ul>
              </div>
            </div>

        <!-- Copyright Bottom Hairline (Smoked Frosted Glass Strip) -->
        <div class="relative z-10 border-t border-white/10 bg-black/35 backdrop-blur-md">
          <div
            class="mx-auto flex flex-col items-center justify-between gap-2 px-6 py-5 text-xs text-zinc-400 sm:flex-row lg:px-10"
            :class="wide ? 'max-w-[1400px]' : 'max-w-[1200px]'"
          >
            <span>&copy; {{ currentYear }} {{ siteName }}. {{ t('home.footer.allRightsReserved') }}</span>
            <span class="font-mono text-[11px] text-zinc-400">OpenAI &middot; Anthropic &middot; Gemini Compatible</span>
          </div>
        </div>
      </footer>
    </div>

    <!-- Floating Back-to-Top Button with Scroll Progress Ring -->
    <VsveBackToTop />
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import VsveTopNavbar from '@/components/navigation/VsveTopNavbar.vue'
import VsveBackToTop from '@/components/common/VsveBackToTop.vue'
import VsvePatternWaves from '@/components/common/VsvePatternWaves.vue'
import { useAuthModal } from '@/composables/useAuthModal'
import { useJellyScroll } from '@/composables/useJellyScroll'
import { useThemeMode } from '@/composables/useThemeMode'
import { useAppStore, useAuthStore } from '@/stores'
import { sanitizeUrl } from '@/utils/url'

withDefaults(
  defineProps<{
    wide?: boolean
  }>(),
  {
    wide: false,
  }
)

const router = useRouter()
const { t } = useI18n()
const appStore = useAppStore()
const authStore = useAuthStore()
const { openAuthModal } = useAuthModal()
const { isDark, resolveBrandLogo } = useThemeMode()

const portalFrameRef = ref<HTMLElement | null>(null)
useJellyScroll(portalFrameRef)

const currentYear = new Date().getFullYear()
const siteName = computed(() => appStore.siteName || 'VSVE')
const siteSubtitle = computed(() => appStore.cachedPublicSettings?.site_subtitle?.trim() || '')
const docUrl = computed(() => sanitizeUrl(appStore.docUrl || appStore.cachedPublicSettings?.doc_url || ''))
const contactInfo = computed(() => appStore.contactInfo || appStore.cachedPublicSettings?.contact_info || '')
const modelPlazaEnabled = computed(
  () => appStore.cachedPublicSettings?.model_plaza_enabled !== false
)

const brandLogoSrc = computed(() =>
  resolveBrandLogo(
    appStore.siteLogoLight || appStore.cachedPublicSettings?.site_logo_light,
    appStore.siteLogoDark || appStore.cachedPublicSettings?.site_logo_dark,
    appStore.siteLogo || appStore.cachedPublicSettings?.site_logo
  )
)

async function handleConsoleLink(): Promise<void> {
  if (authStore.isAuthenticated) {
    await router.push(authStore.isAdmin ? '/admin/dashboard' : '/dashboard')
  } else {
    await openAuthModal('login', '/dashboard')
  }
}
</script>
