import { useStorage } from '@vueuse/core'

// 顶栏/侧栏结构变更时递增，用于纠正 localStorage 残留导致的选中态冲突
// v35: 资产中心新增「公共设施」入口（FacilityList）
const MENU_SCHEMA_VERSION = 35

const DEFAULT_APP = {
  menu_schema_version: MENU_SCHEMA_VERSION,
  current_system: 'DashBoard',
  system_menu: [
    {
      key: 'DashBoard',
      current_sub_menu: '',
      current_menu_item: 'DashboardPage',
      title: '工作台',
      menus: [],
    },
    {
      key: 'ProjectSystem',
      current_sub_menu: '',
      current_menu_item: 'ProjectList',
      title: '项目管理',
      menus: [
        {
          key: 'ProjectList',
          icon: 'IconFolder',
          title: '项目空间',
        },
      ],
    },
    {
      key: 'ResourceSystem',
      current_sub_menu: '',
      current_menu_item: 'ResourceSearch',
      title: '资产中心',
      menus: [
        {
          key: 'ResourceSearch',
          icon: 'IconSearch',
          title: '资源检索',
          perm: 'ui.cmdb:resource',
        },
        {
          key: 'EnvManage',
          icon: 'IconLocation',
          title: '环境管理',
          perm: 'ui.cmdb:env',
        },
        {
          key: 'FacilityList',
          icon: 'IconCommon',
          title: '公共设施',
          perm: 'ui.cmdb:facility',
        },
        {
          key: 'DomainZoneList',
          icon: 'IconLink',
          title: '域名管理',
          perm: 'ui.cmdb:domain',
        },
        {
          key: 'GatewayList',
          icon: 'IconCloud',
          title: '网关管理',
          perm: 'ui.mdeploy:gateway',
        },
      ],
    },
    {
      key: 'DevelopSystem',
      current_sub_menu: '',
      current_menu_item: 'AppList',
      title: '研发交付',
      needNamespace: true,
      menus: [
        {
          key: 'ReleasePlan',
          icon: 'IconTags',
          title: '发版计划',
          children: [
            {
              key: 'AppList',
              icon: 'IconApps',
              title: '应用管理',
              perm: 'ui.flow:application',
            },
            {
              key: 'ApplicationReleaseList',
              icon: 'IconLayers',
              title: '应用发布',
              perm: 'ui.mdeploy:release',
            },
            {
              key: 'AppArtifactList',
              icon: 'IconArchive',
              title: '应用制品',
              perm: 'ui.flow:artifact',
            },
          ],
        },
        {
          key: 'RuntimeCenter',
          icon: 'IconSend',
          title: '运行中心',
          children: [
            {
              key: 'PipelineTaskList',
              icon: 'IconBranch',
              title: '流水线运行',
              perm: 'ui.flow:pipeline',
            },
            {
              key: 'TaskList',
              icon: 'IconSend',
              title: '任务执行',
              perm: 'ui.flow:task',
            },
            {
              key: 'OperationLogList',
              icon: 'IconStamp',
              title: '操作记录',
              perm: 'ui.flow:event',
            },
          ],
        },
        {
          key: 'OrchestrationConfig',
          icon: 'IconSettings',
          title: '编排配置',
          children: [
            {
              key: 'JobList',
              icon: 'IconCode',
              title: '插件市场',
              perm: 'ui.flow:job',
            },
            {
              key: 'PipelineManage',
              icon: 'IconBranch',
              title: '流水线模板',
              perm: 'ui.flow:template',
            },
            {
              key: 'SecretList',
              icon: 'IconSafe',
              title: '凭证管理',
              perm: 'ui.flow:secret',
            },
          ],
        },
        {
          key: 'AutoTrigger',
          icon: 'IconClockCircle',
          title: '自动触发',
          children: [
            {
              key: 'CronScheduleList',
              icon: 'IconClockCircle',
              title: '定时任务',
              perm: 'ui.flow:crontab',
            },
            {
              key: 'TriggerPolicyList',
              icon: 'IconThunderbolt',
              title: 'Webhook 触发',
              perm: 'ui.flow:trigger',
            },
          ],
        },
        {
          key: 'PlatformCapability',
          icon: 'IconRobot',
          title: '平台能力',
          children: [
            {
              key: 'AgentList',
              icon: 'IconRobot',
              title: 'Agent 管理',
              perm: 'ui.flow:agent',
            },
            {
              key: 'AgentGatewayBoard',
              icon: 'IconDashboard',
              title: 'Agent 接入看板',
              perm: 'ui.flow:agent',
            },
          ],
        },
      ],
    },
    {
      key: 'TestSystem',
      current_sub_menu: '',
      current_menu_item: 'TestApply',
      title: '测试中心',
      hiddenFromTopNav: true,
      needNamespace: true,
      menus: [
        {
          key: 'TestApply',
          icon: 'IconStamp',
          title: '提测申请',
        },
        {
          key: 'TestCase',
          icon: 'IconExperiment',
          title: '测试用例',
        },
        {
          key: 'TestExecution',
          icon: 'IconSend',
          title: '用例执行',
        },
        {
          key: 'DefectManage',
          icon: 'IconBug',
          title: '缺陷管理',
        },
        {
          key: 'TestReport',
          icon: 'IconDashboard',
          title: '测试报告',
        },
      ],
    },
    {
      key: 'SecuritySystem',
      current_sub_menu: '',
      current_menu_item: 'VulnerabilityScan',
      title: '安全合规',
      hiddenFromTopNav: true,
      needNamespace: true,
      menus: [
        {
          key: 'VulnerabilityScan',
          icon: 'IconFindReplace',
          title: '漏洞扫描',
        },
      ],
    },
    {
      key: 'OpsSystem',
      current_sub_menu: '',
      current_menu_item: 'DeployManage',
      title: '运维部署',
      needNamespace: true,
      menus: [
        {
          key: 'DeployManage',
          icon: 'IconLayers',
          title: '服务部署',
          perm: 'ui.mdeploy:deploy',
        },
        {
          key: 'ReleaseProgramList',
          icon: 'IconShareExternal',
          title: '全链路发布',
          perm: 'ui.mdeploy:release',
        },
        {
          key: 'ReleaseSessionList',
          icon: 'IconBranch',
          title: '发布会话',
          perm: 'ui.mdeploy:release',
        },
        {
          key: 'ExecutionApprovalList',
          icon: 'IconSafe',
          title: '执行审批',
          perm: 'ui.mdeploy:release',
        },
        {
          key: 'ConfigBlockManage',
          icon: 'IconStorage',
          title: '公共配置',
          perm: 'ui.mdeploy:config',
        },
        {
          key: 'OpsSecretList',
          icon: 'IconSafe',
          title: '密钥管理',
          perm: 'ui.flow:secret',
        },
      ],
    },
    {
      key: 'SettingsSystem',
      current_sub_menu: '',
      current_menu_item: 'UserList',
      title: '系统设置',
      menus: [
        {
          key: 'UserList',
          icon: 'IconUser',
          title: '用户管理',
          perm: 'ui.settings:user',
        },
        {
          key: 'RoleList',
          icon: 'IconUserGroup',
          title: '角色管理',
          perm: 'ui.settings:role',
        },
        {
          key: 'PolicyList',
          icon: 'IconSafe',
          title: '授权管理',
          perm: 'ui.settings:policy',
        },
        {
          key: 'DeployControl',
          icon: 'IconSafe',
          title: '发布管控',
          perm: 'ui.settings:deploy_control',
        },
        {
          key: 'StorageRetention',
          icon: 'IconStorage',
          title: '数据保留',
          perm: 'ui.settings:sysconfig',
        },
        {
          key: 'ArtifactQualityProfiles',
          icon: 'IconSafe',
          title: '质量门禁',
          perm: 'ui.settings:sysconfig',
        },
        {
          key: 'PlatformAiProvider',
          icon: 'IconRobot',
          title: '模型接入',
          perm: 'ui.settings:sysconfig',
        },
        {
          key: 'PlatformAiBaseline',
          icon: 'IconBook',
          title: '作业规范',
          perm: 'ui.settings:sysconfig',
        },
        {
          key: 'SystemEventList',
          icon: 'IconStamp',
          title: '系统事件',
          perm: 'ui.settings:event',
        },
      ],
    },
    {
      key: 'ProfileSystem',
      current_sub_menu: '',
      current_menu_item: 'ProfilePage',
      title: '个人中心',
      hiddenFromTopNav: true,
      menus: [
        {
          key: 'ProfilePage',
          icon: 'IconUser',
          title: '个人信息',
        },
        {
          key: 'MyAuthzPage',
          icon: 'IconSafe',
          title: '我的权限',
        },
        {
          key: 'AccessRequestList',
          icon: 'IconNotification',
          title: '我的申请',
        },
        {
          key: 'MyFavorites',
          icon: 'IconStar',
          title: '我的收藏',
        },
        {
          key: 'AccessTokenPage',
          icon: 'IconSafe',
          title: '访问令牌',
        },
      ],
    },
  ],
}

