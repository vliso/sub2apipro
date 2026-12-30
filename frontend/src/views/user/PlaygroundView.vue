<template>
  <AppLayout hide-page-header full-bleed>
    <div
      ref="chatRoot"
      class="playground-shell flex min-h-0 flex-1 flex-col bg-[var(--vsve-kumo-canvas)]"
      @pointerdown.capture="session.recordActivity"
      @keydown.capture="session.recordActivity"
      @input.capture="session.recordActivity"
    >
      <!-- Top Header Bar -->
      <div
        class="playground-heading flex shrink-0 flex-wrap items-center justify-between gap-3 border-b border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-base)] px-4 py-3 sm:px-6"
      >
        <div class="min-w-0">
          <h1 class="text-base font-semibold tracking-tight text-gray-950 dark:text-white">
            {{ t('playground.title') }}
          </h1>
          <p class="mt-0.5 text-xs text-gray-500 dark:text-dark-400">
            {{ t('playground.subtitle') }}
          </p>
        </div>
        <div
          v-if="isStreaming"
          class="badge badge-gray"
          data-test="playground-bg-indicator"
        >
          <span class="h-1.5 w-1.5 animate-pulse rounded-full bg-emerald-500" />
          <span>{{ t('playground.backgroundRunning') }}</span>
        </div>
      </div>

      <!-- Secondary Toolbar: Model Picker + API Key + Panel Toggles -->
      <div
        class="playground-tools flex shrink-0 flex-wrap items-center justify-between gap-2.5 border-b border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-elevated)]/65 px-4 py-2 sm:px-6"
      >
        <div class="flex flex-wrap items-center gap-2">
          <!-- Model Selector Pill -->
          <button
            type="button"
            class="inline-flex h-8 items-center gap-2 rounded-lg border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-base)] px-2.5 text-xs font-medium text-gray-900 shadow-2xs transition-colors hover:border-gray-400 disabled:cursor-not-allowed disabled:opacity-50 dark:text-white dark:hover:border-dark-500"
            :disabled="modelPickerDisabled"
            ref="modelPickerRef"
            aria-haspopup="dialog"
            :aria-expanded="modelModalOpen"
            data-test="playground-model-picker"
            @click="openModelModal"
          >
            <ModelVendorIcon :vendor="currentVendor" :model="selectedModelName" size="sm" />
            <span class="max-w-[200px] truncate font-mono text-xs font-semibold">
              {{ selectedModelName || t('playground.selectModel') }}
            </span>
            <Icon name="chevronDown" size="xs" class="text-gray-400" />
          </button>

          <!-- Custom Pixel-Aligned API Key Dropdown -->
          <div v-if="activeKeys.length > 0" ref="keyDropdownRef" class="relative inline-flex h-8 items-center">
            <button
              type="button"
              class="inline-flex h-8 max-w-[240px] items-center gap-1.5 rounded-lg border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-base)] px-2.5 text-xs font-medium text-gray-700 transition-colors hover:border-gray-400 dark:text-dark-200 dark:hover:border-dark-500"
              :aria-label="t('playground.apiKeyLabel')"
              :aria-expanded="keyDropdownOpen"
              @click.stop="keyDropdownOpen = !keyDropdownOpen"
            >
              <Icon name="key" size="xs" class="shrink-0 text-gray-400 dark:text-dark-400" />
              <span class="truncate">{{ selectedApiKeyLabel }}</span>
              <Icon
                name="chevronDown"
                size="xs"
                class="shrink-0 text-gray-400 transition-transform duration-150"
                :class="keyDropdownOpen ? 'rotate-180' : ''"
              />
            </button>

            <div
              v-if="keyDropdownOpen"
              class="absolute left-0 top-full z-40 mt-1.5 max-h-64 w-64 overflow-y-auto rounded-xl border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-base)] p-1 shadow-xl"
            >
              <button
                v-for="k in activeKeys"
                :key="k.id"
                type="button"
                class="flex w-full items-center justify-between gap-2 rounded-lg px-2.5 py-1.5 text-left text-xs transition-colors"
                :class="
                  selectedKeyId === k.id
                    ? 'bg-gray-950 font-medium text-white dark:bg-white dark:text-gray-950'
                    : 'text-gray-700 hover:bg-[var(--vsve-kumo-elevated)] dark:text-dark-200'
                "
                @click="selectApiKey(k.id)"
              >
                <span class="min-w-0 truncate">
                  <span class="block truncate">{{ k.name }}</span>
                  <span
                    class="block truncate text-[10px]"
                    :class="selectedKeyId === k.id ? 'opacity-75' : 'text-gray-400 dark:text-dark-400'"
                  >
                    {{ k.group?.name || t('playground.defaultGroup') }}
                  </span>
                </span>
                <Icon v-if="selectedKeyId === k.id" name="check" size="xs" class="shrink-0" />
              </button>
            </div>
          </div>
          <router-link
            v-else-if="!loadingInit"
            to="/keys"
            class="inline-flex h-8 items-center gap-1.5 rounded-lg border border-amber-300/70 bg-amber-50 px-2.5 text-xs font-medium text-amber-800 transition-colors hover:bg-amber-100 dark:border-amber-500/30 dark:bg-amber-500/10 dark:text-amber-200"
          >
            <Icon name="key" size="xs" />
            <span>{{ t('playground.createKeyFirst') }}</span>
          </router-link>
        </div>

        <div class="flex items-center gap-1.5">
          <button
            v-if="messages.length > 0"
            type="button"
            class="btn btn-ghost btn-sm h-8 text-gray-500 hover:text-gray-950 dark:text-dark-400 dark:hover:text-white"
            :disabled="isStreaming"
            data-test="playground-clear-btn"
            @click="handleClearConversation"
          >
            <Icon name="trash" size="xs" />
            <span>{{ t('playground.clearConversation') }}</span>
          </button>

          <button
            type="button"
            class="inline-flex h-8 items-center gap-1.5 rounded-lg border px-2.5 text-xs font-medium transition-colors"
            :class="
              showSystemPrompt
                ? 'border-gray-950 bg-gray-950 text-white dark:border-white dark:bg-white dark:text-gray-950'
                : 'border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-base)] text-gray-600 hover:text-gray-950 dark:text-dark-300 dark:hover:text-white'
            "
            @click="showSystemPrompt = !showSystemPrompt"
          >
            <Icon name="document" size="xs" />
            <span>{{ t('playground.systemPrompt') }}</span>
          </button>

          <button
            type="button"
            class="inline-flex h-8 items-center gap-1.5 rounded-lg border px-2.5 text-xs font-medium transition-colors"
            :class="
              showParamsDrawer
                ? 'border-gray-950 bg-gray-950 text-white dark:border-white dark:bg-white dark:text-gray-950'
                : 'border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-base)] text-gray-600 hover:text-gray-950 dark:text-dark-300 dark:hover:text-white'
            "
            @click="showParamsDrawer = !showParamsDrawer"
          >
            <Icon name="cog" size="xs" />
            <span>{{ t('playground.parameters') }}</span>
          </button>
        </div>
      </div>

      <!-- Body Split: Main Chat Canvas + Right Adaptive Parameters Panel -->
      <div class="playground-body relative flex min-h-0 flex-1 overflow-hidden">
        <!-- Main Chat Column -->
        <div class="flex min-w-0 flex-1 flex-col overflow-hidden">
          <!-- Collapsible System Prompt Box -->
          <Transition name="vsve-collapse">
            <div
              v-if="showSystemPrompt"
              class="playground-prompt shrink-0 border-b border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-base)] px-4 py-3 sm:px-6"
            >
              <div class="mx-auto max-w-3xl">
                <div class="mb-1.5 flex items-center justify-between">
                  <label for="playground-system-prompt" class="text-[11px] font-semibold uppercase tracking-wider text-gray-500 dark:text-dark-400">
                    {{ t('playground.systemPrompt') }}
                  </label>
                  <button
                    v-if="systemPrompt"
                    type="button"
                    class="text-[11px] text-gray-400 hover:text-gray-700 dark:hover:text-dark-200"
                    @click="systemPrompt = ''"
                  >
                    {{ t('common.clear') }}
                  </button>
                </div>
                <textarea
                  id="playground-system-prompt"
                  v-model="systemPrompt"
                  rows="2"
                  class="w-full resize-none rounded-lg border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-elevated)] px-3 py-2 text-xs text-gray-900 placeholder-gray-400 focus:border-gray-900 focus:outline-none dark:text-white dark:focus:border-white"
                  :placeholder="t('playground.systemPromptPlaceholder')"
                />
              </div>
            </div>
          </Transition>

          <!-- Messages Viewport -->
          <div
            ref="messagesContainerRef"
            class="playground-messages min-h-0 flex-1 overflow-y-auto px-4 py-6 sm:px-6"
            @scroll="handleMessagesScroll"
          >
            <!-- Empty Hero State -->
            <div
              v-if="messages.length === 0"
              class="mx-auto flex min-h-full max-w-2xl flex-col items-center justify-center py-4 text-center"
            >
              <div class="my-auto flex w-full flex-col items-center">
                <div
                  class="flex h-10 w-10 items-center justify-center rounded-xl border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-elevated)] sm:h-12 sm:w-12"
                >
                  <ModelVendorIcon :vendor="currentVendor" :model="selectedModelName" size="detail" />
                </div>

                <h2 class="mt-4 max-w-full text-lg font-semibold tracking-tight text-gray-950 [overflow-wrap:anywhere] dark:text-white sm:text-2xl">
                  {{ t('playground.emptyHeading', { model: selectedModelName || 'VSVE AI' }) }}
                </h2>
                <p class="mt-1.5 text-xs text-gray-500 dark:text-dark-400">
                  {{ modelPickerDisabled ? t('playground.catalogDisabled') : t('playground.emptySubheading') }}
                </p>

                <!-- Starter Prompt Chips -->
                <div class="mt-5 flex flex-wrap items-center justify-center gap-2">
                  <button
                    v-for="(prompt, idx) in starterPrompts"
                    :key="idx"
                    type="button"
                    class="rounded-full border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-base)] px-3.5 py-1.5 text-xs text-gray-700 transition-colors hover:border-gray-400 hover:text-gray-950 dark:text-dark-200 dark:hover:border-dark-500 dark:hover:text-white"
                    @click="applyStarterPrompt(prompt)"
                  >
                    {{ prompt }}
                  </button>
                </div>
              </div>
            </div>

            <!-- Conversation Bubbles -->
            <div v-else class="mx-auto max-w-3xl space-y-5">
              <div
                v-for="(msg, msgIdx) in messages"
                :key="msg.id"
                class="flex gap-3"
                :class="msg.role === 'user' ? 'justify-end' : 'justify-start'"
              >
                <div
                  v-if="msg.role === 'assistant'"
                  class="mt-0.5 flex h-7 w-7 shrink-0 items-center justify-center rounded-lg border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-elevated)]"
                >
                  <ModelVendorIcon :model="msg.model || ''" size="list" />
                </div>

                <div
                  class="min-w-0 max-w-[85%] rounded-2xl px-4 py-3 text-sm leading-relaxed"
                  :class="
                    msg.role === 'user'
                      ? 'bg-gray-950 text-white dark:bg-white dark:text-gray-950'
                      : msg.error
                        ? 'border border-red-200 bg-red-50 text-red-700 dark:border-red-500/30 dark:bg-red-500/10 dark:text-red-300'
                        : 'border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-base)] text-gray-900 dark:text-dark-100'
                  "
                >
                  <!-- User Bubble -->
                  <div v-if="msg.role === 'user'" class="whitespace-pre-wrap">{{ msg.content }}</div>

                  <!-- Assistant Bubble -->
                  <div v-else class="playground-prose">
                    <PlaygroundMarkdown v-if="msg.content" :content="msg.content" @click="handleProseClick" />

                    <!-- Structured Multimodal Image Outputs -->
                    <div
                      v-if="msg.images && msg.images.length > 0"
                      class="mt-3 grid gap-2.5"
                      :class="msg.images.length > 1 ? 'grid-cols-1 sm:grid-cols-2' : 'grid-cols-1'"
                    >
                      <div
                        v-for="(img, imgIdx) in msg.images"
                        :key="`${msg.id}-img-${imgIdx}`"
                        class="group relative overflow-hidden rounded-xl border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-elevated)]"
                      >
                        <img
                          :src="img.url"
                          :alt="img.alt || 'Generated image'"
                          loading="lazy"
                          referrerpolicy="no-referrer"
                          class="max-h-96 w-full cursor-zoom-in object-contain"
                          @click="lightboxImage = img.url"
                        />
                        <div
                          class="absolute right-2 top-2 flex items-center gap-1.5 opacity-85 transition-opacity duration-150 sm:opacity-0 sm:group-hover:opacity-100"
                        >
                          <button
                            type="button"
                            class="inline-flex h-7 items-center gap-1 rounded-lg bg-black/70 px-2 text-[11px] font-medium text-white backdrop-blur-md transition-colors hover:bg-black/85"
                            @click.stop="lightboxImage = img.url"
                          >
                            <Icon name="eye" size="xs" />
                            <span>{{ t('playground.previewImage') }}</span>
                          </button>
                          <button
                            type="button"
                            class="inline-flex h-7 items-center gap-1 rounded-lg bg-black/70 px-2 text-[11px] font-medium text-white backdrop-blur-md transition-colors hover:bg-black/85"
                            @click.stop="downloadGeneratedImage(img.url, imgIdx)"
                          >
                            <Icon name="download" size="xs" />
                            <span>{{ t('playground.downloadImage') }}</span>
                          </button>
                        </div>
                      </div>
                    </div>

                    <!-- Streaming Typing Dots -->
                    <div
                      v-else-if="!msg.content && msg.streaming"
                      class="flex items-center gap-1.5 py-1 text-xs text-gray-400"
                    >
                      <span class="h-1.5 w-1.5 animate-bounce rounded-full bg-current" />
                      <span class="h-1.5 w-1.5 animate-bounce rounded-full bg-current [animation-delay:0.15s]" />
                      <span class="h-1.5 w-1.5 animate-bounce rounded-full bg-current [animation-delay:0.3s]" />
                    </div>
                  </div>

                  <!-- Assistant Message Telemetry Footer -->
                  <div
                    v-if="msg.role === 'assistant' && !msg.streaming"
                    class="mt-2.5 flex flex-wrap items-center justify-between gap-3 border-t border-[var(--vsve-kumo-hairline)] pt-2 text-[11px] text-gray-400 dark:text-dark-400"
                  >
                    <div class="vsve-mono-num flex min-w-0 flex-wrap items-center gap-x-3 gap-y-0.5 font-mono">
                      <span v-if="msg.model" class="min-w-0 [overflow-wrap:anywhere]">{{ msg.model }}</span>
                      <span v-if="msg.ttftMs != null">{{ t('playground.ttftShort') }} {{ msg.ttftMs }}ms</span>
                      <span v-if="msg.latencyMs != null">{{ (msg.latencyMs / 1000).toFixed(2) }}s</span>
                      <span v-if="msg.totalTokens != null">{{ msg.totalTokens }} tokens</span>
                    </div>
                    <div class="flex items-center gap-2.5">
                      <button
                        v-if="msgIdx === messages.length - 1 && !isStreaming"
                        type="button"
                        class="inline-flex items-center gap-1 text-gray-400 transition-colors hover:text-gray-900 dark:hover:text-white"
                        @click="handleRegenerateLast"
                      >
                        <Icon name="refresh" size="xs" />
                        <span>{{ t('playground.regenerate') }}</span>
                      </button>
                      <button
                        v-if="msg.content && !msg.error"
                        type="button"
                        class="inline-flex items-center gap-1 text-gray-400 transition-colors hover:text-gray-900 dark:hover:text-white"
                        @click="copyMessage(msg.id, msg.content)"
                      >
                        <Icon :name="copiedMsgId === msg.id ? 'check' : 'copy'" size="xs" />
                        <span>{{ copiedMsgId === msg.id ? t('playground.copied') : t('common.copy') }}</span>
                      </button>
                    </div>
                  </div>
                </div>
              </div>
            </div>
          </div>

          <!-- Bottom Composer -->
          <div class="playground-composer shrink-0 border-t border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-base)] px-4 py-3 sm:px-6">
            <div class="mx-auto max-w-3xl">
              <div
                class="flex items-end gap-2 rounded-2xl border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-elevated)]/60 p-2 transition-colors focus-within:border-gray-950 dark:focus-within:border-white"
              >
                <textarea
                  ref="composerRef"
                  v-model="inputText"
                  rows="2"
                  class="max-h-40 min-h-[44px] flex-1 resize-none bg-transparent px-2.5 py-1.5 text-sm text-gray-900 placeholder-gray-400 focus:outline-none dark:text-white dark:placeholder-dark-500"
                  :placeholder="t('playground.inputPlaceholder')"
                  @keydown.enter.exact="onComposerEnter"
                />

                <button
                  v-if="isStreaming"
                  type="button"
                  class="inline-flex h-9 w-9 shrink-0 items-center justify-center rounded-xl bg-red-600 text-white transition-colors hover:bg-red-700"
                  :title="t('playground.stop')"
                  @click="stopGeneration"
                >
                  <span class="h-3 w-3 rounded-xs bg-white" />
                </button>
                <button
                  v-else
                  type="button"
                  :disabled="!canSend"
                  class="inline-flex h-9 w-9 shrink-0 items-center justify-center rounded-xl bg-gray-950 text-white transition-colors hover:bg-gray-800 disabled:cursor-not-allowed disabled:opacity-35 dark:bg-white dark:text-gray-950 dark:hover:bg-gray-200"
                  :title="t('playground.send')"
                  @click="handleSend"
                >
                  <Icon name="arrowUp" size="sm" />
                </button>
              </div>
              <p class="mt-1.5 text-center text-[11px] text-gray-400 dark:text-dark-500">
                {{ t('playground.composerHint') }}
              </p>
            </div>
          </div>
        </div>

        <!-- Overlay Backdrop when Params Drawer opens on narrow screens (< xl) -->
        <Transition name="fade">
          <div
            v-if="showParamsDrawer"
            class="absolute inset-0 z-20 bg-black/25 backdrop-blur-[2px] xl:hidden"
            @click="showParamsDrawer = false"
          />
        </Transition>

        <!-- Right Parameters Sidebar: Apple slide-over on < xl, docked inline on xl+ -->
        <Transition name="vsve-drawer">
          <aside
            v-if="showParamsDrawer"
            class="vsve-drawer-panel absolute inset-y-0 right-0 z-30 flex w-[280px] max-w-[85%] shrink-0 flex-col overflow-y-auto border-l border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-base)] p-4 shadow-2xl xl:static xl:z-auto xl:w-[300px] xl:shadow-none"
          >
            <div class="flex items-center justify-between border-b border-[var(--vsve-kumo-hairline)] pb-3">
              <h3 class="text-xs font-semibold uppercase tracking-wider text-gray-900 dark:text-white">
                {{ t('playground.parameters') }}
              </h3>
              <button
                type="button"
                class="rounded p-1 text-gray-400 hover:bg-[var(--vsve-kumo-elevated)] hover:text-gray-900 dark:hover:text-white"
                @click="showParamsDrawer = false"
              >
                <Icon name="x" size="xs" />
              </button>
            </div>

            <div class="mt-4 space-y-5 text-xs">
              <!-- Selected Model Card -->
              <div class="rounded-xl border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-elevated)] p-3">
                <div class="flex items-center gap-2.5">
                  <div
                    class="flex h-7 w-7 shrink-0 items-center justify-center rounded-lg border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-base)]"
                  >
                    <ModelVendorIcon :vendor="currentVendor" :model="selectedModelName" size="list" />
                  </div>
                  <div class="min-w-0">
                    <div class="truncate font-mono font-semibold text-gray-900 dark:text-white">
                      {{ selectedModelName || '—' }}
                    </div>
                    <div class="text-[11px] text-gray-500 dark:text-dark-400">
                      {{ currentModelItem?.vendorLabel || 'VSVE' }}
                      <template v-if="currentModelItem?.effectiveRate != null">
                        · {{ formatRateMultiplier(currentModelItem.effectiveRate) }}
                      </template>
                    </div>
                  </div>
                </div>
              </div>

              <!-- Answer Style 3-Way Segmented Presets -->
              <div class="space-y-2">
                <span class="block font-semibold text-gray-800 dark:text-dark-200">
                  {{ t('playground.styleLabel') }}
                </span>
                <div class="grid grid-cols-3 gap-1 rounded-lg border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-elevated)] p-1">
                  <button
                    v-for="preset in stylePresets"
                    :key="preset.key"
                    type="button"
                    class="rounded-md py-1.5 text-center text-[11px] font-medium transition-colors"
                    :class="
                      activeStyle === preset.key
                        ? 'bg-[var(--vsve-kumo-base)] text-gray-950 shadow-2xs dark:text-white'
                        : 'text-gray-500 hover:text-gray-900 dark:text-dark-400 dark:hover:text-white'
                    "
                    @click="applyStylePreset(preset.key)"
                  >
                    {{ preset.label }}
                  </button>
                </div>
                <p class="text-[11px] text-gray-400 dark:text-dark-500">
                  {{ currentStyleDescription }}
                </p>
              </div>

              <!-- Collapsible Advanced Settings -->
              <div class="border-t border-[var(--vsve-kumo-hairline)] pt-4">
                <button
                  type="button"
                  class="flex w-full items-center justify-between font-semibold text-gray-800 dark:text-dark-200"
                  @click="showAdvanced = !showAdvanced"
                >
                  <span>{{ t('playground.advancedSettings') }}</span>
                  <Icon
                    name="chevronDown"
                    size="xs"
                    class="text-gray-400 transition-transform"
                    :class="showAdvanced ? 'rotate-180' : ''"
                  />
                </button>

                <div v-show="showAdvanced" class="mt-3.5 space-y-4">
                  <!-- Temperature -->
                  <div>
                    <div class="mb-1 flex items-center justify-between">
                      <span class="text-gray-600 dark:text-dark-300">Temperature</span>
                      <span class="vsve-mono-num rounded bg-[var(--vsve-kumo-elevated)] px-1.5 py-0.5 font-mono text-[11px] text-gray-900 dark:text-white">
                        {{ params.temperature.toFixed(2) }}
                      </span>
                    </div>
                    <input
                      v-model.number="params.temperature"
                      type="range"
                      min="0"
                      max="2"
                      step="0.05"
                      class="w-full accent-gray-950 dark:accent-white"
                    />
                  </div>

                  <!-- Top P -->
                  <div>
                    <div class="mb-1 flex items-center justify-between">
                      <span class="text-gray-600 dark:text-dark-300">Top P</span>
                      <span class="vsve-mono-num rounded bg-[var(--vsve-kumo-elevated)] px-1.5 py-0.5 font-mono text-[11px] text-gray-900 dark:text-white">
                        {{ params.topP.toFixed(2) }}
                      </span>
                    </div>
                    <input
                      v-model.number="params.topP"
                      type="range"
                      min="0"
                      max="1"
                      step="0.05"
                      class="w-full accent-gray-950 dark:accent-white"
                    />
                  </div>

                  <!-- Max Tokens -->
                  <div>
                    <div class="mb-1 flex items-center justify-between">
                      <span class="text-gray-600 dark:text-dark-300">{{ t('playground.maxTokens') }}</span>
                      <span class="vsve-mono-num rounded bg-[var(--vsve-kumo-elevated)] px-1.5 py-0.5 font-mono text-[11px] text-gray-900 dark:text-white">
                        {{ params.maxTokens }}
                      </span>
                    </div>
                    <input
                      v-model.number="params.maxTokens"
                      type="range"
                      min="128"
                      max="8192"
                      step="128"
                      class="w-full accent-gray-950 dark:accent-white"
                    />
                  </div>

                  <!-- Stream SSE Switch -->
                  <div class="flex items-center justify-between border-t border-[var(--vsve-kumo-hairline)] pt-3">
                    <div>
                      <div class="font-medium text-gray-800 dark:text-dark-200">{{ t('playground.streamResponse') }}</div>
                      <div class="text-[11px] text-gray-400 dark:text-dark-500">SSE Token Stream</div>
                    </div>
                    <button
                      type="button"
                      role="switch"
                      :aria-checked="params.stream"
                      class="switch shrink-0"
                      :class="{ 'switch-active': params.stream }"
                      @click="params.stream = !params.stream"
                    >
                      <span class="switch-thumb" />
                    </button>
                  </div>
                </div>
              </div>
            </div>
          </aside>
        </Transition>
      </div>
    </div>

    <!-- Centered Command-Palette Model Selector Modal -->
    <Teleport to="body">
      <Transition name="modal">
        <div
          v-if="modelModalOpen"
          class="fixed inset-0 z-[95] bg-black/40 backdrop-blur-[6px]"
          role="dialog"
          aria-modal="true"
          :aria-label="t('playground.selectModel')"
          @pointerdown.capture="session.recordActivity"
          @keydown.capture="session.recordActivity"
          @click="session.recordActivity"
          @input.capture="session.recordActivity"
          @click.self="modelModalOpen = false"
        >
          <div ref="modelViewportRef" class="dialog-viewport">
          <div ref="modelPanelRef" tabindex="-1" class="modal-content max-w-xl rounded-2xl border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-base)] outline-none">
            <!-- Command Search Bar -->
            <div class="modal-header gap-2.5 border-[var(--vsve-kumo-hairline)] px-4 py-3">
              <Icon name="search" size="sm" class="text-gray-400" />
              <input
                ref="modelSearchInputRef"
                v-model="modelSearch"
                type="text"
                class="min-w-0 flex-1 bg-transparent text-sm text-gray-900 placeholder-gray-400 focus:outline-none dark:text-white"
                :placeholder="t('playground.searchModelPlaceholder')"
                :aria-label="t('playground.searchModelPlaceholder')"
              />
              <span class="vsve-mono-num font-mono text-[11px] text-gray-400">
                {{ filteredModelsCount }} / {{ availableModels.length }}
              </span>
            </div>

            <!-- Grouped Model List -->
            <div class="modal-body p-2 sm:px-2">
              <div v-if="groupedModalModels.length === 0" class="space-y-3 py-10 text-center text-xs text-gray-400">
                <p>{{ t('modelPlaza.noSearchResult') }}</p>
                <button
                  v-if="modelSearch.trim()"
                  type="button"
                  data-test="playground-use-custom-model"
                  class="inline-flex max-w-full items-center gap-1.5 rounded-lg border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-elevated)] px-3 py-1.5 font-mono text-xs font-medium text-gray-900 transition-colors [overflow-wrap:anywhere] hover:border-gray-400 dark:text-white"
                  @click="chooseModel(modelSearch.trim(), true)"
                >
                  {{ t('playground.useCustomModel', { model: modelSearch.trim() }) }}
                </button>
              </div>
              <div v-for="group in groupedModalModels" :key="group.vendor" class="mb-3 last:mb-0">
                <div class="px-2.5 py-1 text-[11px] font-semibold uppercase tracking-wider text-gray-400 dark:text-dark-400">
                  {{ group.label }}
                </div>
                <button
                  v-for="m in group.models"
                  :key="m.name"
                  type="button"
                  :aria-pressed="selectedModelName === m.name"
                  class="flex w-full items-center justify-between gap-3 rounded-lg px-2.5 py-2 text-left text-xs transition-colors [@media(pointer:coarse)]:min-h-11"
                  :class="
                    selectedModelName === m.name
                      ? 'bg-[var(--vsve-kumo-recessed)] text-gray-950 ring-1 ring-inset ring-gray-950 dark:text-white dark:ring-white'
                      : 'text-gray-800 hover:bg-[var(--vsve-kumo-elevated)] dark:text-dark-200'
                  "
                  @click="chooseModel(m.name)"
                >
                  <span class="flex min-w-0 items-center gap-2.5">
                    <ModelVendorIcon :vendor="m.vendor" :model="m.name" size="sm" />
                    <span class="min-w-0 font-mono font-medium [overflow-wrap:anywhere]">{{ m.name }}</span>
                  </span>
                  <span
                    v-if="m.effectiveRate != null"
                    class="vsve-mono-num shrink-0 font-mono text-[11px]"
                    :class="selectedModelName === m.name ? 'opacity-80' : 'text-gray-400 dark:text-dark-400'"
                  >
                    {{ formatRateMultiplier(m.effectiveRate) }}
                  </span>
                </button>
              </div>
            </div>

            <!-- Footer Hints -->
            <div
              class="modal-footer justify-between border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-elevated)] px-4 py-2 text-[11px] text-gray-400"
            >
              <span>{{ t('playground.modalHint') }}</span>
              <kbd class="rounded border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-base)] px-1.5 py-0.5 font-mono text-[10px]">
                ESC
              </kbd>
            </div>
          </div>
          </div>
        </div>
      </Transition>
    </Teleport>

    <!-- Image Preview Lightbox -->
    <Teleport to="body">
      <Transition name="modal">
        <div
          v-if="lightboxImage"
          class="fixed inset-0 z-[105] flex items-center justify-center bg-black/75 p-4 backdrop-blur-md"
          role="dialog"
          aria-modal="true"
          @pointerdown.capture="session.recordActivity"
          @keydown.capture="session.recordActivity"
          @click.self="lightboxImage = null"
        >
          <div
            ref="lightboxPanelRef"
            tabindex="-1"
            class="modal-content relative flex max-h-[90vh] max-w-[92vw] flex-col items-center gap-3 outline-none"
          >
            <img
              :src="lightboxImage"
              alt="Preview"
              referrerpolicy="no-referrer"
              class="max-h-[82vh] max-w-full rounded-2xl border border-white/15 bg-black/40 object-contain shadow-2xl"
            />
            <div class="flex items-center gap-2">
              <button
                type="button"
                class="inline-flex h-9 items-center gap-1.5 rounded-xl bg-white px-4 text-xs font-medium text-gray-950 shadow-lg transition-colors hover:bg-gray-200"
                @click="downloadGeneratedImage(lightboxImage, 0)"
              >
                <Icon name="download" size="xs" />
                <span>{{ t('playground.downloadImage') }}</span>
              </button>
              <button
                type="button"
                class="inline-flex h-9 items-center gap-1.5 rounded-xl border border-white/20 bg-white/10 px-4 text-xs font-medium text-white backdrop-blur-md transition-colors hover:bg-white/20"
                @click="lightboxImage = null"
              >
                <Icon name="x" size="xs" />
                <span>{{ t('common.close') }}</span>
              </button>
            </div>
          </div>
        </div>
      </Transition>
    </Teleport>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, toRef, watch } from 'vue'
