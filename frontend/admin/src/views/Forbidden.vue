<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import { ShieldAlert } from 'lucide-vue-next'
import { Button } from '@/components/ui/button'

const { t } = useI18n()
const router = useRouter()

const handleBack = () => {
  window.history.length > 1 ? router.back() : router.push('/')
}
</script>

<template>
  <div class="mx-auto max-w-2xl rounded-2xl border border-border bg-card p-6 text-center shadow-sm sm:p-10">
    <div class="mx-auto mb-4 flex h-14 w-14 items-center justify-center rounded-full bg-destructive/10 text-destructive">
      <ShieldAlert class="h-7 w-7" />
    </div>
    <h1 class="text-2xl font-semibold tracking-tight">{{ t('common.api.forbidden') }}</h1>
    <p class="mt-3 text-sm text-muted-foreground">{{ t('admin.extra.forbiddenDescription') }}</p>
    <div class="mt-8 flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-center">
      <Button class="w-full sm:w-auto" variant="outline" @click="handleBack">{{ t('admin.extra.goBack') }}</Button>
      <Button class="w-full sm:w-auto" @click="router.push('/')">{{ t('admin.extra.backHome') }}</Button>
    </div>
  </div>
</template>
