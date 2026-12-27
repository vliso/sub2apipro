<template>
  <AppLayout hide-page-header full-bleed>
    <div class="flex min-h-0 flex-1 flex-col bg-[var(--vsve-kumo-canvas)]">
      <!-- Top Header Bar -->
      <div
        class="flex shrink-0 flex-wrap items-center justify-between gap-3 border-b border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-base)] px-4 py-3 sm:px-6"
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

      <!-- Secondary Toolbar: Mode Tabs + Model Picker + API Key + Panel Toggles -->
      <div
        class="flex shrink-0 flex-wrap items-center justify-between gap-2.5 border-b border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-elevated)]/65 px-4 py-2 sm:px-6"
      >
        <div class="flex flex-wrap items-center gap-2">
          <!-- Chat / Video Mode Segmented Switch -->
          <VsveSegmentedTabs
            v-model="mode"
            :options="modeOptions"
            size="sm"
            data-test="playground-mode-tabs"
          />

          <!-- Model Selector Pill -->
          <button
            type="button"
            class="inline-flex h-8 items-center gap-2 rounded-lg border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-base)] px-2.5 text-xs font-medium text-gray-900 shadow-2xs transition-colors hover:border-gray-400 disabled:cursor-not-allowed disabled:opacity-50 dark:text-white dark:hover:border-dark-500"
            :disabled="modelPickerDisabled"
            data-test="playground-model-picker"
            @click="openModelModal"
          >
            <ModelVendorIcon :vendor="currentVendor" size="xs" />
            <span class="max-w-[200px] truncate font-mono text-xs font-semibold">
              {{ selectedModelName || t('playground.selectModel') }}
            </span>
            <span
              v-if="isVideoModelName(selectedModelName)"
              class="rounded bg-[var(--vsve-kumo-recessed)] px-1 py-0.5 text-[10px] font-medium leading-none text-gray-600 dark:text-dark-300"
            >
              {{ t('playground.videoBadge') }}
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
            v-if="mode === 'chat'"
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
      <div class="relative flex min-h-0 flex-1 overflow-hidden">
        <!-- Main Chat Column -->
        <div class="flex min-w-0 flex-1 flex-col overflow-hidden">
          <!-- Collapsible System Prompt Box (Chat Mode) -->
          <Transition name="vsve-collapse">
            <div
              v-if="mode === 'chat' && showSystemPrompt"
              class="shrink-0 border-b border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-base)] px-4 py-3 sm:px-6"
            >
              <div class="mx-auto max-w-3xl">
                <div class="mb-1.5 flex items-center justify-between">
                  <label class="text-[11px] font-semibold uppercase tracking-wider text-gray-500 dark:text-dark-400">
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
            class="flex-1 overflow-y-auto px-4 py-6 sm:px-6"
            @scroll="handleMessagesScroll"
          >
            <!-- Empty Hero State -->
            <div
              v-if="messages.length === 0"
              class="mx-auto flex min-h-full max-w-2xl flex-col items-center justify-center py-4 text-center"
            >
              <div class="my-auto flex w-full flex-col items-center">
                <div
                  class="flex h-14 w-14 items-center justify-center rounded-2xl border shadow-xs"
                  :class="currentVendorWellClass"
                >
                  <ModelVendorIcon :vendor="currentVendor" size="lg" />
                </div>

                <h2 class="mt-4 text-lg font-semibold tracking-tight text-gray-950 dark:text-white sm:text-2xl">
                  {{
                    mode === 'video'
                      ? t('playground.videoEmptyHeading', { model: selectedModelName || 'VSVE Video' })
                      : t('playground.emptyHeading', { model: selectedModelName || 'VSVE AI' })
                  }}
                </h2>
                <p class="mt-1.5 text-xs text-gray-500 dark:text-dark-400">
                  {{
                    modelPickerDisabled
                      ? t('playground.catalogDisabled')
                      : mode === 'video'
                        ? t('playground.videoEmptySubheading')
                        : t('playground.emptySubheading')
                  }}
                </p>

                <!-- Starter Prompt Chips -->
                <div class="mt-5 flex flex-wrap items-center justify-center gap-2">
                  <button
                    v-for="(prompt, idx) in activeStarterPrompts"
                    :key="`${mode}-${idx}`"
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
                  class="mt-0.5 flex h-8 w-8 shrink-0 items-center justify-center rounded-lg border"
                  :class="getVendorWellClass(msg.vendor || currentVendor)"
                >
                  <ModelVendorIcon :vendor="msg.vendor || currentVendor" size="sm" />
                </div>

                <div
                  class="max-w-[85%] rounded-2xl px-4 py-3 text-sm leading-relaxed"
                  :class="
                    msg.role === 'user'
                      ? 'bg-gray-950 text-white dark:bg-white dark:text-gray-950'
                      : msg.error
                        ? 'border border-red-200 bg-red-50 text-red-700 dark:border-red-500/30 dark:bg-red-500/10 dark:text-red-300'
                        : 'border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-base)] text-gray-900 dark:text-dark-100'
                  "
                >
                  <!-- User Bubble -->
                  <div v-if="msg.role === 'user'" class="space-y-2">
                    <img
                      v-if="msg.referenceImagePreview"
                      :src="msg.referenceImagePreview"
                      :alt="t('playground.videoReferenceImage')"
                      class="max-h-36 rounded-lg border border-white/15 object-cover"
                    />
                    <div class="whitespace-pre-wrap">{{ msg.content }}</div>
                  </div>

                  <!-- Assistant Bubble -->
                  <div v-else class="playground-prose">
                    <PlaygroundMarkdown v-if="msg.content" :content="msg.content" @click="handleProseClick" />

                    <!-- Video Generation Progress Card -->
                    <div
                      v-if="msg.videoTask && msg.streaming"
                      class="min-w-[260px] space-y-2.5 rounded-xl border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-elevated)]/70 p-3.5"
                      data-test="playground-video-progress"
                    >
                      <div class="flex items-center justify-between gap-3">
                        <span class="inline-flex items-center gap-2 text-xs font-medium text-gray-900 dark:text-white">
                          <Icon name="refresh" size="xs" class="animate-spin text-gray-500 dark:text-dark-300" />
                          <span>{{ formatVideoTaskStatus(msg.videoTask.status) }}</span>
                        </span>
                        <span class="badge badge-gray font-mono text-[10px] uppercase">
                          {{ msg.videoTask.protocol === 'seedance' ? 'Seedance' : 'Grok' }}
                        </span>
                      </div>

                      <div class="h-1.5 w-full overflow-hidden rounded-full bg-[var(--vsve-kumo-recessed)]">
                        <div
                          v-if="msg.videoTask.progress != null && msg.videoTask.progress > 0"
                          class="h-full rounded-full bg-gray-950 transition-all duration-300 dark:bg-white"
                          :style="{ width: `${Math.min(100, Math.max(5, msg.videoTask.progress))}%` }"
                        />
                        <div
                          v-else
                          class="h-full w-1/3 animate-pulse rounded-full bg-gray-950/70 dark:bg-white/70"
                        />
                      </div>

                      <div class="flex flex-wrap items-center justify-between gap-2 font-mono text-[11px] text-gray-500 dark:text-dark-400">
                        <span v-if="msg.videoTask.requestId" class="truncate">
                          ID: {{ msg.videoTask.requestId }}
                        </span>
                        <span v-if="msg.videoTask.progress != null">
                          {{ Math.round(msg.videoTask.progress) }}%
                        </span>
                      </div>
                    </div>

                    <!-- Generated Video Player Cards -->
                    <div
                      v-if="msg.videos && msg.videos.length > 0"
                      class="mt-2 space-y-2.5"
                      data-test="playground-video-output"
                    >
                      <div
                        v-for="(vid, vidIdx) in msg.videos"
                        :key="`${msg.id}-vid-${vidIdx}`"
                        class="overflow-hidden rounded-xl border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-elevated)]"
                      >
                        <video
                          :src="vid.url"
                          controls
                          playsinline
                          preload="metadata"
                          class="max-h-[420px] w-full bg-black object-contain"
                        />
                        <div class="flex flex-wrap items-center justify-between gap-2 border-t border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-base)] px-3 py-2 text-xs">
                          <div class="vsve-mono-num flex flex-wrap items-center gap-2 font-mono text-[11px] text-gray-500 dark:text-dark-400">
                            <span v-if="vid.resolution">{{ vid.resolution }}</span>
                            <span v-if="vid.aspectRatio">{{ vid.aspectRatio }}</span>
                            <span v-if="vid.duration">{{ vid.duration }}s</span>
                          </div>
                          <div class="flex items-center gap-1.5">
                            <a
                              v-if="!vid.isBlobUrl && /^https?:\/\//i.test(vid.url)"
                              :href="vid.url"
                              target="_blank"
                              rel="noopener noreferrer"
                              class="btn btn-ghost btn-xs"
                            >
                              {{ t('playground.videoOpenNewTab') }}
                            </a>
                            <button
                              type="button"
                              class="btn btn-secondary btn-xs"
                              @click="downloadGeneratedVideo(vid.url, vidIdx)"
                            >
                              <Icon name="download" size="xs" />
                              <span>{{ t('playground.videoDownload') }}</span>
                            </button>
                          </div>
                        </div>
                      </div>
                    </div>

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

                    <!-- Streaming Typing Dots (Chat) -->
                    <div
                      v-else-if="!msg.content && !msg.videoTask && (!msg.videos || msg.videos.length === 0) && msg.streaming"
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
                    <div class="vsve-mono-num flex flex-wrap items-center gap-x-3 gap-y-0.5 font-mono">
                      <span v-if="msg.model">{{ msg.model }}</span>
                      <span v-if="msg.ttftMs != null">{{ t('playground.ttftShort') }} {{ msg.ttftMs }}ms</span>
                      <span v-if="msg.latencyMs != null">{{ (msg.latencyMs / 1000).toFixed(2) }}s</span>
                      <span v-if="msg.totalTokens != null">{{ msg.totalTokens }} tokens</span>
                    </div>
                    <div class="flex items-center gap-2.5">
                      <button
                        v-if="msgIdx === messages.length - 1 && msg.mode !== 'video' && !isStreaming"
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
          <div class="shrink-0 border-t border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-base)] px-4 py-3 sm:px-6">
            <div class="mx-auto max-w-3xl">
              <!-- Reference Image Preview Pill (Video Mode) -->
              <div
                v-if="mode === 'video' && referenceImageDataUrl"
                class="mb-2 flex items-center gap-2.5 rounded-xl border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-elevated)]/70 px-3 py-2 text-xs"
              >
                <img
                  :src="referenceImageDataUrl"
                  :alt="referenceImageName || t('playground.videoReferenceImage')"
                  class="h-10 w-10 rounded-lg border border-[var(--vsve-kumo-hairline)] object-cover"
                />
                <div class="min-w-0 flex-1">
                  <div class="truncate font-medium text-gray-900 dark:text-white">
                    {{ referenceImageName || t('playground.videoReferenceImage') }}
                  </div>
                  <div class="text-[11px] text-gray-500 dark:text-dark-400">
                    {{ t('playground.videoReferenceImage') }}
                  </div>
                </div>
                <button
                  type="button"
                  class="btn btn-ghost btn-xs"
                  :title="t('playground.videoRemoveReferenceImage')"
                  @click="clearReferenceImage"
                >
                  <Icon name="x" size="xs" />
                </button>
              </div>

              <div
                class="flex items-end gap-2 rounded-2xl border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-elevated)]/60 p-2 transition-colors focus-within:border-gray-950 dark:focus-within:border-white"
              >
                <!-- Optional Reference Image Picker (Video Mode) -->
                <template v-if="mode === 'video'">
                  <input
                    ref="refImageInputRef"
                    type="file"
                    accept="image/png,image/jpeg,image/webp"
                    class="hidden"
                    @change="handleReferenceImageUpload"
                  />
                  <button
                    type="button"
                    class="inline-flex h-9 w-9 shrink-0 items-center justify-center rounded-xl border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-base)] text-gray-600 transition-colors hover:border-gray-400 hover:text-gray-950 dark:text-dark-300 dark:hover:text-white"
                    :title="t('playground.videoReferenceImage')"
                    :disabled="isStreaming"
                    @click="refImageInputRef?.click()"
                  >
                    <Icon name="plus" size="sm" />
                  </button>
                </template>

                <textarea
                  ref="composerRef"
                  v-model="inputText"
                  rows="2"
                  class="max-h-40 min-h-[44px] flex-1 resize-none bg-transparent px-2.5 py-1.5 text-sm text-gray-900 placeholder-gray-400 focus:outline-none dark:text-white dark:placeholder-dark-500"
                  :placeholder="mode === 'video' ? t('playground.videoInputPlaceholder') : t('playground.inputPlaceholder')"
                  @keydown.enter.exact.prevent="handleSend"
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
                {{ mode === 'video' ? t('playground.videoComposerHint') : t('playground.composerHint') }}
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
                    class="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg border"
                    :class="currentVendorWellClass"
                  >
                    <ModelVendorIcon :vendor="currentVendor" size="sm" />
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

              <!-- VIDEO MODE PARAMETERS -->
              <template v-if="mode === 'video'">
                <!-- Video Protocol -->
                <div class="space-y-2">
                  <span class="block font-semibold text-gray-800 dark:text-dark-200">
                    {{ t('playground.videoProtocolLabel') }}
                  </span>
                  <div class="grid grid-cols-3 gap-1 rounded-lg border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-elevated)] p-1">
                    <button
                      v-for="opt in videoProtocolOptions"
                      :key="opt.value"
                      type="button"
                      class="rounded-md py-1.5 text-center text-[11px] font-medium transition-colors"
                      :class="
                        videoParams.protocol === opt.value
                          ? 'bg-[var(--vsve-kumo-base)] text-gray-950 shadow-2xs dark:text-white'
                          : 'text-gray-500 hover:text-gray-900 dark:text-dark-400 dark:hover:text-white'
                      "
                      @click="videoParams.protocol = opt.value"
                    >
                      {{ opt.label }}
                    </button>
                  </div>
                </div>

                <!-- Aspect Ratio -->
                <div class="space-y-2">
                  <span class="block font-semibold text-gray-800 dark:text-dark-200">
                    {{ t('playground.videoAspectRatio') }}
                  </span>
                  <div class="grid grid-cols-3 gap-1 rounded-lg border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-elevated)] p-1">
                    <button
                      v-for="ratio in videoAspectRatios"
                      :key="ratio"
                      type="button"
                      class="vsve-mono-num rounded-md py-1.5 text-center font-mono text-[11px] font-medium transition-colors"
                      :class="
                        videoParams.aspectRatio === ratio
                          ? 'bg-[var(--vsve-kumo-base)] text-gray-950 shadow-2xs dark:text-white'
                          : 'text-gray-500 hover:text-gray-900 dark:text-dark-400 dark:hover:text-white'
                      "
                      @click="videoParams.aspectRatio = ratio"
                    >
                      {{ ratio }}
                    </button>
                  </div>
                </div>

                <!-- Resolution -->
                <div class="space-y-2">
                  <span class="block font-semibold text-gray-800 dark:text-dark-200">
                    {{ t('playground.videoResolution') }}
                  </span>
                  <div class="grid grid-cols-3 gap-1 rounded-lg border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-elevated)] p-1">
                    <button
                      v-for="res in videoResolutions"
                      :key="res"
                      type="button"
                      class="vsve-mono-num rounded-md py-1.5 text-center font-mono text-[11px] font-medium transition-colors"
                      :class="
                        videoParams.resolution === res
                          ? 'bg-[var(--vsve-kumo-base)] text-gray-950 shadow-2xs dark:text-white'
                          : 'text-gray-500 hover:text-gray-900 dark:text-dark-400 dark:hover:text-white'
                      "
                      @click="videoParams.resolution = res"
                    >
                      {{ res }}
                    </button>
                  </div>
                </div>

                <!-- Duration -->
                <div>
                  <div class="mb-1 flex items-center justify-between">
                    <span class="font-semibold text-gray-800 dark:text-dark-200">{{ t('playground.videoDuration') }}</span>
                    <span class="vsve-mono-num rounded bg-[var(--vsve-kumo-elevated)] px-1.5 py-0.5 font-mono text-[11px] text-gray-900 dark:text-white">
                      {{ videoParams.duration }}s
                    </span>
                  </div>
                  <input
                    v-model.number="videoParams.duration"
                    type="range"
                    min="4"
                    max="12"
                    step="1"
                    class="w-full accent-gray-950 dark:accent-white"
                  />
                </div>

                <!-- Generate Audio (Seedance) -->
                <div class="flex items-center justify-between border-t border-[var(--vsve-kumo-hairline)] pt-3">
                  <div>
                    <div class="font-medium text-gray-800 dark:text-dark-200">{{ t('playground.videoGenerateAudio') }}</div>
                    <div class="text-[11px] text-gray-400 dark:text-dark-500">{{ t('playground.videoGenerateAudioHint') }}</div>
                  </div>
                  <button
                    type="button"
                    role="switch"
                    :aria-checked="videoParams.generateAudio"
                    class="switch shrink-0"
                    :class="{ 'switch-active': videoParams.generateAudio }"
                    @click="videoParams.generateAudio = !videoParams.generateAudio"
                  >
                    <span class="switch-thumb" />
                  </button>
                </div>
              </template>

              <!-- CHAT MODE PARAMETERS -->
              <template v-else>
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
              </template>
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
          class="fixed inset-0 z-[95] flex items-start justify-center bg-black/40 px-4 pt-20 backdrop-blur-[6px]"
          role="dialog"
          aria-modal="true"
          @click.self="modelModalOpen = false"
        >
          <div
            class="modal-content flex max-h-[70vh] w-full max-w-xl flex-col overflow-hidden rounded-2xl border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-base)] shadow-2xl"
          >
            <!-- Command Search Bar -->
            <div class="flex items-center gap-2.5 border-b border-[var(--vsve-kumo-hairline)] px-4 py-3">
              <Icon name="search" size="sm" class="text-gray-400" />
              <input
                ref="modelSearchInputRef"
                v-model="modelSearch"
                type="text"
                class="flex-1 bg-transparent text-sm text-gray-900 placeholder-gray-400 focus:outline-none dark:text-white"
                :placeholder="t('playground.searchModelPlaceholder')"
                @keydown.escape="modelModalOpen = false"
              />
              <span class="vsve-mono-num font-mono text-[11px] text-gray-400">
                {{ filteredModelsCount }} / {{ availableModels.length }}
              </span>
            </div>

            <!-- Grouped Model List -->
            <div class="flex-1 overflow-y-auto p-2">
              <div v-if="groupedModalModels.length === 0" class="space-y-3 py-10 text-center text-xs text-gray-400">
                <p>{{ t('modelPlaza.noSearchResult') }}</p>
                <button
                  v-if="modelSearch.trim()"
                  type="button"
                  data-test="playground-use-custom-model"
                  class="inline-flex items-center gap-1.5 rounded-lg border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-elevated)] px-3 py-1.5 font-mono text-xs font-medium text-gray-900 transition-colors hover:border-gray-400 dark:text-white"
                  @click="chooseModel(modelSearch.trim())"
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
                  class="flex w-full items-center justify-between gap-3 rounded-lg px-2.5 py-2 text-left text-xs transition-colors"
                  :class="
                    selectedModelName === m.name
                      ? 'bg-gray-950 text-white dark:bg-white dark:text-gray-950'
                      : 'text-gray-800 hover:bg-[var(--vsve-kumo-elevated)] dark:text-dark-200'
                  "
                  @click="chooseModel(m.name)"
                >
                  <span class="flex min-w-0 items-center gap-2.5">
                    <ModelVendorIcon :vendor="m.vendor" size="sm" :branded="selectedModelName !== m.name" />
                    <span class="truncate font-mono font-medium">{{ m.name }}</span>
                    <span
                      v-if="isVideoModelName(m.name)"
                      class="shrink-0 rounded px-1.5 py-0.5 text-[10px] font-medium leading-none"
                      :class="
                        selectedModelName === m.name
                          ? 'bg-white/20 text-white dark:bg-black/20 dark:text-gray-950'
                          : 'bg-[var(--vsve-kumo-recessed)] text-gray-600 dark:text-dark-300'
                      "
                    >
                      {{ t('playground.videoBadge') }}
                    </span>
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
              class="flex items-center justify-between border-t border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-elevated)] px-4 py-2 text-[11px] text-gray-400"
            >
              <span>{{ t('playground.modalHint') }}</span>
              <kbd class="rounded border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-base)] px-1.5 py-0.5 font-mono text-[10px]">
                ESC
              </kbd>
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
          @click.self="lightboxImage = null"
        >
          <div class="modal-content relative flex max-h-[90vh] max-w-[92vw] flex-col items-center gap-3">
            <img
              :src="lightboxImage"
              alt="Preview"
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
import VsveSegmentedTabs from '@/components/console/VsveSegmentedTabs.vue'
import Icon from '@/components/icons/Icon.vue'
import ModelVendorIcon from '@/components/icons/ModelVendorIcon.vue'
import { keysAPI } from '@/api'
import { getModelPlaza } from '@/api/modelPlaza'
import type { ApiKey } from '@/types'
import {
  buildAggregatedCatalog,
  detectVendor,
  formatRateMultiplier,
  getVendorLabel,
  getVendorWellClass,
  type AggregatedModelItem,
  type ModelVendorId,
} from '@/components/modelPlaza/catalogUtils'
import {
  isSafeMediaUrl,
  isVideoModelName,
  usePlaygroundSession,
  type VideoAspectRatio,
  type VideoProtocol,
  type VideoResolution,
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
const mode = toRef(session.state, 'mode')
const selectedModelName = toRef(session.state, 'selectedModelName')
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
const videoParams = session.state.videoParams
const referenceImageDataUrl = toRef(session.state, 'referenceImageDataUrl')
const referenceImageName = toRef(session.state, 'referenceImageName')

const loadingInit = ref(true)
const plazaModels = ref<AggregatedModelItem[]>([])
const liveKeyModelIds = ref<string[]>([])
const activeKeys = ref<ApiKey[]>([])

const modelModalOpen = ref(false)
const keyDropdownOpen = ref(false)
const keyDropdownRef = ref<HTMLElement | null>(null)
const modelSearch = ref('')
const modelSearchInputRef = ref<HTMLInputElement | null>(null)
const messagesContainerRef = ref<HTMLElement | null>(null)
const composerRef = ref<HTMLTextAreaElement | null>(null)
const refImageInputRef = ref<HTMLInputElement | null>(null)
const copiedMsgId = ref<string | null>(null)
const lightboxImage = ref<string | null>(null)

let modelsAbortController: AbortController | null = null
let userScrolledUp = false

const modeOptions = computed(() => [
  { value: 'chat', label: t('playground.modeChat') },
  { value: 'video', label: t('playground.modeVideo') },
])

const videoProtocolOptions = computed<Array<{ value: VideoProtocol; label: string }>>(() => [
  { value: 'auto', label: t('playground.videoProtocolAuto') },
  { value: 'grok', label: t('playground.videoProtocolGrok') },
  { value: 'seedance', label: t('playground.videoProtocolSeedance') },
])

const videoAspectRatios: VideoAspectRatio[] = ['16:9', '9:16', '1:1']
const videoResolutions: VideoResolution[] = ['480p', '720p', '1080p']

const stylePresets = computed(() => [
  { key: 'strict' as const, label: t('playground.styles.strict') },
  { key: 'balanced' as const, label: t('playground.styles.balanced') },
  { key: 'creative' as const, label: t('playground.styles.creative') },
])

const currentStyleDescription = computed(() => t(`playground.styles.${activeStyle.value}Desc`))

const activeStarterPrompts = computed(() =>
  mode.value === 'video'
    ? [
        t('playground.videoStarters.v1'),
        t('playground.videoStarters.v2'),
        t('playground.videoStarters.v3'),
        t('playground.videoStarters.v4'),
      ]
    : [
        t('playground.starters.p1'),
        t('playground.starters.p2'),
        t('playground.starters.p3'),
        t('playground.starters.p4'),
      ]
)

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

  if (liveKeyModelIds.value.length > 0) {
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
  const source = fallbackList.length > 0 ? fallbackList : plazaModels.value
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
const currentVendorWellClass = computed(() => getVendorWellClass(currentVendor.value))

const selectedApiKeyLabel = computed(() => {
  const k = selectedApiKey.value
  if (!k) return t(route.query.keyId === undefined ? 'playground.apiKeyLabel' : 'playground.keyUnavailable')
  const g = k.group?.name || t('playground.defaultGroup')
  return `${k.name} (${g})`
})

function syncSelectedModelWithAvailable(options?: { allowReplaceNonEmpty?: boolean }) {
  const list = availableModels.value
  if (list.length === 0) return
  const queryModel = typeof route.query.model === 'string' ? route.query.model.trim() : ''
  if (queryModel && list.some((m) => m.name === queryModel)) {
    selectedModelName.value = queryModel
    if (isVideoModelName(queryModel)) {
      mode.value = 'video'
    }
    return
  }
  if (selectedModelName.value && list.some((m) => m.name === selectedModelName.value)) {
    return
  }
  if (!selectedModelName.value || options?.allowReplaceNonEmpty) {
    selectedModelName.value = list[0].name
  }
}

async function loadModelsForSelectedKey() {
  if (modelsAbortController) {
    modelsAbortController.abort()
    modelsAbortController = null
  }
  const key = selectedApiKey.value
  if (!key?.key || typeof fetch !== 'function') {
    liveKeyModelIds.value = []
    syncSelectedModelWithAvailable()
    return
  }

  const controller = new AbortController()
  modelsAbortController = controller
  try {
    const res = await fetch('/v1/models', {
      method: 'GET',
      headers: {
        Authorization: `Bearer ${key.key}`,
      },
      signal: controller.signal,
    })
    if (controller.signal.aborted || !res?.ok) {
      if (!controller.signal.aborted) {
        liveKeyModelIds.value = []
        syncSelectedModelWithAvailable()
      }
      return
    }
    const contentType = res.headers?.get('content-type')?.toLowerCase() ?? ''
    if (contentType && !contentType.includes('application/json')) {
      return
    }
    const reader = typeof res.clone === 'function' ? res.clone() : res
    if (typeof reader.json !== 'function') return
    const payload = (await reader.json()) as { data?: Array<{ id?: string }> }
    if (controller.signal.aborted) return

    const seen = new Set<string>()
    const ids: string[] = []
    for (const entry of Array.isArray(payload?.data) ? payload.data : []) {
      const id = typeof entry?.id === 'string' ? entry.id.trim() : ''
      if (id && !seen.has(id)) {
        seen.add(id)
        ids.push(id)
      }
    }
    liveKeyModelIds.value = ids
    syncSelectedModelWithAvailable({ allowReplaceNonEmpty: ids.length > 0 })
  } catch {
    if (!controller.signal.aborted) {
      liveKeyModelIds.value = []
      syncSelectedModelWithAvailable()
    }
  } finally {
    if (modelsAbortController === controller) {
      modelsAbortController = null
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
    mode,
    selectedKeyId,
    selectedModelName,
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
    () => videoParams.protocol,
    () => videoParams.duration,
    () => videoParams.aspectRatio,
    () => videoParams.resolution,
    () => videoParams.generateAudio,
  ],
  () => {
    session.schedulePersist()
  }
)

if (authStore) {
  watch(
    () => authStore.user?.id ?? null,
    (nextUserId, prevUserId) => {
      if (nextUserId === prevUserId) return
      session.hydrateForUser(nextUserId)
    }
  )
}

function selectApiKey(id: number) {
  selectedKeyId.value = id
  keyDropdownOpen.value = false
}

function handleDocumentClick(e: MouseEvent) {
  if (keyDropdownOpen.value && keyDropdownRef.value && !keyDropdownRef.value.contains(e.target as Node)) {
    keyDropdownOpen.value = false
  }
}

const canSend = computed(
  () =>
    !isStreaming.value &&
    inputText.value.trim().length > 0 &&
    Boolean(selectedModelName.value) &&
    Boolean(selectedApiKey.value?.key)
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

function chooseModel(name: string) {
  selectedModelName.value = name
  if (isVideoModelName(name)) {
    mode.value = 'video'
  }
  modelModalOpen.value = false
}

function applyStarterPrompt(prompt: string) {
  inputText.value = prompt
  composerRef.value?.focus()
}

function clearReferenceImage() {
  session.clearReferenceImage()
  if (refImageInputRef.value) {
    refImageInputRef.value.value = ''
  }
}

function handleReferenceImageUpload(event: Event) {
  const input = event.target as HTMLInputElement | null
  const file = input?.files?.[0]
  if (!file) return
  if (file.size > 10 * 1024 * 1024) {
    appStore.showError?.(t('playground.videoReferenceImageTooLarge'))
    if (input) input.value = ''
    return
  }
  const reader = new FileReader()
  reader.onload = () => {
    if (typeof reader.result === 'string') {
      referenceImageDataUrl.value = reader.result
      referenceImageName.value = file.name
    }
  }
  reader.readAsDataURL(file)
}

function formatVideoTaskStatus(status: string): string {
  const s = status.toLowerCase()
  if (s === 'submitting') return t('playground.videoStatusSubmitting')
  if (s === 'queued' || s === 'pending' || s === 'created') return t('playground.videoStatusQueued')
  return t('playground.videoStatusProcessing')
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

async function downloadGeneratedImage(url: string, index: number) {
  const filename = `vsve-generated-${Date.now()}-${index + 1}.png`
  if (url.startsWith('data:image/')) {
    const extMatch = /^data:image\/([a-z0-9+.-]+);/i.exec(url)
    const ext = extMatch?.[1]?.replace('jpeg', 'jpg') || 'png'
    const a = document.createElement('a')
    a.href = url
    a.download = `vsve-generated-${Date.now()}-${index + 1}.${ext}`
    a.click()
    return
  }

  try {
    const res = await fetch(url)
    const blob = await res.blob()
    const objectUrl = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = objectUrl
    a.download = filename
    a.click()
    setTimeout(() => URL.revokeObjectURL(objectUrl), 1500)
  } catch {
    window.open(url, '_blank', 'noopener,noreferrer')
  }
}

async function downloadGeneratedVideo(url: string, index: number) {
  const filename = `vsve-video-${Date.now()}-${index + 1}.mp4`
  if (url.startsWith('blob:') || url.startsWith('data:video/')) {
    const a = document.createElement('a')
    a.href = url
    a.download = filename
    a.click()
    return
  }
  try {
    const res = await fetch(url)
    const blob = await res.blob()
    const objectUrl = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = objectUrl
    a.download = filename
    a.click()
    setTimeout(() => URL.revokeObjectURL(objectUrl), 1500)
  } catch {
    window.open(url, '_blank', 'noopener,noreferrer')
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

watch(
  () => session.sessionUpdateTick.value,
  () => {
    scrollToBottom()
  }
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
    setTimeout(() => {
      copiedMsgId.value = null
    }, 1600)
  } catch {
    // ignore
  }
}

async function handleSend() {
  if (!canSend.value || !selectedApiKey.value) return

  const prompt = inputText.value.trim()
  inputText.value = ''
  userScrolledUp = false

  if (mode.value === 'video') {
    const refImg = referenceImageDataUrl.value || undefined
    clearReferenceImage()
    await session.runVideo({
      apiKey: selectedApiKey.value.key,
      model: selectedModelName.value,
      vendor: currentVendor.value,
      prompt,
      referenceImageDataUrl: refImg,
      requestFailedLabel: t('playground.requestFailed'),
      videoTimeoutLabel: t('playground.videoTimeout'),
      onProgress: () => scrollToBottom(),
    })
    return
  }

  await session.runChat({
    apiKey: selectedApiKey.value.key,
    model: selectedModelName.value,
    vendor: currentVendor.value,
    prompt,
    requestFailedLabel: t('playground.requestFailed'),
    onProgress: () => scrollToBottom(),
  })
}

async function handleRegenerateLast() {
  if (isStreaming.value || !selectedApiKey.value || !selectedModelName.value) return
  if (messages.value.length === 0) return

  const lastMsg = messages.value[messages.value.length - 1]
  if (lastMsg.role !== 'assistant' || lastMsg.mode === 'video') return

  // Find the preceding user prompt
  let lastUserPrompt = ''
  for (let i = messages.value.length - 2; i >= 0; i--) {
    if (messages.value[i].role === 'user') {
      lastUserPrompt = messages.value[i].content
      break
    }
  }
  if (!lastUserPrompt) return

  messages.value.pop()
  userScrolledUp = false
  await session.runChat({
    apiKey: selectedApiKey.value.key,
    model: selectedModelName.value,
    vendor: currentVendor.value,
    prompt: lastUserPrompt,
    requestFailedLabel: t('playground.requestFailed'),
    skipAppendUserMessage: true,
    onProgress: () => scrollToBottom(),
  })
}

onMounted(async () => {
  document.addEventListener('click', handleDocumentClick)
  session.hydrateForUser(authStore?.user?.id ?? null)

  // Restore saved scroll offset when returning from another page
  if (session.state.scrollTop > 0) {
    await nextTick()
    if (messagesContainerRef.value) {
      messagesContainerRef.value.scrollTop = session.state.scrollTop
    }
  }

  try {
    const [plazaRes, keysRes] = await Promise.allSettled([
      catalogDisabled.value ? null : getModelPlaza(),
      keysAPI.list(1, 50, { status: 'active' }),
    ])

    if (plazaRes.status === 'fulfilled' && plazaRes.value) {
      plazaModels.value = buildAggregatedCatalog(plazaRes.value.groups ?? [])
      syncSelectedModelWithAvailable()
    }

    if (keysRes.status === 'fulfilled' && keysRes.value?.items) {
      activeKeys.value = keysRes.value.items.filter((k) => k.status === 'active')
    }

    const requested = route.query.keyId
    if (requested === undefined) {
      // Preserve previously selected active key across route navigation
      const preservedKey =
        selectedKeyId.value != null && activeKeys.value.some((k) => k.id === selectedKeyId.value)
      if (!preservedKey) {
        selectedKeyId.value = activeKeys.value[0]?.id ?? null
      } else {
        // Selected key id unchanged (watcher won't fire), refresh live models explicitly
        void loadModelsForSelectedKey()
      }
    } else if (
      typeof requested === 'string' &&
      /^[1-9]\d*$/.test(requested) &&
      Number.isSafeInteger(Number(requested))
    ) {
      const id = Number(requested)
      // A deep link may refer to a key beyond the first page. Never bill a different key silently.
      if (!activeKeys.value.some((k) => k.id === id)) {
        const key = await keysAPI.getById(id).catch(() => null)
        if (key?.id !== id || key.status !== 'active') {
          selectedKeyId.value = null
          return
        }
        activeKeys.value.push(key)
      }
      const prevId = selectedKeyId.value
      selectedKeyId.value = id
      if (prevId === id) {
        void loadModelsForSelectedKey()
      }
    } else {
      selectedKeyId.value = null
    }
  } finally {
    loadingInit.value = false
  }
})

onBeforeUnmount(() => {
  // Intentionally do NOT abort active generation/video polling here so switching
  // pages keeps in-flight chat streams and async video tasks running in background.
  if (scrollFrame !== null) cancelAnimationFrame(scrollFrame)
  if (modelsAbortController) modelsAbortController.abort()
  session.persistNow()
  document.removeEventListener('click', handleDocumentClick)
})
</script>

<style scoped>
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