import { getActivePinia } from 'pinia'
import { useRoute } from 'vue-router'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'
import { useI18n } from 'vue-i18n'
import PlaygroundMarkdown from '@/components/playground/PlaygroundMarkdown.vue'
import AppLayout from '@/components/layout/AppLayout.vue'
import Icon from '@/components/icons/Icon.vue'
import ModelVendorIcon from '@/components/icons/ModelVendorIcon.vue'
import { useDialogViewport } from '@/composables/useDialogViewport'
import { isTopDialog, registerDialog } from '@/utils/dialogStack'
import { keysAPI } from '@/api'
import { buildGatewayUrl } from '@/api/url'
import { getModelPlaza } from '@/api/modelPlaza'
import type { ApiKey } from '@/types'
import {
  buildAggregatedCatalog,
  detectVendor,
  formatRateMultiplier,
  getVendorLabel,
  type AggregatedModelItem,
  type ModelVendorId,
} from '@/components/modelPlaza/catalogUtils'
import {
  isSafeMediaUrl,
  usePlaygroundSession,
} from '@/composables/usePlaygroundSession'

interface PlaygroundModelItem {
  name: string
  vendor: ModelVendorId
  vendorLabel: string
  effectiveRate: number | null
}

const route = useRoute()
const appStore = useAppStore()
const authStore = getActivePinia() ? useAuthStore() : null
const catalogDisabled = computed(() => appStore.cachedPublicSettings?.model_plaza_enabled === false)
const { t } = useI18n()

