<template>
  <AppLayout hide-page-header>
    <div class="space-y-5">
      <!-- Page Header (Title + Actions consolidated like LLMoxy) -->
      <VsvePageHeader
        :title="t('nav.apiKeysManage')"
        :subtitle="t('keys.subtitle', '为不同环境、项目或团队成员签发独立密钥，按需限制预算与模型范围。')"
      >
        <template #actions>
          <div class="flex items-center gap-2">
            <button
              @click="loadApiKeys"
              :disabled="loading"
              class="btn btn-secondary h-9 px-2.5"
              :title="t('common.refresh')"
            >
              <Icon name="refresh" size="sm" :class="loading ? 'animate-spin' : ''" />
            </button>
            <div class="relative" ref="columnDropdownRef">
              <button
                @click="showColumnDropdown = !showColumnDropdown"
                class="btn btn-secondary h-9 px-2.5 md:px-3"
                :title="t('keys.columnSettings')"
              >
                <svg class="h-4 w-4 md:mr-1.5" fill="none" stroke="currentColor" viewBox="0 0 24 24" stroke-width="1.5">
                  <path stroke-linecap="round" stroke-linejoin="round" d="M9 4.5v15m6-15v15m-10.875 0h15.75c.621 0 1.125-.504 1.125-1.125V5.625c0-.621-.504-1.125-1.125-1.125H4.125C3.504 4.5 3 5.004 3 5.625v12.75c0 .621.504 1.125 1.125 1.125z" />
                </svg>
                <span class="hidden text-xs md:inline">{{ t('keys.columnSettings') }}</span>
              </button>
              <div
                v-if="showColumnDropdown"
                class="absolute right-0 top-full z-50 mt-1 max-h-80 w-48 overflow-y-auto rounded-xl border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-base)] py-1 shadow-xl"
              >
                <button
                  v-for="col in toggleableColumns"
                  :key="col.key"
                  @click="toggleColumn(col.key)"
                  class="flex w-full items-center justify-between px-3.5 py-2 text-left text-xs text-gray-700 hover:bg-[var(--vsve-kumo-recessed)] dark:text-dark-200"
                >
                  <span>{{ col.label }}</span>
                  <Icon
                    v-if="isColumnVisible(col.key)"
                    name="check"
                    size="xs"
                    class="text-gray-950 dark:text-white"
                    :stroke-width="2"
                  />
                </button>
              </div>
            </div>
            <button @click="showCreateModal = true" class="btn btn-primary h-9 text-xs sm:text-sm" data-tour="keys-create-btn">
              <Icon name="plus" size="sm" class="mr-1.5" />
              {{ t('keys.createKey') }}
            </button>
          </div>
        </template>
      </VsvePageHeader>

      <VsveMetricStrip :items="keySummaryMetrics" :cols="4" />
      <VsveUnderlineTabs
        :model-value="filterStatus"
        :tabs="keyStatusTabs"
        @update:model-value="onStatusFilterChange"
      />

      <TablePageLayout>
      <template #filters>
        <div class="flex flex-col gap-2.5">
          <div class="flex flex-wrap items-center gap-2.5">
            <SearchInput
              v-model="filterSearch"
              :placeholder="t('keys.searchPlaceholder')"
              class="w-full sm:w-64"
              @search="onFilterChange"
            />
            <Select
              :model-value="filterGroupId"
              class="w-40"
              :options="groupFilterOptions"
              @update:model-value="onGroupFilterChange"
            />
            <Select
              :model-value="selectedSortPreset"
              class="w-36"
              :options="sortPresetOptions"
              @update:model-value="onSortPresetChange"
            />
            <div class="sm:ml-auto">
              <EndpointPopover
                v-if="publicSettings?.api_base_url || (publicSettings?.custom_endpoints?.length ?? 0) > 0"
                :api-base-url="publicSettings?.api_base_url || ''"
                :custom-endpoints="publicSettings?.custom_endpoints || []"
              />
            </div>
          </div>
          <div v-if="selectedIds.length" class="flex flex-wrap items-center gap-3 text-sm">
            <span class="text-gray-600 dark:text-gray-300">
              {{ t('keys.bulkEdit.selectedCount', { count: selectedIds.length }) }}
            </span>
            <button
              class="btn btn-primary btn-sm"
              :disabled="loading"
              data-test="bulk-edit-keys"
              @click="showBulkEditModal = true"
            >
              {{ t('keys.bulkEdit.title') }}
            </button>
            <button class="btn btn-secondary btn-sm" @click="selectedIds = []">
              {{ t('keys.bulkEdit.clearSelection') }}
            </button>
          </div>
        </div>
      </template>

      <template #table>
        <DataTable
          :columns="columns"
          :data="apiKeys"
          :loading="loading"
          selectable
          row-key="id"
          :selected-keys="selectedIds"
          :selection-label="(key: ApiKey) => t('keys.bulkEdit.selectKey', { name: key.name })"
          @update:selected-keys="handleSelectionChange"
          :server-side-sort="true"
          default-sort-key="created_at"
          default-sort-order="desc"
          @sort="handleSort"
        >
          <template #cell-id="{ value }">
            <span class="font-mono text-xs text-gray-500 dark:text-gray-400">#{{ value }}</span>
          </template>

          <template #cell-key="{ value, row }">
            <div class="flex items-center gap-1.5">
              <code
                class="inline-block max-w-[260px] truncate rounded-md bg-[var(--vsve-kumo-elevated)] px-2.5 py-1 font-mono text-xs text-gray-700 ring-1 ring-[var(--vsve-kumo-hairline)] dark:text-dark-200"
                data-test="api-key-value"
              >
                {{ revealedKeyIds.has(row.id) ? value : '••••••••••••••••' }}
              </code>
              <button
                type="button"
                @click="toggleRevealKey(row.id)"
                data-test="toggle-reveal-key"
                class="inline-flex h-7 w-7 items-center justify-center rounded-md text-gray-400 transition-colors hover:bg-[var(--vsve-kumo-recessed)] hover:text-gray-700 dark:hover:text-dark-200"
                :title="revealedKeyIds.has(row.id) ? t('keys.hideKey') : t('keys.revealKey')"
                :aria-label="revealedKeyIds.has(row.id) ? t('keys.hideKey') : t('keys.revealKey')"
              >
                <Icon :name="revealedKeyIds.has(row.id) ? 'eyeOff' : 'eye'" size="xs" />
              </button>
              <button
                type="button"
                @click="copyToClipboard(value, row.id)"
                data-test="copy-api-key"
                class="inline-flex h-7 w-7 items-center justify-center rounded-md transition-colors hover:bg-[var(--vsve-kumo-recessed)]"
                :class="
                  copiedKeyId === row.id
                    ? 'text-emerald-600 dark:text-emerald-400'
                    : 'text-gray-400 hover:text-gray-700 dark:hover:text-dark-200'
                "
                :title="copiedKeyId === row.id ? t('keys.copied') : t('keys.copyToClipboard')"
                :aria-label="copiedKeyId === row.id ? t('keys.copied') : t('keys.copyToClipboard')"
              >
                <Icon
                  v-if="copiedKeyId === row.id"
                  name="check"
                  size="xs"
                  :stroke-width="2"
                />
                <Icon v-else name="copy" size="xs" />
              </button>
            </div>
          </template>

          <template #cell-name="{ value, row }">
            <div class="min-w-0 max-w-[240px]">
              <div class="flex items-center gap-1.5">
                <span class="truncate font-medium text-gray-950 dark:text-white">{{ value }}</span>
                <Icon
                  v-if="row.ip_whitelist?.length > 0 || row.ip_blacklist?.length > 0"
                  name="shield"
                  size="xs"
                  class="shrink-0 text-blue-500"
                  :title="t('keys.ipRestrictionEnabled')"
                />
              </div>
              <p
                class="mt-0.5 truncate font-mono text-[11px] text-gray-400 dark:text-dark-400"
                :title="buildNameSublineTooltip(row)"
              >
                {{ buildNameSubline(row) }}
              </p>
            </div>
          </template>

          <template #cell-group="{ row }">
            <div class="group/dropdown relative">
              <button
                :ref="(el) => setGroupButtonRef(row.id, el)"
                @click="openGroupSelector(row)"
                class="-mx-2 -my-1 flex cursor-pointer items-center gap-1.5 rounded-lg px-2 py-1 transition-all duration-150 hover:bg-[var(--vsve-kumo-recessed)]"
                :title="t('keys.clickToChangeGroup')"
              >
                <GroupBadge
                  neutral
                  v-if="row.group"
                  :name="row.group.name"
                  :platform="row.group.platform"
                  :subscription-type="row.group.subscription_type"
                  :rate-multiplier="row.group.rate_multiplier"
                  :user-rate-multiplier="userGroupRates[row.group.id]"
                  :peak-rate-enabled="row.group.peak_rate_enabled"
                  :peak-start="row.group.peak_start"
                  :peak-end="row.group.peak_end"
                  :peak-rate-multiplier="row.group.peak_rate_multiplier"
                />
                <span v-else class="text-xs text-gray-400 dark:text-dark-500">{{
                  t('keys.noGroup')
                }}</span>
                <Icon
                  name="sort"
                  size="xs"
                  class="text-gray-400 opacity-0 transition-opacity group-hover/dropdown:opacity-100"
                />
              </button>
            </div>
          </template>

          <template #cell-current_concurrency="{ value }">
            <span
              :class="[
                'inline-flex min-w-8 items-center justify-center rounded px-2 py-1 text-sm font-semibold tabular-nums',
                (value ?? 0) > 0
                  ? 'bg-emerald-50 text-emerald-700 ring-1 ring-emerald-200 dark:bg-emerald-900/25 dark:text-emerald-300 dark:ring-emerald-800'
                  : 'bg-gray-100 text-gray-500 dark:bg-dark-700 dark:text-dark-400'
              ]"
            >
              {{ value ?? 0 }}
            </span>
          </template>

          <template #cell-usage="{ row }">
            <div class="min-w-[140px]" :title="buildUsageTooltip(row)">
              <!-- Capped key: minimalist LLMoxy 2-line quota + hairline progress track -->
              <div v-if="row.quota > 0" class="space-y-1.5">
                <div class="flex items-baseline justify-between gap-2 font-mono text-xs tabular-nums">
                  <span
                    :class="[
                      'font-medium',
                      row.quota_used >= row.quota
                        ? 'text-red-500'
                        : row.quota_used >= row.quota * 0.8
                          ? 'text-amber-600 dark:text-amber-400'
                          : 'text-gray-950 dark:text-white'
                    ]"
                  >
                    {{ formatSiteMoney(row.quota_used || 0, 2) }}
                  </span>
                  <span class="text-gray-400 dark:text-dark-400">
                    / {{ formatSiteMoney(row.quota || 0, 2) }}
                  </span>
                </div>
                <div class="h-1.5 w-full overflow-hidden rounded-full bg-gray-200 dark:bg-dark-700">
                  <div
                    :class="[
                      'h-full rounded-full transition-all',
                      row.quota_used >= row.quota
                        ? 'bg-red-500'
                        : row.quota_used >= row.quota * 0.8
                          ? 'bg-amber-500'
                          : 'bg-gray-900 dark:bg-white'
                    ]"
                    :style="{ width: Math.min((row.quota_used / row.quota) * 100, 100) + '%' }"
                  />
                </div>
              </div>
              <!-- Unlimited key: crisp ∞ with subtle usage pulse / cost hint -->
              <div v-else class="flex items-center gap-2 font-mono text-xs tabular-nums">
                <span class="text-sm text-gray-400 dark:text-dark-400">∞</span>
                <span
                  v-if="usageLoading"
                  data-test="usage-pending"
                  class="inline-block h-3 w-12 animate-pulse rounded bg-gray-200 dark:bg-dark-700"
                />
                <span
                  v-else-if="usageStats[row.id]"
                  class="text-[11px] text-gray-400 dark:text-dark-400"
                >
                  {{ formatSiteCost(usageStats[row.id].total_actual_cost, 4) }}
                </span>
                <span v-else class="text-[11px] text-gray-300 dark:text-dark-500" :title="t('usage.statsUnavailable')">—</span>
              </div>
            </div>
          </template>

          <template #cell-rate_limit="{ row }">
            <div v-if="row.rate_limit_5h > 0 || row.rate_limit_1d > 0 || row.rate_limit_7d > 0" class="space-y-1.5 min-w-[140px]">
              <!-- 5h window -->
              <div v-if="row.rate_limit_5h > 0">
                <div class="flex items-center justify-between text-xs">
                  <span class="text-gray-500 dark:text-gray-400">5h</span>
                  <span :class="[
                    'font-medium tabular-nums',
                    row.usage_5h >= row.rate_limit_5h ? 'text-red-500' :
                    row.usage_5h >= row.rate_limit_5h * 0.8 ? 'text-yellow-500' :
                    'text-gray-700 dark:text-gray-300'
                  ]">
                    {{ formatSiteMoney(row.usage_5h || 0, 2) }}/{{ formatSiteMoney(row.rate_limit_5h || 0, 2) }}
                  </span>
                </div>
                <div class="h-1 w-full overflow-hidden rounded-full bg-gray-200 dark:bg-dark-600">
                  <div
                    :class="[
                      'h-full rounded-full transition-all',
                      row.usage_5h >= row.rate_limit_5h ? 'bg-red-500' :
                      row.usage_5h >= row.rate_limit_5h * 0.8 ? 'bg-yellow-500' :
                      'bg-emerald-500'
                    ]"
                    :style="{ width: Math.min((row.usage_5h / row.rate_limit_5h) * 100, 100) + '%' }"
                  />
                </div>
                <div v-if="row.reset_5h_at && formatResetTime(row.reset_5h_at)" class="text-[10px] text-gray-400 dark:text-gray-500 tabular-nums">
                  ⟳ {{ formatResetTime(row.reset_5h_at) }}
                </div>
              </div>
              <!-- 1d window -->
              <div v-if="row.rate_limit_1d > 0">
                <div class="flex items-center justify-between text-xs">
                  <span class="text-gray-500 dark:text-gray-400">1d</span>
                  <span :class="[
                    'font-medium tabular-nums',
                    row.usage_1d >= row.rate_limit_1d ? 'text-red-500' :
                    row.usage_1d >= row.rate_limit_1d * 0.8 ? 'text-yellow-500' :
                    'text-gray-700 dark:text-gray-300'
                  ]">
                    {{ formatSiteMoney(row.usage_1d || 0, 2) }}/{{ formatSiteMoney(row.rate_limit_1d || 0, 2) }}
                  </span>
                </div>
                <div class="h-1 w-full overflow-hidden rounded-full bg-gray-200 dark:bg-dark-600">
                  <div
                    :class="[
                      'h-full rounded-full transition-all',
                      row.usage_1d >= row.rate_limit_1d ? 'bg-red-500' :
                      row.usage_1d >= row.rate_limit_1d * 0.8 ? 'bg-yellow-500' :
                      'bg-emerald-500'
                    ]"
                    :style="{ width: Math.min((row.usage_1d / row.rate_limit_1d) * 100, 100) + '%' }"
                  />
                </div>
                <div v-if="row.reset_1d_at && formatResetTime(row.reset_1d_at)" class="text-[10px] text-gray-400 dark:text-gray-500 tabular-nums">
                  ⟳ {{ formatResetTime(row.reset_1d_at) }}
                </div>
              </div>
              <!-- 7d window -->
              <div v-if="row.rate_limit_7d > 0">
                <div class="flex items-center justify-between text-xs">
                  <span class="text-gray-500 dark:text-gray-400">7d</span>
                  <span :class="[
                    'font-medium tabular-nums',
                    row.usage_7d >= row.rate_limit_7d ? 'text-red-500' :
                    row.usage_7d >= row.rate_limit_7d * 0.8 ? 'text-yellow-500' :
                    'text-gray-700 dark:text-gray-300'
                  ]">
                    {{ formatSiteMoney(row.usage_7d || 0, 2) }}/{{ formatSiteMoney(row.rate_limit_7d || 0, 2) }}
                  </span>
                </div>
                <div class="h-1 w-full overflow-hidden rounded-full bg-gray-200 dark:bg-dark-600">
                  <div
                    :class="[
                      'h-full rounded-full transition-all',
                      row.usage_7d >= row.rate_limit_7d ? 'bg-red-500' :
                      row.usage_7d >= row.rate_limit_7d * 0.8 ? 'bg-yellow-500' :
                      'bg-emerald-500'
                    ]"
                    :style="{ width: Math.min((row.usage_7d / row.rate_limit_7d) * 100, 100) + '%' }"
                  />
                </div>
                <div v-if="row.reset_7d_at && formatResetTime(row.reset_7d_at)" class="text-[10px] text-gray-400 dark:text-gray-500 tabular-nums">
                  ⟳ {{ formatResetTime(row.reset_7d_at) }}
                </div>
              </div>
              <!-- Reset button -->
              <button
                v-if="row.usage_5h > 0 || row.usage_1d > 0 || row.usage_7d > 0"
                @click.stop="confirmResetRateLimitFromTable(row)"
                class="mt-0.5 inline-flex items-center gap-1 rounded px-1.5 py-0.5 text-xs text-gray-500 transition-colors hover:bg-gray-100 hover:text-primary-600 dark:hover:bg-dark-700 dark:hover:text-primary-400"
                :title="t('keys.resetRateLimitUsage')"
              >
                <Icon name="refresh" size="xs" />
                {{ t('keys.resetUsage') }}
              </button>
            </div>
            <span v-else class="text-sm text-gray-400 dark:text-dark-500">-</span>
          </template>

          <template #cell-expires_at="{ value }">
            <span v-if="value" :class="[
              'text-sm',
              new Date(value) < new Date() ? 'text-red-500 dark:text-red-400' : 'text-gray-500 dark:text-dark-400'
            ]">
              {{ formatDateTime(value) }}
            </span>
            <span v-else class="text-sm text-gray-400 dark:text-dark-500">{{ t('keys.noExpiration') }}</span>
          </template>

          <template #cell-status="{ value }">
            <span
              class="inline-flex items-center gap-1.5 whitespace-nowrap rounded-full border border-[var(--vsve-kumo-hairline)] bg-transparent px-2.5 py-0.5 text-xs font-medium text-gray-800 dark:text-dark-100"
            >
              <span
                class="h-1.5 w-1.5 rounded-full"
                :class="
                  value === 'active'
                    ? 'bg-emerald-500'
                    : value === 'quota_exhausted'
                      ? 'bg-amber-500'
                      : value === 'expired'
                        ? 'bg-red-500'
                        : 'bg-gray-400 dark:bg-dark-400'
                "
              />
              <span>{{ t('keys.status.' + value) }}</span>
            </span>
          </template>

          <template #cell-last_used_at="{ value }">
            <span
              v-if="value"
              class="whitespace-nowrap font-mono text-xs tabular-nums text-gray-500 dark:text-dark-400"
              :title="formatDateTime(value)"
            >
              {{ formatRelativeTime(value) }}
            </span>
            <span v-else class="text-xs text-gray-400 dark:text-dark-500">{{ t('keys.neverUsed') }}</span>
          </template>

          <template #cell-last_used_ip="{ value }">
            <span v-if="value" class="font-mono text-xs text-gray-500 dark:text-dark-400">
              {{ value }}
            </span>
            <span v-else class="text-xs text-gray-400 dark:text-dark-500">-</span>
          </template>

          <template #cell-created_at="{ value }">
            <span class="whitespace-nowrap font-mono text-xs text-gray-500 dark:text-dark-400">{{ formatDateTime(value) }}</span>
          </template>

          <template #cell-actions="{ row }">
            <div class="flex items-center justify-end">
              <!-- Single Minimalist Overflow Menu Button (...) -->
              <button
                type="button"
                :ref="(el) => setActionMenuButtonRef(row.id, el)"
                class="action-menu-trigger inline-flex h-7 w-7 items-center justify-center rounded-lg border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-base)] text-gray-600 transition-colors hover:bg-[var(--vsve-kumo-recessed)] hover:text-gray-950 dark:text-dark-300 dark:hover:text-white"
                :class="{
                  'border-gray-950 bg-[var(--vsve-kumo-recessed)] text-gray-950 dark:border-white dark:text-white':
                    actionMenuKeyId === row.id
                }"
                :title="t('common.actions')"
                :aria-label="t('common.actions')"
                :aria-expanded="actionMenuKeyId === row.id"
                data-test="key-row-actions-menu"
                @click.stop="toggleActionMenu(row)"
              >
                <Icon name="more" size="sm" />
              </button>
            </div>
          </template>

          <template #empty>
            <EmptyState
              :title="t('keys.noKeysYet')"
              :description="t('keys.createFirstKey')"
              :action-text="t('keys.createKey')"
              @action="showCreateModal = true"
            />
          </template>
        </DataTable>
      </template>

      <template #pagination>
        <Pagination
          v-if="pagination.total > 0"
          :page="pagination.page"
          :total="pagination.total"
          :page-size="pagination.page_size"
          @update:page="handlePageChange"
          @update:pageSize="handlePageSizeChange"
        />
      </template>
    </TablePageLayout>
    </div>

    <!-- Create/Edit Modal -->
    <ApiKeyFormModal
      :show="showCreateModal || showEditModal"
      :editing-key="showEditModal ? selectedKey : null"
      :groups="groups"
      :user-group-rates="userGroupRates"
      :submitting="submitting"
      @close="closeModals"
      @submit="handleFormSubmit"
      @reset-quota="confirmResetQuota"
      @reset-rate-limit="confirmResetRateLimit"
    />

    <BulkEditKeysModal
      :show="showBulkEditModal"
      :selected-keys="selectedApiKeys"
      :groups="groups"
      @close="showBulkEditModal = false"
      @updated="handleBulkUpdated"
    />

    <!-- Delete Confirmation Dialog -->
    <ConfirmDialog
      :show="showDeleteDialog"
      :title="t('keys.deleteKey')"
      :message="t('keys.deleteConfirmMessage', { name: selectedKey?.name })"
      :confirm-text="t('common.delete')"
      :cancel-text="t('common.cancel')"
      :danger="true"
      @confirm="handleDelete"
      @cancel="showDeleteDialog = false"
    />

    <!-- Reset Quota Confirmation Dialog -->
    <ConfirmDialog
      :show="showResetQuotaDialog"
      :title="t('keys.resetQuotaTitle')"
      :message="t('keys.resetQuotaConfirmMessage', { name: selectedKey?.name, used: selectedKey?.quota_used?.toFixed(4) })"
      :confirm-text="t('keys.reset')"
      :cancel-text="t('common.cancel')"
      :danger="true"
      @confirm="resetQuotaUsed"
      @cancel="showResetQuotaDialog = false"
    />

    <!-- Reset Rate Limit Confirmation Dialog -->
    <ConfirmDialog
      :show="showResetRateLimitDialog"
      :title="t('keys.resetRateLimitTitle')"
      :message="t('keys.resetRateLimitConfirmMessage', { name: selectedKey?.name })"
      :confirm-text="t('keys.reset')"
      :cancel-text="t('common.cancel')"
      :danger="true"
      @confirm="resetRateLimitUsage"
      @cancel="showResetRateLimitDialog = false"
    />

    <!-- Use Key Modal -->
    <UseKeyModal
      :show="showUseKeyModal"
      :api-key="selectedKey?.key || ''"
      :base-url="publicSettings?.api_base_url || ''"
      :platform="selectedKey?.group?.platform || null"
      :claude-code-only="selectedKey?.group?.claude_code_only || false"
      :allow-messages-dispatch="selectedKey?.group?.allow_messages_dispatch || false"
      @close="closeUseKeyModal"
    />

    <!-- CC Switch Import Modal (Windows & macOS, legacy v3.x + latest v4.x) -->
    <CcSwitchImportModal
      :show="pendingCcsRow !== null"
      :api-key="pendingCcsRow"
      :base-url="publicSettings?.api_base_url || ''"
      :custom-endpoints="publicSettings?.custom_endpoints || []"
      :site-name="publicSettings?.site_name || 'VSVE'"
      @close="closeCcsClientSelect"
    />

    <!-- Row Overflow Action Menu (Teleported to avoid table overflow clipping) -->
    <Teleport to="body">
      <div
        v-if="selectedKeyForActions && actionMenuPosition"
        ref="actionMenuRef"
        class="fixed z-[10055] w-40 overflow-hidden rounded-xl border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-base)] p-1 shadow-xl"
        style="pointer-events: auto !important;"
        :style="{
          top: actionMenuPosition.top !== undefined ? actionMenuPosition.top + 'px' : undefined,
          bottom: actionMenuPosition.bottom !== undefined ? actionMenuPosition.bottom + 'px' : undefined,
          left: actionMenuPosition.left + 'px'
        }"
        role="menu"
        @click.stop
      >
        <button
          type="button"
          role="menuitem"
          data-test="key-action-chat"
          class="flex w-full items-center gap-2.5 rounded-lg px-2.5 py-2 text-left text-xs font-medium text-gray-800 transition-colors hover:bg-[var(--vsve-kumo-recessed)] hover:text-gray-950 dark:text-dark-200 dark:hover:text-white"
          @click="runRowAction(openKeyInPlayground)"
        >
          <Icon name="chat" size="xs" class="text-gray-500 dark:text-dark-400" />
          <span>{{ t('keys.chatAction') }}</span>
        </button>
        <button
          v-if="!publicSettings?.hide_ccs_import_button"
          type="button"
          role="menuitem"
          data-test="key-action-ccswitch"
          class="flex w-full items-center gap-2.5 rounded-lg px-2.5 py-2 text-left text-xs font-medium text-gray-800 transition-colors hover:bg-[var(--vsve-kumo-recessed)] hover:text-gray-950 dark:text-dark-200 dark:hover:text-white"
          @click="runRowAction(importToCcswitch)"
        >
          <Icon name="swap" size="xs" class="text-gray-500 dark:text-dark-400" />
          <span>{{ t('keys.importToCcSwitch') }}</span>
        </button>
        <button
          type="button"
          role="menuitem"
          data-test="key-action-use"
          class="flex w-full items-center gap-2.5 rounded-lg px-2.5 py-2 text-left text-xs font-medium text-gray-800 transition-colors hover:bg-[var(--vsve-kumo-recessed)] hover:text-gray-950 dark:text-dark-200 dark:hover:text-white"
          @click="runRowAction(openUseKeyModal)"
        >
          <Icon name="terminal" size="xs" class="text-gray-500 dark:text-dark-400" />
          <span>{{ t('keys.useKey') }}</span>
        </button>
        <button
          type="button"
          role="menuitem"
          data-test="key-action-edit"
          class="flex w-full items-center gap-2.5 rounded-lg px-2.5 py-2 text-left text-xs font-medium text-gray-800 transition-colors hover:bg-[var(--vsve-kumo-recessed)] hover:text-gray-950 dark:text-dark-200 dark:hover:text-white"
          @click="runRowAction(editKey)"
        >
          <Icon name="edit" size="xs" class="text-gray-500 dark:text-dark-400" />
          <span>{{ t('common.edit') }}</span>
        </button>
        <button
          type="button"
          role="menuitem"
          data-test="key-action-toggle-status"
          class="flex w-full items-center gap-2.5 rounded-lg px-2.5 py-2 text-left text-xs font-medium text-gray-800 transition-colors hover:bg-[var(--vsve-kumo-recessed)] hover:text-gray-950 dark:text-dark-200 dark:hover:text-white"
          @click="runRowAction(toggleKeyStatus)"
        >
          <Icon
            :name="selectedKeyForActions.status === 'active' ? 'power' : 'checkCircle'"
            size="xs"
            class="text-gray-500 dark:text-dark-400"
          />
          <span>{{ selectedKeyForActions.status === 'active' ? t('keys.disable') : t('keys.enable') }}</span>
        </button>
        <div class="my-1 border-t border-[var(--vsve-kumo-hairline)]" />
        <button
          type="button"
          role="menuitem"
          data-test="key-action-delete"
          class="flex w-full items-center gap-2.5 rounded-lg px-2.5 py-2 text-left text-xs font-medium text-red-600 transition-colors hover:bg-red-50 dark:text-red-400 dark:hover:bg-red-500/15"
          @click="runRowAction(confirmDelete)"
        >
          <Icon name="trash" size="xs" />
          <span>{{ t('common.delete') }}</span>
        </button>
      </div>
    </Teleport>

    <!-- Group Selector Dropdown (Teleported to body to avoid overflow clipping) -->
    <Teleport to="body">
      <div
        v-if="groupSelectorKeyId !== null && dropdownPosition"
        ref="dropdownRef"
        class="animate-in fade-in slide-in-from-top-2 fixed z-[10050] flex w-[380px] flex-col max-w-[calc(100vw-16px)] overflow-hidden rounded-xl bg-white shadow-lg ring-1 ring-black/5 duration-200 dark:bg-dark-800 dark:ring-white/10"
        style="pointer-events: auto !important;"
        :style="{
          top: dropdownPosition.top !== undefined ? dropdownPosition.top + 'px' : undefined,
          bottom: dropdownPosition.bottom !== undefined ? dropdownPosition.bottom + 'px' : undefined,
          left: dropdownPosition.left + 'px',
          maxHeight: dropdownPosition.maxHeight + 'px'
        }"
      >
        <!-- Search box -->
        <div class="shrink-0 border-b border-gray-100 p-2 dark:border-dark-700">
          <div class="relative">
            <svg class="absolute left-2.5 top-1/2 h-4 w-4 -translate-y-1/2 text-gray-400" fill="none" stroke="currentColor" viewBox="0 0 24 24" stroke-width="2">
              <path stroke-linecap="round" stroke-linejoin="round" d="M21 21l-6-6m2-5a7 7 0 11-14 0 7 7 0 0114 0z" />
            </svg>
            <input
              v-model="groupSearchQuery"
              type="text"
              class="w-full rounded-lg border border-gray-200 bg-gray-50 py-1.5 pl-8 pr-3 text-sm text-gray-900 placeholder-gray-400 outline-none focus:border-primary-300 focus:ring-1 focus:ring-primary-300 dark:border-dark-600 dark:bg-dark-700 dark:text-white dark:placeholder-gray-500 dark:focus:border-primary-600 dark:focus:ring-primary-600"
              :placeholder="t('keys.searchGroup')"
              @click.stop
            />
          </div>
        </div>
        <!-- Group list -->
        <div data-test="key-group-list" class="min-h-0 max-h-80 overflow-y-auto overscroll-contain p-1.5">
          <button
            v-for="option in filteredGroupOptions"
            :key="option.value ?? 'null'"
            @click="changeGroup(selectedKeyForGroup!, option.value)"
            :class="[
              'flex w-full items-center justify-between rounded-lg px-3 py-2.5 text-sm transition-colors',
              'border-b border-gray-100 last:border-0 dark:border-dark-700',
              selectedKeyForGroup?.group_id === option.value ||
              (!selectedKeyForGroup?.group_id && option.value === null)
                ? 'bg-primary-50 dark:bg-primary-900/20'
                : 'hover:bg-gray-100 dark:hover:bg-dark-700'
            ]"
            :title="option.description || undefined"
          >
            <GroupOptionItem
              :name="option.label"
              :platform="option.platform"
              :subscription-type="option.subscriptionType"
              :rate-multiplier="option.rate"
              :user-rate-multiplier="option.userRate"
              :peak-rate-enabled="option.peakRateEnabled"
              :peak-start="option.peakStart"
              :peak-end="option.peakEnd"
              :peak-rate-multiplier="option.peakRateMultiplier"
              :description="option.description"
              :selected="
                selectedKeyForGroup?.group_id === option.value ||
                (!selectedKeyForGroup?.group_id && option.value === null)
              "
            />
          </button>
          <!-- Empty state when search has no results -->
          <div v-if="filteredGroupOptions.length === 0" class="py-4 text-center text-sm text-gray-400 dark:text-gray-500">
            {{ t('keys.noGroupFound') }}
          </div>
        </div>
      </div>
    </Teleport>
  </AppLayout>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted, onUnmounted, type ComponentPublicInstance } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import { useOnboardingStore } from '@/stores/onboarding'