function dedupeMenus(menus = []) {
  const seen = new Set()
  const result = []
  for (const menu of menus) {
    if (!menu?.key || seen.has(menu.key)) {
      continue
    }
    seen.add(menu.key)
    result.push({
      ...menu,
      children: menu.children?.length ? dedupeMenus(menu.children) : menu.children,
    })
  }
  return result
}

function collectChildKeys(menus = [], keys = new Set()) {
  for (const menu of menus) {
    if (!menu?.children?.length) continue
    for (const child of menu.children) {
      if (child?.key) keys.add(child.key)
      collectChildKeys([child], keys)
    }
  }
  return keys
}

function mergeMenus(storedMenus = [], defaultMenus = [], options = {}) {
  // 这些 key 只允许出现在子菜单中，顶层残留需清理
  const obsoleteTopLevelKeys = [
    'PipelineTemplate',
    'AppPage',
    'K8sCluster', // 已归入环境公共设施 kind=kubernetes
    'AssetSync', // 已归入环境详情「资产同步」
    'ArtifactManage', // 制品已归入环境详情「部署制品」
    'ReleaseProgramLinkTemplateList', // 链路模板已并入全链路发布页「管理模板」
  ]
  const excludeKeys = new Set(options.excludeKeys || [])
  const nestedKeys = collectChildKeys(defaultMenus)

  const migrated = dedupeMenus(storedMenus)
    .map((menu) => {
      if (obsoleteTopLevelKeys.includes(menu.key) || excludeKeys.has(menu.key)) {
        return null
      }
      // 已挂在默认菜单 children 下的项，不允许再以顶层形式残留
      if (nestedKeys.has(menu.key)) {
        return null
      }
      return {
        ...menu,
        children: menu.children?.length ? dedupeMenus(menu.children) : menu.children,
      }
    })
    .filter(Boolean)

  const menuMap = new Map()
  for (const menu of migrated) {
    menuMap.set(menu.key, menu)
  }

  for (const defaultMenu of defaultMenus) {
    const existing = menuMap.get(defaultMenu.key)
    if (!existing) {
      menuMap.set(defaultMenu.key, {
        ...defaultMenu,
        children: defaultMenu.children?.length
          ? dedupeMenus(defaultMenu.children.map((child) => ({ ...child })))
          : defaultMenu.children,
      })
      continue
    }

    const mergedMenu = {
      ...defaultMenu,
      ...existing,
      title: defaultMenu.title,
      icon: defaultMenu.icon || existing.icon,
      // 权限字段始终以默认菜单为准（schema 变更可生效）
      perm: defaultMenu.perm,
      anyPerm: defaultMenu.anyPerm,
    }
    if (defaultMenu.perm == null) delete mergedMenu.perm
    if (defaultMenu.anyPerm == null) delete mergedMenu.anyPerm
    if (defaultMenu.children?.length) {
      // 子菜单严格对齐默认结构，避免旧分组下的子项（如发版计划里的制品）残留复现
      mergedMenu.children = mergeMenus(existing.children || [], defaultMenu.children, {
        strict: true,
      })
    } else {
      // 默认已是叶子时，丢弃缓存里残留的 children，避免旧分组壳复现
      delete mergedMenu.children
    }
    menuMap.set(defaultMenu.key, mergedMenu)
  }

  const result = []
  const usedKeys = new Set()
  for (const defaultMenu of defaultMenus) {
    if (menuMap.has(defaultMenu.key)) {
      result.push(menuMap.get(defaultMenu.key))
      usedKeys.add(defaultMenu.key)
      menuMap.delete(defaultMenu.key)
    }
  }
  // 仅顶层允许保留未知自定义菜单；子菜单 strict 时不回挂残留
  if (!options.strict) {
    for (const menu of menuMap.values()) {
      if (
        !usedKeys.has(menu.key) &&
        !nestedKeys.has(menu.key) &&
        !obsoleteTopLevelKeys.includes(menu.key) &&
        !excludeKeys.has(menu.key)
      ) {
        result.push(menu)
        usedKeys.add(menu.key)
      }
    }
  }
  return dedupeMenus(result)
}