const session = usePlaygroundSession()
const selectedModelName = toRef(session.state, 'selectedModelName')
const isCustomModel = toRef(session.state, 'isCustomModel')
const selectedKeyId = toRef(session.state, 'selectedKeyId')
const showSystemPrompt = toRef(session.state, 'showSystemPrompt')
const showParamsDrawer = toRef(session.state, 'showParamsDrawer')
const showAdvanced = toRef(session.state, 'showAdvanced')
const systemPrompt = toRef(session.state, 'systemPrompt')
const inputText = toRef(session.state, 'inputText')
const messages = toRef(session.state, 'messages')
const isStreaming = toRef(session.state, 'isStreaming')
const activeStyle = toRef(session.state, 'activeStyle')
const params = session.state.params

const loadingInit = ref(true)
const plazaModels = ref<AggregatedModelItem[]>([])
// null means live discovery failed. An empty list is an authoritative response.
const liveKeyModelIds = ref<string[] | null>(null)
const modelsLoading = ref(false)
const activeKeys = ref<ApiKey[]>([])

const modelModalOpen = ref(false)
const modelPickerRef = ref<HTMLButtonElement | null>(null)
const modelViewportRef = ref<HTMLElement | null>(null)
const modelPanelRef = ref<HTMLElement | null>(null)
useDialogViewport(modelViewportRef, modelPanelRef)
watch([modelModalOpen, modelPanelRef], ([open, panel], _, onCleanup) => {
  if (!open || !panel) return
  const unregister = registerDialog({
    element: () => panel,
    zIndex: 95,
    trapFocus: true,
    inertApp: true,
    onEscape: () => { modelModalOpen.value = false },
  })
  onCleanup(() => {
    const restore = isTopDialog(panel)
    unregister()
    if (restore) modelPickerRef.value?.focus({ preventScroll: true })
  })
}, { flush: 'post' })
const keyDropdownOpen = ref(false)
const keyDropdownRef = ref<HTMLElement | null>(null)
const modelSearch = ref('')
const modelSearchInputRef = ref<HTMLInputElement | null>(null)
const messagesContainerRef = ref<HTMLElement | null>(null)
const composerRef = ref<HTMLTextAreaElement | null>(null)
const copiedMsgId = ref<string | null>(null)
const lightboxImage = ref<string | null>(null)
const lightboxPanelRef = ref<HTMLElement | null>(null)

