<template>
  <a-trigger
    v-model:popup-visible="open"
    trigger="click"
    position="br"
    :auto-fit-popup-min-width="false"
    :popup-offset="4"
    content-class="detail-hero-more-menu"
    update-at-scroll
  >
    <a-button :loading="loading">
      <template #icon><icon-more-vertical /></template>
      更多操作
    </a-button>
    <template #content>
      <div class="detail-hero-more-menu__panel" role="menu">
        <template v-for="item in items" :key="item.key">
          <div v-if="item.divider" class="detail-hero-more-menu__divider" role="separator" />
          <a-tooltip
            v-else-if="item.disabled && item.disabledReason"
            :content="item.disabledReason"
          >
            <span class="detail-hero-more-menu__disabled-wrap">
              <button
                type="button"
                class="detail-hero-more-menu__item"
                :class="item.tone ? `is-${item.tone}` : ''"
                disabled
                role="menuitem"
              >
                <component :is="item.icon" class="detail-hero-more-menu__icon" />
                <span class="detail-hero-more-menu__label">{{ item.label }}</span>
              </button>
            </span>
          </a-tooltip>
          <button
            v-else
            type="button"
            class="detail-hero-more-menu__item"
            :class="item.tone ? `is-${item.tone}` : ''"
            :disabled="item.disabled"
            role="menuitem"
            @click="onSelect(item)"
          >
            <component :is="item.icon" class="detail-hero-more-menu__icon" />
            <span class="detail-hero-more-menu__label">{{ item.label }}</span>
          </button>
        </template>
      </div>
    </template>
  </a-trigger>
</template>

<script setup>
import { ref } from 'vue'
import { IconMoreVertical } from '@arco-design/web-vue/es/icon'

defineProps({
  loading: { type: Boolean, default: false },
  items: {
    type: Array,
    default: () => [],
  },
})

const emit = defineEmits(['select'])

const open = ref(false)

const onSelect = (item) => {
  if (!item || item.disabled || item.divider) return
  open.value = false
  emit('select', item.key)
}
</script>
