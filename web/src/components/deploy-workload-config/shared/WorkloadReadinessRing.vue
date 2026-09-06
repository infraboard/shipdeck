<template>
  <div class="dwc-readiness" :class="`is-${tone}`" role="img" :aria-label="ariaLabel">
    <svg class="dwc-readiness-svg" viewBox="0 0 56 56" aria-hidden="true">
      <circle class="dwc-readiness-track" cx="28" cy="28" r="22" />
      <circle
        class="dwc-readiness-progress"
        cx="28"
        cy="28"
        r="22"
        :stroke-dasharray="circumference"
        :stroke-dashoffset="dashOffset"
      />
    </svg>
    <div class="dwc-readiness-center">
      <div class="dwc-readiness-ratio">
        <strong>{{ ready }}</strong>
        <span class="dwc-readiness-sep">/</span>
        <span>{{ desired }}</span>
      </div>
      <div class="dwc-readiness-label">就绪</div>
    </div>
  </div>
</template>

<script setup>
import { computed } from 'vue'

const props = defineProps({
  ready: { type: Number, default: 0 },
  desired: { type: Number, default: 0 },
  health: { type: String, default: 'unknown' },
})

const circumference = 2 * Math.PI * 22

const ratio = computed(() => {
  if (!props.desired) return props.ready > 0 ? 1 : 0
  return Math.min(1, Math.max(0, props.ready / props.desired))
})

const dashOffset = computed(() => circumference * (1 - ratio.value))

const tone = computed(() => {
  if (props.health === 'absent' || (!props.desired && !props.ready)) return 'muted'
  if (props.health === 'failed') return 'danger'
  if (ratio.value >= 1 && props.health === 'healthy') return 'ok'
  if (ratio.value > 0) return 'warn'
  return 'muted'
})

const ariaLabel = computed(() => `就绪 ${props.ready} / ${props.desired}`)
</script>

<style scoped>
.dwc-readiness {
  position: relative;
  width: 72px;
  height: 72px;
  flex-shrink: 0;
}

.dwc-readiness-svg {
  width: 100%;
  height: 100%;
  transform: rotate(-90deg);
}

.dwc-readiness-track,
.dwc-readiness-progress {
  fill: none;
  stroke-width: 4;
}

.dwc-readiness-track {
  stroke: var(--color-fill-3);
}

.dwc-readiness-progress {
  stroke: rgb(var(--primary-6));
  stroke-linecap: round;
  transition: stroke-dashoffset 0.35s ease, stroke 0.2s ease;
}

.dwc-readiness.is-ok .dwc-readiness-progress {
  stroke: rgb(var(--green-6));
}

.dwc-readiness.is-warn .dwc-readiness-progress {
  stroke: rgb(var(--orange-6));
}

.dwc-readiness.is-danger .dwc-readiness-progress {
  stroke: rgb(var(--red-6));
}

.dwc-readiness.is-muted .dwc-readiness-progress {
  stroke: var(--color-text-4);
}

.dwc-readiness-center {
  position: absolute;
  inset: 0;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  pointer-events: none;
}

.dwc-readiness-ratio {
  font-size: 13px;
  line-height: 1.2;
  color: var(--color-text-1);
}

.dwc-readiness-ratio strong {
  font-weight: 700;
}

.dwc-readiness-sep {
  margin: 0 1px;
  color: var(--color-text-4);
}

.dwc-readiness-label {
  margin-top: 2px;
  font-size: 10px;
  color: var(--color-text-3);
}
</style>