watch([lightboxImage, lightboxPanelRef], ([img, panel], _, onCleanup) => {
  if (!img || !panel) return
  const previous = document.activeElement instanceof HTMLElement ? document.activeElement : null
  const unregister = registerDialog({
    element: () => panel,
    zIndex: 105,
    trapFocus: true,
    inertApp: true,
    onEscape: () => { lightboxImage.value = null },
  })
  panel.focus({ preventScroll: true })
  onCleanup(() => {
    const restore = isTopDialog(panel)
    unregister()
    if (restore && previous?.isConnected) previous.focus({ preventScroll: true })
  })
}, { flush: 'post' })

let modelsAbortController: AbortController | null = null
let copyResetTimer: ReturnType<typeof setTimeout> | null = null
let userScrolledUp = false

const stylePresets = computed(() => [
  { key: 'strict' as const, label: t('playground.styles.strict') },
  { key: 'balanced' as const, label: t('playground.styles.balanced') },
  { key: 'creative' as const, label: t('playground.styles.creative') },
])

const currentStyleDescription = computed(() => t(`playground.styles.${activeStyle.value}Desc`))

const starterPrompts = computed(() => [
  t('playground.starters.p1'),
  t('playground.starters.p2'),
  t('playground.starters.p3'),
  t('playground.starters.p4'),
])

