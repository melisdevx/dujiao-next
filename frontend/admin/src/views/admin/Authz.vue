<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  adminAPI,
  type AdminAuthzAdmin,
  type AdminAuthzPolicy,
  type AdminAuthzRole,
  type AdminPermissionCatalogItem,
} from '@/api/admin'
import { useAdminAuthStore } from '@/stores/auth'
import IdCell from '@/components/IdCell.vue'
import AdminAPITokens from '@/components/AdminAPITokens.vue'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Switch } from '@/components/ui/switch'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { notifyError, notifySuccess } from '@/utils/notify'
import { confirmAction } from '@/utils/confirm'

const { t } = useI18n()

const formatDateTime = (value?: string) => {
  if (!value) {
    return '-'
  }
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) {
    return value
  }
  return date.toLocaleString('ru-RU')
}

const loadingRoles = ref(false)
const loadingPolicies = ref(false)
const loadingCatalog = ref(false)
const loadingAdmins = ref(false)
const savingAdminRoles = ref(false)
const savingAdminForm = ref(false)

const roles = ref<string[]>([])
const selectedRole = ref('')
const newRole = ref('')
const policies = ref<AdminAuthzPolicy[]>([])

const catalogKeyword = ref('')
const permissionCatalog = ref<AdminPermissionCatalogItem[]>([])
const collapsedModules = ref<string[]>([])

const admins = ref<AdminAuthzAdmin[]>([])
const authStore = useAdminAuthStore()
const selectedAdminId = ref<number>(0)
const selectedAdminRoles = ref<string[]>([])
const adminKeyword = ref('')

const adminFormMode = ref<'create' | 'edit'>('create')
const adminForm = reactive({
  id: 0,
  username: '',
  password: '',
  isSuper: false,
})

const policyForm = reactive({
  object: '/admin/',
  action: 'GET',
})

const actionOptions = ['GET', 'POST', 'PUT', 'PATCH', 'DELETE', '*']
const immutableRoles = ref<Set<string>>(new Set())
const stripRolePrefix = (role: string) => role.replace(/^role:/, '')
const isRoleImmutable = (role: string) => immutableRoles.value.has(role)

const roleLabels = new Map([
  ['readonly_auditor', t('admin.extra.roleAuditor')],
  ['operations', t('admin.extra.roleOperations')],
  ['support', t('admin.extra.roleSupport')],
  ['integration', t('admin.extra.roleIntegration')],
  ['finance', t('admin.extra.roleFinance')],
  ['system_admin', t('admin.extra.roleSystemAdmin')],
])

const roleLabel = (role: string) => {
  const name = stripRolePrefix(role)
  return roleLabels.get(name) || name
}

const moduleLabels = new Map([
  ['2fa', t('admin.twofa.title')],
  ['ads', t('admin.extra.moduleAds')],
  ['affiliates', t('admin.navGroups.affiliateManagement')],
  ['api-credentials', t('admin.navItems.apiCredentials')],
  ['auth', t('admin.extra.moduleAuth')],
  ['authz', t('admin.navItems.authz')],
  ['banners', t('admin.nav.banners')],
  ['card-secrets', t('admin.navItems.cardSecrets')],
  ['categories', t('admin.navItems.productCategories')],
  ['channel-clients', t('admin.navItems.telegramBotChannelClients')],
  ['compliance', t('compliance.dialog.title')],
  ['coupons', t('admin.navItems.coupons')],
  ['dashboard', t('admin.navItems.dashboard')],
  ['fulfillments', t('admin.orders.detailFulfillmentTitle')],
  ['gift-cards', t('admin.navItems.giftCards')],
  ['invite-codes', t('admin.navItems.inviteCodes')],
  ['media', t('admin.navItems.media')],
  ['member-level-prices', t('admin.extra.moduleLevelPrices')],
  ['member-levels', t('admin.navItems.memberLevels')],
  ['member-user-prices', t('admin.navItems.userPrices')],
  ['order-refunds', t('admin.navItems.orderRefunds')],
  ['orders', t('admin.nav.orders')],
  ['password', t('admin.login.password')],
  ['payment-channels', t('admin.navItems.paymentChannels')],
  ['payments', t('admin.nav.payments')],
  ['post-categories', t('admin.navItems.postCategories')],
  ['posts', t('admin.nav.articleList')],
  ['procurement-orders', t('admin.navItems.procurementOrders')],
  ['product-mappings', t('admin.navItems.productMappings')],
  ['products', t('admin.nav.products')],
  ['promotions', t('admin.navItems.promotions')],
  ['reconciliation', t('admin.navItems.reconciliation')],
  ['resellers', t('admin.navGroups.resellerManagement')],
  ['settings', t('admin.nav.settings')],
  ['site-connections', t('admin.navItems.siteConnections')],
  ['system', t('admin.extra.moduleSystem')],
  ['telegram-bot', t('admin.navGroups.telegramBot')],
  ['upload', t('admin.media.uploadNew')],
  ['upstream-categories', t('admin.extra.moduleSupplierCategories')],
  ['upstream-category-counts', t('admin.extra.moduleSupplierCounts')],
  ['upstream-products', t('admin.extra.moduleSupplierProducts')],
  ['user-login-logs', t('admin.navItems.userLoginLogs')],
  ['users', t('admin.nav.users')],
  ['wallet', t('admin.navItems.walletManagement')],
  ['other', t('admin.extra.moduleOther')],
])
const moduleLabel = (name: string) => moduleLabels.get(name) || name