import { useClipboard } from '@/composables/useClipboard'
import { getPersistedPageSize } from '@/composables/usePersistedPageSize'

const { t } = useI18n()
import { keysAPI, authAPI, usageAPI, userGroupsAPI } from '@/api'
import AppLayout from '@/components/layout/AppLayout.vue'
import VsvePageHeader from '@/components/console/VsvePageHeader.vue'
import VsveMetricStrip, { type VsveMetricItem } from '@/components/console/VsveMetricStrip.vue'
import VsveUnderlineTabs, { type UnderlineTabItem } from '@/components/console/VsveUnderlineTabs.vue'
import TablePageLayout from '@/components/layout/TablePageLayout.vue'
import ApiKeyFormModal, { type ApiKeyFormSubmitPayload } from '@/components/keys/ApiKeyFormModal.vue'
import BulkEditKeysModal from '@/components/keys/BulkEditKeysModal.vue'
import DataTable from '@/components/common/DataTable.vue'
import Pagination from '@/components/common/Pagination.vue'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import Select from '@/components/common/Select.vue'
import SearchInput from '@/components/common/SearchInput.vue'
import Icon from '@/components/icons/Icon.vue'
import UseKeyModal from '@/components/keys/UseKeyModal.vue'
import CcSwitchImportModal from '@/components/keys/CcSwitchImportModal.vue'
import EndpointPopover from '@/components/keys/EndpointPopover.vue'
import GroupBadge from '@/components/common/GroupBadge.vue'
import GroupOptionItem from '@/components/common/GroupOptionItem.vue'
import type { ApiKey, Group, PublicSettings, UpdateApiKeyRequest } from '@/types'
import type { Column } from '@/components/common/types'
import type { BatchApiKeyUsageStats } from '@/api/usage'
import { formatDateTime } from '@/utils/format'
import { formatSiteCost, formatSiteMoney } from '@/composables/useSiteCurrency'
import { extractApiErrorMessage } from '@/utils/apiError'