// 已从顶栏迁走的系统，合并时丢弃，避免 localStorage 残留顶栏入口
const OBSOLETE_SYSTEM_KEYS = ['ArtifactSystem']

// 顶栏可见系统：仅允许这些 key 参与顶栏选中态
const TOP_NAV_SYSTEM_KEYS = DEFAULT_APP.system_menu
  .filter((item) => item.hiddenFromTopNav !== true)
  .map((item) => item.key)

function mergeSystemMenu(storedMenu = []) {
  const storedMap = new Map()
  for (const item of storedMenu) {
    if (!item?.key || OBSOLETE_SYSTEM_KEYS.includes(item.key)) continue
    storedMap.set(item.key, item)
  }

  // 严格按默认顺序重建，丢弃未知系统，强制同步 title / 顶栏可见性
  return DEFAULT_APP.system_menu.map((defaultSystem) => {
    const existing = storedMap.get(defaultSystem.key)
    if (!existing) {
      return {
        ...defaultSystem,
        menus: defaultSystem.menus?.map((menu) => ({ ...menu, children: menu.children?.map((c) => ({ ...c })) })),
      }
    }

    const defaultMenus = defaultSystem.menus || []
    const defaultMenuItem = defaultSystem.current_menu_item
    // 缓存里的 current_menu_item 若已不属于本系统，回退默认，避免顶栏切换路由错乱
    const allowedKeys = new Set()
    const collectKeys = (menus = []) => {
      for (const m of menus) {
        if (m?.key) allowedKeys.add(m.key)
        if (m?.children?.length) collectKeys(m.children)
      }
    }
    collectKeys(defaultMenus)
    if (defaultMenuItem) allowedKeys.add(defaultMenuItem)

    const cachedItem = existing.current_menu_item
    const currentMenuItem = allowedKeys.has(cachedItem) ? cachedItem : defaultMenuItem

    return {
      ...defaultSystem,
      current_sub_menu: existing.current_sub_menu ?? defaultSystem.current_sub_menu,
      current_menu_item: currentMenuItem,
      title: defaultSystem.title,
      menus: defaultMenus.length === 0
        ? []
        : mergeMenus(existing.menus || [], defaultMenus, {
            excludeKeys:
              defaultSystem.key === 'OpsSystem'
                ? ['EnvManage', 'GatewayList', 'OnlineApply', 'DeployControl', 'ReleaseProgramLinkTemplateList']
                : defaultSystem.key === 'DevelopSystem'
                  ? ['ArtifactManage', 'RegistryPage', 'AssetPage']
                  : defaultSystem.key === 'SettingsSystem'
                    ? ['AccessRequestList']
                    : [],
          }),
      hiddenFromTopNav: defaultSystem.hiddenFromTopNav === true,
      needNamespace: defaultSystem.needNamespace === true,
    }
  })
}

function normalizeAppState(state) {
  state.system_menu = mergeSystemMenu(state.system_menu || [])
  state.menu_schema_version = MENU_SCHEMA_VERSION

  if (
    OBSOLETE_SYSTEM_KEYS.includes(state.current_system)
    || !state.system_menu.some((item) => item.key === state.current_system)
  ) {
    state.current_system = 'DevelopSystem'
  }
}

const app = useStorage('app', DEFAULT_APP, localStorage, { mergeDefaults: true })

normalizeAppState(app.value)

export default app
export { TOP_NAV_SYSTEM_KEYS, MENU_SCHEMA_VERSION }
