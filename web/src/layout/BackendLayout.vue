<template>
    <div class="layout-container">
        <HeaderNav @system-change="handleSystemChange" @user-option-click="handleUserOption" />

        <!-- 主内容区 -->
        <div class="main-content-wrapper">
            <!-- 可收缩侧边栏（工作台等无菜单模块不展示） -->
            <div
                v-if="showSidebar"
                class="fixed-sidebar"
                :class="{ 'collapsed': isSidebarCollapsed }"
            >
                <div v-if="showNamespaceSwitcher && !isSidebarCollapsed" class="namespace-switcher">
                    <a-select
                        :model-value="currentNamespace"
                        :loading="namespaceLoading"
                        :disabled="namespaceSwitching"
                        placeholder="Namespace"
                        allow-search
                        class="namespace-select"
                        @change="handleNamespaceChange"
                    >
                        <a-option
                            v-for="ns in namespaceOptions"
                            :key="ns.code"
                            :value="ns.code"
                            :label="ns.name || ns.code"
                        >
                            {{ ns.name || ns.code }}
                        </a-option>
                    </a-select>
                </div>
                <div
                    v-else-if="showNamespaceSwitcher && isSidebarCollapsed"
                    class="namespace-switcher collapsed"
                    :title="currentNamespaceLabel"
                >
                    <span class="namespace-collapsed-code">{{ currentNamespaceLabel?.[0] || 'N' }}</span>
                </div>

                <!-- 使用原生a-menu确保折叠效果 -->
                <a-menu theme="light" :selected-keys="[currentSelectMenuItem]" :open-keys="openMenuKeys"
                    :collapsed="isSidebarCollapsed"
                    :collapsed-width="64" @update:open-keys="openMenuKeys = $event"
                    @menu-item-click="handleMenuItemClick"
                    breakpoint="xl" :style="{ width: '100%', height: '100%' }">
                    <template v-for="menu in currentMenus" :key="menu.key">
                        <a-sub-menu v-if="menu.children?.length" :key="`${menu.key}__sub`">
                            <template #icon>
                                <component :is="resolveMenuIcon(menu.icon)" />
                            </template>
                            <template #title>
                                <span class="menu-title">{{ menu.title }}</span>
                            </template>
                            <a-menu-item v-for="child in menu.children" :key="child.key">
                                <template #icon>
                                    <component :is="resolveMenuIcon(child.icon)" />
                                </template>
                                <span class="menu-title">
                                    {{ child.title }}
                                </span>
                            </a-menu-item>
                        </a-sub-menu>
                        <a-menu-item v-else :key="menu.key">
                            <template #icon>
                                <component :is="resolveMenuIcon(menu.icon)" />
                            </template>
                            <span class="menu-title">
                                {{ menu.title }}
                            </span>
                        </a-menu-item>
                    </template>
                </a-menu>

                <!-- 自定义收缩按钮 -->
                <div class="collapse-btn-wrapper">
                    <a-button class="collapse-btn" @click="toggleSidebar">
                        <template #icon>
                            <icon-left v-if="!isSidebarCollapsed" />
                            <icon-right v-else />
                        </template>
                    </a-button>
                </div>
            </div>

            <!-- 内容滚动区域（关键修改） -->
            <div
                class="scrollable-content"
                :class="{
                    'expanded': isSidebarCollapsed && showSidebar,
                    'no-sidebar': !showSidebar,
                }"
            >
                <div class="content-scroll-wrapper">
                    <!-- 面包屑（会随内容滚动） -->
                    <div v-if="showSidebar" class="breadcrumb">
                        <a-breadcrumb>
                            <a-breadcrumb-item v-for="m in $route.matched" :key="m.name">{{ m.meta.title
                                }}</a-breadcrumb-item>
                        </a-breadcrumb>
                    </div>

                    <!-- 主内容区 -->
                    <a-watermark :content="token.user_name" :font="{ color: 'rgba(0, 0, 0, 0.06)' }">
                        <main class="router-view-wrapper">
                            <!-- 业务域随空间 remount；个人中心与工作空间隔离，切空间不重载 -->
                            <router-view :key="routerViewKey" />
                        </main>
                    </a-watermark>

                    <AssistantDrawer />

                    <!-- 页脚（会随内容滚动） -->
                    <footer class="layout-footer">
                        <p>© 2026 研发交付平台 · 人和 AI 一起交付</p>
                    </footer>
                </div>
            </div>
        </div>
    </div>
</template>