const appStore = useAppStore()
const onboardingStore = useOnboardingStore()
const { copyToClipboard: clipboardCopy } = useClipboard()

const allColumns = computed<Column[]>(() => [
  { key: 'name', label: t('common.name'), sortable: true },
  { key: 'id', label: t('keys.id'), sortable: true },
  { key: 'key', label: t('keys.apiKey'), sortable: false },
  { key: 'status', label: t('common.status'), sortable: true },
  { key: 'usage', label: t('keys.quota'), sortable: false },
  { key: 'group', label: t('keys.group'), sortable: true },
  { key: 'current_concurrency', label: t('keys.currentConcurrency'), sortable: true },
  { key: 'rate_limit', label: t('keys.rateLimitColumn'), sortable: false },
  { key: 'expires_at', label: t('keys.expiresAt'), sortable: true },
  { key: 'last_used_at', label: t('keys.lastUsedAt'), sortable: true },
  { key: 'last_used_ip', label: t('keys.lastUsedIP'), sortable: false },
  { key: 'created_at', label: t('keys.created'), sortable: true },
  { key: 'actions', label: t('common.actions'), sortable: false }
])

const ALWAYS_VISIBLE_COLUMNS = new Set(['name', 'actions'])
const DEFAULT_HIDDEN_COLUMNS = [
  'id',
  'current_concurrency',
  'rate_limit',
  'expires_at',
  'last_used_ip',
  'created_at',
]
const HIDDEN_COLUMNS_KEY = 'api-key-hidden-columns'
const COLUMN_SETTINGS_VERSION_KEY = 'api-key-column-settings-version'
const COLUMN_SETTINGS_VERSION = 4
const VERSION_NEW_HIDDEN_COLUMNS: Record<number, string[]> = {
  2: ['last_used_ip'],
  3: ['id'],
  4: ['current_concurrency', 'expires_at', 'created_at'],
}
const VERSION_NEW_SHOWN_COLUMNS: Record<number, string[]> = {
  4: ['last_used_at'],
}

