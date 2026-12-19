<template>
  <div class="rounded-2xl border bg-card p-7 shadow-sm">
    <PanelHeading :title="t('personalCenter.profile.title')" :description="t('personalCenter.profile.subtitle')" :icon="UserCircle">
      <template #actions>
        <Badge variant="accent" size="sm">{{ t('personalCenter.tabs.profile') }}</Badge>
      </template>
    </PanelHeading>

    <Alert v-if="profileAlert" class="mb-5" :variant="pageAlertVariant(profileAlert.level)" :class="pageAlertToneClass(profileAlert.level)">
      <AlertDescription>{{ profileAlert.message }}</AlertDescription>
    </Alert>

    <form class="space-y-6" @submit.prevent="handleSaveProfile">
      <div class="grid grid-cols-1 gap-5 md:grid-cols-2">
        <div class="md:col-span-2">
          <Label class="mb-2 block">{{ t('personalCenter.profile.emailLabel') }}</Label>
          <Input :model-value="userProfileStore.profile?.email || ''" disabled class="h-11" />
        </div>

        <div>
          <Label class="mb-2 block">{{ t('personalCenter.profile.nicknameLabel') }}</Label>
          <Input
            v-model="profileForm.nickname"
            :placeholder="t('personalCenter.profile.nicknamePlaceholder')"
            maxlength="32"
            class="h-11"
          />
        </div>

        <div>
          <Label class="mb-2 block">{{ t('personalCenter.profile.localeLabel') }}</Label>
          <Select v-model="profileForm.locale">
            <SelectTrigger class="h-11 w-full">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              <SelectItem v-for="lang in languages" :key="lang.code" :value="lang.code">{{ lang.name }}</SelectItem>
            </SelectContent>
          </Select>
        </div>
      </div>

      <div class="flex flex-col gap-3 border-t pt-5 sm:flex-row sm:items-center sm:justify-between">
        <p class="text-xs text-muted-foreground">{{ t('personalCenter.profile.subtitle') }}</p>
        <Button type="submit" :disabled="userProfileStore.savingProfile" class="h-11 font-bold">
          {{ userProfileStore.savingProfile ? t('personalCenter.profile.saving') : t('personalCenter.profile.save') }}
        </Button>
      </div>
    </form>
  </div>
</template>

<script setup lang="ts">
import { getLocaleRequestId } from '@/i18n'
import { isSupported, languages } from '@/i18n/locale'
import { useAppStore } from '@/stores/app'
import { reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { UserCircle } from 'lucide-vue-next'
import { pageAlertVariant, pageAlertToneClass, type PageAlert } from '../../utils/alerts'
import { useUserProfileStore } from '../../stores/userProfile'
import PanelHeading from '../../components/shared/PanelHeading.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Label } from '@/components/ui/label'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'

const { t } = useI18n()
const appStore = useAppStore()
const userProfileStore = useUserProfileStore()

const profileForm = reactive({
  nickname: '',
  locale: appStore.locale,
})

const profileAlert = ref<PageAlert | null>(null)
let initialLocale = profileForm.locale

const handleSaveProfile = async () => {
  profileAlert.value = null
  const localeRequestId = getLocaleRequestId()
  const payload = {
    nickname: profileForm.nickname.trim(),
    locale: profileForm.locale !== initialLocale && isSupported(profileForm.locale) ? profileForm.locale : undefined,
  }
  const ok = await userProfileStore.saveProfile(payload)
  if (!ok) {
    profileAlert.value = {
      level: 'error',
      message: userProfileStore.profileError || t('personalCenter.common.saveFailed'),
    }
    return
  }
  // A nickname edit or a late response must not override the storefront menu.
  if (payload.locale && getLocaleRequestId() === localeRequestId) {
    await appStore.setLocale(payload.locale)
  }
  profileAlert.value = {
    level: 'success',
    message: t('personalCenter.profile.saveSuccess'),
  }
}

watch(
  () => userProfileStore.profile,
  (profile) => {
    if (!profile) return
    profileForm.nickname = profile.nickname || ''
    initialLocale = isSupported(profile.locale) ? profile.locale : appStore.locale
    profileForm.locale = initialLocale
  },
  { immediate: true }
)
</script>