const selectedApiKey = computed<ApiKey | null>(
  () => activeKeys.value.find((k) => k.id === selectedKeyId.value) ?? null
)

const plazaModelByName = computed(() => {
  const map = new Map<string, AggregatedModelItem>()
  for (const item of plazaModels.value) {
    map.set(item.name, item)
  }
  return map
})

const availableModels = computed<PlaygroundModelItem[]>(() => {
  const key = selectedApiKey.value
  const keyPlatform = key?.group?.platform || ''
  const keyGroupId = key?.group_id ?? null
  const keyGroupRate = key?.group?.rate_multiplier ?? null

  if (liveKeyModelIds.value !== null) {
    return liveKeyModelIds.value.map((id) => {
      const plazaItem = plazaModelByName.value.get(id)
      const matchedOffer =
        keyGroupId != null && plazaItem?.offers
          ? plazaItem.offers.find((o) => o.groupId === keyGroupId)
          : undefined
      const vendor: ModelVendorId =
        plazaItem?.vendor ?? (typeof detectVendor === 'function' ? detectVendor(id, keyPlatform) : 'other')
      const vendorLabel =
        plazaItem?.vendorLabel ?? (typeof getVendorLabel === 'function' ? getVendorLabel(vendor) : vendor)
      const effectiveRate =
        matchedOffer?.effectiveRate ?? plazaItem?.defaultOffer?.effectiveRate ?? keyGroupRate
      return {
        name: id,
        vendor,
        vendorLabel,
        effectiveRate,
      }
    })
  }

  const fallbackList =
    keyGroupId != null
      ? plazaModels.value.filter((m) => m.offers?.some((o) => o.groupId === keyGroupId))
      : []
  const source = keyGroupId != null ? fallbackList : plazaModels.value
  return source.map((item) => {
    const matchedOffer =
      keyGroupId != null && item.offers
        ? item.offers.find((o) => o.groupId === keyGroupId)
        : undefined
    return {
      name: item.name,
      vendor: item.vendor,
      vendorLabel: item.vendorLabel,
      effectiveRate: matchedOffer?.effectiveRate ?? item.defaultOffer?.effectiveRate ?? null,
    }
  })
})