const toggleableColumns = computed(() =>
  allColumns.value.filter((col) => !ALWAYS_VISIBLE_COLUMNS.has(col.key))
)

const hiddenColumns = reactive<Set<string>>(new Set())

const saveColumnsToStorage = () => {
  try {
    localStorage.setItem(HIDDEN_COLUMNS_KEY, JSON.stringify([...hiddenColumns]))
    localStorage.setItem(COLUMN_SETTINGS_VERSION_KEY, String(COLUMN_SETTINGS_VERSION))
  } catch (error) {
    console.error('Failed to save API key table columns:', error)
  }
}

const loadSavedColumns = () => {
  hiddenColumns.clear()
  try {
    const saved = localStorage.getItem(HIDDEN_COLUMNS_KEY)
    if (saved) {
      const parsed = JSON.parse(saved) as string[]
      const validColumnKeys = new Set(allColumns.value.map((col) => col.key))
      parsed
        .filter((key) =>
          typeof key === 'string' &&
          validColumnKeys.has(key) &&
          !ALWAYS_VISIBLE_COLUMNS.has(key)
        )
        .forEach((key) => hiddenColumns.add(key))
      const storedVersion = Number(localStorage.getItem(COLUMN_SETTINGS_VERSION_KEY) ?? '1')
      if (storedVersion < COLUMN_SETTINGS_VERSION) {
        for (let v = storedVersion + 1; v <= COLUMN_SETTINGS_VERSION; v++) {
          for (const key of VERSION_NEW_HIDDEN_COLUMNS[v] ?? []) {
            if (validColumnKeys.has(key) && !ALWAYS_VISIBLE_COLUMNS.has(key)) {
              hiddenColumns.add(key)
            }
          }
          for (const key of VERSION_NEW_SHOWN_COLUMNS[v] ?? []) {
            hiddenColumns.delete(key)
          }
        }
        saveColumnsToStorage()
      } else {
        localStorage.setItem(COLUMN_SETTINGS_VERSION_KEY, String(COLUMN_SETTINGS_VERSION))
      }
    } else {
      DEFAULT_HIDDEN_COLUMNS.forEach((key) => hiddenColumns.add(key))
      localStorage.setItem(COLUMN_SETTINGS_VERSION_KEY, String(COLUMN_SETTINGS_VERSION))
    }
  } catch (error) {
    console.error('Failed to load API key table columns:', error)
    DEFAULT_HIDDEN_COLUMNS.forEach((key) => hiddenColumns.add(key))
  }
}