const normalizedRoleOptions = computed(() => roles.value.map((item) => item.trim()).filter((item) => !!item))
const selectedRoleImmutable = computed(() => isRoleImmutable(selectedRole.value))
const selectedAdmin = computed(() => admins.value.find((item) => item.id === selectedAdminId.value) || null)
const adminFormTitle = computed(() => (adminFormMode.value === 'create' ? t('admin.extra.authzAdminFormTitleCreate') : t('admin.extra.authzAdminFormTitleEdit')))
const adminSubmitLabel = computed(() => (adminFormMode.value === 'create' ? t('admin.common.create') : t('admin.common.save')))

const filteredAdmins = computed(() => {
  const keyword = adminKeyword.value.trim().toLowerCase()
  if (!keyword) {
    return admins.value
  }
  return admins.value.filter((item) => {
    const haystack = `${item.id} ${item.username}`.toLowerCase()
    return haystack.includes(keyword)
  })
})

const filteredCatalog = computed(() => {
  const keyword = catalogKeyword.value.trim().toLowerCase()
  if (!keyword) {
    return permissionCatalog.value
  }
  return permissionCatalog.value.filter((item) => {
    const haystack = `${moduleLabel(item.module)} ${item.module} ${item.method} ${item.object} ${item.permission}`.toLowerCase()
    return haystack.includes(keyword)
  })
})

const groupedCatalog = computed(() => {
  const groupMap = new Map<string, AdminPermissionCatalogItem[]>()
  filteredCatalog.value.forEach((item) => {
    const key = (item.module || 'other').trim() || 'other'
    const list = groupMap.get(key) || []
    list.push(item)
    groupMap.set(key, list)
  })
  return Array.from(groupMap.entries())
    .sort((a, b) => moduleLabel(a[0]).localeCompare(moduleLabel(b[0]), 'ru-RU'))
    .map(([module, items]) => ({ module, items }))
})

const isModuleCollapsed = (module: string) => collapsedModules.value.includes(module)

const toggleModule = (module: string) => {
  if (isModuleCollapsed(module)) {
    collapsedModules.value = collapsedModules.value.filter((item) => item !== module)
    return
  }
  collapsedModules.value = [...collapsedModules.value, module]
}

const expandAllModules = () => {
  collapsedModules.value = []
}

const collapseAllModules = () => {
  collapsedModules.value = groupedCatalog.value.map((item) => item.module)
}

const resetAdminForm = () => {
  adminFormMode.value = 'create'
  adminForm.id = 0
  adminForm.username = ''
  adminForm.password = ''
  adminForm.isSuper = false
}

const openAdminEditForm = (admin: AdminAuthzAdmin) => {
  adminFormMode.value = 'edit'
  adminForm.id = admin.id
  adminForm.username = admin.username
  adminForm.password = ''
  adminForm.isSuper = Boolean(admin.is_super)
}

const pickAdminForRoles = (admin: AdminAuthzAdmin) => {
  selectedAdminId.value = admin.id
}

const fetchRoles = async () => {
  loadingRoles.value = true
  try {
    const res = await adminAPI.listAuthzRoles()
    const items: AdminAuthzRole[] = Array.isArray(res.data.data) ? res.data.data : []
    roles.value = items.map((item) => item.role.trim()).filter((item) => !!item)
    immutableRoles.value = new Set(
      items
        .filter((item) => item.immutable)
        .map((item) => item.role.trim())
        .filter((item) => !!item),
    )
    if (selectedRole.value && !roles.value.includes(selectedRole.value)) {
      selectedRole.value = ''
      policies.value = []
    }
    if (!selectedRole.value && roles.value.length) {
      selectedRole.value = roles.value[0] ?? ''
    }
  } catch (err: any) {
    notifyError(err?.message || t('admin.extra.authzFetchRolesFailed'))
  } finally {
    loadingRoles.value = false
  }
}

const fetchRolePolicies = async () => {
  if (!selectedRole.value) {
    policies.value = []
    return
  }
  loadingPolicies.value = true
  try {
    const res = await adminAPI.getAuthzRolePolicies(selectedRole.value)
    policies.value = Array.isArray(res.data.data) ? res.data.data : []
  } catch (err: any) {
    policies.value = []
    notifyError(err?.message || t('admin.extra.authzFetchPoliciesFailed'))
  } finally {
    loadingPolicies.value = false
  }
}

