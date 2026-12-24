<template>
  <DshOverlaySafe>
    <Dropdown trigger="click" position="br" @select="handleSelect">
      <Button
        variant="ghost"
        size="sm"
        :loading="switching"
        :title="currentLocale?.name"
        class="!px-2"
      >
        <span class="flex items-center gap-1.5">
          <span class="text-base">{{ currentLocale?.flag }}</span>
          <span class="hidden sm:inline">{{ currentLocale?.code.toUpperCase() }}</span>
          <Icon name="chevronDown" size="xs" class="text-gray-400" />
        </span>
      </Button>

      <template #content>
        <Doption
          v-for="item in availableLocales"
          :key="item.code"
          :value="item.code"
          :disabled="switching"
        >
          <div class="flex min-w-[104px] items-center gap-2">
            <span class="text-base">{{ item.flag }}</span>
            <span>{{ item.name }}</span>
            <Icon
              v-if="item.code === currentLocaleCode"
              name="check"
              size="sm"
              class="ml-auto text-primary-500"
            />
          </div>
        </Doption>
      </template>
    </Dropdown>
  </DshOverlaySafe>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { Button, Dropdown, Doption } from '@dsh-plugin/dsh-ui-components-vue'
import Icon from '@/components/icons/Icon.vue'
import DshOverlaySafe from './DshOverlaySafe.vue'
import { setLocale, availableLocales } from '@/i18n'

const { locale } = useI18n()
const switching = ref(false)

const currentLocaleCode = computed(() => locale.value)
const currentLocale = computed(() => availableLocales.find((l) => l.code === locale.value))

async function handleSelect(value: string | number | Record<string, unknown> | undefined) {
  const code = String(value ?? '')
  if (!code || switching.value || code === currentLocaleCode.value) {
    return
  }
  switching.value = true
  try {
    await setLocale(code)
    window.location.reload()
  } finally {
    switching.value = false
  }
}
</script>