const toggleColumn = (key: string) => {
  if (ALWAYS_VISIBLE_COLUMNS.has(key)) return
  if (hiddenColumns.has(key)) {
    hiddenColumns.delete(key)
  } else {
    hiddenColumns.add(key)
  }
  saveColumnsToStorage()
}

const isColumnVisible = (key: string) => !hiddenColumns.has(key)

const columns = computed<Column[]>(() =>
  allColumns.value.filter((col) => ALWAYS_VISIBLE_COLUMNS.has(col.key) || !hiddenColumns.has(col.key))
)

const apiKeys = ref<ApiKey[]>([])
const selectedIds = ref<number[]>([])
const showBulkEditModal = ref(false)
const selectedApiKeys = computed(() => apiKeys.value.filter((key) => selectedIds.value.includes(key.id)))

const handleSelectionChange = (ids: Array<string | number>) => {
  const visibleIds = new Set(apiKeys.value.map((key) => key.id))
  selectedIds.value = [...new Set(ids.map(Number))].filter((id) => visibleIds.has(id))
}

const handleBulkUpdated = (succeededIds: number[]) => {
  const succeeded = new Set(succeededIds)
  selectedIds.value = selectedIds.value.filter((id) => !succeeded.has(id))
  loadApiKeys()
}

const groups = ref<Group[]>([])
const loading = ref(false)
const submitting = ref(false)
const now = ref(new Date())
let resetTimer: ReturnType<typeof setInterval> | null = null
const usageStats = ref<Record<string, BatchApiKeyUsageStats>>({})
const usageLoading = ref(false)
const userGroupRates = ref<Record<number, number>>({})

const pagination = ref({
  page: 1,
  page_size: getPersistedPageSize(),
  total: 0,
  pages: 0
})
const sortState = ref({
  sort_by: 'created_at',
  sort_order: 'desc' as 'asc' | 'desc'
})