const fetchPermissionCatalog = async () => {
  loadingCatalog.value = true
  try {
    const res = await adminAPI.listAuthzPermissionCatalog()
    permissionCatalog.value = Array.isArray(res.data.data) ? res.data.data : []
  } catch (err: any) {
    permissionCatalog.value = []
    notifyError(err?.message || t('admin.extra.authzFetchCatalogFailed'))
  } finally {
    loadingCatalog.value = false
  }
}

const fetchAdmins = async () => {
  loadingAdmins.value = true
  try {
    const res = await adminAPI.listAuthzAdmins()
    admins.value = Array.isArray(res.data.data) ? res.data.data : []

    if (selectedAdminId.value && !admins.value.some((item) => item.id === selectedAdminId.value)) {
      selectedAdminId.value = 0
    }
    if (!selectedAdminId.value && admins.value.length) {
      selectedAdminId.value = admins.value[0]?.id ?? 0
    }

    if (adminFormMode.value === 'edit' && adminForm.id && !admins.value.some((item) => item.id === adminForm.id)) {
      resetAdminForm()
    }
  } catch (err: any) {
    notifyError(err?.message || t('admin.extra.authzFetchAdminsFailed'))
  } finally {
    loadingAdmins.value = false
  }
}

const fetchSelectedAdminRoles = async () => {
  if (!selectedAdminId.value) {
    selectedAdminRoles.value = []
    return
  }
  try {
    const res = await adminAPI.getAuthzAdminRoles(selectedAdminId.value)
    selectedAdminRoles.value = Array.isArray(res.data.data) ? res.data.data : []
  } catch (err: any) {
    selectedAdminRoles.value = []
    notifyError(err?.message || t('admin.extra.authzFetchAdminRolesFailed'))
  }
}

const isRoleChecked = (role: string) => selectedAdminRoles.value.includes(role)

const toggleAdminRole = (role: string, v: boolean | 'indeterminate') => {
  const next = new Set(selectedAdminRoles.value)
  if (v === true) {
    next.add(role)
  } else {
    next.delete(role)
  }
  selectedAdminRoles.value = Array.from(next)
}

const hasCoveredPolicy = (item: AdminPermissionCatalogItem) => {
  return policies.value.some((policy) => {
    if (policy.object !== item.object) {
      return false
    }
    if (item.method === '*') {
      return policy.action === '*'
    }
    return policy.action === item.method || policy.action === '*'
  })
}

const handleCreateRole = async () => {
  const role = newRole.value.trim()
  if (!role) {
    notifyError(t('admin.extra.authzRoleRequired'))
    return
  }
  try {
    await adminAPI.createAuthzRole({ role })
    newRole.value = ''
    await fetchRoles()
    selectedRole.value = `role:${role}`
    await fetchRolePolicies()
    notifySuccess(t('admin.extra.authzRoleCreated'))
  } catch (err: any) {
    notifyError(err?.message || t('admin.extra.authzCreateRoleFailed'))
  }
}

const handleDeleteRole = async (role: string) => {
  if (isRoleImmutable(role)) {
    notifyError(t('admin.extra.authzImmutableRoleHint'))
    return
  }
  const confirmed = await confirmAction({
    description: t('admin.extra.authzConfirmDeleteRole', { role: stripRolePrefix(role) }),
    confirmText: t('admin.common.delete'),
    variant: 'destructive',
  })
  if (!confirmed) {
    return
  }
  try {
    await adminAPI.deleteAuthzRole(role)
    if (selectedRole.value === role) {
      selectedRole.value = ''
    }
    await fetchRoles()
    await fetchRolePolicies()
    await fetchSelectedAdminRoles()
    notifySuccess(t('admin.extra.authzRoleDeleted'))
  } catch (err: any) {
    notifyError(err?.message || t('admin.extra.authzDeleteRoleFailed'))
  }
}

const handleGrantPolicy = async () => {
  if (!selectedRole.value) {
    notifyError(t('admin.extra.authzSelectRoleHint'))
    return
  }
  if (selectedRoleImmutable.value) {
    notifyError(t('admin.extra.authzImmutableRoleHint'))
    return
  }
  const object = policyForm.object.trim()
  if (!object) {
    notifyError(t('admin.extra.authzObjectRequired'))
    return
  }
  try {
    await adminAPI.grantAuthzPolicy({
      role: selectedRole.value,
      object,
      action: policyForm.action,
    })
    await fetchRolePolicies()
    notifySuccess(t('admin.extra.authzPolicyGranted'))
  } catch (err: any) {
    notifyError(err?.message || t('admin.extra.authzGrantPolicyFailed'))
  }
}

