<template>
  <!-- Console Embedded Mode (?embedded=1 while logged in): standardized VsvePageHeader shell -->
  <AppLayout v-if="isEmbedded" hide-page-header>
    <VsveModelPlazaCatalog :response="plazaData" :loading="loading" :error="loadFailed" embedded />
  </AppLayout>

  <!-- Public Portal Mode (wide architectural frame for 260px filter rail + 3-col cards) -->
  <PortalLayout v-else wide>
    <!-- Auth Required Gate -->
    <section
      v-if="requiresLoginPrompt"
      class="px-4 py-20 text-center sm:px-8 lg:px-10"
    >
      <div class="mx-auto max-w-md rounded-2xl border border-gray-200 bg-gray-50/70 p-8 dark:border-dark-800 dark:bg-dark-900">
        <h1 class="text-base font-semibold text-gray-900 dark:text-white">
          {{ t('portal.pricingPage.loginRequiredTitle') }}
        </h1>
        <p class="mt-2 text-xs leading-relaxed text-gray-500 dark:text-dark-400">
          {{ t('portal.pricingPage.loginRequiredDesc') }}
        </p>
        <button
          type="button"
          class="mt-5 inline-flex h-9 items-center justify-center gap-1.5 rounded-full bg-[#09090b] px-5 text-xs font-medium text-white transition-colors hover:bg-[#27272a] dark:bg-[#fafafa] dark:text-[#09090b] dark:hover:bg-[#e4e4e7]"
          @click="openAuthModal('login', '/pricing')"
        >
          <span>{{ t('portal.nav.loginOrRegister') }}</span>
          <span aria-hidden="true">&rarr;</span>
        </button>
      </div>
    </section>

    <!-- Unified Model Plaza Catalog -->
    <VsveModelPlazaCatalog
      v-else
      :response="plazaData"
      :loading="loading"
      :error="loadFailed"
    />
  </PortalLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import AppLayout from '@/components/layout/AppLayout.vue'
import PortalLayout from '@/components/layout/PortalLayout.vue'
import VsveModelPlazaCatalog from '@/components/modelPlaza/VsveModelPlazaCatalog.vue'
import { getModelPlaza, type ModelPlazaResponse } from '@/api/modelPlaza'
import { useAuthModal } from '@/composables/useAuthModal'
import { useAppStore, useAuthStore } from '@/stores'
import { extractApiErrorStatus } from '@/utils/apiError'

const route = useRoute()
const { t } = useI18n()
const appStore = useAppStore()
const authStore = useAuthStore()
const { openAuthModal } = useAuthModal()

const isEmbedded = computed(() => route.query.embedded === '1' && authStore.isAuthenticated)

const plazaData = ref<ModelPlazaResponse | null>(null)
const loading = ref(true)
const loadFailed = ref(false)
const requiresLoginPrompt = ref(false)

onMounted(async () => {
  void appStore.fetchPublicSettings()
  try {
    plazaData.value = await getModelPlaza()
  } catch (err: unknown) {
    const status = extractApiErrorStatus(err)
    if (status === 401 || status === 403) {
      requiresLoginPrompt.value = true
    } else {
      loadFailed.value = true
    }
  } finally {
    loading.value = false
  }
})
</script>