// Filter state
const filterSearch = ref('')
const filterStatus = ref('')
const filterGroupId = ref<string | number>('')

const showCreateModal = ref(false)
const showEditModal = ref(false)
const showDeleteDialog = ref(false)
const showResetQuotaDialog = ref(false)
const showResetRateLimitDialog = ref(false)
const showUseKeyModal = ref(false)
const showColumnDropdown = ref(false)
const pendingCcsRow = ref<ApiKey | null>(null)
const selectedKey = ref<ApiKey | null>(null)
const copiedKeyId = ref<number | null>(null)
const revealedKeyIds = reactive<Set<number>>(new Set())
const groupSelectorKeyId = ref<number | null>(null)
const actionMenuKeyId = ref<number | null>(null)
const publicSettings = ref<PublicSettings | null>(null)
const dropdownRef = ref<HTMLElement | null>(null)
const actionMenuRef = ref<HTMLElement | null>(null)
const columnDropdownRef = ref<HTMLElement | null>(null)
const dropdownPosition = ref<{ top?: number; bottom?: number; left: number; maxHeight: number } | null>(null)
const actionMenuPosition = ref<{ top?: number; bottom?: number; left: number } | null>(null)
const groupButtonRefs = ref<Map<number, HTMLElement>>(new Map())
const actionMenuButtonRefs = ref<Map<number, HTMLElement>>(new Map())
let abortController: AbortController | null = null

// Get the currently selected key for group change
const selectedKeyForGroup = computed(() => {
  if (groupSelectorKeyId.value === null) return null
  return apiKeys.value.find((k) => k.id === groupSelectorKeyId.value) || null
})

const selectedKeyForActions = computed(() => {
  if (actionMenuKeyId.value === null) return null
  return apiKeys.value.find((k) => k.id === actionMenuKeyId.value) || null
})

const setGroupButtonRef = (keyId: number, el: Element | ComponentPublicInstance | null) => {
  if (el instanceof HTMLElement) {
    groupButtonRefs.value.set(keyId, el)
  } else {
    groupButtonRefs.value.delete(keyId)
  }
}

const setActionMenuButtonRef = (keyId: number, el: Element | ComponentPublicInstance | null) => {
  if (el instanceof HTMLElement) {
    actionMenuButtonRefs.value.set(keyId, el)
  } else {
    actionMenuButtonRefs.value.delete(keyId)
  }
}

const toggleActionMenu = (key: ApiKey) => {
  if (actionMenuKeyId.value === key.id) {
    actionMenuKeyId.value = null
    actionMenuPosition.value = null
    return
  }
  const btn = actionMenuButtonRefs.value.get(key.id)
  if (btn) {
    const rect = btn.getBoundingClientRect()
    const menuWidth = 176
    const menuHeight = 220
    const left = Math.max(8, Math.min(rect.right - menuWidth, window.innerWidth - menuWidth - 8))
    const spaceBelow = window.innerHeight - rect.bottom
    if (spaceBelow < menuHeight && rect.top > spaceBelow) {
      actionMenuPosition.value = { bottom: window.innerHeight - rect.top + 4, left }
    } else {
      actionMenuPosition.value = { top: rect.bottom + 4, left }
    }
  } else {
    actionMenuPosition.value = { top: 0, left: 0 }
  }
  actionMenuKeyId.value = key.id
}

const closeActionMenu = () => {
  actionMenuKeyId.value = null
  actionMenuPosition.value = null
}

const runRowAction = (fn: (key: ApiKey) => void) => {
  const target = selectedKeyForActions.value
  closeActionMenu()
  if (target) fn(target)
}

const shouldSubmitEditStatus = (key: ApiKey, status: 'active' | 'inactive') => {
  if (key.status === 'quota_exhausted' || key.status === 'expired') {
    return status === 'active'
  }
  return true
}

// Filter & sort dropdown options
const groupFilterOptions = computed(() => [
  { value: '', label: t('keys.allGroups') },
  { value: 0, label: t('keys.noGroup') },
  ...groups.value.map((g) => ({ value: g.id, label: g.name }))
])

const sortPresetOptions = computed(() => [
  { value: 'created_at:desc', label: t('keys.sortCreatedDesc') },
  { value: 'last_used_at:desc', label: t('keys.sortLastUsedDesc') },
  { value: 'name:asc', label: t('keys.sortNameAsc') },
])

const selectedSortPreset = computed(() => {
  const current = `${sortState.value.sort_by}:${sortState.value.sort_order}`
  return sortPresetOptions.value.some((o) => o.value === current) ? current : 'created_at:desc'
})

const onSortPresetChange = (value: string | number | boolean | null) => {
  const raw = String(value || 'created_at:desc')
  const [sortBy, sortOrder] = raw.split(':') as [string, 'asc' | 'desc']
  handleSort(sortBy || 'created_at', sortOrder === 'asc' ? 'asc' : 'desc')
}

const toggleRevealKey = (keyId: number) => {
  if (revealedKeyIds.has(keyId)) {
    revealedKeyIds.delete(keyId)
  } else {
    revealedKeyIds.add(keyId)
  }
}

const formatRelativeTime = (iso: string | null | undefined): string => {
  if (!iso) return ''
  const ts = new Date(iso).getTime()
  if (Number.isNaN(ts)) return iso
  const diffSec = Math.max(0, Math.floor((now.value.getTime() - ts) / 1000))
  if (diffSec < 60) return t('keys.relativeJustNow')
  const diffMin = Math.floor(diffSec / 60)
  if (diffMin < 60) return t('keys.relativeMinutesAgo', { n: diffMin })
  const diffHr = Math.floor(diffMin / 60)
  if (diffHr < 24) return t('keys.relativeHoursAgo', { n: diffHr })
  const diffDay = Math.floor(diffHr / 24)
  return t('keys.relativeDaysAgo', { n: diffDay })
}

const buildNameSubline = (row: ApiKey): string => {
  if (row.notes && row.notes.trim()) {
    return row.notes.trim()
  }
  if (row.created_at) {
    return t('keys.createdRelative', { time: formatRelativeTime(row.created_at) })
  }
  return ''
}

const buildNameSublineTooltip = (row: ApiKey): string => {
  const parts: string[] = []
  if (row.notes && row.notes.trim()) parts.push(row.notes.trim())
  if (row.created_at) parts.push(`${t('keys.created')}: ${formatDateTime(row.created_at)}`)
  return parts.join(' · ')
}

const buildUsageTooltip = (row: ApiKey): string => {
  const stats = usageStats.value[row.id]
  if (!stats) return ''
  return `${t('keys.today')}: ${formatSiteCost(stats.today_actual_cost, 4)} · ${t('keys.total')}: ${formatSiteCost(stats.total_actual_cost, 4)}`
}

const onFilterChange = () => {
  selectedIds.value = []
  pagination.value.page = 1
  loadApiKeys()
}

const onGroupFilterChange = (value: string | number | boolean | null) => {
  filterGroupId.value = value as string | number
  onFilterChange()
}

const onStatusFilterChange = (value: string | number | boolean | null) => {
  filterStatus.value = value as string
  onFilterChange()
}

const keySummaryMetrics = computed<VsveMetricItem[]>(() => {
  const list = apiKeys.value
  const activeCount = list.filter((k) => k.status === 'active').length
  const inactiveCount = list.filter((k) => k.status === 'inactive').length
  const abnormalCount = list.filter((k) => k.status === 'expired' || k.status === 'quota_exhausted').length
  const nearLimitCount = list.filter((k) => {
    const quota = Number(k.quota || 0)
    const used = Number(k.quota_used || 0)
    return quota > 0 && used / quota >= 0.8
  }).length
  const totalUsed = list.reduce((sum, k) => sum + Number(k.quota_used || 0), 0)
  return [
    {
      key: 'total',
      label: t('keys.totalKeys', 'API Key 总数'),
      value: pagination.value.total || list.length,
      subtext: `${activeCount} ${t('common.active')} · ${inactiveCount} ${t('common.inactive')}`,
      dot: activeCount > 0 ? 'success' : 'neutral',
    },
    {
      key: 'used',
      label: t('keys.usedQuotaTotal', '已用额度合计'),
      value: formatSiteMoney(totalUsed, 2),
      subtext: t('keys.currentPageTotal', '当前页累计'),
    },
    {
      key: 'nearLimit',
      label: t('keys.nearLimit', '接近上限'),
      value: nearLimitCount,
      subtext: t('keys.nearLimitHint', '预算已用 ≥ 80%'),
      dot: nearLimitCount > 0 ? 'warning' : 'neutral',
    },
    {
      key: 'abnormal',
      label: t('keys.abnormalStatus', '异常状态'),
      value: abnormalCount,
      subtext: t('keys.abnormalHint', '已过期或额度耗尽'),
      dot: abnormalCount > 0 ? 'danger' : 'neutral',
    },
  ]
})