<script setup>
import { computed, ref, watch } from 'vue';
import HeaderNav from './components/HeaderNav.vue';
import { useRoute, useRouter } from 'vue-router';
import { useWindowSize, useEventListener } from '@vueuse/core'
import { Message } from '@arco-design/web-vue'
import { IconLeft, IconRight } from '@arco-design/web-vue/es/icon'
import token from '@/stores/token'
import app from '@/stores/app'
import API from '@/api'
import { resolveMenuIcon } from '@/utils/menuIcons'
import { useAuthzStore } from '@/stores/authz'
import { resolveMenusForSystem } from '@/utils/perm'
import { usePendingAccessRequests } from '@/composables/usePendingAccessRequests'
import { usePendingExecutionApprovals } from '@/composables/usePendingExecutionApprovals'
import { provideAssistant } from '@/composables/useAssistant'
import AssistantDrawer from '@/components/AssistantDrawer.vue'
import { goCurrentNamespaceMembers, goCurrentNamespaceExecutionApprovals } from '@/utils/namespaceNav'

provideAssistant()

const router = useRouter()
const route = useRoute()
const authzStore = useAuthzStore()
const { refresh: refreshPendingAccess } = usePendingAccessRequests()
const { refresh: refreshPendingExecution } = usePendingExecutionApprovals()

const refreshAuthz = async () => {
    try {
        await authzStore.load(token.value?.namespace_name)
    } catch {
        authzStore.reset()
    }
}

/** 审批人切回页面时刷新待审角标，避免多管理员协作时角标过期 */
useEventListener(document, 'visibilitychange', () => {
    if (document.visibilityState !== 'visible') return
    if (!authzStore.loaded) return
    const tasks = []
    if (authzStore.canReviewAccess()) tasks.push(refreshPendingAccess())
    if (authzStore.canReviewExecution()) tasks.push(refreshPendingExecution())
    if (tasks.length) Promise.all(tasks)
})

const isSidebarCollapsed = ref(false);
const openMenuKeys = ref([]);
const namespaceOptions = ref([])
const namespaceLoading = ref(false)
const namespaceSwitching = ref(false)

const currentSystem = computed(() => {
    return app.value.system_menu.find(item => item.key === app.value.current_system)
})

const showNamespaceSwitcher = computed(() => !!currentSystem.value?.needNamespace)

const currentNamespace = computed(() => token.value?.namespace_name || 'default')

/** 个人中心（ProfileSystem）不受空间隔离：切空间不 remount 页面 */
const PERSONAL_SYSTEMS = new Set(['ProfileSystem'])
const routerViewKey = computed(() => {
  const sys = app.value.current_system || ''
  if (PERSONAL_SYSTEMS.has(sys)) return sys
  return `${sys}:${currentNamespace.value}`
})

const currentNamespaceLabel = computed(() => {
    const hit = namespaceOptions.value.find((item) => item.code === currentNamespace.value)
    return hit?.name || currentNamespace.value
})

const currentSelectMenuItem = computed(() => {
    return currentSystem.value?.current_menu_item || app.value.current_system
})

const loadMyNamespaces = async () => {
    if (!showNamespaceSwitcher.value) return
    try {
        namespaceLoading.value = true
        const resp = await API.mcenter.MyNamespaceList()
        namespaceOptions.value = resp?.items || []
        const current = token.value?.namespace_name || 'default'
        const allowed = namespaceOptions.value.some((item) => item.code === current)
        if (!token.value?.namespace_name) {
            token.value = { ...token.value, namespace_name: 'default' }
        } else if (!allowed && current !== 'default') {
            // 当前空间已不在授权列表中，回退到 default
            await handleNamespaceChange('default')
        }
    } catch {
        namespaceOptions.value = [{ code: 'default', name: 'default' }]
    } finally {
        namespaceLoading.value = false
    }
}

const handleNamespaceChange = async (code) => {
    if (!code || code === currentNamespace.value) return
    try {
        namespaceSwitching.value = true
        const resp = await API.mcenter.ChangeNamespace({ namespace: code })
        token.value = {
            ...token.value,
            ...resp,
            namespace_name: resp?.namespace_name || code,
        }
        await refreshAuthz()
        const pending = authzStore.pendingAccessCount
        if (pending > 0 && authzStore.canReviewAccess()) {
            Message.success(`已切换到空间 ${code}，有 ${pending} 笔权限申请待审批`)
        } else {
            Message.success(`已切换到空间 ${code}`)
        }
    } catch {
        // 错误已由 client 拦截器提示
    } finally {
        namespaceSwitching.value = false
    }
}

const currentMenus = computed(() => {
    const systemKey = app.value.current_system
    const raw =
        app.value.system_menu.find(item => item.key === systemKey)?.menus || []
    // authz 加载后：MenuCatalog 系统直接用 menu_tree；占位域仍用本地
    return resolveMenusForSystem(raw, systemKey, authzStore)
})

