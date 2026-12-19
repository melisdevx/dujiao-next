<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useDebounceFn } from '@vueuse/core'
import { adminAPI, type AdminAuthzAuditLog } from '@/api/admin'
import IdCell from '@/components/IdCell.vue'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import TableSkeleton from '@/components/TableSkeleton.vue'
import { useListRefresh, type ListFetchOptions } from '@/composables/useListRefresh'
import { notifyError } from '@/utils/notify'
import { formatDate, toRFC3339 } from '@/utils/format'

const { t } = useI18n()
const { refreshing, refreshList } = useListRefresh()

const loading = ref(false)
const logs = ref<AdminAuthzAuditLog[]>([])
const pagination = ref({
  page: 1,
  page_size: 20,
  total: 0,
  total_page: 1,
})

const filters = reactive({
  operator_admin_id: '',
  target_admin_id: '',
  action: '__all__',
  role: '',
  object: '',
  method: '__all__',
  created_from: '',
  created_to: '',
})

const actionLabels = new Map([
  ['role_create', t('admin.extra.auditRoleCreate')],
  ['role_delete', t('admin.extra.auditRoleDelete')],
  ['policy_grant', t('admin.extra.auditPolicyGrant')],
  ['policy_revoke', t('admin.extra.auditPolicyRevoke')],
  ['admin_roles_update', t('admin.extra.auditAdminRolesUpdate')],
  ['admin_create', t('admin.extra.auditAdminCreate')],
  ['admin_update', t('admin.extra.auditAdminUpdate')],
  ['admin_delete', t('admin.extra.auditAdminDelete')],
  ['admin_api_token_create', t('adminApiTokens.auditActions.admin_api_token_create')],
  ['admin_api_token_revoke', t('adminApiTokens.auditActions.admin_api_token_revoke')],
  ['admin_api_token_rotate', t('adminApiTokens.auditActions.admin_api_token_rotate')],
  ['admin_api_token_request', t('adminApiTokens.auditActions.admin_api_token_request')],
  ['reseller_profile_approve', t('admin.extra.auditResellerProfileApprove')],
  ['reseller_profile_update', t('admin.extra.auditResellerProfileUpdate')],
  ['reseller_profile_system_domain_update', t('admin.extra.auditResellerProfileSystemDomainUpdate')],
  ['reseller_profile_reject', t('admin.extra.auditResellerProfileReject')],
  ['reseller_profile_disable', t('admin.extra.auditResellerProfileDisable')],
  ['reseller_profile_restore', t('admin.extra.auditResellerProfileRestore')],
  ['reseller_domain_approve', t('admin.extra.auditResellerDomainApprove')],
  ['reseller_domain_disable', t('admin.extra.auditResellerDomainDisable')],
  ['reseller_domain_set_primary', t('admin.extra.auditResellerDomainSetPrimary')],
  ['reseller_site_config_update', t('admin.extra.auditResellerSiteConfigUpdate')],
  ['reseller_site_config_reset', t('admin.extra.auditResellerSiteConfigReset')],
  ['reseller_product_setting_save', t('admin.extra.auditResellerProductSettingSave')],
  ['reseller_product_setting_reset', t('admin.extra.auditResellerProductSettingReset')],
])
const actionLabel = (action: string) => actionLabels.get(action) || action

const roleLabels = new Map([
  ['readonly_auditor', t('admin.extra.roleAuditor')],
  ['operations', t('admin.extra.roleOperations')],
  ['support', t('admin.extra.roleSupport')],
  ['integration', t('admin.extra.roleIntegration')],
  ['finance', t('admin.extra.roleFinance')],
  ['system_admin', t('admin.extra.roleSystemAdmin')],
])

const roleLabel = (role: string) => roleLabels.get(role.replace(/^role:/, '')) || role

const methodOptions = ['GET', 'POST', 'PUT', 'PATCH', 'DELETE', '*']

const fetchLogs = async (page = 1, options: ListFetchOptions = {}) => {
  if (!options.preserveRows) loading.value = true
  try {
    const response = await adminAPI.listAuthzAuditLogs({
      page,
      page_size: pagination.value.page_size,
      operator_admin_id: filters.operator_admin_id || undefined,
      target_admin_id: filters.target_admin_id || undefined,
      action: filters.action !== '__all__' ? filters.action || undefined : undefined,
      role: filters.role || undefined,
      object: filters.object || undefined,
      method: filters.method !== '__all__' ? filters.method || undefined : undefined,
      created_from: toRFC3339(filters.created_from),
      created_to: toRFC3339(filters.created_to),
    })
    logs.value = Array.isArray(response.data.data) ? response.data.data : []
    pagination.value = response.data.pagination || pagination.value
  } catch (err: any) {
    if (!options.preserveRows) logs.value = []
    notifyError(err?.message || t('admin.extra.auditLoadFailed'))
  } finally {
    if (!options.preserveRows) loading.value = false
  }
}