const keyStatusTabs = computed<UnderlineTabItem<string>[]>(() => {
  const list = apiKeys.value
  return [
    { value: '', label: t('common.all'), count: pagination.value.total || list.length },
    { value: 'active', label: t('common.active'), count: list.filter((k) => k.status === 'active').length },
    { value: 'inactive', label: t('common.inactive'), count: list.filter((k) => k.status === 'inactive').length },
    { value: 'expired', label: t('keys.statusExpired', '已过期'), count: list.filter((k) => k.status === 'expired').length },
    { value: 'quota_exhausted', label: t('keys.statusQuotaExhausted', '已耗尽'), count: list.filter((k) => k.status === 'quota_exhausted').length },
  ]
})

// Convert groups to Select options format with rate multiplier and subscription type
const groupOptions = computed(() =>
  groups.value.map((group) => ({
    value: group.id,
    label: group.name,
    description: group.description,
    rate: group.rate_multiplier,
    userRate: userGroupRates.value[group.id] ?? null,
    peakRateEnabled: group.peak_rate_enabled,
    peakStart: group.peak_start,
    peakEnd: group.peak_end,
    peakRateMultiplier: group.peak_rate_multiplier,
    subscriptionType: group.subscription_type,
    platform: group.platform
  }))
)

// Group dropdown search
const groupSearchQuery = ref('')
const filteredGroupOptions = computed(() => {
  const query = groupSearchQuery.value.trim().toLowerCase()
  if (!query) return groupOptions.value
  return groupOptions.value.filter((opt) => {
    return opt.label.toLowerCase().includes(query) ||
      (opt.description && opt.description.toLowerCase().includes(query))
  })
})

const copyToClipboard = async (text: string, keyId: number) => {
  const success = await clipboardCopy(text, t('keys.copied'))
  if (success) {
    copiedKeyId.value = keyId
    setTimeout(() => {
      copiedKeyId.value = null
    }, 800)
  }
}

const isAbortError = (error: unknown) => {
  if (!error || typeof error !== 'object') return false
  const { name, code } = error as { name?: string; code?: string }
  return name === 'AbortError' || code === 'ERR_CANCELED'
}

const loadApiKeys = async () => {
  abortController?.abort()
  const controller = new AbortController()
  abortController = controller
  const { signal } = controller
  loading.value = true
  usageStats.value = {}
  usageLoading.value = false
  try {
    // Build filters
    const filters: {
      search?: string
      status?: string
      group_id?: number | string
      sort_by?: string
      sort_order?: 'asc' | 'desc'
    } = {}
    if (filterSearch.value) filters.search = filterSearch.value
    if (filterStatus.value) filters.status = filterStatus.value
    if (filterGroupId.value !== '') filters.group_id = filterGroupId.value
    filters.sort_by = sortState.value.sort_by
    filters.sort_order = sortState.value.sort_order

    const response = await keysAPI.list(pagination.value.page, pagination.value.page_size, filters, {
      signal
    })
    if (signal.aborted) return
    revealedKeyIds.clear()
    apiKeys.value = response.items
    handleSelectionChange(selectedIds.value)
    pagination.value.total = response.total
    pagination.value.pages = response.pages

    // 用量统计要聚合 30 天的 usage_logs，可能比列表慢很多：不阻塞表格渲染，单独加载
    usageLoading.value = response.items.length > 0
    if (response.items.length > 0) {
      void loadUsageStats(response.items.map((k) => k.id), signal)
    }
  } catch (error) {
    if (isAbortError(error)) {
      return
    }
    appStore.showError(t('keys.failedToLoad'))
  } finally {
    if (abortController === controller) {
      loading.value = false
    }
  }
}

const loadUsageStats = async (keyIds: number[], signal: AbortSignal) => {
  try {
    const usageResponse = await usageAPI.getDashboardApiKeysUsage(keyIds, { signal })
    if (signal.aborted) return
    usageStats.value = usageResponse?.stats ?? {}
  } catch (e) {
    if (!isAbortError(e)) {
      console.error('Failed to load usage stats:', e)
    }
  } finally {
    if (!signal.aborted) {
      usageLoading.value = false
    }
  }
}

const loadGroups = async () => {
  try {
    groups.value = await userGroupsAPI.getAvailable()
  } catch (error) {
    console.error('Failed to load groups:', error)
  }
}

const loadUserGroupRates = async () => {
  try {
    userGroupRates.value = await userGroupsAPI.getUserGroupRates()
  } catch (error) {
    console.error('Failed to load user group rates:', error)
  }
}

const loadPublicSettings = async () => {
  try {
    publicSettings.value = await authAPI.getPublicSettings()
  } catch (error) {
    console.error('Failed to load public settings:', error)
  }
}

const openUseKeyModal = (key: ApiKey) => {
  selectedKey.value = key
  showUseKeyModal.value = true
}

const openKeyInPlayground = async (key: ApiKey) => {
  const { default: router } = await import('@/router')
  await router.push({ path: '/playground', query: { keyId: String(key.id) } })
}

const closeUseKeyModal = () => {
  showUseKeyModal.value = false
  selectedKey.value = null
}

const handlePageChange = (page: number) => {
  selectedIds.value = []
  pagination.value.page = page
  loadApiKeys()
}

const handlePageSizeChange = (pageSize: number) => {
  selectedIds.value = []
  pagination.value.page_size = pageSize
  pagination.value.page = 1
  loadApiKeys()
}

const handleSort = (key: string, order: 'asc' | 'desc') => {
  selectedIds.value = []
  sortState.value.sort_by = key
  sortState.value.sort_order = order
  pagination.value.page = 1
  loadApiKeys()
}

const editKey = (key: ApiKey) => {
  selectedKey.value = key
  showEditModal.value = true
}

const toggleKeyStatus = async (key: ApiKey) => {
  const newStatus = key.status === 'active' ? 'inactive' : 'active'
  try {
    await keysAPI.toggleStatus(key.id, newStatus)
    appStore.showSuccess(
      newStatus === 'active' ? t('keys.keyEnabledSuccess') : t('keys.keyDisabledSuccess')
    )
    loadApiKeys()
  } catch (error) {
    appStore.showError(t('keys.failedToUpdateStatus'))
  }
}

const openGroupSelector = (key: ApiKey) => {
  if (groupSelectorKeyId.value === key.id) {
    groupSelectorKeyId.value = null
    dropdownPosition.value = null
  } else {
    const buttonEl = groupButtonRefs.value.get(key.id)
    if (buttonEl) {
      const rect = buttonEl.getBoundingClientRect()
      const dropdownEstHeight = 400 // estimated max dropdown height
      const dropdownEstWidth = Math.min(380, window.innerWidth - 16)
      const spaceBelow = window.innerHeight - rect.bottom
      const spaceAbove = rect.top
      // 夹取 left，避免窄屏下浮层超出视口右缘
      const left = Math.max(8, Math.min(rect.left, window.innerWidth - dropdownEstWidth - 8))

      if (spaceBelow < dropdownEstHeight && spaceAbove > spaceBelow) {
        // Not enough space below, pop upward
        dropdownPosition.value = {
          bottom: window.innerHeight - rect.top + 4,
          maxHeight: Math.max(0, spaceAbove - 12),
          left
        }
      } else {
        // Default: pop downward
        dropdownPosition.value = {
          top: rect.bottom + 4,
          maxHeight: Math.max(0, spaceBelow - 12),
          left
        }
      }
    }
    groupSelectorKeyId.value = key.id
    groupSearchQuery.value = ''
  }
}

