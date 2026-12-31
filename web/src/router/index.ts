import { createRouter, createWebHistory } from 'vue-router'
import FrontendLayout from '@/layout/FrontendLayout.vue'
import BackendLayout from '@/layout/BackendLayout.vue'
import { beforeEach } from './interceptor'

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    {
      path: '/',
      name: 'Frontend',
      redirect: { name: 'ProductPage' },
      component: () => FrontendLayout,
      children: [
        {
          path: 'product',
          name: 'ProductPage',
          component: () => import('@/pages/frontend/ProductPage.vue'),
          meta: { title: '产品' },
        },
        {
          path: 'docs',
          name: 'DocsPage',
          component: () => import('@/pages/frontend/DocsPage.vue'),
          meta: { title: '文档' },
        },
      ],
    },
    {
      path: '/login',
      name: 'LoginPage',
      component: () => import('@/pages/login/LoginPage.vue'),
      meta: { title: '登录' },
    },
    {
      path: '/session-expired',
      name: 'SessionExpiredPage',
      component: () => import('@/pages/login/SessionExpiredPage.vue'),
      meta: {
        title: '登录已过期',
      },
    },
    {
      path: '/service-unavailable',
      name: 'ServiceUnavailablePage',
      component: () => import('@/pages/error/ServiceUnavailablePage.vue'),
      meta: {
        title: '服务暂时不可用',
      },
    },
    // 工作台
    {
      path: '/dashboard',
      name: 'DashBoard',
      redirect: { name: 'DashboardPage' },
      component: BackendLayout,
      meta: {
        title: '工作台',
        system: 'DashBoard',
      },
      children: [
        {
          path: '',
          name: 'DashboardPage',
          component: () => import('@/pages/dashboard/DashboardPage.vue'),
          meta: {
            title: '工作台',
            parentTitle: '工作台',
          },
        },
      ],
    },
    // 项目管理
    {
      path: '/project',
      name: 'ProjectSystem',
      redirect: { name: 'ProjectList' },
      component: BackendLayout,
      meta: {
        title: '项目管理',
        system: 'ProjectSystem',
      },
      children: [
        {
          path: 'list',
          name: 'ProjectList',
          component: () => import('@/pages/project/ProjectList.vue'),
          meta: {
            title: '项目空间',
            parentTitle: '项目管理',
          },
        },
        {
          path: 'create',
          name: 'ProjectCreate',
          component: () => import('@/pages/project/ProjectFormPage.vue'),
          meta: {
            title: '新建空间',
            parentTitle: '项目管理',
            activeMenu: 'ProjectList',
          },
        },
        {
          path: ':id/edit',
          name: 'ProjectEdit',
          component: () => import('@/pages/project/ProjectFormPage.vue'),
          meta: {
            title: '编辑空间',
            parentTitle: '项目管理',
            activeMenu: 'ProjectList',
          },
        },
        {
          path: ':id/release-policy/edit',
          name: 'ProjectReleasePolicyEdit',
          component: () => import('@/pages/project/ProjectReleasePolicyFormPage.vue'),
          meta: {
            title: '发版策略',
            parentTitle: '项目管理',
            activeMenu: 'ProjectList',
          },
        },
        {
          path: ':id/ai/quota/edit',
          name: 'ProjectAiQuotaEdit',
          component: () => import('@/pages/project/ProjectAiQuotaFormPage.vue'),
          meta: {
            title: 'LLM 配额',
            parentTitle: '项目管理',
            activeMenu: 'ProjectList',
          },
        },
        {
          path: ':id/ai/agent-policy/edit',
          name: 'ProjectAiAgentPolicyEdit',
          component: () => import('@/pages/project/ProjectAiAgentPolicyFormPage.vue'),
          meta: {
            title: '智能体档位',
            parentTitle: '项目管理',
            activeMenu: 'ProjectList',
          },
        },
        {
          path: ':id/ai/llm/edit',
          name: 'ProjectAiLlmEdit',
          component: () => import('@/pages/project/ProjectAiLlmFormPage.vue'),
          meta: {
            title: '大模型',
            parentTitle: '项目管理',
            activeMenu: 'ProjectList',
          },
        },
        {
          path: ':id/ai/resources',
          name: 'ProjectAiResourceList',
          component: () => import('@/pages/project/ProjectAiResourceListPage.vue'),
          meta: {
            title: '空间 AI 资源',
            parentTitle: '项目管理',
            activeMenu: 'ProjectList',
          },
        },
        {
          path: ':id/ai/resources/create',
          name: 'ProjectAiResourceCreate',
          component: () => import('@/pages/project/ProjectAiResourceFormPage.vue'),
          meta: {
            title: '覆盖项目规范',
            parentTitle: '项目管理',
            activeMenu: 'ProjectList',
          },
        },
        {
          path: ':id/ai/resources/:rid/view',
          name: 'ProjectAiResourceView',
          component: () => import('@/pages/project/ProjectAiResourceViewPage.vue'),
          meta: {
            title: '查看 AI 资源',
            parentTitle: '项目管理',
            activeMenu: 'ProjectList',
          },
        },
        {
          path: ':id/ai/resources/:rid/edit',
          name: 'ProjectAiResourceEdit',
          component: () => import('@/pages/project/ProjectAiResourceFormPage.vue'),
          meta: {
            title: '编辑项目规范',
            parentTitle: '项目管理',
            activeMenu: 'ProjectList',
          },
        },
        {
          path: ':id/ai/knowledge',
          name: 'ProjectAiKnowledgeList',
          component: () => import('@/pages/project/ProjectAiKnowledgeListPage.vue'),
          meta: {
            title: 'Runbook / 知识',
            parentTitle: '项目管理',
            activeMenu: 'ProjectList',
          },
        },
        {
          path: ':id/ai/knowledge/create',
          name: 'ProjectAiKnowledgeCreate',
          component: () => import('@/pages/project/ProjectAiKnowledgeFormPage.vue'),
          meta: {
            title: '新建 Runbook',
            parentTitle: '项目管理',
            activeMenu: 'ProjectList',
          },
        },
        {
          path: ':id/ai/knowledge/:entryId/edit',
          name: 'ProjectAiKnowledgeEdit',
          component: () => import('@/pages/project/ProjectAiKnowledgeFormPage.vue'),
          meta: {
            title: '编辑 Runbook',
            parentTitle: '项目管理',
            activeMenu: 'ProjectList',
          },
        },
        {
          path: ':id/build-policy/edit',
          name: 'ProjectBuildPolicyEdit',
          component: () => import('@/pages/project/ProjectBuildPolicyFormPage.vue'),
          meta: {
            title: '构建策略',
            parentTitle: '项目管理',
            activeMenu: 'ProjectList',
          },
        },
        {
          path: ':id/quality-policy/edit',
          name: 'ProjectQualityPolicyEdit',
          component: () => import('@/pages/project/ProjectQualityPolicyFormPage.vue'),
          meta: {
            title: '质量门禁',
            parentTitle: '项目管理',
            activeMenu: 'ProjectList',
          },
        },
        {
          path: ':id/credentials',
          name: 'ProjectCredentials',
          redirect: (to) => ({
            name: 'ProjectDetail',
            params: { id: to.params.id },
            query: { ...to.query, tab: 'credentials' },
          }),
          meta: {
            title: '项目凭证',
            parentTitle: '项目管理',
            activeMenu: 'ProjectList',
          },
        },
        {
          path: ':id/service-accounts/create',
          name: 'ServiceAccountCreate',
          component: () => import('@/pages/project/ServiceAccountFormPage.vue'),
          meta: {
            title: '新建服务账号',
            parentTitle: '项目管理',
            activeMenu: 'ProjectList',
          },
        },
        {
          path: ':id/service-accounts/:saId/edit',
          name: 'ServiceAccountEdit',
          component: () => import('@/pages/project/ServiceAccountFormPage.vue'),
          meta: {
            title: '调整服务账号',
            parentTitle: '项目管理',
            activeMenu: 'ProjectList',
          },
        },
        {
          path: ':id/service-accounts/:saId/workload-identities',
          name: 'ServiceAccountWorkloadIdentities',
          component: () => import('@/pages/project/ServiceAccountWorkloadIdentitiesPage.vue'),
          meta: {
            title: 'OIDC 工作负载身份',
            parentTitle: '项目管理',
            activeMenu: 'ProjectList',
          },
        },
        {
          path: ':id/service-accounts/:saId/api-keys/create',
          name: 'ServiceAccountApiKeyCreate',
          component: () => import('@/pages/project/ServiceAccountApiKeyFormPage.vue'),
          meta: {
            title: '创建 API Key',
            parentTitle: '项目管理',
            activeMenu: 'ProjectList',
          },
        },
        {
          path: ':id/service-accounts/:saId/api-keys/:keyId/edit',
          name: 'ServiceAccountApiKeyEdit',
          component: () => import('@/pages/project/ServiceAccountApiKeyFormPage.vue'),
          meta: {
            title: '调整 API Key 能力',
            parentTitle: '项目管理',
            activeMenu: 'ProjectList',
          },
        },
        {
          path: ':id/service-accounts/:saId/api-keys/:keyId',
          name: 'ServiceAccountApiKeyDetail',
          component: () => import('@/pages/project/ServiceAccountApiKeyDetailPage.vue'),
          meta: {
            title: 'API Key 详情',
            parentTitle: '项目管理',
            activeMenu: 'ProjectList',
          },
        },
        {
          path: ':id/service-accounts/:saId/api-keys',
          name: 'ServiceAccountApiKeyList',
          component: () => import('@/pages/project/ServiceAccountApiKeyListPage.vue'),
          meta: {
            title: 'API Key',
            parentTitle: '项目管理',
            activeMenu: 'ProjectList',
          },
        },
        {
          path: ':id',
          name: 'ProjectDetail',
          component: () => import('@/pages/project/ProjectDetailPage.vue'),
          meta: {
            title: '空间详情',
            parentTitle: '项目管理',
            activeMenu: 'ProjectList',
          },
        },
      ],
    },
    // 系统设置
    {
      path: '/settings',
      name: 'SettingsSystem',
      redirect: { name: 'UserList' },
      component: BackendLayout,
      meta: {
        title: '系统设置',
        system: 'SettingsSystem',
      },
      children: [
        {
          path: 'users',
          name: 'UserList',
          component: () => import('@/pages/settings/UserList.vue'),
          meta: {
            title: '用户管理',
            parentTitle: '系统设置',
          },
        },
        {
          path: 'users/create',
          name: 'UserCreate',
          component: () => import('@/pages/settings/UserFormPage.vue'),
          meta: {
            title: '新建用户',
            parentTitle: '系统设置',
            activeMenu: 'UserList',
          },
        },
        {
          path: 'users/:id/edit',
          name: 'UserEdit',
          component: () => import('@/pages/settings/UserFormPage.vue'),
          meta: {
            title: '编辑用户',
            parentTitle: '系统设置',
            activeMenu: 'UserList',
          },
        },
        {
          path: 'users/:id',
          name: 'UserDetail',
          component: () => import('@/pages/settings/UserDetailPage.vue'),
          meta: {
            title: '用户详情',
            parentTitle: '系统设置',
            activeMenu: 'UserList',
          },
        },
        {
          path: 'roles',
          name: 'RoleList',
          component: () => import('@/pages/settings/RoleList.vue'),
          meta: {
            title: '角色管理',
            parentTitle: '系统设置',
          },
        },
        {
          path: 'roles/create',
          name: 'RoleCreate',
          component: () => import('@/pages/settings/RoleFormPage.vue'),
          meta: {
            title: '新建角色',
            parentTitle: '系统设置',
            activeMenu: 'RoleList',
          },
        },
        {
          path: 'roles/:id/edit',
          name: 'RoleEdit',
          component: () => import('@/pages/settings/RoleFormPage.vue'),
          meta: {
            title: '编辑角色',
            parentTitle: '系统设置',
            activeMenu: 'RoleList',
          },
        },
        {
          path: 'roles/:id',
          name: 'RoleDetail',
          component: () => import('@/pages/settings/RoleDetailPage.vue'),
          meta: {
            title: '角色详情',
            parentTitle: '系统设置',
            activeMenu: 'RoleList',
          },
        },
        {
          path: 'policies',
          name: 'PolicyList',
          component: () => import('@/pages/settings/PolicyList.vue'),
          meta: {
            title: '授权管理',
            parentTitle: '系统设置',
          },
        },
        {
          path: 'policies/create',
          name: 'PolicyCreate',
          component: () => import('@/pages/settings/PolicyFormPage.vue'),
          meta: {
            title: '新建授权',
            parentTitle: '系统设置',
            activeMenu: 'PolicyList',
          },
        },
        {
          path: 'policies/:id/edit',
          name: 'PolicyEdit',
          component: () => import('@/pages/settings/PolicyFormPage.vue'),
          meta: {
            title: '编辑授权',
            parentTitle: '系统设置',
            activeMenu: 'PolicyList',
          },
        },
        {
          path: 'policies/:id',
          name: 'PolicyDetail',
          component: () => import('@/pages/settings/PolicyDetailPage.vue'),
          meta: {
            title: '授权详情',
            parentTitle: '系统设置',
            activeMenu: 'PolicyList',
          },
        },
        {
          path: 'storage-retention',
          name: 'StorageRetention',
          component: () => import('@/pages/settings/StorageRetentionPage.vue'),
          meta: {
            title: '数据保留',
            parentTitle: '系统设置',
          },
        },
        {
          path: 'artifact-quality-profiles',
          name: 'ArtifactQualityProfiles',
          component: () => import('@/pages/settings/ArtifactQualityProfilesPage.vue'),
          meta: {
            title: '质量门禁',
            parentTitle: '系统设置',
          },
        },
        {
          path: 'ai-provider',
          name: 'PlatformAiProvider',
          component: () => import('@/pages/settings/PlatformAiProviderPage.vue'),
          meta: {
            title: '模型接入',
            parentTitle: '系统设置',
          },
        },
        {
          path: 'ai-provider/create',
          name: 'PlatformAiProviderCreate',
          component: () => import('@/pages/settings/PlatformAiProviderFormPage.vue'),
          meta: {
            title: '新建接入',
            parentTitle: '模型接入',
          },
        },
        {
          path: 'ai-provider/:id/edit',
          name: 'PlatformAiProviderEdit',
          component: () => import('@/pages/settings/PlatformAiProviderFormPage.vue'),
          meta: {
            title: '编辑接入',
            parentTitle: '模型接入',
          },
        },
        {
          path: 'ai-baselines',
          name: 'PlatformAiBaseline',
          component: () => import('@/pages/settings/PlatformAiBaselineListPage.vue'),
          meta: {
            title: '作业规范',
            parentTitle: '系统设置',
          },
        },
        {
          path: 'ai-baselines/create',
          name: 'PlatformAiBaselineCreate',
          component: () => import('@/pages/settings/PlatformAiBaselineFormPage.vue'),
          meta: {
            title: '新建技能',
            parentTitle: '作业规范',
            activeMenu: 'PlatformAiBaseline',
          },
        },
        {
          path: 'ai-baselines/:id/edit',
          name: 'PlatformAiBaselineEdit',
          component: () => import('@/pages/settings/PlatformAiBaselineFormPage.vue'),
          meta: {
            title: '编辑作业规范',
            parentTitle: '作业规范',
            activeMenu: 'PlatformAiBaseline',
          },
        },
        {
          path: 'system-events',
          name: 'SystemEventList',
          component: () => import('@/pages/settings/SystemEventList.vue'),
          meta: {
            title: '系统事件',
            parentTitle: '系统设置',
          },
        },
        {
          path: 'deploy-control',
          name: 'DeployControl',
          component: () => import('@/pages/settings/DeployControlPage.vue'),
          meta: {
            title: '发布管控',
            parentTitle: '系统设置',
          },
        },
        {
          path: 'deploy-control/policies/create',
          name: 'DeployPolicyCreate',
          component: () => import('@/pages/settings/DeployPolicyFormPage.vue'),
          meta: {
            title: '新建管控策略',
            parentTitle: '发布管控',
            activeMenu: 'DeployControl',
          },
        },
        {
          path: 'deploy-control/policies/:id/edit',
          name: 'DeployPolicyEdit',
          component: () => import('@/pages/settings/DeployPolicyFormPage.vue'),
          meta: {
            title: '编辑管控策略',
            parentTitle: '发布管控',
            activeMenu: 'DeployControl',
          },
        },
        {
          path: 'deploy-control/windows/create',
          name: 'DeployWindowCreate',
          component: () => import('@/pages/settings/DeployWindowFormPage.vue'),
          meta: {
            title: '新建变更窗口',
            parentTitle: '发布管控',
            activeMenu: 'DeployControl',
          },
        },
        {
          path: 'deploy-control/windows/:id/edit',
          name: 'DeployWindowEdit',
          component: () => import('@/pages/settings/DeployWindowFormPage.vue'),
          meta: {
            title: '编辑变更窗口',
            parentTitle: '发布管控',
            activeMenu: 'DeployControl',
          },
        },
        {
          path: 'deploy-control/breakglass/:id',
          name: 'BreakglassEventDetail',
          component: () => import('@/pages/settings/BreakglassEventDetailPage.vue'),
          meta: {
            title: '破窗审阅',
            parentTitle: '发布管控',
            activeMenu: 'DeployControl',
          },
        },
      ],
    },
    // 个人中心
    {
      path: '/profile',
      name: 'ProfileSystem',
      redirect: { name: 'ProfilePage' },
      component: BackendLayout,
      meta: {
        title: '个人中心',
        system: 'ProfileSystem',
      },
      children: [
        {
          path: '',
          name: 'ProfilePage',
          component: () => import('@/pages/profile/ProfilePage.vue'),
          meta: {
            title: '个人信息',
            parentTitle: '个人中心',
          },
        },
        {
          path: 'favorites',
          name: 'MyFavorites',
          component: () => import('@/pages/profile/MyFavoritesPage.vue'),
          meta: {
            title: '我的收藏',
            parentTitle: '个人中心',
          },
        },
        {
          path: 'access-tokens',
          name: 'AccessTokenPage',
          component: () => import('@/pages/profile/AccessTokenPage.vue'),
          meta: {
            title: '访问令牌',
            parentTitle: '个人中心',
          },
        },
        {
          path: 'authz',
          name: 'MyAuthzPage',
          component: () => import('@/pages/profile/MyAuthzPage.vue'),
          meta: {
            title: '我的权限',
            parentTitle: '个人中心',
          },
        },
        {
          path: 'access-requests',
          name: 'AccessRequestList',
          component: () => import('@/pages/profile/AccessRequestList.vue'),
          meta: {
            title: '我的申请',
            parentTitle: '个人中心',
          },
        },
      ],
    },
    // 兼容旧链接：系统设置下的权限申请 → 个人中心
    {
      path: '/settings/access-requests',
      redirect: { name: 'AccessRequestList' },
    },
    // 研发交付
    {
      path: '/develop',
      name: 'DevelopSystem',
      redirect: { name: 'AppList' },
      component: BackendLayout,
      meta: {
        title: '研发交付',
        system: 'DevelopSystem',
      },
      children: [
        {
          path: 'apps',
          name: 'AppList',
          component: () => import('@/pages/develop/AppList.vue'),
          meta: {
            title: '应用管理',
            parentTitle: '发版计划',
          },
        },
        // 兼容旧「版本迭代/应用发布」应用列表入口 → 发版单列表
        {
          path: 'app-release',
          name: 'VersionIteration',
          redirect: { name: 'ApplicationReleaseList' },
        },
        {
          path: 'release-records',
          name: 'ApplicationReleaseList',
          component: () => import('@/pages/develop/ApplicationReleaseListPage.vue'),
          meta: {
            title: '应用发布',
            parentTitle: '发版计划',
          },
        },
        {
          path: 'release-approvals',
          name: 'ApplicationReleaseApprovalList',
          component: () => import('@/pages/develop/ApplicationReleaseApprovalListPage.vue'),
          meta: {
            title: '发版准入待办',
            parentTitle: '发版计划',
          },
        },
        {
          path: 'release-records/create',
          name: 'ApplicationReleaseCreate',
          component: () => import('@/pages/develop/ApplicationReleaseCreatePage.vue'),
          meta: {
            title: '新建发版单',
            parentTitle: '发版计划',
            activeMenu: 'ApplicationReleaseList',
          },
        },
        {
          path: 'release-records/:id/edit',
          name: 'ApplicationReleaseEdit',
          component: () => import('@/pages/develop/ApplicationReleaseCreatePage.vue'),
          meta: {
            title: '编辑发版草稿',
            parentTitle: '发版计划',
            activeMenu: 'ApplicationReleaseList',
          },
        },
        {
          path: 'release-records/:id',
          name: 'ApplicationReleaseDetail',
          component: () => import('@/pages/develop/ApplicationReleaseDetailPage.vue'),
          meta: {
            title: '发版单详情',
            parentTitle: '发版计划',
            activeMenu: 'ApplicationReleaseList',
          },
        },
        {
          path: 'artifacts',
          name: 'AppArtifactList',
          component: () => import('@/pages/develop/AppArtifactList.vue'),
          meta: {
            title: '应用制品',
            parentTitle: '发版计划',
          },
        },
        {
          path: 'artifacts/analytics',
          name: 'ArtifactAnalytics',
          component: () => import('@/pages/develop/ArtifactAnalyticsPage.vue'),
          meta: {
            title: '质量分析',
            parentTitle: '发版计划',
            activeMenu: 'AppArtifactList',
          },
        },
        {
          path: 'artifacts/plugin-manifests',
          name: 'ArtifactPluginManifest',
          component: () => import('@/pages/develop/ArtifactPluginManifestPage.vue'),
          meta: {
            title: 'Job 插件契约',
            parentTitle: '发版计划',
            activeMenu: 'AppArtifactList',
          },
        },
        {
          path: 'artifacts/sbom-components',
          name: 'ArtifactSBOMSearch',
          component: () => import('@/pages/develop/ArtifactSBOMSearchPage.vue'),
          meta: {
            title: 'SBOM 组件',
            parentTitle: '发版计划',
            activeMenu: 'AppArtifactList',
          },
        },
        {
          path: 'artifacts/security-impact',
          name: 'ArtifactSecurityImpact',
          component: () => import('@/pages/develop/ArtifactSecurityImpactPage.vue'),
          meta: {
            title: '安全影响面',
            parentTitle: '发版计划',
            activeMenu: 'AppArtifactList',
          },
        },
        {
          path: 'artifacts/:id',
          name: 'AppArtifactDetail',
          component: () => import('@/pages/develop/AppArtifactDetailPage.vue'),
          meta: {
            title: '制品详情',
            parentTitle: '发版计划',
            activeMenu: 'AppArtifactList',
          },
        },
        {
          path: 'operation-logs',
          name: 'OperationLogList',
          component: () => import('@/pages/develop/OperationLogList.vue'),
          meta: {
            title: '操作记录',
            parentTitle: '运行中心',
          },
        },
        {
          path: 'apps/create',
          name: 'AppCreate',
          component: () => import('@/pages/develop/AppFormPage.vue'),
          meta: {
            title: '新建应用',
            parentTitle: '发版计划',
            activeMenu: 'AppList',
          },
        },
        {
          path: 'apps/:id/edit',
          name: 'AppEdit',
          component: () => import('@/pages/develop/AppFormPage.vue'),
          meta: {
            title: '编辑应用',
            parentTitle: '发版计划',
            activeMenu: 'AppList',
          },
        },
        {
          path: 'apps/:id/services/create',
          name: 'AppServiceCreate',
          component: () => import('@/pages/develop/AppServiceFormPage.vue'),
          meta: {
            title: '添加服务',
            parentTitle: '发版计划',
            activeMenu: 'AppList',
          },
        },
        {
          path: 'apps/:id/services/:serviceId/edit',
          name: 'AppServiceEdit',
          component: () => import('@/pages/develop/AppServiceFormPage.vue'),
          meta: {
            title: '编辑服务',
            parentTitle: '发版计划',
            activeMenu: 'AppList',
          },
        },
        {
          path: 'apps/:id/services/:serviceId',
          name: 'AppServiceDetail',
          component: () => import('@/pages/develop/AppServiceDetailPage.vue'),
          meta: {
            title: '服务详情',
            parentTitle: '发版计划',
            activeMenu: 'AppList',
          },
        },
        {
          path: 'apps/:id',
          name: 'AppDetail',
          component: () => import('@/pages/develop/AppDetailPage.vue'),
          meta: {
            title: '应用详情',
            parentTitle: '发版计划',
            activeMenu: 'AppList',
          },
        },
        {
          path: 'pipeline',
          name: 'PipelineManage',
          component: () => import('@/pages/develop/PipelineManage.vue'),
          meta: {
            title: '流水线模板',
            parentTitle: '编排配置',
          },
        },
        {
          path: 'pipeline/create',
          name: 'PipelineTemplateCreate',
          component: () => import('@/pages/develop/PipelineTemplateEditorPage.vue'),
          meta: {
            title: '新建流水线模板',
            parentTitle: '编排配置',
            activeMenu: 'PipelineManage',
          },
        },
        {
          path: 'pipeline/:id/edit',
          name: 'PipelineTemplateEdit',
          component: () => import('@/pages/develop/PipelineTemplateEditorPage.vue'),
          meta: {
            title: '编辑流水线模板',
            parentTitle: '编排配置',
            activeMenu: 'PipelineManage',
          },
        },
        {
          path: 'pipeline/:id',
          name: 'PipelineTemplateDetail',
          component: () => import('@/pages/develop/PipelineTemplateDetailPage.vue'),
          meta: {
            title: '流水线模板详情',
            parentTitle: '编排配置',
            activeMenu: 'PipelineManage',
          },
        },
        {
          path: 'pipeline/:templateId/run',
          name: 'PipelineRun',
          component: () => import('@/pages/develop/PipelineRunPage.vue'),
          meta: {
            title: '运行流水线',
            parentTitle: '运行中心',
            activeMenu: 'PipelineTaskList',
          },
        },
        {
          path: 'pipeline-runs',
          name: 'PipelineTaskList',
          component: () => import('@/pages/develop/PipelineTaskListPage.vue'),
          meta: {
            title: '流水线运行',
            parentTitle: '运行中心',
          },
        },
        {
          path: 'pipeline-runs/analytics',
          name: 'PipelineTaskAnalytics',
          component: () => import('@/pages/develop/PipelineTaskAnalyticsPage.vue'),
          meta: {
            title: '流水线运行分析',
            parentTitle: '运行中心',
            activeMenu: 'PipelineTaskList',
          },
        },
        {
          path: 'pipeline-runs/market',
          name: 'PipelineTemplateMarket',
          component: () => import('@/pages/develop/PipelineTemplateMarketPage.vue'),
          meta: {
            title: '选择流水线模板',
            parentTitle: '运行中心',
            activeMenu: 'PipelineTaskList',
          },
        },
        {
          path: 'pipeline-runs/:id',
          name: 'PipelineTaskDetail',
          component: () => import('@/pages/develop/PipelineTaskDetailPage.vue'),
          meta: {
            title: '流水线运行详情',
            parentTitle: '运行中心',
            activeMenu: 'PipelineTaskList',
          },
        },
        {
          path: 'agents',
          name: 'AgentList',
          component: () => import('@/pages/develop/AgentList.vue'),
          meta: {
            title: 'Agent管理',
            parentTitle: '平台能力',
          },
        },
        {
          path: 'agent-gateways',
          name: 'AgentGatewayBoard',
          component: () => import('@/pages/develop/AgentGatewayBoard.vue'),
          meta: {
            title: 'Agent 接入看板',
            parentTitle: '平台能力',
          },
        },
        {
          path: 'agents/create',
          name: 'AgentCreate',
          component: () => import('@/pages/develop/AgentFormPage.vue'),
          meta: {
            title: '新建Agent',
            parentTitle: '平台能力',
            activeMenu: 'AgentList',
          },
        },
        {
          path: 'agents/:id/edit',
          name: 'AgentEdit',
          component: () => import('@/pages/develop/AgentFormPage.vue'),
          meta: {
            title: '编辑Agent',
            parentTitle: '平台能力',
            activeMenu: 'AgentList',
          },
        },
        {
          path: 'agents/:id',
          name: 'AgentDetail',
          component: () => import('@/pages/develop/AgentDetailPage.vue'),
          meta: {
            title: 'Agent详情',
            parentTitle: '平台能力',
            activeMenu: 'AgentList',
          },
        },
        {
          path: 'secrets',
          name: 'SecretList',
          component: () => import('@/pages/develop/SecretList.vue'),
          meta: {
            title: '凭证管理',
            parentTitle: '编排配置',
            secretDomain: 'delivery',
          },
        },
        {
          path: 'secrets/notify-inbox',
          name: 'SecretNotifyInbox',
          component: () => import('@/pages/develop/SecretNotifyInboxPage.vue'),
          meta: {
            title: '密钥通知',
            parentTitle: '编排配置',
            activeMenu: 'SecretList',
            secretDomain: 'delivery',
          },
        },
        {
          path: 'secrets/create',
          name: 'SecretCreate',
          component: () => import('@/pages/develop/SecretFormPage.vue'),
          meta: {
            title: '新建凭证',
            parentTitle: '编排配置',
            activeMenu: 'SecretList',
            secretDomain: 'delivery',
          },
        },
        {
          path: 'secrets/:id/edit',
          name: 'SecretEdit',
          component: () => import('@/pages/develop/SecretFormPage.vue'),
          meta: {
            title: '编辑凭证',
            parentTitle: '编排配置',
            activeMenu: 'SecretList',
            secretDomain: 'delivery',
          },
        },
        {
          path: 'secrets/:id/rotation',
          name: 'SecretRotationEdit',
          component: () => import('@/pages/develop/SecretRotationFormPage.vue'),
          meta: {
            title: '配置轮转',
            parentTitle: '编排配置',
            activeMenu: 'SecretList',
            secretDomain: 'delivery',
          },
        },
        {
          path: 'secrets/:id/access',
          name: 'SecretAccessEdit',
          component: () => import('@/pages/develop/SecretAccessFormPage.vue'),
          meta: {
            title: '访问策略',
            parentTitle: '编排配置',
            activeMenu: 'SecretList',
            secretDomain: 'delivery',
          },
        },
        {
          path: 'secrets/:id/share',
          name: 'SecretShareEdit',
          component: () => import('@/pages/develop/SecretShareFormPage.vue'),
          meta: {
            title: '跨空间共享',
            parentTitle: '编排配置',
            activeMenu: 'SecretList',
            secretDomain: 'delivery',
          },
        },
        {
          path: 'secrets/:id/lifecycle',
          name: 'SecretLifecycleEdit',
          component: () => import('@/pages/develop/SecretLifecycleFormPage.vue'),
          meta: {
            title: '生命周期与责任人',
            parentTitle: '编排配置',
            activeMenu: 'SecretList',
            secretDomain: 'delivery',
          },
        },
        {
          path: 'secrets/:id/versions/:version',
          name: 'SecretVersionDetail',
          component: () => import('@/pages/develop/SecretVersionDetailPage.vue'),
          meta: {
            title: '凭证版本详情',
            parentTitle: '编排配置',
            activeMenu: 'SecretList',
            secretDomain: 'delivery',
          },
        },
        {
          path: 'secrets/:id',
          name: 'SecretDetail',
          component: () => import('@/pages/develop/SecretDetailPage.vue'),
          meta: {
            title: '凭证详情',
            parentTitle: '编排配置',
            activeMenu: 'SecretList',
            secretDomain: 'delivery',
          },
        },
        {
          path: 'jobs',
          name: 'JobList',
          component: () => import('@/pages/develop/JobList.vue'),
          meta: {
            title: '插件市场',
            parentTitle: '编排配置',
          },
        },
        {
          path: 'jobs/handbook',
          name: 'JobPluginHandbook',
          component: () => import('@/pages/develop/JobPluginHandbookPage.vue'),
          meta: {
            title: '插件开发手册',
            parentTitle: '编排配置',
            activeMenu: 'JobList',
          },
        },
        {
          path: 'jobs/create',
          name: 'JobCreate',
          component: () => import('@/pages/develop/JobFormPage.vue'),
          meta: {
            title: '上架插件',
            parentTitle: '编排配置',
            activeMenu: 'JobList',
          },
        },
        {
          path: 'jobs/:id/edit',
          name: 'JobEdit',
          component: () => import('@/pages/develop/JobFormPage.vue'),
          meta: {
            title: '编辑插件',
            parentTitle: '编排配置',
            activeMenu: 'JobList',
          },
        },
        {
          path: 'jobs/:id/debug',
          name: 'JobDebug',
          component: () => import('@/pages/develop/JobDebugPage.vue'),
          meta: {
            title: '调试插件',
            parentTitle: '编排配置',
            activeMenu: 'JobList',
          },
        },
        {
          path: 'jobs/:id',
          name: 'JobDetail',
          component: () => import('@/pages/develop/JobDetailPage.vue'),
          meta: {
            title: '插件详情',
            parentTitle: '编排配置',
            activeMenu: 'JobList',
          },
        },
        {
          path: 'schedules',
          name: 'CronScheduleList',
          component: () => import('@/pages/develop/CronScheduleList.vue'),
          meta: {
            title: '定时任务',
            parentTitle: '自动触发',
          },
        },
        {
          path: 'schedules/create',
          name: 'CronScheduleCreate',
          component: () => import('@/pages/develop/CronScheduleFormPage.vue'),
          meta: {
            title: '新建定时任务',
            parentTitle: '自动触发',
            activeMenu: 'CronScheduleList',
          },
        },
        {
          path: 'schedules/:id/edit',
          name: 'CronScheduleEdit',
          component: () => import('@/pages/develop/CronScheduleFormPage.vue'),
          meta: {
            title: '编辑定时任务',
            parentTitle: '自动触发',
            activeMenu: 'CronScheduleList',
          },
        },
        {
          path: 'schedules/:id',
          name: 'CronScheduleDetail',
          component: () => import('@/pages/develop/CronScheduleDetailPage.vue'),
          meta: {
            title: '定时任务详情',
            parentTitle: '自动触发',
            activeMenu: 'CronScheduleList',
          },
        },
        {
          path: 'triggers',
          name: 'TriggerPolicyList',
          component: () => import('@/pages/develop/TriggerPolicyList.vue'),
          meta: {
            title: 'Webhook 触发',
            parentTitle: '自动触发',
          },
        },
        {
          path: 'triggers/create',
          name: 'TriggerPolicyCreate',
          component: () => import('@/pages/develop/TriggerPolicyFormPage.vue'),
          meta: {
            title: '新建触发策略',
            parentTitle: '自动触发',
            activeMenu: 'TriggerPolicyList',
          },
        },
        {
          path: 'triggers/:id/edit',
          name: 'TriggerPolicyEdit',
          component: () => import('@/pages/develop/TriggerPolicyFormPage.vue'),
          meta: {
            title: '编辑触发策略',
            parentTitle: '自动触发',
            activeMenu: 'TriggerPolicyList',
          },
        },
        {
          path: 'triggers/:id',
          name: 'TriggerPolicyDetail',
          component: () => import('@/pages/develop/TriggerPolicyDetailPage.vue'),
          meta: {
            title: '触发策略详情',
            parentTitle: '自动触发',
            activeMenu: 'TriggerPolicyList',
          },
        },
        {
          path: 'tasks',
          name: 'TaskList',
          component: () => import('@/pages/develop/TaskList.vue'),
          meta: {
            title: '任务执行',
            parentTitle: '运行中心',
          },
        },
        {
          path: 'tasks/analytics',
          name: 'TaskAnalytics',
          component: () => import('@/pages/develop/TaskAnalyticsPage.vue'),
          meta: {
            title: '任务执行分析',
            parentTitle: '运行中心',
            activeMenu: 'TaskList',
          },
        },
        {
          path: 'tasks/:id/rerun',
          name: 'TaskRerun',
          component: () => import('@/pages/develop/TaskRerunPage.vue'),
          meta: {
            title: '重新运行任务',
            parentTitle: '运行中心',
            activeMenu: 'TaskList',
          },
        },
        {
          path: 'tasks/:id',
          name: 'TaskDetail',
          component: () => import('@/pages/develop/TaskDetailPage.vue'),
          meta: {
            title: '任务详情',
            parentTitle: '运行中心',
            activeMenu: 'TaskList',
          },
        },
      ],
    },
    // 资产中心
    {
      path: '/resource',
      name: 'ResourceSystem',
      redirect: { name: 'ResourceSearch' },
      component: BackendLayout,
      meta: {
        title: '资产中心',
        system: 'ResourceSystem',
      },
      children: [
        {
          path: 'resources',
          name: 'ResourceSearch',
          component: () => import('@/pages/ops/ResourceList.vue'),
          meta: {
            title: '资源检索',
            parentTitle: '资产中心',
          },
        },
        {
          path: 'resources/:id',
          name: 'ResourceDetail',
          component: () => import('@/pages/ops/ResourceDetailPage.vue'),
          meta: {
            title: '资源详情',
            parentTitle: '资产中心',
            activeMenu: 'ResourceSearch',
          },
        },
        {
          path: 'environments',
          name: 'EnvManage',
          component: () => import('@/pages/ops/EnvList.vue'),
          meta: {
            title: '环境管理',
            parentTitle: '资产中心',
          },
        },
        {
          path: 'environments/create',
          name: 'EnvCreate',
          component: () => import('@/pages/ops/EnvFormPage.vue'),
          meta: {
            title: '新建环境',
            parentTitle: '资产中心',
            activeMenu: 'EnvManage',
          },
        },
        {
          path: 'environments/:id/edit',
          name: 'EnvEdit',
          component: () => import('@/pages/ops/EnvFormPage.vue'),
          meta: {
            title: '编辑环境',
            parentTitle: '资产中心',
            activeMenu: 'EnvManage',
          },
        },
        {
          path: 'environments/:envId/facilities/create/:kind',
          name: 'FacilityCreate',
          component: () => import('@/pages/ops/FacilityFormPage.vue'),
          meta: {
            title: '新建公共设施',
            parentTitle: '资产中心',
            activeMenu: 'EnvManage',
          },
        },
        {
          path: 'environments/:envId/facilities/:facilityId/edit',
          name: 'FacilityEdit',
          component: () => import('@/pages/ops/FacilityFormPage.vue'),
          meta: {
            title: '编辑公共设施',
            parentTitle: '资产中心',
            activeMenu: 'EnvManage',
          },
        },
        {
          path: 'environments/:envId/deploy-templates/create',
          name: 'DeployTemplateCreate',
          component: () => import('@/pages/ops/DeployTemplateFormPage.vue'),
          meta: {
            title: '新建部署模版',
            parentTitle: '资产中心',
            activeMenu: 'EnvManage',
          },
        },
        {
          path: 'environments/:envId/deploy-templates/:templateId/edit',
          name: 'DeployTemplateEdit',
          component: () => import('@/pages/ops/DeployTemplateFormPage.vue'),
          meta: {
            title: '编辑部署模版',
            parentTitle: '资产中心',
            activeMenu: 'EnvManage',
          },
        },
        {
          path: 'environments/:envId/artifacts/create',
          name: 'ArtifactCreate',
          component: () => import('@/pages/ops/ArtifactCreatePage.vue'),
          meta: {
            title: '补录应用制品',
            parentTitle: '资产中心',
            activeMenu: 'EnvManage',
          },
        },
        {
          path: 'environments/:envId/artifact-retention',
          name: 'ArtifactRetention',
          component: () => import('@/pages/ops/ArtifactRetentionPage.vue'),
          meta: {
            title: '制品清理策略',
            parentTitle: '资产中心',
            activeMenu: 'EnvManage',
          },
        },
        {
          path: 'environments/:envId/artifact-quality-gate',
          name: 'ArtifactQualityGate',
          component: () => import('@/pages/ops/ArtifactQualityGatePage.vue'),
          meta: {
            title: '质量门禁',
            parentTitle: '资产中心',
            activeMenu: 'EnvManage',
          },
        },
        {
          path: 'environments/:id',
          name: 'EnvDetail',
          component: () => import('@/pages/ops/EnvDetailPage.vue'),
          meta: {
            title: '环境详情',
            parentTitle: '资产中心',
            activeMenu: 'EnvManage',
          },
        },
        {
          path: 'gateways',
          name: 'GatewayList',
          component: () => import('@/pages/ops/GatewayListPage.vue'),
          meta: {
            title: '网关管理',
            parentTitle: '资产中心',
          },
        },
        {
          path: 'system-components',
          name: 'SystemComponentList',
          component: () => import('@/pages/ops/SystemComponentListPage.vue'),
          meta: {
            title: '系统组件',
            parentTitle: '资产中心',
          },
        },
        {
          path: 'facilities',
          name: 'FacilityList',
          component: () => import('@/pages/ops/FacilityListPage.vue'),
          meta: {
            title: '公共设施',
            parentTitle: '资产中心',
          },
        },
        {
          path: 'domains',
          name: 'DomainZoneList',
          component: () => import('@/pages/ops/DomainZoneListPage.vue'),
          meta: {
            title: '域名管理',
            parentTitle: '资产中心',
          },
        },
        {
          path: 'domains/create',
          name: 'DomainZoneCreate',
          component: () => import('@/pages/ops/DomainZoneFormPage.vue'),
          meta: {
            title: '纳管 Zone',
            parentTitle: '域名管理',
            activeMenu: 'DomainZoneList',
          },
        },
        {
          path: 'domains/:id',
          name: 'DomainZoneDetail',
          component: () => import('@/pages/ops/DomainZoneDetailPage.vue'),
          meta: {
            title: 'Zone 详情',
            parentTitle: '域名管理',
            activeMenu: 'DomainZoneList',
          },
        },
        {
          path: 'gateways/create',
          name: 'GatewayCreate',
          component: () => import('@/pages/ops/GatewayFormPage.vue'),
          meta: {
            title: '新建网关',
            parentTitle: '网关管理',
            activeMenu: 'GatewayList',
          },
        },
        {
          path: 'gateways/:id/edit',
          name: 'GatewayEdit',
          component: () => import('@/pages/ops/GatewayFormPage.vue'),
          meta: {
            title: '编辑网关',
            parentTitle: '网关管理',
            activeMenu: 'GatewayList',
          },
        },
        {
          path: 'gateways/:id/admit/:ruleId',
          name: 'GatewayAdmitRule',
          component: () => import('@/pages/ops/GatewayAdmitRulePage.vue'),
          meta: {
            title: '规则详情',
            parentTitle: '网关管理',
            activeMenu: 'GatewayList',
          },
        },
        {
          path: 'gateways/:id/admit',
          name: 'GatewayAdmit',
          redirect: (to) => ({
            name: 'GatewayDetail',
            params: { id: to.params.id },
            query: { tab: 'admit' },
          }),
        },
        {
          path: 'gateways/:id',
          name: 'GatewayDetail',
          component: () => import('@/pages/ops/GatewayDetailPage.vue'),
          meta: {
            title: '网关详情',
            parentTitle: '网关管理',
            activeMenu: 'GatewayList',
          },
        },
      ],
    },
    // 运维部署
    {
      path: '/ops',
      name: 'OpsSystem',
      redirect: { name: 'DeployManage' },
      component: BackendLayout,
      meta: {
        title: '运维部署',
        system: 'OpsSystem',
      },
      children: [
        {
          path: 'environments',
          redirect: { name: 'EnvManage' },
        },
        {
          path: 'environments/:rest(.*)',
          redirect: (to) => ({
            path: `/resource/environments/${String(to.params.rest || '').replace(/^\//, '')}`,
          }),
        },
        {
          path: 'gateways',
          redirect: { name: 'GatewayList' },
        },
        {
          path: 'gateways/:rest(.*)',
          redirect: (to) => ({
            path: `/resource/gateways/${String(to.params.rest || '').replace(/^\//, '')}`,
            query: to.query,
          }),
        },
        {
          path: 'deploy-units',
          name: 'DeployManage',
          component: () => import('@/pages/ops/DeployUnitList.vue'),
          meta: {
            title: '服务部署',
            parentTitle: '运维部署',
          },
        },
        {
          path: 'release-sessions',
          name: 'ReleaseSessionList',
          component: () => import('@/pages/ops/ReleaseSessionListPage.vue'),
          meta: {
            title: '发布会话',
            parentTitle: '运维部署',
          },
        },
        {
          path: 'execution-approvals',
          name: 'ExecutionApprovalList',
          component: () => import('@/pages/ops/ExecutionApprovalListPage.vue'),
          meta: {
            title: '执行审批',
            parentTitle: '运维部署',
          },
        },
        {
          path: 'release-sessions/create',
          name: 'ReleaseSessionCreate',
          component: () => import('@/pages/ops/ReleaseSessionCreatePage.vue'),
          meta: {
            title: '新建发布会话',
            parentTitle: '发布会话',
            activeMenu: 'ReleaseSessionList',
          },
        },
        {
          path: 'release-programs',
          name: 'ReleaseProgramList',
          component: () => import('@/pages/ops/ReleaseProgramListPage.vue'),
          meta: {
            title: '全链路发布',
            parentTitle: '运维部署',
          },
        },
        {
          path: 'release-programs/create',
          name: 'ReleaseProgramCreate',
          component: () => import('@/pages/ops/ReleaseProgramCreatePage.vue'),
          meta: {
            title: '新建全链路发布',
            parentTitle: '全链路发布',
            activeMenu: 'ReleaseProgramList',
          },
        },
        {
          path: 'release-programs/:id',
          name: 'ReleaseProgramDetail',
          component: () => import('@/pages/ops/ReleaseProgramDetailPage.vue'),
          meta: {
            title: '全链路发布工作台',
            parentTitle: '全链路发布',
            activeMenu: 'ReleaseProgramList',
          },
        },
        {
          path: 'release-programs/:id/dye',
          name: 'ReleaseProgramDye',
          component: () => import('@/pages/ops/ReleaseProgramDyePage.vue'),
          meta: {
            title: '染色策略',
            parentTitle: '全链路发布',
            activeMenu: 'ReleaseProgramList',
          },
        },
        {
          path: 'release-programs/link-templates',
          name: 'ReleaseProgramLinkTemplateList',
          component: () => import('@/pages/ops/ReleaseProgramLinkTemplateListPage.vue'),
          meta: {
            title: '链路模板',
            parentTitle: '全链路发布',
            activeMenu: 'ReleaseProgramList',
          },
        },
        {
          path: 'release-programs/link-templates/create',
          name: 'ReleaseProgramLinkTemplateCreate',
          component: () => import('@/pages/ops/ReleaseProgramLinkTemplateFormPage.vue'),
          meta: {
            title: '新建链路模板',
            parentTitle: '全链路发布',
            activeMenu: 'ReleaseProgramList',
          },
        },
        {
          path: 'release-programs/link-templates/:id/edit',
          name: 'ReleaseProgramLinkTemplateEdit',
          component: () => import('@/pages/ops/ReleaseProgramLinkTemplateFormPage.vue'),
          meta: {
            title: '编辑链路模板',
            parentTitle: '全链路发布',
            activeMenu: 'ReleaseProgramList',
          },
        },
        {
          path: 'release-sessions/:id',
          name: 'ReleaseSessionDetail',
          component: () => import('@/pages/ops/ReleaseSessionDetailPage.vue'),
          meta: {
            title: '发布会话工作区',
            parentTitle: '发布会话',
            activeMenu: 'ReleaseSessionList',
          },
        },
        {
          path: 'deploy-units/create',
          name: 'DeployUnitCreate',
          component: () => import('@/pages/ops/DeployUnitCreateSelectPage.vue'),
          meta: {
            title: '选择部署方式',
            parentTitle: '服务部署',
            activeMenu: 'DeployManage',
          },
        },
        {
          path: 'deploy-units/create/release-profile',
          redirect: (to) => {
            const sessionType = String(to.query.session_type || '').trim()
            const target = sessionType === 'sequential' ? 'DeployUnitCreateVm' : 'DeployUnitCreateK8s'
            return { name: target, query: to.query }
          },
        },
        {
          path: 'deploy-units/create/k8s',
          name: 'DeployUnitCreateK8s',
          component: () => import('@/pages/ops/DeployUnitReleaseProfileWizardPage.vue'),
          meta: {
            title: '新建 K8s 部署单元',
            parentTitle: '服务部署',
            activeMenu: 'DeployManage',
            createPlatform: 'k8s',
          },
        },
        {
          path: 'deploy-units/create/blue-green',
          redirect: { name: 'DeployUnitCreateK8s', query: { session_type: 'blue_green' } },
        },
        {
          path: 'deploy-units/create/vm',
          name: 'DeployUnitCreateVm',
          component: () => import('@/pages/ops/DeployUnitReleaseProfileWizardPage.vue'),
          meta: {
            title: '新建虚拟机部署单元',
            parentTitle: '服务部署',
            activeMenu: 'DeployManage',
            createPlatform: 'vm',
          },
        },
        {
          path: 'deploy-units/create/lambda',
          name: 'DeployUnitCreateLambda',
          component: () => import('@/pages/ops/DeployUnitFormPage.vue'),
          meta: {
            title: '新建 Lambda 部署单元',
            parentTitle: '服务部署',
            activeMenu: 'DeployManage',
            createType: 'lambda',
          },
        },
        {
          path: 'deploy-units/create/aws-stack',
          name: 'DeployUnitCreateAwsStack',
          component: () => import('@/pages/ops/DeployUnitFormPage.vue'),
          meta: {
            title: '新建 AWS Stack 部署单元',
            parentTitle: '服务部署',
            activeMenu: 'DeployManage',
            createType: 'aws-stack',
          },
        },
        {
          path: 'deploy-units/:id/edit',
          name: 'DeployUnitEdit',
          component: () => import('@/pages/ops/DeployUnitFormPage.vue'),
          meta: {
            title: '编辑部署单元',
            parentTitle: '服务部署',
            activeMenu: 'DeployManage',
          },
        },
        {
          path: 'deploy-units/:id/config-blocks/create',
          name: 'DeployUnitConfigBlockCreate',
          component: () => import('@/pages/ops/ConfigBlockFormPage.vue'),
          meta: {
            title: '新建私有配置',
            parentTitle: '服务部署',
            activeMenu: 'DeployManage',
          },
        },
        {
          path: 'deploy-units/:id/config-blocks/:blockId/edit',
          name: 'DeployUnitConfigBlockEdit',
          component: () => import('@/pages/ops/ConfigBlockFormPage.vue'),
          meta: {
            title: '编辑私有配置',
            parentTitle: '服务部署',
            activeMenu: 'DeployManage',
          },
        },
        {
          path: 'deploy-units/:id/config-copy',
          name: 'ConfigCopy',
          component: () => import('@/pages/ops/ConfigCopyPage.vue'),
          meta: {
            title: '复制已有配置',
            parentTitle: '服务部署',
            activeMenu: 'DeployManage',
          },
        },
        {
          path: 'deploy-units/:id/config-manage',
          name: 'DeployUnitConfigManage',
          component: () => import('@/pages/ops/DeployUnitConfigManagePage.vue'),
          meta: {
            title: '配置管理',
            parentTitle: '服务部署',
            activeMenu: 'DeployManage',
          },
        },
        {
          path: 'service-deploys/:id',
          name: 'ServiceDeployDetail',
          component: () => import('@/pages/ops/ServiceDeployDetailPage.vue'),
          meta: {
            title: '部署记录详情',
            parentTitle: '服务部署',
            activeMenu: 'DeployManage',
          },
        },
        {
          path: 'deploy-units/:id/instances/:instanceId/shell',
          name: 'DeployUnitInstanceShell',
          component: () => import('@/pages/ops/DeployUnitInstanceConsolePage.vue'),
          props: { mode: 'shell' },
          meta: {
            title: '实例终端',
            parentTitle: '部署单元详情',
            activeMenu: 'DeployManage',
          },
        },
        {
          path: 'deploy-units/:id/instances/:instanceId/logs',
          name: 'DeployUnitInstanceLogs',
          component: () => import('@/pages/ops/DeployUnitInstanceConsolePage.vue'),
          props: { mode: 'logs' },
          meta: {
            title: '实例日志',
            parentTitle: '部署单元详情',
            activeMenu: 'DeployManage',
          },
        },
        {
          path: 'deploy-units/:id/workload-config/edit',
          name: 'DeployUnitWorkloadConfigEdit',
          component: () => import('@/pages/ops/DeployUnitWorkloadConfigEditPage.vue'),
          meta: {
            title: '编辑部署配置',
            parentTitle: '部署单元详情',
            activeMenu: 'DeployManage',
          },
        },
        {
          path: 'deploy-units/:id/rollback',
          name: 'DeployUnitRollback',
          component: () => import('@/pages/ops/DeployUnitRollbackPage.vue'),
          meta: {
            title: '回滚到某版',
            parentTitle: '部署单元详情',
            activeMenu: 'DeployManage',
          },
        },
        {
          path: 'deploy-units/:id',
          name: 'DeployUnitDetail',
          component: () => import('@/pages/ops/DeployUnitDetailPage.vue'),
          meta: {
            title: '部署单元详情',
            parentTitle: '服务部署',
            activeMenu: 'DeployManage',
          },
        },
        {
          path: 'config-blocks',
          name: 'ConfigBlockManage',
          component: () => import('@/pages/ops/ConfigBlockList.vue'),
          meta: {
            title: '公共配置',
            parentTitle: '运维部署',
          },
        },
        {
          path: 'config-blocks/create',
          name: 'ConfigBlockCreate',
          component: () => import('@/pages/ops/ConfigBlockFormPage.vue'),
          meta: {
            title: '新建公共配置',
            parentTitle: '公共配置',
            activeMenu: 'ConfigBlockManage',
          },
        },
        {
          path: 'config-blocks/:id/edit',
          name: 'ConfigBlockEdit',
          component: () => import('@/pages/ops/ConfigBlockFormPage.vue'),
          meta: {
            title: '编辑配置块',
            parentTitle: '公共配置',
            activeMenu: 'ConfigBlockManage',
          },
        },
        {
          path: 'config-blocks/:id',
          name: 'ConfigBlockDetail',
          component: () => import('@/pages/ops/ConfigBlockDetailPage.vue'),
          meta: {
            title: '配置块详情',
            parentTitle: '公共配置',
            activeMenu: 'ConfigBlockManage',
          },
        },
        {
          path: 'secrets',
          name: 'OpsSecretList',
          component: () => import('@/pages/develop/SecretList.vue'),
          meta: {
            title: '密钥管理',
            parentTitle: '运维部署',
            secretDomain: 'ops',
          },
        },
        {
          path: 'secrets/notify-inbox',
          name: 'OpsSecretNotifyInbox',
          component: () => import('@/pages/develop/SecretNotifyInboxPage.vue'),
          meta: {
            title: '密钥通知',
            parentTitle: '密钥管理',
            activeMenu: 'OpsSecretList',
            secretDomain: 'ops',
          },
        },
        {
          path: 'secrets/create',
          name: 'OpsSecretCreate',
          component: () => import('@/pages/develop/SecretFormPage.vue'),
          meta: {
            title: '新建密钥',
            parentTitle: '密钥管理',
            activeMenu: 'OpsSecretList',
            secretDomain: 'ops',
          },
        },
        {
          path: 'secrets/:id/edit',
          name: 'OpsSecretEdit',
          component: () => import('@/pages/develop/SecretFormPage.vue'),
          meta: {
            title: '编辑密钥',
            parentTitle: '密钥管理',
            activeMenu: 'OpsSecretList',
            secretDomain: 'ops',
          },
        },
        {
          path: 'secrets/:id/rotation',
          name: 'OpsSecretRotationEdit',
          component: () => import('@/pages/develop/SecretRotationFormPage.vue'),
          meta: {
            title: '配置轮转',
            parentTitle: '密钥管理',
            activeMenu: 'OpsSecretList',
            secretDomain: 'ops',
          },
        },
        {
          path: 'secrets/:id/access',
          name: 'OpsSecretAccessEdit',
          component: () => import('@/pages/develop/SecretAccessFormPage.vue'),
          meta: {
            title: '访问策略',
            parentTitle: '密钥管理',
            activeMenu: 'OpsSecretList',
            secretDomain: 'ops',
          },
        },
        {
          path: 'secrets/:id/share',
          name: 'OpsSecretShareEdit',
          component: () => import('@/pages/develop/SecretShareFormPage.vue'),
          meta: {
            title: '跨空间共享',
            parentTitle: '密钥管理',
            activeMenu: 'OpsSecretList',
            secretDomain: 'ops',
          },
        },
        {
          path: 'secrets/:id/lifecycle',
          name: 'OpsSecretLifecycleEdit',
          component: () => import('@/pages/develop/SecretLifecycleFormPage.vue'),
          meta: {
            title: '生命周期与责任人',
            parentTitle: '密钥管理',
            activeMenu: 'OpsSecretList',
            secretDomain: 'ops',
          },
        },
        {
          path: 'secrets/:id/versions/:version',
          name: 'OpsSecretVersionDetail',
          component: () => import('@/pages/develop/SecretVersionDetailPage.vue'),
          meta: {
            title: '密钥版本详情',
            parentTitle: '密钥管理',
            activeMenu: 'OpsSecretList',
            secretDomain: 'ops',
          },
        },
        {
          path: 'secrets/:id',
          name: 'OpsSecretDetail',
          component: () => import('@/pages/develop/SecretDetailPage.vue'),
          meta: {
            title: '密钥详情',
            parentTitle: '密钥管理',
            activeMenu: 'OpsSecretList',
            secretDomain: 'ops',
          },
        },
      ],
    },
    {
      path: '/:pathMatch(.*)*',
      name: 'NotFoundPage',
      component: () => import('@/pages/error/NotFoundPage.vue'),
      meta: {
        title: '页面不存在',
      },
    },
  ],
})

// 导航守卫
router.beforeEach(beforeEach)
router.afterEach((to) => {
  const page = typeof to.meta.title === 'string' ? to.meta.title : ''
  document.title = page ? `${page} · 研发交付平台` : '研发交付平台'
})

export default router