const modelPickerDisabled = computed(
  () => catalogDisabled.value && availableModels.value.length === 0
)

const currentModelItem = computed<PlaygroundModelItem | null>(
  () => availableModels.value.find((m) => m.name === selectedModelName.value) ?? null
)
const currentVendor = computed<ModelVendorId>(() => {
  if (currentModelItem.value) return currentModelItem.value.vendor
  if (selectedModelName.value && typeof detectVendor === 'function') {
    return detectVendor(selectedModelName.value, selectedApiKey.value?.group?.platform || '')
  }
  return 'other'
})

const selectedApiKeyLabel = computed(() => {
  const k = selectedApiKey.value
  if (!k) return t(route.query.keyId === undefined ? 'playground.apiKeyLabel' : 'playground.keyUnavailable')
  const g = k.group?.name || t('playground.defaultGroup')
  return `${k.name} (${g})`
})

const keyModelsAuthoritativelyEmpty = computed(
  () => liveKeyModelIds.value !== null && liveKeyModelIds.value.length === 0
)

function syncSelectedModelWithAvailable(options?: { allowReplaceNonEmpty?: boolean }) {
  const list = availableModels.value
  if (list.length === 0) {
    if (options?.allowReplaceNonEmpty && (!isCustomModel.value || keyModelsAuthoritativelyEmpty.value)) {
      selectedModelName.value = ''
      isCustomModel.value = false
    }
    return
  }
  const queryModel = typeof route.query.model === 'string' ? route.query.model.trim() : ''
  if (queryModel && list.some((m) => m.name === queryModel)) {
    selectedModelName.value = queryModel
    isCustomModel.value = false
    return
  }
  if (selectedModelName.value && list.some((m) => m.name === selectedModelName.value)) {
    isCustomModel.value = false
    return
  }
  if (isCustomModel.value && selectedModelName.value) {
    return
  }
  if (!selectedModelName.value || options?.allowReplaceNonEmpty) {
    selectedModelName.value = list[0].name
    isCustomModel.value = false
  }
}

async function loadModelsForSelectedKey() {
  modelsAbortController?.abort()
  modelsAbortController = null
  modelsLoading.value = false
  liveKeyModelIds.value = null
  const key = selectedApiKey.value
  if (!key?.key || typeof fetch !== 'function') {
    syncSelectedModelWithAvailable()
    return
  }

  const controller = new AbortController()
  modelsAbortController = controller
  modelsLoading.value = true
  liveKeyModelIds.value = []
  try {
    const res = await fetch(buildGatewayUrl('/v1/models'), {
      method: 'GET',
      headers: {
        Authorization: `Bearer ${key.key}`,
      },
      signal: controller.signal,
    })
    if (controller.signal.aborted) return
    if (!res.ok) {
      // A rejected key must not inherit models from the public catalog.
      if (res.status >= 500) liveKeyModelIds.value = null
      return
    }
    const payload = (await res.json()) as { data?: Array<{ id?: string }> }
    if (controller.signal.aborted || !Array.isArray(payload?.data)) return

    const seen = new Set<string>()
    const ids: string[] = []
    for (const entry of payload.data) {
      const id = typeof entry?.id === 'string' ? entry.id.trim() : ''
      if (id && !seen.has(id)) {
        seen.add(id)
        ids.push(id)
      }
    }
    liveKeyModelIds.value = ids
  } catch {
    if (!controller.signal.aborted) liveKeyModelIds.value = null
  } finally {
    if (modelsAbortController === controller) {
      modelsAbortController = null
      modelsLoading.value = false
      if (!controller.signal.aborted) syncSelectedModelWithAvailable({ allowReplaceNonEmpty: true })
    }
  }
}

watch(
  () => selectedApiKey.value?.id ?? null,
  () => {
    void loadModelsForSelectedKey()
  }
)

watch(
  [
    selectedKeyId,
    selectedModelName,
    isCustomModel,
    systemPrompt,
    inputText,
    activeStyle,
    showSystemPrompt,
    showParamsDrawer,
    showAdvanced,
    () => params.temperature,
    () => params.topP,
    () => params.maxTokens,
    () => params.stream,
  ],
  () => {
    session.schedulePersist()
  }
)

let keysReloadSeq = 0