const changeGroup = async (key: ApiKey, newGroupId: number | null) => {
  groupSelectorKeyId.value = null
  dropdownPosition.value = null
  if (key.group_id === newGroupId) return

  try {
    await keysAPI.update(key.id, { group_id: newGroupId })
    appStore.showSuccess(t('keys.groupChangedSuccess'))
    loadApiKeys()
  } catch (error) {
    appStore.showError(t('keys.failedToChangeGroup'))
  }
}

const closeGroupSelector = (event: MouseEvent) => {
  const target = event.target as HTMLElement
  // Check if click is inside the dropdown or the trigger button
  if (!target.closest('.group\\/dropdown') && !dropdownRef.value?.contains(target)) {
    groupSelectorKeyId.value = null
    dropdownPosition.value = null
  }
  if (!target.closest('.action-menu-trigger') && !actionMenuRef.value?.contains(target)) {
    closeActionMenu()
  }
  if (columnDropdownRef.value && !columnDropdownRef.value.contains(target)) {
    showColumnDropdown.value = false
  }
}

const confirmDelete = (key: ApiKey) => {
  selectedKey.value = key
  showDeleteDialog.value = true
}

const handleFormSubmit = async (payload: ApiKeyFormSubmitPayload) => {
  submitting.value = true
  try {
    if (payload.isEdit && selectedKey.value) {
      const updates: UpdateApiKeyRequest = {
        name: payload.name,
        notes: payload.notes,
        ip_whitelist: payload.ipWhitelist,
        ip_blacklist: payload.ipBlacklist,
        quota: payload.quotaUsd,
        expires_at: payload.expiresAt,
        rate_limit_5h: payload.rateLimit5hUsd,
        rate_limit_1d: payload.rateLimit1dUsd,
        rate_limit_7d: payload.rateLimit7dUsd,
      }
      // Only submit group_id when actually changed so revoked/ungrouped keys can still be renamed or disabled.
      if (payload.groupId !== selectedKey.value.group_id) {
        updates.group_id = payload.groupId
      }
      if (shouldSubmitEditStatus(selectedKey.value, payload.status)) {
        updates.status = payload.status
      }
      await keysAPI.update(selectedKey.value.id, updates)
      appStore.showSuccess(t('keys.keyUpdatedSuccess'))
    } else {
      await keysAPI.createWithPayload({
        name: payload.name,
        notes: payload.notes,
        group_id: payload.groupId,
        custom_key: payload.customKey,
        ip_whitelist: payload.ipWhitelist,
        ip_blacklist: payload.ipBlacklist,
        quota: payload.quotaUsd,
        expires_in_days: payload.expiresInDays,
        expires_at: payload.expiresAt,
        rate_limit_5h: payload.rateLimit5hUsd,
        rate_limit_1d: payload.rateLimit1dUsd,
        rate_limit_7d: payload.rateLimit7dUsd,
      })
      appStore.showSuccess(t('keys.keyCreatedSuccess'))
      // Only advance tour if active, on submit step, and creation succeeded
      if (onboardingStore.isCurrentStep('[data-tour="key-form-submit"]')) {
        onboardingStore.nextStep(500)
      }
    }
    closeModals()
    loadApiKeys()
  } catch (error: unknown) {
    appStore.showError(extractApiErrorMessage(error, t('keys.failedToSave')))
  } finally {
    submitting.value = false
  }
}

/**
 * 处理删除 API Key 的操作
 * 优化：错误处理改进，优先显示后端返回的具体错误消息（如权限不足等），
 * 若后端未返回消息则显示默认的国际化文本
 */
const handleDelete = async () => {
  if (!selectedKey.value) return

  try {
    await keysAPI.delete(selectedKey.value.id)
    appStore.showSuccess(t('keys.keyDeletedSuccess'))
    showDeleteDialog.value = false
    loadApiKeys()
  } catch (error: unknown) {
    // 优先使用后端返回的错误消息，提供更具体的错误信息给用户
    appStore.showError(extractApiErrorMessage(error, t('keys.failedToDelete')))
  }
}

const closeModals = () => {
  showCreateModal.value = false
  showEditModal.value = false
  selectedKey.value = null
}

// Show reset quota confirmation dialog
const confirmResetQuota = () => {
  showResetQuotaDialog.value = true
}

// Reset quota used for an API key
const resetQuotaUsed = async () => {
  const key = selectedKey.value
  if (!key) return
  showResetQuotaDialog.value = false
  try {
    const updatedKey = await keysAPI.update(key.id, { reset_quota: true })
    appStore.showSuccess(t('keys.quotaResetSuccess'))
    key.quota_used = updatedKey.quota_used
    if (key.status !== updatedKey.status) {
      key.status = updatedKey.status
    }
  } catch (error: unknown) {
    appStore.showError(extractApiErrorMessage(error, t('keys.failedToResetQuota')))
  }
}

// Show reset rate limit confirmation dialog (from edit modal)
const confirmResetRateLimit = () => {
  showResetRateLimitDialog.value = true
}

// Show reset rate limit confirmation dialog (from table row)
const confirmResetRateLimitFromTable = (row: ApiKey) => {
  selectedKey.value = row
  showResetRateLimitDialog.value = true
}

// Reset rate limit usage for an API key
const resetRateLimitUsage = async () => {
  const keyId = selectedKey.value?.id
  if (!keyId) return
  showResetRateLimitDialog.value = false
  try {
    await keysAPI.update(keyId, { reset_rate_limit_usage: true })
    appStore.showSuccess(t('keys.rateLimitResetSuccess'))
    // Refresh key data
    await loadApiKeys()
    // Update the editing key with fresh data only if still targeting the same key
    if (selectedKey.value?.id === keyId) {
      const refreshedKey = apiKeys.value.find(k => k.id === keyId)
      if (refreshedKey) {
        selectedKey.value = refreshedKey
      }
    }
  } catch (error: unknown) {
    appStore.showError(extractApiErrorMessage(error, t('keys.failedToResetRateLimit')))
  }
}

const importToCcswitch = (row: ApiKey) => {
  pendingCcsRow.value = row
}

const closeCcsClientSelect = () => {
  pendingCcsRow.value = null
}

function formatResetTime(resetAt: string | null): string {
  if (!resetAt) return ''
  const diff = new Date(resetAt).getTime() - now.value.getTime()
  if (diff <= 0) return t('keys.resetNow')
  const days = Math.floor(diff / 86400000)
  const hours = Math.floor((diff % 86400000) / 3600000)
  const mins = Math.floor((diff % 3600000) / 60000)
  if (days > 0) return `${days}d ${hours}h`
  if (hours > 0) return `${hours}h ${mins}m`
  return `${mins}m`
}

const handleGlobalKeydown = (event: KeyboardEvent) => {
  if (event.key === 'Escape') {
    closeActionMenu()
    groupSelectorKeyId.value = null
    dropdownPosition.value = null
    showColumnDropdown.value = false
  }
}

const handleViewportChange = (event: Event) => {
  // Capture sees scroll events from the teleported menu too.
  if (event.type === 'scroll' && event.target instanceof Node &&
      (dropdownRef.value?.contains(event.target) || actionMenuRef.value?.contains(event.target))) return
  if (actionMenuKeyId.value !== null) {
    closeActionMenu()
  }
  if (groupSelectorKeyId.value !== null) {
    groupSelectorKeyId.value = null
    dropdownPosition.value = null
  }
}

onMounted(() => {
  loadSavedColumns()
  loadApiKeys()
  loadGroups()
  loadUserGroupRates()
  loadPublicSettings()
  document.addEventListener('click', closeGroupSelector)
  window.addEventListener('keydown', handleGlobalKeydown)
  window.addEventListener('resize', handleViewportChange)
  window.addEventListener('scroll', handleViewportChange, true)
  resetTimer = setInterval(() => { now.value = new Date() }, 60000)
})

onUnmounted(() => {
  document.removeEventListener('click', closeGroupSelector)
  window.removeEventListener('keydown', handleGlobalKeydown)
  window.removeEventListener('resize', handleViewportChange)
  window.removeEventListener('scroll', handleViewportChange, true)
  if (resetTimer) clearInterval(resetTimer)
})
</script>
