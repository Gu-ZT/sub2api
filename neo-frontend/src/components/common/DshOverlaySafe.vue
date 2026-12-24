<template>
  <slot v-if="hasProvider" />
  <DshProvider v-else theme="auto" radius="md">
    <slot />
  </DshProvider>
</template>

<script setup lang="ts">
import { DshProvider, useDshTheme } from '@dsh-plugin/dsh-ui-components-vue'

let hasProvider = false
try {
  useDshTheme()
  hasProvider = true
} catch {
  hasProvider = false
}
</script>
