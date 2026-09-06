/** 挂载路径目录树（UX 提示，非真实文件系统） */

const NGINX_MOUNT_TREE = [
  {
    title: '/etc/nginx',
    key: '/etc/nginx',
    children: [
      { title: 'nginx.conf', key: '/etc/nginx/nginx.conf', isLeaf: true },
      { title: 'mime.types', key: '/etc/nginx/mime.types', isLeaf: true },
      { title: 'fastcgi_params', key: '/etc/nginx/fastcgi_params', isLeaf: true },
      {
        title: 'conf.d',
        key: '/etc/nginx/conf.d',
        children: [
          { title: 'default.conf', key: '/etc/nginx/conf.d/default.conf', isLeaf: true },
          { title: 'upstream.conf', key: '/etc/nginx/conf.d/upstream.conf', isLeaf: true },
          { title: 'ssl.conf', key: '/etc/nginx/conf.d/ssl.conf', isLeaf: true },
        ],
      },
      {
        title: 'snippets',
        key: '/etc/nginx/snippets',
        children: [
          { title: 'ssl.conf', key: '/etc/nginx/snippets/ssl.conf', isLeaf: true },
          { title: 'proxy.conf', key: '/etc/nginx/snippets/proxy.conf', isLeaf: true },
        ],
      },
    ],
  },
]

const DEFAULT_MOUNT_TREE = [
  {
    title: '/etc/app',
    key: '/etc/app',
    children: [
      { title: 'config.yaml', key: '/etc/app/config.yaml', isLeaf: true },
      { title: 'config.json', key: '/etc/app/config.json', isLeaf: true },
      { title: 'application.properties', key: '/etc/app/application.properties', isLeaf: true },
      { title: '.env', key: '/etc/app/.env', isLeaf: true },
      { title: 'logback.xml', key: '/etc/app/logback.xml', isLeaf: true },
    ],
  },
  {
    title: '/opt/app',
    key: '/opt/app',
    children: [
      { title: 'config.yaml', key: '/opt/app/config.yaml', isLeaf: true },
      { title: 'settings.toml', key: '/opt/app/settings.toml', isLeaf: true },
    ],
  },
  {
    title: '/var/lib/app',
    key: '/var/lib/app',
    children: [
      { title: 'config.yaml', key: '/var/lib/app/config.yaml', isLeaf: true },
    ],
  },
]

export function getMountPathTree(format) {
  if (String(format || '') === 'nginx') return NGINX_MOUNT_TREE
  return DEFAULT_MOUNT_TREE
}

/** @param {string} format */
export function getMountPathPresets(format) {
  if (String(format || '') === 'nginx') {
    return [
      { label: '主配置', value: '/etc/nginx/nginx.conf' },
      { label: 'MIME 类型', value: '/etc/nginx/mime.types' },
      { label: '默认站点', value: '/etc/nginx/conf.d/default.conf' },
      { label: '上游定义', value: '/etc/nginx/conf.d/upstream.conf' },
      { label: 'SSL 参数', value: '/etc/nginx/snippets/ssl.conf' },
    ]
  }
  return [
    { label: '应用 YAML', value: '/etc/app/config.yaml' },
    { label: '应用 JSON', value: '/etc/app/config.json' },
    { label: '环境变量文件', value: '/etc/app/.env' },
    { label: '日志配置', value: '/etc/app/logback.xml' },
    { label: '服务属性', value: '/etc/app/application.properties' },
  ]
}