const showSidebar = computed(() => currentMenus.value.length > 0)

const syncOpenMenuKeys = () => {
    // 折叠态走弹出 SubMenu：保留 open-keys 会触发 Trigger 连闪，Vue 3.5 下刷屏 slot warn 并卡死页面
    if (isSidebarCollapsed.value) {
        openMenuKeys.value = []
        return
    }
    // 各领域菜单项不多：分组默认全部展开，方便直接点选（与当前可见侧栏一致）
    openMenuKeys.value = (currentMenus.value || [])
        .filter((menu) => menu.children?.length)
        .map((menu) => `${menu.key}__sub`)
}

const toggleSidebar = () => {
    isSidebarCollapsed.value = !isSidebarCollapsed.value;
};

// 侧边栏响应式
const { width } = useWindowSize()
watch(width, (newWidth) => {
    isSidebarCollapsed.value = newWidth < 1200; // 小于1200px时自动折叠
}, { immediate: true });

watch(isSidebarCollapsed, () => {
    syncOpenMenuKeys()
})

watch(
    () => route.fullPath,
    () => {
        const system = route.matched.find((record) => record.meta.system)?.meta.system
        if (typeof system === 'string') {
            app.value.current_system = system
            const menu = app.value.system_menu.find((item) => item.key === system)
            if (menu && route.name) {
                menu.current_menu_item = route.meta.activeMenu || route.name
            }
        }
        syncOpenMenuKeys()
    },
    { immediate: true },
);

watch(
    () => [showNamespaceSwitcher.value, app.value.current_system],
    ([needNs]) => {
        if (needNs) {
            loadMyNamespaces()
        }
        refreshAuthz()
    },
    { immediate: true },
);

watch(currentSelectMenuItem, () => {
    syncOpenMenuKeys()
}, { immediate: true });

watch(
    () => authzStore.menuTree,
    () => {
        syncOpenMenuKeys()
    },
)

const handleSystemChange = (system) => {
    const targetSystem = app.value.system_menu.find((item) => item.key === system)
    let targetRoute = targetSystem?.current_menu_item || system
    if (authzStore.loaded && targetSystem) {
        const visible = resolveMenusForSystem(targetSystem.menus || [], system, authzStore)
        const flat = []
        const walk = (menus = []) => {
            for (const m of menus) {
                if (m.children?.length) walk(m.children)
                else if (m.key) flat.push(m.key)
            }
        }
        walk(visible)
        if (flat.length && !flat.includes(targetRoute)) {
            targetRoute = flat[0]
            targetSystem.current_menu_item = targetRoute
        }
    }
    try {
        router.push({ name: targetRoute })
    } catch (error) {
        console.log('switch system error, %s', error)
        router.push({ name: 'DashboardPage' })
    }
}

// 菜单项被选中
const handleMenuItemClick = (key) => {
    app.value.system_menu.find(item => item.key === app.value.current_system).current_menu_item = key
    router.push({ name: key })
}

const handleUserOption = (option) => {
    switch (option) {
        case 'profile':
            app.value.current_system = 'ProfileSystem'
            router.push({ name: 'ProfilePage' })
            break
        case 'my-authz':
            app.value.current_system = 'ProfileSystem'
            router.push({ name: 'MyAuthzPage' })
            break
        case 'access-request':
            app.value.current_system = 'ProfileSystem'
            router.push({ name: 'AccessRequestList', query: { mine: 'true' } })
            break
        case 'space-review':
            goCurrentNamespaceMembers(router).catch(() => {
                Message.error('打开空间成员失败')
                router.push({ name: 'ProjectList' })
            })
            break
        case 'execution-review':
            goCurrentNamespaceExecutionApprovals(router).catch(() => {
                Message.error('打开执行审批失败')
                router.push({ name: 'ExecutionApprovalList' })
            })
            break
        case 'logout':
            break
    }
}

</script>

