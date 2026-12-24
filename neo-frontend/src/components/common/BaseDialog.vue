<template>
  <DshOverlaySafe>
    <Modal
      :visible="show"
      :title="title"
      :width="modalWidth"
      :closable="showCloseButton"
      :esc-to-close="closeOnEscape"
      :mask-closable="closeOnClickOutside"
      :footer="Boolean($slots.footer)"
      :unmount-on-close="true"
      :scroll-gutter="true"
      :modal-style="modalStyle"
      :mask-style="maskStyle"
      @update:visible="handleVisibleChange"
      @cancel="emit('close')"
    >
      <div class="neo-dsh-modal-body">
        <slot />
      </div>
      <template v-if="$slots.footer" #footer>
        <slot name="footer" />
      </template>
    </Modal>
  </DshOverlaySafe>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { Modal } from '@dsh-plugin/dsh-ui-components-vue'
import DshOverlaySafe from './DshOverlaySafe.vue'

type DialogWidth = 'narrow' | 'normal' | 'wide' | 'extra-wide' | 'full'

interface Props {
  show: boolean
  title: string
  width?: DialogWidth
  closeOnEscape?: boolean
  closeOnClickOutside?: boolean
  showCloseButton?: boolean
  zIndex?: number
}

interface Emits {
  (e: 'close'): void
}

const props = withDefaults(defineProps<Props>(), {
  width: 'normal',
  closeOnEscape: true,
  closeOnClickOutside: false,
  showCloseButton: true,
  zIndex: 50
})

const emit = defineEmits<Emits>()

const modalWidth = computed(() => {
  const widths: Record<DialogWidth, string> = {
    narrow: 'min(448px, calc(100vw - 2rem))',
    normal: 'min(540px, calc(100vw - 2rem))',
    wide: 'min(896px, calc(100vw - 2rem))',
    'extra-wide': 'min(1152px, calc(100vw - 2rem))',
    full: 'min(1280px, calc(100vw - 2rem))'
  }
  return widths[props.width]
})

const modalStyle = computed(() => {
  if (props.zIndex !== 50) {
    return { zIndex: props.zIndex }
  }
  return undefined
})

const maskStyle = computed(() => {
  if (props.zIndex !== 50) {
    return { zIndex: props.zIndex - 1 }
  }
  return undefined
})

const handleVisibleChange = (visible: boolean) => {
  if (!visible && props.show) {
    emit('close')
  }
}
</script>