const handleGrantCatalogPolicy = async (item: AdminPermissionCatalogItem) => {
  if (!selectedRole.value) {
    notifyError(t('admin.extra.authzSelectRoleHint'))
    return
  }
  if (selectedRoleImmutable.value) {
    notifyError(t('admin.extra.authzImmutableRoleHint'))
    return
  }
  if (hasCoveredPolicy(item)) {
    return
  }
  try {
    await adminAPI.grantAuthzPolicy({
      role: selectedRole.value,
      object: item.object,
      action: item.method,
    })
    policyForm.object = item.object
    policyForm.action = item.method
    await fetchRolePolicies()
    notifySuccess(t('admin.extra.authzPolicyGranted'))
  } catch (err: any) {
    notifyError(err?.message || t('admin.extra.authzGrantPolicyFailed'))
  }
}

const handleRevokePolicy = async (item: AdminAuthzPolicy) => {
  if (selectedRoleImmutable.value) {
    notifyError(t('admin.extra.authzImmutableRoleHint'))
    return
  }
  const confirmed = await confirmAction({
    description: t('admin.extra.authzConfirmRevokePolicy', { object: item.object, action: item.action }),
    confirmText: t('admin.common.delete'),
    variant: 'destructive',
  })
  if (!confirmed) {
    return
  }
  try {
    await adminAPI.revokeAuthzPolicy({
      role: selectedRole.value,
      object: item.object,
      action: item.action,
    })
    await fetchRolePolicies()
    notifySuccess(t('admin.extra.authzPolicyRevoked'))
  } catch (err: any) {
    notifyError(err?.message || t('admin.extra.authzRevokePolicyFailed'))
  }
}

const handleSubmitAdminForm = async () => {
  const username = adminForm.username.trim()
  if (!username) {
    notifyError(t('admin.extra.authzAdminUsernameRequired'))
    return
  }

  if (adminFormMode.value === 'create') {
    const password = adminForm.password.trim()
    if (!password) {
      notifyError(t('admin.extra.authzAdminPasswordRequired'))
      return
    }

    savingAdminForm.value = true
    try {
      const res = await adminAPI.createAuthzAdmin({
        username,
        password,
        is_super: adminForm.isSuper,
      })
      const createdAdminID = Number(res.data?.data?.id || 0)
      await fetchAdmins()
      if (createdAdminID > 0) {
        selectedAdminId.value = createdAdminID
      }
      await fetchSelectedAdminRoles()
      resetAdminForm()
      notifySuccess(t('admin.extra.authzAdminCreated'))
    } catch (err: any) {
      notifyError(err?.message || t('admin.extra.authzCreateAdminFailed'))
    } finally {
      savingAdminForm.value = false
    }
    return
  }

  if (!adminForm.id) {
    notifyError(t('admin.extra.authzSelectAdmin'))
    return
  }

  savingAdminForm.value = true
  try {
    const payload: { username?: string; password?: string; is_super?: boolean } = {
      username,
      is_super: adminForm.isSuper,
    }
    const password = adminForm.password.trim()
    if (password) {
      payload.password = password
    }

    await adminAPI.updateAuthzAdmin(adminForm.id, payload)
    await fetchAdmins()
    if (selectedAdminId.value === adminForm.id) {
      await fetchSelectedAdminRoles()
    }
    resetAdminForm()
    notifySuccess(t('admin.extra.authzAdminUpdated'))
  } catch (err: any) {
    notifyError(err?.message || t('admin.extra.authzUpdateAdminFailed'))
  } finally {
    savingAdminForm.value = false
  }
}

const handleDeleteAdmin = async (admin: AdminAuthzAdmin) => {
  const confirmed = await confirmAction({
    description: t('admin.extra.authzConfirmDeleteAdmin', { username: admin.username }),
    confirmText: t('admin.common.delete'),
    variant: 'destructive',
  })
  if (!confirmed) {
    return
  }

  try {
    await adminAPI.deleteAuthzAdmin(admin.id)
    if (selectedAdminId.value === admin.id) {
      selectedAdminId.value = 0
      selectedAdminRoles.value = []
    }
    if (adminFormMode.value === 'edit' && adminForm.id === admin.id) {
      resetAdminForm()
    }
    await fetchAdmins()
    if (selectedAdminId.value) {
      await fetchSelectedAdminRoles()
    }
    notifySuccess(t('admin.extra.authzAdminDeleted'))
  } catch (err: any) {
    notifyError(err?.message || t('admin.extra.authzDeleteAdminFailed'))
  }
}

const resetAdmin2FA = async (admin: AdminAuthzAdmin) => {
  const confirmed = await confirmAction({
    description: t('admin.extra.authzAdminTotpResetConfirm', { name: admin.username }),
    variant: 'destructive',
  })
  if (!confirmed) return
  try {
    await adminAPI.resetAdmin2FA(admin.id)
    notifySuccess(t('admin.extra.authzAdminTotpResetSuccess'))
    await fetchAdmins()
  } catch (err: any) {
    if (!err?.__notified) {
      notifyError(t('admin.extra.authzAdminTotpResetFailed'))
    }
  }
}

