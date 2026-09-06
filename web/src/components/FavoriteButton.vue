<template>
  <a-button
    type="text"
    size="medium"
    :loading="loading"
    :title="favorited ? '取消收藏' : '收藏'"
    @click="toggle"
  >
    <template #icon>
      <icon-star-fill v-if="favorited" style="color: #f5a623" />
      <icon-star v-else />
    </template>
    {{ favorited ? '已收藏' : '收藏' }}
  </a-button>
</template>

<script setup>
import { ref, watch, onMounted } from 'vue'
import { Message } from '@arco-design/web-vue'
import { IconStar, IconStarFill } from '@arco-design/web-vue/es/icon'
import API from '@/api'

const props = defineProps({
  resourceKind: { type: String, required: true },
  resourceId: { type: String, required: true },
  title: { type: String, required: true },
  routeName: { type: String, required: true },
  routeParams: { type: Object, default: () => ({}) },
  icon: { type: String, default: '' },
})

const loading = ref(false)
const favorited = ref(false)
const favoriteId = ref('')

const load = async () => {
  if (!props.resourceId) return
  try {
    const resp = await API.mcenter.FavoriteList({
      page_size: 100,
      page_number: 1,
      resource_kind: props.resourceKind,
    })
    const hit = (resp?.items || []).find(
      (item) => String(item.resource_id) === String(props.resourceId),
    )
    favorited.value = !!hit
    favoriteId.value = hit?.id || ''
  } catch {
    favorited.value = false
    favoriteId.value = ''
  }
}

const toggle = async () => {
  try {
    loading.value = true
    if (favorited.value && favoriteId.value) {
      await API.mcenter.DeleteFavorite(favoriteId.value)
      favorited.value = false
      favoriteId.value = ''
      Message.success('已取消收藏')
    } else {
      const ins = await API.mcenter.CreateFavorite({
        resource_kind: props.resourceKind,
        resource_id: props.resourceId,
        title: props.title,
        route_name: props.routeName,
        route_params: props.routeParams,
        icon: props.icon,
      })
      favorited.value = true
      favoriteId.value = ins?.id || ''
      Message.success('已收藏')
    }
  } catch (e) {
    Message.error(e?.message || '操作失败')
  } finally {
    loading.value = false
  }
}

watch(
  () => [props.resourceKind, props.resourceId],
  () => load(),
)

onMounted(load)
</script>
