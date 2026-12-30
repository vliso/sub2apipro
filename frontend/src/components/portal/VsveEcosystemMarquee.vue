<template>
  <div
    class="vsve-marquee-shell relative rounded-2xl border border-[#27272a] bg-[#09090b] py-1 shadow-sm"
    :aria-label="t('portal.hero.ecosystemLabel')"
  >
    <!-- Viewport owns vertical padding so hover lift + border + glow never clip -->
    <div class="vsve-marquee-viewport overflow-hidden py-3">
      <div class="vsve-marquee-track flex w-max items-center">
        <!-- Render 2 identical groups for seamless 50% infinite loop -->
        <div
          v-for="copy in 2"
          :key="copy"
          class="flex shrink-0 items-center gap-3 pr-3"
          :aria-hidden="copy === 2 ? 'true' : undefined"
        >
          <button
            v-for="item in products"
            :key="`${copy}-${item.id}`"
            type="button"
            class="vsve-marquee-item group inline-flex items-center gap-2.5 rounded-xl border border-transparent px-3.5 py-2 text-xs font-medium text-[#b4b4bc]"
            @click="handleItemClick(item.id)"
          >
            <!-- Official Brand SVG Logos -->
            <span
              class="inline-flex h-5 w-5 shrink-0 items-center justify-center opacity-85 transition-all duration-200 group-hover:scale-105 group-hover:opacity-100"
            >
              <ModelVendorIcon
                v-if="item.vendor"
                :vendor="item.vendor"
                :model="item.id === 'anthropic' || item.id === 'openai' ? undefined : item.id"
                size="sm"
                class="[&_svg]:text-white"
              />

              <!-- Cursor prism/pointer -->
              <svg
                v-else-if="item.toolIcon === 'cursor'"
                class="h-[18px] w-[18px] text-white"
                viewBox="0 0 24 24"
                fill="none"
                stroke="currentColor"
                stroke-width="1.75"
                stroke-linejoin="round"
              >
                <path d="M12 2.5 20.5 7.5v9L12 21.5 3.5 16.5v-9L12 2.5Z" />
                <path d="M12 2.5v19M20.5 7.5 12 12 3.5 7.5" />
              </svg>

              <!-- VS Code brand blue ribbon -->
              <svg
                v-else-if="item.toolIcon === 'vscode'"
                class="h-[18px] w-[18px] text-[#22A7F2]"
                viewBox="0 0 24 24"
                fill="none"
                stroke="currentColor"
                stroke-width="1.8"
                stroke-linecap="round"
                stroke-linejoin="round"
              >
                <path d="M16.5 3.5 20.5 5.5v13l-4 2-9-8.5 9-8.5Z" />
                <path d="M16.5 3.5v17M3.5 8.5l4 3.5-4 3.5" />
              </svg>

              <!-- Cherry Studio rose twin cherries -->
              <svg
                v-else
                class="h-[18px] w-[18px] text-[#F43F5E]"
                viewBox="0 0 24 24"
                fill="none"
                stroke="currentColor"
                stroke-width="1.8"
                stroke-linecap="round"
                stroke-linejoin="round"
              >
                <circle cx="8.5" cy="16" r="3.5" />
                <circle cx="16" cy="15" r="3.5" />
                <path d="M9.5 12.6C10.5 8.5 13 6 16.5 5M15.5 11.5C15 8.5 14.5 6.5 16.5 5" />
              </svg>
            </span>

            <span class="whitespace-nowrap tracking-tight transition-colors duration-200 group-hover:text-white">
              {{ item.name }}
            </span>
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import ModelVendorIcon from '@/components/icons/ModelVendorIcon.vue'
import type { ModelVendorId } from '@/components/modelPlaza/catalogUtils'

const router = useRouter()
const { t } = useI18n()

interface EcosystemProduct {
  id: string
  name: string
  vendor?: ModelVendorId
  toolIcon?: 'cursor' | 'vscode' | 'cherry'
}

const products: EcosystemProduct[] = [
  { id: 'claude-code', name: 'Claude Code', vendor: 'anthropic' },
  { id: 'codex', name: 'Codex', vendor: 'openai' },
  { id: 'cursor', name: 'Cursor', toolIcon: 'cursor' },
  { id: 'vscode', name: 'VS Code', toolIcon: 'vscode' },
  { id: 'openai', name: 'OpenAI', vendor: 'openai' },
  { id: 'anthropic', name: 'Anthropic', vendor: 'anthropic' },
  { id: 'gemini', name: 'Gemini', vendor: 'google' },
  { id: 'deepseek', name: 'DeepSeek', vendor: 'deepseek' },
  { id: 'grok', name: 'xAI Grok', vendor: 'xai' },
  { id: 'qwen', name: 'Qwen', vendor: 'qwen' },
  { id: 'kimi', name: 'Kimi', vendor: 'kimi' },
  { id: 'glm', name: 'GLM', vendor: 'zhipu' },
  { id: 'minimax', name: 'MiniMax', vendor: 'minimax' },
  { id: 'cherry-studio', name: 'Cherry Studio', toolIcon: 'cherry' },
]

function handleItemClick(_id: string): void {
  void router.push('/quickstart')
}
</script>

<style scoped>
.vsve-marquee-viewport {
  -webkit-mask-image: linear-gradient(
    to right,
    transparent 0%,
    #000 7%,
    #000 93%,
    transparent 100%
  );
  mask-image: linear-gradient(
    to right,
    transparent 0%,
    #000 7%,
    #000 93%,
    transparent 100%
  );
}

.vsve-marquee-track {
  animation: vsveMarqueeLeft 34s linear infinite;
  will-change: transform;
}

.vsve-marquee-shell:hover .vsve-marquee-track {
  animation-play-state: paused;
}

.vsve-marquee-item {
  transition:
    transform 0.22s cubic-bezier(0.22, 1, 0.36, 1),
    background-color 0.2s ease,
    border-color 0.2s ease,
    box-shadow 0.2s ease,
    color 0.2s ease;
}

.vsve-marquee-item:hover {
  transform: translateY(-2px);
  background-color: rgba(255, 255, 255, 0.09);
  border-color: rgba(255, 255, 255, 0.22);
  box-shadow: 0 6px 16px -6px rgba(0, 0, 0, 0.75);
  color: #ffffff;
}

.vsve-marquee-item:active {
  transform: translateY(0) scale(0.98);
}

@keyframes vsveMarqueeLeft {
  0% {
    transform: translate3d(0, 0, 0);
  }
  100% {
    transform: translate3d(-50%, 0, 0);
  }
}

@media (prefers-reduced-motion: reduce) {
  .vsve-marquee-track {
    animation: none;
  }
}
</style>