async function applyLoadedActiveKeys(
  seq: number,
  keysRes: { items?: ApiKey[] } | null,
  requestedKeyQuery: unknown
): Promise<void> {
  if (disposed || seq !== keysReloadSeq) return

  if (requestedKeyQuery !== undefined) {
    // Clear stale hydrated key before populating activeKeys so we never fire a premature /v1/models request
    selectedKeyId.value = null
    isCustomModel.value = false
  }

  activeKeys.value = Array.isArray(keysRes?.items)
    ? keysRes.items.filter((k) => k.status === 'active')
    : []

  if (requestedKeyQuery === undefined) {
    // Preserve previously selected active key across route navigation
    const preservedKey =
      selectedKeyId.value != null && activeKeys.value.some((k) => k.id === selectedKeyId.value)
    if (!preservedKey) {
      selectedKeyId.value = activeKeys.value[0]?.id ?? null
    }
  } else if (
    typeof requestedKeyQuery === 'string' &&
    /^[1-9]\d*$/.test(requestedKeyQuery) &&
    Number.isSafeInteger(Number(requestedKeyQuery))
  ) {
    const id = Number(requestedKeyQuery)
    // A deep link may refer to a key beyond the first page. Never bill a different key silently.
    if (!activeKeys.value.some((k) => k.id === id)) {
      const key = await keysAPI.getById(id).catch(() => null)
      if (disposed || seq !== keysReloadSeq) return
      if (key?.id !== id || key.status !== 'active') {
        selectedKeyId.value = null
        return
      }
      activeKeys.value.push(key)
    }
    selectedKeyId.value = id
  } else {
    selectedKeyId.value = null
  }
}

async function loadActiveKeysForRoute(requestedKeyQuery: unknown = route.query.keyId): Promise<void> {
  const seq = ++keysReloadSeq
  const keysRes = await keysAPI.list(1, 50, { status: 'active' }).catch(() => null)
  await applyLoadedActiveKeys(seq, keysRes, requestedKeyQuery)
}

if (authStore) {
  watch(
    () => authStore.user?.id ?? null,
    (nextUserId, prevUserId) => {
      if (nextUserId === prevUserId) return
      keysReloadSeq += 1
      modelsAbortController?.abort()
      modelsAbortController = null
      activeKeys.value = []
      liveKeyModelIds.value = null
      session.hydrateForUser(nextUserId)
      if (nextUserId != null) {
        void loadActiveKeysForRoute(undefined)
      }
    }
  )
}

function selectApiKey(id: number) {
  if (selectedKeyId.value !== id) {
    isCustomModel.value = false
  }
  selectedKeyId.value = id
  keyDropdownOpen.value = false
}

function handleDocumentClick(e: MouseEvent) {
  if (keyDropdownOpen.value && keyDropdownRef.value && !keyDropdownRef.value.contains(e.target as Node)) {
    keyDropdownOpen.value = false
  }
}

const modelReady = computed(() =>
  !loadingInit.value &&
  !modelsLoading.value &&
  !keyModelsAuthoritativelyEmpty.value &&
  Boolean(selectedApiKey.value?.key) &&
  Boolean(
    currentModelItem.value ||
    (isCustomModel.value && selectedModelName.value.trim().length > 0)
  )
)
const canSend = computed(() =>
  !isStreaming.value && inputText.value.trim().length > 0 && modelReady.value
)

const groupedModalModels = computed(() => {
  const q = modelSearch.value.trim().toLowerCase()
  const filtered = availableModels.value.filter(
    (m) => !q || m.name.toLowerCase().includes(q) || m.vendorLabel.toLowerCase().includes(q)
  )
  const map = new Map<ModelVendorId, { vendor: ModelVendorId; label: string; models: PlaygroundModelItem[] }>()
  for (const m of filtered) {
    const existing = map.get(m.vendor)
    if (existing) {
      existing.models.push(m)
    } else {
      map.set(m.vendor, { vendor: m.vendor, label: m.vendorLabel, models: [m] })
    }
  }
  return Array.from(map.values())
})

const filteredModelsCount = computed(() =>
  groupedModalModels.value.reduce((sum, g) => sum + g.models.length, 0)
)

function applyStylePreset(style: 'strict' | 'balanced' | 'creative') {
  activeStyle.value = style
  if (style === 'strict') {
    params.temperature = 0.2
    params.topP = 0.9
  } else if (style === 'creative') {
    params.temperature = 1.1
    params.topP = 1.0
  } else {
    params.temperature = 0.7
    params.topP = 1.0
  }
}

async function openModelModal() {
  modelModalOpen.value = true
  modelSearch.value = ''
  await nextTick()
  modelSearchInputRef.value?.focus()
}

function chooseModel(name: string, custom = false) {
  const trimmed = name.trim()
  if (!trimmed) return
  selectedModelName.value = trimmed
  isCustomModel.value = custom && !availableModels.value.some((m) => m.name === trimmed)
  modelModalOpen.value = false
}

function applyStarterPrompt(prompt: string) {
  inputText.value = prompt
  composerRef.value?.focus()
}

function handleProseClick(e: MouseEvent) {
  const target = e.target as HTMLElement | null
  if (target && target.tagName === 'IMG') {
    const src = (target as HTMLImageElement).src
    if (src && isSafeMediaUrl(src)) {
      lightboxImage.value = src
    }
  }
}

function downloadGeneratedImage(url: string, index: number) {
  const ext = /^data:image\/([a-z0-9+.-]+);/i.exec(url)?.[1]?.replace('jpeg', 'jpg') || 'png'
  return downloadMedia(url, `vsve-generated-${Date.now()}-${index + 1}.${ext}`)
}

async function downloadMedia(url: string, filename: string) {
  if (!isSafeMediaUrl(url)) return
  const link = document.createElement('a')
  link.download = filename
  if (url.startsWith('blob:') || url.startsWith('data:')) {
    link.href = url
    link.click()
    return
  }
  try {
    const res = await fetch(url, { credentials: 'omit' })
    if (!res.ok) {
      appStore.showError?.(t('playground.requestFailed'))
      return
    }
    const objectUrl = URL.createObjectURL(await res.blob())
    setTimeout(() => URL.revokeObjectURL(objectUrl), 1500)
    link.href = objectUrl
    link.click()
  } catch {
    if (/^https?:\/\//i.test(url)) {
      window.open(url, '_blank', 'noopener,noreferrer')
    }
  }
}

let scrollFrame: number | null = null
function scrollToBottom(force = false) {
  if (!force && userScrolledUp) return
  if (scrollFrame !== null || !messagesContainerRef.value) return
  scrollFrame = requestAnimationFrame(() => {
    scrollFrame = null
    const container = messagesContainerRef.value
    if (container) {
      container.scrollTop = container.scrollHeight
      session.state.scrollTop = container.scrollTop
    }
  })
}

function handleMessagesScroll() {
  const container = messagesContainerRef.value
  if (!container) return
  session.state.scrollTop = container.scrollTop
  const distanceFromBottom = container.scrollHeight - container.scrollTop - container.clientHeight
  userScrolledUp = distanceFromBottom > 80
}

watch(() => messages.value.length, (count) => {
  if (count === 0) lightboxImage.value = null
})

watch(
  session.sessionUpdateTick,
  () => scrollToBottom(),
  { flush: 'post' }
)

function stopGeneration() {
  session.stopGeneration()
}

function handleClearConversation() {
  userScrolledUp = false
  session.clearConversation()
}

async function copyMessage(id: string, text: string) {
  try {
    await navigator.clipboard.writeText(text)
    copiedMsgId.value = id
    if (copyResetTimer !== null) clearTimeout(copyResetTimer)
    copyResetTimer = setTimeout(() => {
      copiedMsgId.value = null
      copyResetTimer = null
    }, 1600)
  } catch {
    // ignore
  }
}

