<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { ref } from 'vue'
import { Button } from '@/components/ui/button'
import { cn } from '@/lib/utils'

interface Props {
  accept?: string
  multiple?: boolean
  disabled?: boolean
  buttonText?: string
  class?: string
}

const { t } = useI18n()

const props = withDefaults(defineProps<Props>(), {
  accept: '*',
  multiple: false,
  disabled: false,
})

const emit = defineEmits<{
  (e: 'change', files: FileList | null): void
}>()

const inputRef = ref<HTMLInputElement | null>(null)
const fileName = ref<string>('')

function trigger() {
  inputRef.value?.click()
}

function onChange(e: Event) {
  const target = e.target as HTMLInputElement
  const files = target.files
  fileName.value = files && files.length > 0
    ? (files.length === 1 ? (files[0]?.name ?? '') : t('admin.common.selectedFiles', { count: files.length }))
    : ''
  emit('change', files)
}
</script>

<template>
  <div :class="cn('flex items-center gap-2', props.class)">
    <input
      ref="inputRef"
      type="file"
      :accept="accept"
      :multiple="multiple"
      :disabled="disabled"
      class="hidden"
      @change="onChange"
    />
    <Button type="button" variant="outline" :disabled="disabled" @click="trigger">
      {{ buttonText ?? t('admin.common.selectFile') }}
    </Button>
    <span v-if="fileName" class="text-sm text-muted-foreground">{{ fileName }}</span>
  </div>
</template>