const handleSearch = () => {
  fetchLogs(1, { preserveRows: true })
}
const debouncedSearch = useDebounceFn(handleSearch, 300)

const handleReset = () => {
  filters.operator_admin_id = ''
  filters.target_admin_id = ''
  filters.action = '__all__'
  filters.role = ''
  filters.object = ''
  filters.method = '__all__'
  filters.created_from = ''
  filters.created_to = ''
  fetchLogs(1, { preserveRows: true })
}

const refresh = () => {
  refreshList(() => fetchLogs(pagination.value.page, { preserveRows: true }))
}

const changePage = (next: number) => {
  if (next < 1 || next > pagination.value.total_page) return
  fetchLogs(next)
}

onMounted(() => {
  fetchLogs()
})
</script>

<template>
  <div class="space-y-6">
    <div>
      <h1 class="text-2xl font-semibold">{{ t('admin.navItems.authzAudit') }}</h1>
      <p class="mt-1 text-sm text-muted-foreground">{{ t('admin.extra.auditSubtitle') }}</p>
    </div>

    <section class="rounded-xl border border-border bg-card p-4 space-y-3">
      <div class="grid gap-3 md:grid-cols-2 xl:grid-cols-4">
        <Input v-model="filters.operator_admin_id" type="number" min="1" :placeholder="t('admin.extra.auditOperatorId')" class="h-9" @update:modelValue="debouncedSearch" />
        <Input v-model="filters.target_admin_id" type="number" min="1" :placeholder="t('admin.extra.auditTargetId')" class="h-9" @update:modelValue="debouncedSearch" />
        <Select v-model="filters.action">
          <SelectTrigger class="h-auto min-h-9 whitespace-normal [&>span]:whitespace-normal">
            <SelectValue :placeholder="t('admin.extra.auditAllActions')" />
          </SelectTrigger>
          <SelectContent class="max-w-[min(24rem,calc(100vw-2rem))]">
            <SelectItem value="__all__">{{ t('admin.extra.auditAllActions') }}</SelectItem>
            <SelectItem v-for="[action, label] in actionLabels" :key="action" :value="action">{{ label }}</SelectItem>
          </SelectContent>
        </Select>
        <Input v-model="filters.role" type="text" :placeholder="t('admin.extra.auditRole')" class="h-9" @update:modelValue="debouncedSearch" />
      </div>

      <div class="grid gap-3 md:grid-cols-2 xl:grid-cols-4">
        <Input v-model="filters.object" type="text" :placeholder="t('admin.extra.resource')" class="h-9" @update:modelValue="debouncedSearch" />
        <Select v-model="filters.method">
          <SelectTrigger class="h-9">
            <SelectValue :placeholder="t('admin.extra.auditAllMethods')" />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="__all__">{{ t('admin.extra.auditAllMethods') }}</SelectItem>
            <SelectItem v-for="item in methodOptions" :key="item" :value="item">{{ item }}</SelectItem>
          </SelectContent>
        </Select>
        <Input v-model="filters.created_from" type="datetime-local" class="h-9" :placeholder="t('admin.userLoginLogs.filterCreatedFrom')" />
        <Input v-model="filters.created_to" type="datetime-local" class="h-9" :placeholder="t('admin.userLoginLogs.filterCreatedTo')" />
      </div>

      <div class="flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-end">
        <Button size="sm" variant="outline" class="w-full sm:w-auto" @click="handleReset">{{ t('admin.common.reset') }}</Button>
        <Button size="sm" variant="outline" class="w-full sm:w-auto" :disabled="refreshing" @click="refresh">{{ t('admin.common.refresh') }}</Button>
        <Button size="sm" class="w-full sm:w-auto" @click="handleSearch">{{ t('admin.common.search') }}</Button>
      </div>
    </section>

    <p class="text-sm text-muted-foreground lg:hidden">{{ t('adminApiTokens.scrollHint') }}</p>
    <section class="rounded-xl border border-border bg-card overflow-hidden overflow-x-auto">
      <Table class="min-w-[1270px]">
        <TableHeader class="border-b border-border bg-muted/40 text-xs uppercase text-muted-foreground">
          <TableRow>
            <TableHead class="px-4 py-3">{{ t('admin.extra.id') }}</TableHead>
            <TableHead>{{ t('adminApiTokens.auditDetail') }}</TableHead>
            <TableHead class="min-w-[100px] px-4 py-3">{{ t('admin.extra.auditOperator') }}</TableHead>
            <TableHead class="min-w-[100px] px-4 py-3">{{ t('admin.extra.auditTarget') }}</TableHead>
            <TableHead class="min-w-[180px] px-4 py-3">{{ t('admin.extra.auditAction') }}</TableHead>
            <TableHead class="min-w-[90px] px-4 py-3">{{ t('admin.extra.auditRole') }}</TableHead>
            <TableHead class="min-w-[100px] px-4 py-3">{{ t('admin.extra.resource') }}</TableHead>
            <TableHead class="min-w-[90px] px-4 py-3">{{ t('admin.extra.httpMethod') }}</TableHead>
            <TableHead class="min-w-[90px] px-4 py-3">{{ t('admin.extra.auditRequestId') }}</TableHead>
            <TableHead class="min-w-[100px] px-4 py-3">{{ t('admin.userLoginLogs.table.createdAt') }}</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody class="divide-y divide-border">
          <TableRow v-if="loading">
            <TableCell :colspan="10" class="p-0">
              <TableSkeleton :columns="10" :rows="5" />
            </TableCell>
          </TableRow>
          <TableRow v-else-if="logs.length === 0">
            <TableCell colspan="10" class="px-4 py-6 text-center text-muted-foreground">{{ t('admin.extra.auditEmpty') }}</TableCell>
          </TableRow>
          <TableRow v-for="item in logs" :key="item.id" class="hover:bg-muted/30">
            <TableCell class="px-4 py-3"><IdCell :value="item.id" /></TableCell>
            <TableCell class="min-w-40 max-w-56 break-words text-xs">
              <template v-if="item.detail?.token_id">
                <div>#{{ item.detail.token_id }}</div>
                <div v-if="item.detail.http_status" class="whitespace-nowrap text-muted-foreground">
                  {{ t('adminApiTokens.auditResult', { http: item.detail.http_status, code: item.detail.status_code }) }}
                </div>
                <div v-if="item.detail.client_ip" class="font-mono">{{ item.detail.client_ip }}</div>
                <div v-if="item.detail.denial_reason === 'ip_not_allowed'" class="font-medium text-foreground">{{ t('adminApiTokens.ipRejected') }}</div>
              </template>
              <span v-else>-</span>
            </TableCell>
            <TableCell class="min-w-[100px] px-4 py-3 text-xs">
              <div class="break-words">#{{ item.operator_admin_id }} {{ item.operator_username || '-' }}</div>
            </TableCell>
            <TableCell class="min-w-[100px] px-4 py-3 text-xs">
              <span v-if="item.target_admin_id" class="break-words">#{{ item.target_admin_id }} {{ item.target_username || '-' }}</span>
              <span v-else>-</span>
            </TableCell>
            <TableCell class="min-w-[180px] px-4 py-3 font-medium break-words" :title="item.action">{{ actionLabel(item.action) }}</TableCell>
            <TableCell class="min-w-[140px] px-4 py-3 text-xs break-words">
              {{ item.role ? roleLabel(item.role) : '-' }}
              <div v-if="item.role && roleLabel(item.role) !== item.role" class="font-mono text-muted-foreground">{{ item.role }}</div>
            </TableCell>
            <TableCell class="min-w-[100px] px-4 py-3 font-mono text-xs text-muted-foreground break-all">{{ item.object || '-' }}</TableCell>
            <TableCell class="min-w-[90px] px-4 py-3">{{ item.method || '-' }}</TableCell>
            <TableCell class="min-w-[90px] px-4 py-3 font-mono text-xs text-muted-foreground break-all">{{ item.request_id || '-' }}</TableCell>
            <TableCell class="min-w-[100px] px-4 py-3 text-xs text-muted-foreground">{{ formatDate(item.created_at) }}</TableCell>
          </TableRow>
        </TableBody>
      </Table>

      <div class="flex flex-wrap items-center justify-between gap-3 border-t border-border px-4 py-3 text-sm text-muted-foreground">
        <span>{{ pagination.page }} / {{ pagination.total_page }} · {{ pagination.total }}</span>
        <div class="flex items-center gap-2">
          <Button size="sm" variant="outline" :disabled="pagination.page <= 1" @click="changePage(pagination.page - 1)">{{ t('admin.common.prevPage') }}</Button>
          <Button size="sm" variant="outline" :disabled="pagination.page >= pagination.total_page" @click="changePage(pagination.page + 1)">{{ t('admin.common.nextPage') }}</Button>
        </div>
      </div>
    </section>
  </div>
</template>