const handleSaveAdminRoles = async () => {
  if (!selectedAdminId.value) {
    notifyError(t('admin.extra.authzSelectAdmin'))
    return
  }
  savingAdminRoles.value = true
  try {
    await adminAPI.setAuthzAdminRoles(selectedAdminId.value, { roles: selectedAdminRoles.value })
    await fetchSelectedAdminRoles()
    await fetchAdmins()
    notifySuccess(t('admin.extra.authzAdminRolesSaved'))
  } catch (err: any) {
    notifyError(err?.message || t('admin.extra.authzSaveAdminRolesFailed'))
  } finally {
    savingAdminRoles.value = false
  }
}

watch(selectedRole, () => {
  fetchRolePolicies()
})

watch(selectedAdminId, () => {
  fetchSelectedAdminRoles()
})

watch(catalogKeyword, () => {
  expandAllModules()
})

onMounted(async () => {
  await Promise.all([fetchRoles(), fetchAdmins(), fetchPermissionCatalog()])
  await Promise.all([fetchRolePolicies(), fetchSelectedAdminRoles()])
})
</script>

<template>
  <div class="space-y-6">
    <div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
      <div>
        <h1 class="text-2xl font-semibold">{{ t('admin.navItems.authz') }}</h1>
        <p class="text-sm text-muted-foreground mt-1">{{ t('admin.extra.authzSubtitle') }}</p>
      </div>
    </div>

    <section class="rounded-xl border border-border bg-card p-5 space-y-4">
      <div class="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h2 class="text-base font-medium">{{ t('admin.extra.authzAdminManageTitle') }}</h2>
          <p class="text-xs text-muted-foreground mt-1">{{ t('admin.extra.authzAdminManageHint') }}</p>
        </div>
        <span class="text-xs text-muted-foreground">{{ admins.length }}</span>
      </div>

      <div class="grid grid-cols-1 xl:grid-cols-[minmax(0,1fr)_360px] gap-4">
        <div class="min-w-0 space-y-3">
          <Input v-model="adminKeyword" :placeholder="t('admin.extra.authzAdminSearchPlaceholder')" class="h-9" />
          <div class="rounded-lg border border-border overflow-x-auto">
            <Table class="min-w-[1120px]">
              <TableHeader class="border-b border-border bg-muted/40 text-xs uppercase text-muted-foreground">
                <TableRow>
                  <TableHead class="px-4 py-3">{{ t('admin.extra.id') }}</TableHead>
                  <TableHead class="min-w-[140px] px-4 py-3">{{ t('admin.login.username') }}</TableHead>
                  <TableHead class="min-w-[160px] px-4 py-3">{{ t('admin.extra.authzRolesTitle') }}</TableHead>
                  <TableHead class="min-w-[175px] px-4 py-3">{{ t('admin.extra.authzSuperAdmin') }}</TableHead>
                  <TableHead class="min-w-[90px] px-4 py-3">{{ t('admin.extra.authzAdminTableTotp') }}</TableHead>
                  <TableHead class="min-w-[140px] px-4 py-3">{{ t('admin.users.table.createdAt') }}</TableHead>
                  <TableHead class="min-w-[140px] px-4 py-3">{{ t('admin.users.table.lastLoginAt') }}</TableHead>
                  <TableHead class="min-w-[160px] px-4 py-3 text-right">{{ t('admin.extra.actions') }}</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody class="divide-y divide-border">
                <TableRow v-if="loadingAdmins">
                  <TableCell colspan="8" class="px-4 py-6 text-center text-muted-foreground">{{ t('admin.common.loading') }}</TableCell>
                </TableRow>
                <TableRow v-else-if="filteredAdmins.length === 0">
                  <TableCell colspan="8" class="px-4 py-6 text-center text-muted-foreground">{{ t('admin.extra.authzAdminListEmpty') }}</TableCell>
                </TableRow>
                <TableRow
                  v-for="item in filteredAdmins"
                  :key="item.id"
                  class="hover:bg-muted/30"
                  :class="selectedAdminId === item.id ? 'bg-primary/5' : ''"
                >
                  <TableCell class="px-4 py-3">
                    <IdCell :value="item.id" />
                  </TableCell>
                  <TableCell class="min-w-[140px] px-4 py-3 font-medium break-words">{{ item.username }}</TableCell>
                  <TableCell class="min-w-[160px] px-4 py-3 text-xs text-muted-foreground break-words">
                    <span v-if="item.roles && item.roles.length" :title="item.roles.join(', ')">{{ item.roles.map(roleLabel).join(', ') }}</span>
                    <span v-else>{{ t('admin.extra.authzAdminRolesEmpty') }}</span>
                  </TableCell>
                  <TableCell class="min-w-[90px] px-4 py-3 text-xs">
                    <span :class="item.is_super ? 'text-emerald-600' : 'text-muted-foreground'">{{ item.is_super ? t('admin.common.yes') : t('admin.common.no') }}</span>
                  </TableCell>
                  <TableCell class="min-w-[90px] px-4 py-3 text-xs">
                    <span :class="item.totp_enabled ? 'text-emerald-600' : 'text-muted-foreground'">{{ item.totp_enabled ? t('admin.common.enabled') : t('admin.common.disabled') }}</span>
                  </TableCell>
                  <TableCell class="min-w-[140px] px-4 py-3 text-xs text-muted-foreground">{{ formatDateTime(item.created_at) }}</TableCell>
                  <TableCell class="min-w-[140px] px-4 py-3 text-xs text-muted-foreground">{{ formatDateTime(item.last_login_at) }}</TableCell>
                  <TableCell class="min-w-[240px] px-4 py-3">
                    <div class="flex flex-wrap items-center justify-end gap-2">
                      <Button size="sm" variant="outline" @click="pickAdminForRoles(item)">
                        {{ selectedAdminId === item.id ? t('admin.extra.authzAdminRoleTargetSelected') : t('admin.extra.authzAdminSelectRoleTarget') }}
                      </Button>
                      <Button size="sm" variant="outline" @click="openAdminEditForm(item)">
                        {{ t('admin.common.edit') }}
                      </Button>
                      <Button
                        v-if="authStore.isSuper && item.totp_enabled"
                        size="sm"
                        variant="outline"
                        @click="resetAdmin2FA(item)"
                      >
                        {{ t('admin.extra.authzAdminTotpReset') }}
                      </Button>
                      <Button size="sm" variant="outline" class="text-destructive" @click="handleDeleteAdmin(item)">
                        {{ t('admin.common.delete') }}
                      </Button>
                    </div>
                  </TableCell>
                </TableRow>
              </TableBody>
            </Table>
          </div>
        </div>

        <div class="rounded-lg border border-border p-4 space-y-3">
          <div class="flex flex-wrap items-center justify-between gap-2">
            <h3 class="text-sm font-medium">{{ adminFormTitle }}</h3>
            <Button size="sm" variant="ghost" @click="resetAdminForm">{{ t('admin.common.reset') }}</Button>
          </div>
          <div class="space-y-2">
            <label for="admin-username" class="text-xs text-muted-foreground">{{ t('admin.login.username') }}</label>
            <Input id="admin-username" v-model="adminForm.username" aria-describedby="admin-username-hint" />
            <p id="admin-username-hint" class="text-xs text-muted-foreground">{{ t('admin.extra.authzAdminUsernamePlaceholder') }}</p>
          </div>
          <div class="space-y-2">
            <label class="text-xs text-muted-foreground">{{ t('admin.login.password') }}</label>
            <Input
              v-model="adminForm.password"
              type="password"
              :placeholder="adminFormMode === 'create' ? t('admin.extra.authzAdminPasswordPlaceholderCreate') : t('admin.extra.authzAdminPasswordPlaceholderEdit')"
            />
          </div>
          <Label class="flex flex-col items-start gap-2 rounded-lg border border-border px-3 py-2 text-sm leading-snug cursor-pointer min-[420px]:flex-row min-[420px]:items-center">
            <Switch v-model="adminForm.isSuper" />
            <span class="min-w-0 max-w-full break-words">{{ t('admin.extra.authzAdminIsSuper') }}</span>
          </Label>
          <Button class="h-auto w-full whitespace-normal" :disabled="savingAdminForm" @click="handleSubmitAdminForm">
            {{ savingAdminForm ? t('admin.common.loading') : adminSubmitLabel }}
          </Button>
        </div>
      </div>
    </section>

    <div class="grid grid-cols-1 xl:grid-cols-3 gap-6">
      <section class="rounded-xl border border-border bg-card p-5 space-y-4">
        <div class="flex items-center justify-between">
          <h2 class="text-base font-medium">{{ t('admin.extra.authzRolesTitle') }}</h2>
          <span class="text-xs text-muted-foreground">{{ roles.length }}</span>
        </div>
        <div class="flex flex-wrap gap-2">
          <Input v-model="newRole" class="min-w-40 flex-1" :placeholder="t('admin.extra.authzRolePlaceholder')" />
          <Button @click="handleCreateRole">{{ t('admin.common.create') }}</Button>
        </div>
        <div class="space-y-2 max-h-[420px] overflow-auto pr-1">
          <div v-if="loadingRoles" class="text-sm text-muted-foreground">{{ t('admin.common.loading') }}</div>
          <div v-else-if="roles.length === 0" class="text-sm text-muted-foreground">{{ t('admin.extra.authzRolesEmpty') }}</div>
          <button
            v-for="role in roles"
            :key="role"
            type="button"
            class="w-full rounded-lg border px-3 py-2 text-left text-sm transition-colors"
            :class="selectedRole === role ? 'border-primary bg-primary/5 text-foreground' : 'border-border hover:bg-muted/40 text-muted-foreground'"
            @click="selectedRole = role"
          >
            <div class="flex items-center justify-between gap-2">
              <span class="min-w-0 break-words font-medium" :title="stripRolePrefix(role)">{{ roleLabel(role) }}</span>
              <Button
                size="sm"
                variant="ghost"
                class="h-7 px-2 text-destructive"
                :disabled="isRoleImmutable(role)"
                @click.stop="handleDeleteRole(role)"
              >
                {{ t('admin.common.delete') }}
              </Button>
            </div>
          </button>
        </div>
      </section>

      <section class="min-w-0 rounded-xl border border-border bg-card p-5 space-y-4 xl:col-span-2">
        <div class="flex flex-wrap items-center justify-between gap-2">
          <h2 class="text-base font-medium">{{ t('admin.extra.authzPoliciesTitle') }}</h2>
          <span v-if="selectedRole" class="min-w-0 break-words text-right text-xs text-muted-foreground" :title="stripRolePrefix(selectedRole)">{{ roleLabel(selectedRole) }}</span>
        </div>

        <div v-if="!selectedRole" class="text-sm text-muted-foreground">{{ t('admin.extra.authzSelectRoleHint') }}</div>

        <template v-else>
          <div v-if="selectedRoleImmutable" class="rounded-lg border border-border bg-muted/40 px-3 py-2 text-sm text-muted-foreground">
            {{ t('admin.extra.authzImmutableRoleHint') }}
          </div>
          <div class="grid grid-cols-1 md:grid-cols-[minmax(0,1fr)_120px_auto] gap-2">
            <Input v-model="policyForm.object" :placeholder="t('admin.extra.authzObjectPlaceholder')" :disabled="selectedRoleImmutable" />
            <Select v-model="policyForm.action" :disabled="selectedRoleImmutable">
              <SelectTrigger class="h-10">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                <SelectItem v-for="action in actionOptions" :key="action" :value="action">{{ action }}</SelectItem>
              </SelectContent>
            </Select>
            <Button :disabled="selectedRoleImmutable" @click="handleGrantPolicy">{{ t('admin.extra.authzAddPolicy') }}</Button>
          </div>

          <div class="rounded-lg border border-border p-3 space-y-3">
            <div class="flex items-center justify-between gap-2">
              <div>
                <div class="text-sm font-medium">{{ t('admin.extra.authzCatalogTitle') }}</div>
                <div class="text-xs text-muted-foreground">{{ t('admin.extra.authzCatalogHint') }}</div>
              </div>
              <div class="text-xs text-muted-foreground">{{ filteredCatalog.length }}/{{ permissionCatalog.length }}</div>
            </div>
            <div class="flex flex-wrap gap-2">
              <Input v-model="catalogKeyword" :placeholder="t('admin.extra.authzCatalogSearch')" class="h-9 min-w-0 flex-[1_1_14rem]" />
              <Button size="sm" variant="outline" @click="expandAllModules">{{ t('admin.extra.authzCatalogExpandAll') }}</Button>
              <Button size="sm" variant="outline" @click="collapseAllModules">{{ t('admin.extra.authzCatalogCollapseAll') }}</Button>
            </div>
            <div class="max-h-56 overflow-auto space-y-2 pr-1">
              <div v-if="loadingCatalog" class="text-xs text-muted-foreground">{{ t('admin.common.loading') }}</div>
              <div v-else-if="groupedCatalog.length === 0" class="text-xs text-muted-foreground">{{ t('admin.extra.authzCatalogEmpty') }}</div>
              <div v-for="group in groupedCatalog" :key="group.module" class="space-y-2">
                <button
                  type="button"
                  class="w-full flex items-center justify-between gap-2 rounded-lg border border-border bg-muted/30 px-3 py-2 text-left"
                  @click="toggleModule(group.module)"
                >
                  <span class="min-w-0 break-words text-xs font-semibold uppercase tracking-wide">{{ moduleLabel(group.module) }}</span>
                  <span class="text-xs text-muted-foreground">{{ group.items.length }} · {{ isModuleCollapsed(group.module) ? '+' : '-' }}</span>
                </button>
                <div v-if="!isModuleCollapsed(group.module)" class="space-y-2 pl-1">
                  <div
                    v-for="item in group.items"
                    :key="item.permission"
                    class="flex flex-wrap items-center justify-between gap-2 rounded-lg border border-border px-3 py-2"
                  >
                    <div class="min-w-0">
                      <div class="text-[11px] text-muted-foreground uppercase tracking-wide">{{ moduleLabel(item.module) }}</div>
                      <div class="break-all text-xs font-mono">{{ item.method }} {{ item.object }}</div>
                    </div>
                    <Button
                      size="sm"
                      :variant="hasCoveredPolicy(item) ? 'outline' : 'default'"
                      :disabled="selectedRoleImmutable || hasCoveredPolicy(item)"
                      @click="handleGrantCatalogPolicy(item)"
                    >
                      {{ hasCoveredPolicy(item) ? t('admin.extra.authzCatalogAdded') : t('admin.extra.authzCatalogAdd') }}
                    </Button>
                  </div>
                </div>
              </div>
            </div>
          </div>

          <div class="rounded-lg border border-border overflow-x-auto">
            <Table class="min-w-[720px]">
              <TableHeader class="border-b border-border bg-muted/40 text-xs uppercase text-muted-foreground">
                <TableRow>
                  <TableHead class="min-w-[320px] px-4 py-3">{{ t('admin.extra.resource') }}</TableHead>
                  <TableHead class="min-w-[140px] px-4 py-3">{{ t('admin.extra.httpMethod') }}</TableHead>
                  <TableHead class="min-w-[140px] px-4 py-3 text-right">{{ t('admin.extra.actions') }}</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody class="divide-y divide-border">
                <TableRow v-if="loadingPolicies">
                  <TableCell colspan="3" class="px-4 py-6 text-center text-muted-foreground">{{ t('admin.common.loading') }}</TableCell>
                </TableRow>
                <TableRow v-else-if="policies.length === 0">
                  <TableCell colspan="3" class="px-4 py-6 text-center text-muted-foreground">{{ t('admin.extra.authzPoliciesEmpty') }}</TableCell>
                </TableRow>
                <TableRow v-for="item in policies" :key="`${item.object}:${item.action}`" class="hover:bg-muted/30">
                  <TableCell class="min-w-[320px] px-4 py-3 font-mono text-xs text-muted-foreground break-all">{{ item.object }}</TableCell>
                  <TableCell class="min-w-[140px] px-4 py-3 font-medium break-words">{{ item.action }}</TableCell>
                  <TableCell class="min-w-[140px] px-4 py-3 text-right">
                    <Button size="sm" variant="outline" :disabled="selectedRoleImmutable" @click="handleRevokePolicy(item)">
                      {{ t('admin.common.delete') }}
                    </Button>
                  </TableCell>
                </TableRow>
              </TableBody>
            </Table>
          </div>
        </template>
      </section>
    </div>

    <section class="rounded-xl border border-border bg-card p-5 space-y-4">
      <div class="flex items-center justify-between">
        <h2 class="text-base font-medium">{{ t('admin.extra.authzAdminRolesTitle') }}</h2>
      </div>

      <div class="grid grid-cols-1 lg:grid-cols-[320px_1fr] gap-4">
        <div class="space-y-2">
          <label class="text-sm text-muted-foreground">{{ t('admin.extra.authzAdminLabel') }}</label>
          <Select :model-value="String(selectedAdminId)" @update:model-value="selectedAdminId = Number($event)">
            <SelectTrigger class="h-10 w-full">
              <SelectValue :placeholder="t('admin.extra.authzSelectAdmin')" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="0">{{ t('admin.extra.authzSelectAdmin') }}</SelectItem>
              <SelectItem v-for="admin in admins" :key="admin.id" :value="String(admin.id)">
                {{ admin.username }}<template v-if="admin.is_super"> ({{ t('admin.extra.authzSuperAdmin') }})</template>
              </SelectItem>
            </SelectContent>
          </Select>
          <div v-if="loadingAdmins" class="text-xs text-muted-foreground">{{ t('admin.common.loading') }}</div>
          <div v-else-if="selectedAdmin" class="rounded-lg border border-border px-3 py-2 text-xs text-muted-foreground space-y-1">
            <div class="flex items-center justify-between">
              <span>{{ t('admin.extra.authzAdminId') }}</span>
              <IdCell :value="selectedAdmin.id" />
            </div>
            <div class="flex items-center justify-between">
              <span>{{ t('admin.extra.authzSuperAdmin') }}</span>
              <span>{{ selectedAdmin.is_super ? t('admin.common.yes') : t('admin.common.no') }}</span>
            </div>
          </div>
        </div>

        <div class="min-w-0 space-y-3">
          <div class="text-sm text-muted-foreground">{{ t('admin.extra.authzRolesLabel') }}</div>
          <div class="grid grid-cols-1 sm:grid-cols-2 2xl:grid-cols-3 gap-2">
            <Label
              v-for="role in normalizedRoleOptions"
              :key="`admin-role-${role}`"
              class="flex items-center gap-2 rounded-lg border border-border px-3 py-2 text-sm leading-snug cursor-pointer"
            >
              <Checkbox
                :model-value="isRoleChecked(role)"
                @update:model-value="(v) => toggleAdminRole(role, v)"
              />
              <span class="min-w-0 break-words" :title="stripRolePrefix(role)">{{ roleLabel(role) }}</span>
            </Label>
          </div>
          <div class="flex items-center justify-end">
            <Button :disabled="savingAdminRoles" @click="handleSaveAdminRoles">
              {{ savingAdminRoles ? t('admin.common.loading') : t('admin.extra.authzSaveRoles') }}
            </Button>
          </div>
        </div>
      </div>
    </section>
    <AdminAPITokens
      v-if="selectedAdmin && authStore.hasPermission(`GET:/admin/authz/admins/${selectedAdmin.id}/api-tokens`)"
      :key="selectedAdmin.id"
      :admin="selectedAdmin"
    />
  </div>
</template>