<style lang="less" scoped>
/* 基础布局 */
.layout-container {
    min-height: 100vh;
    background-color: var(--brand-page-bg, #f7f8fa);
    position: relative;
    overflow: hidden;
}

/* 顶部导航已抽到 HeaderNav；此处不再定义 .fixed-header，避免样式干扰 */

/* 主内容区 */
.main-content-wrapper {
    display: flex;
    padding-top: 60px;
    height: calc(100vh - 60px);
}

/* 侧边栏 */
.fixed-sidebar {
    position: fixed;
    left: 0;
    top: 60px;
    padding: 12px 8px;
    bottom: 0;
    width: 220px;
    background: var(--brand-sidebar-bg, #fff);
    border-right: 1px solid var(--color-border-2);
    z-index: 90;
    transition: width 0.3s ease;
    display: flex;
    flex-direction: column;

    &.collapsed {
        width: 64px;
    }

    .namespace-switcher {
        flex-shrink: 0;
        padding: 4px 8px 12px;
        margin-bottom: 4px;
        border-bottom: 1px solid var(--color-border-2);

        &.collapsed {
            display: flex;
            justify-content: center;
            padding: 8px 0 12px;
        }

        .namespace-select {
            width: 100%;
        }

        .namespace-collapsed-code {
            display: inline-flex;
            align-items: center;
            justify-content: center;
            width: 28px;
            height: 28px;
            border-radius: 0;
            background: var(--color-fill-2);
            color: var(--color-text-2);
            font-size: 12px;
            font-weight: 600;
            text-transform: uppercase;
        }
    }

    .sidebar-header {
        padding: 16px;
        background-color: var(--color-primary-light-1);
        height: 60px;
        display: flex;
        align-items: center;
        justify-content: center;
        position: relative;

        h3 {
            color: var(--color-text-1);
            font-size: 16px;
            font-weight: 500;
            margin: 0;
            white-space: nowrap;
        }
    }

    .menu-title {
        display: inline-flex;
        align-items: center;
        gap: 8px;
    }

    .menu-badge :deep(.arco-badge-number) {
        position: static;
        transform: none;
        box-shadow: none;
        min-width: 18px;
        height: 18px;
        line-height: 18px;
        font-size: 12px;
    }

    /* 强制修正折叠菜单样式 */
    :deep(.arco-menu) {
        flex: 1;
        min-height: 0;
        height: auto;
        overflow: auto;
        border-right: none;
        background: transparent;

        .arco-menu-item,
        .arco-menu-inline-header {
            border-radius: 0;
        }

        .arco-menu-item.arco-menu-selected,
        .arco-menu-item.arco-menu-selected:hover {
            box-shadow: none !important;
        }

        .arco-menu-item.arco-menu-selected::before,
        .arco-menu-item.arco-menu-selected::after {
            display: none !important;
            content: none !important;
        }

        &.arco-menu-collapsed {
            .arco-menu-item {
                justify-content: center !important;
                padding: 0 12px !important;

                .arco-menu-icon {
                    margin: 0 auto !important;
                }

                .arco-menu-title {
                    display: inline-block;
                    width: 0;
                    overflow: hidden;
                }
            }
        }
    }
}

/* 自定义收缩按钮 */
.collapse-btn-wrapper {
    position: absolute;
    right: -12px;
    top: 50%;
    transform: translateY(-50%);
    z-index: 110;
    width: 24px;
    height: 32px;

    .collapse-btn {
        width: 100%;
        height: 100%;
        display: flex;
        align-items: center;
        justify-content: center;
        background: #fff;
        border: 1px solid var(--color-border-2);
        border-radius: 0;
        padding: 0;
        transition: all 0.2s;
        cursor: pointer;

        // &:hover {
        //   background: var(--color-fill-2);
        //   border-color: var(--color-border-3);
        //   box-shadow: 0 2px 10px rgba(0, 0, 0, 0.2);
        // }

        &> :deep(svg) {
            font-size: 14px;
            color: var(--color-text-2);
        }
    }
}

/* 内容滚动区域（关键修改） */
.scrollable-content {
    flex: 1;
    margin-left: 220px;
    height: 100%;
    overflow-y: auto;
    transition: margin-left 0.3s ease;

    &.expanded {
        margin-left: 64px;
    }

    &.no-sidebar {
        margin-left: 0;
    }

    .content-scroll-wrapper {
        min-height: 100%;
        display: flex;
        flex-direction: column;
    }
}

/* 面包屑 */
.breadcrumb {
    padding: 16px 40px 8px;
    flex-shrink: 0;
}

/* 路由视图容器：全宽内容 + 统一左右留白 */
.router-view-wrapper {
    flex: 1;
    width: 100%;
    padding: 0 40px 32px;
    min-height: calc(100vh - 180px);
    box-sizing: border-box;
}

/* 无侧边栏（如工作台）时没有面包屑，补顶部间距避免贴顶导航 */
.scrollable-content.no-sidebar .router-view-wrapper {
    padding-top: 24px;
}

/* 页脚 */
.layout-footer {
    padding: 16px 40px;
    margin-top: auto;
    /* 关键：使页脚始终在底部 */
    text-align: center;
    color: var(--color-text-3);
    font-size: 12px;
    border-top: 1px solid var(--color-border-2);
    background: var(--brand-page-bg, #f7f8fa);
}

@media (max-width: 768px) {
    .breadcrumb,
    .router-view-wrapper,
    .layout-footer {
        padding-left: 16px;
        padding-right: 16px;
    }
}
</style>