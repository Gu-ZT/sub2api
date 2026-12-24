<template>
  <Surface
    variant="transparent"
    class="relative flex min-h-screen items-center justify-center overflow-hidden bg-gray-50 px-4 dark:bg-dark-950"
  >
    <!-- Background Decoration -->
    <div class="pointer-events-none absolute inset-0 overflow-hidden">
      <div
        class="absolute -right-40 -top-40 h-80 w-80 rounded-full bg-primary-400/10 blur-3xl"
      ></div>
      <div
        class="absolute -bottom-40 -left-40 h-80 w-80 rounded-full bg-primary-500/10 blur-3xl"
      ></div>
    </div>

    <div class="relative z-10 w-full max-w-md text-center">
      <Result status="404" :title="t('errors.pageNotFound')" subtitle="The page you are looking for doesn't exist or has been moved.">
        <template #extra>
          <div class="flex flex-col justify-center gap-3 sm:flex-row">
            <Button variant="secondary" @click="goBack">
              <template #icon>
                <Icon name="arrowLeft" size="sm" />
              </template>
              Go Back
            </Button>
            <router-link to="/dashboard">
              <Button variant="primary">
                <template #icon>
                  <Icon name="home" size="sm" />
                </template>
                Go to Dashboard
              </Button>
            </router-link>
          </div>
        </template>
      </Result>
    </div>
  </Surface>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import { Button, Result, Surface } from '@dsh-plugin/dsh-ui-components-vue'
import Icon from '@/components/icons/Icon.vue'

const { t } = useI18n()
const router = useRouter()

function goBack(): void {
  router.back()
}
</script>
