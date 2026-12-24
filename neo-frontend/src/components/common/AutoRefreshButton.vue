<template>
  <DshOverlaySafe>
    <Dropdown trigger="click" position="br">
      <Button
        variant="secondary"
        size="sm"
        :title="t('common.autoRefresh.title')"
      >
        <span class="inline-flex items-center gap-1.5 text-xs">
          <svg
            class="h-3.5 w-3.5"
            :class="enabled ? 'animate-spin' : ''"
            xmlns="http://www.w3.org/2000/svg"
            viewBox="0 0 20 20"
            fill="currentColor"
          >
            <path
              fill-rule="evenodd"
              d="M15.312 11.424a5.5 5.5 0 01-9.201 2.466l-.312-.311h2.433a.75.75 0 000-1.5H4.598a.75.75 0 00-.75.75v3.634a.75.75 0 001.5 0v-2.033l.312.312a7 7 0 0011.712-3.138.75.75 0 00-1.449-.39zm-10.624-2.848a5.5 5.5 0 019.201-2.466l.312.311H11.768a.75.75 0 000 1.5h3.634a.75.75 0 00.75-.75V3.537a.75.75 0 00-1.5 0v2.034l-.312-.312A7 7 0 002.628 8.397a.75.75 0 001.449.39z"
              clip-rule="evenodd"
            />
          </svg>
          <span>
            {{
              enabled
                ? t('common.autoRefresh.countdown', { seconds: countdown })
                : t('common.autoRefresh.title')
            }}
          </span>
        </span>
      </Button>

      <template #content>
        <Doption @click="$emit('update:enabled', !enabled)">
          <div class="flex min-w-[136px] items-center justify-between gap-2">
            <span>{{ t('common.autoRefresh.enable') }}</span>
            <Icon v-if="enabled" name="check" size="sm" class="text-primary-500" />
          </div>
        </Doption>
        <Separator class="!my-1" />
        <Doption
          v-for="sec in intervals"
          :key="sec"
          @click="$emit('update:interval', sec)"
        >
          <div class="flex min-w-[136px] items-center justify-between gap-2">
            <span>{{ t('common.autoRefresh.seconds', { n: sec }) }}</span>
            <Icon v-if="intervalSeconds === sec" name="check" size="sm" class="text-primary-500" />
          </div>
        </Doption>
      </template>
    </Dropdown>
  </DshOverlaySafe>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { Button, Dropdown, Doption, Separator } from '@dsh-plugin/dsh-ui-components-vue'
import Icon from '@/components/icons/Icon.vue'
import DshOverlaySafe from './DshOverlaySafe.vue'

defineProps<{
  enabled: boolean
  intervalSeconds: number
  countdown: number
  intervals: readonly number[]
}>()

defineEmits<{
  (e: 'update:enabled', value: boolean): void
  (e: 'update:interval', value: number): void
}>()

const { t } = useI18n()
</script>