function onComposerEnter(event: KeyboardEvent) {
  if (event.isComposing || event.keyCode === 229) return
  event.preventDefault()
  if (!event.repeat) void handleSend()
}

async function handleSend() {
  if (session.checkIdleExpiry() || !canSend.value || !selectedApiKey.value) return

  const prompt = inputText.value.trim()
  inputText.value = ''
  userScrolledUp = false

  await session.runChat({
    apiKey: selectedApiKey.value.key,
    model: selectedModelName.value,
    vendor: currentVendor.value,
    prompt,
    requestFailedLabel: t('playground.requestFailed'),
  })
}

async function handleRegenerateLast() {
  if (session.checkIdleExpiry() || isStreaming.value || !selectedApiKey.value || !modelReady.value) return
  if (messages.value.length === 0) return

  const lastMsg = messages.value[messages.value.length - 1]
  if (lastMsg.role !== 'assistant') return

  // Find the preceding user prompt
  let lastUserPrompt = ''
  for (let i = messages.value.length - 2; i >= 0; i--) {
    if (messages.value[i].role === 'user') {
      lastUserPrompt = messages.value[i].content
      break
    }
  }
  const prompt = lastUserPrompt.trim()
  if (!prompt || !selectedApiKey.value.key) return

  messages.value.pop()
  userScrolledUp = false
  await session.runChat({
    apiKey: selectedApiKey.value.key,
    model: selectedModelName.value,
    vendor: currentVendor.value,
    prompt,
    requestFailedLabel: t('playground.requestFailed'),
    skipAppendUserMessage: true,
  })
}

const chatRoot = ref<HTMLElement | null>(null)
let viewportFrame: number | undefined
let observedMessages: ResizeObserver | undefined

function syncViewport() {
  viewportFrame = undefined
  const el = chatRoot.value
  if (!el) return
  const viewport = window.visualViewport
  if (!viewport || viewport.height <= 0 || viewport.scale > 1) {
    el.style.removeProperty('max-height')
    return
  }
  // Mobile keyboards can shrink only the visual viewport. Leave the normal
  // flex height in control when the keyboard closes, including split screens.
  const available = Math.max(0, viewport.offsetTop + viewport.height - el.getBoundingClientRect().top)
  el.style.maxHeight = available + 'px'
}

function scheduleViewport() {
  if (viewportFrame === undefined) viewportFrame = requestAnimationFrame(syncViewport)
}

let disposed = false
onMounted(async () => {
  syncViewport()
  window.visualViewport?.addEventListener('resize', scheduleViewport)
  window.visualViewport?.addEventListener('scroll', scheduleViewport)
  window.addEventListener('resize', scheduleViewport)
  if (typeof ResizeObserver !== 'undefined' && messagesContainerRef.value) {
    observedMessages = new ResizeObserver(() => {
      if (!disposed && messages.value.length > 0) scrollToBottom()
    })
    observedMessages.observe(messagesContainerRef.value)
  }
  document.addEventListener('click', handleDocumentClick)
  document.addEventListener('visibilitychange', session.checkIdleExpiry)
  window.addEventListener('pageshow', session.checkIdleExpiry)
  window.addEventListener('pagehide', session.persistNow)
  session.hydrateForUser(authStore?.user?.id ?? null)

  // Restore saved scroll offset when returning from another page
  if (session.state.scrollTop > 0) {
    await nextTick()
    if (messagesContainerRef.value) {
      messagesContainerRef.value.scrollTop = session.state.scrollTop
      handleMessagesScroll()
    }
  }

  try {
    const seq = ++keysReloadSeq
    const [plazaRes, keysRes] = await Promise.allSettled([
      catalogDisabled.value ? null : getModelPlaza(),
      keysAPI.list(1, 50, { status: 'active' }),
    ])

    if (disposed) return
    if (plazaRes.status === 'fulfilled' && plazaRes.value) {
      plazaModels.value = buildAggregatedCatalog(plazaRes.value.groups ?? [])
      syncSelectedModelWithAvailable()
    }

    await applyLoadedActiveKeys(
      seq,
      keysRes.status === 'fulfilled' ? keysRes.value : null,
      route.query.keyId
    )
  } finally {
    loadingInit.value = false
  }
})

onBeforeUnmount(() => {
  disposed = true
  observedMessages?.disconnect()
  if (viewportFrame !== undefined) cancelAnimationFrame(viewportFrame)
  window.visualViewport?.removeEventListener('resize', scheduleViewport)
  window.visualViewport?.removeEventListener('scroll', scheduleViewport)
  window.removeEventListener('resize', scheduleViewport)
  // Intentionally do NOT abort active generation here so switching pages
  // keeps in-flight SSE streams running in background.
  if (scrollFrame !== null) cancelAnimationFrame(scrollFrame)
  if (copyResetTimer !== null) {
    clearTimeout(copyResetTimer)
    copyResetTimer = null
  }
  if (modelsAbortController) modelsAbortController.abort()
  session.persistNow()
  document.removeEventListener('click', handleDocumentClick)
  document.removeEventListener('visibilitychange', session.checkIdleExpiry)
  window.removeEventListener('pageshow', session.checkIdleExpiry)
  window.removeEventListener('pagehide', session.persistNow)
})
</script>

<style scoped>
.playground-shell {
  container: chat / size;
  overflow-y: auto;
}

/* The available height excludes app navigation and the onscreen keyboard. */
@container chat (max-height: 430px) {
  .playground-heading {
    padding-block: 2px;
    gap: 4px;
  }
  .playground-heading p,
  .playground-composer p {
    display: none;
  }
  .playground-tools {
    padding-block: 3px;
    gap: 4px;
  }
  .playground-body {
    /* If even these controls don't fit, scroll the containing shell. */
    min-height: 158px;
  }
  .playground-prompt {
    max-height: 56px;
    overflow-y: auto;
    padding-block: 3px;
  }
  .playground-prompt > div {
    display: flex;
    align-items: center;
    gap: 8px;
  }
  .playground-prompt > div > div {
    flex: none;
    flex-direction: column;
    margin-bottom: 0;
  }
  .playground-prompt textarea {
    min-width: 0;
    height: 48px;
    padding-block: 4px;
  }
  .playground-messages {
    padding-block: 4px;
  }
  .playground-composer {
    padding-block: 4px;
  }
  .playground-composer textarea {
    height: 44px;
    min-width: 0;
  }
}
@container chat (max-height: 280px) {
  .playground-heading {
    display: none;
  }
}

.playground-prose :deep(pre) {
  margin: 0.75rem 0;
  overflow-x: auto;
  border-radius: 0.75rem;
  background-color: #09090b;
  padding: 0.875rem 1rem;
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 0.75rem;
  color: #f4f4f5;
}
.playground-prose :deep(code:not(pre code)) {
  border-radius: 0.375rem;
  background-color: var(--vsve-kumo-elevated);
  padding: 0.125rem 0.375rem;
  font-size: 0.85em;
}
.playground-prose :deep(p + p) {
  margin-top: 0.5rem;
}
.playground-prose :deep(img) {
  margin-top: 0.625rem;
  max-height: 24rem;
  border-radius: 0.75rem;
  border: 1px solid var(--vsve-kumo-hairline);
  cursor: zoom-in;
}
</style>
