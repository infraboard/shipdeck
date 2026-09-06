/** 应用服务「语言」选项 */
export const SERVICE_LANGUAGE_OPTIONS = [
  { value: 'go', label: 'Go' },
  { value: 'javascript', label: 'JavaScript' },
  { value: 'typescript', label: 'TypeScript' },
  { value: 'java', label: 'Java' },
  { value: 'python', label: 'Python' },
  { value: 'rust', label: 'Rust' },
  { value: 'csharp', label: 'C#' },
  { value: 'cpp', label: 'C / C++' },
  { value: 'php', label: 'PHP' },
  { value: 'ruby', label: 'Ruby' },
  { value: 'kotlin', label: 'Kotlin' },
  { value: 'swift', label: 'Swift' },
  { value: 'scala', label: 'Scala' },
  { value: 'other', label: '其他' },
]

const OTHER = { value: 'other', label: '其他' }

/** 按语言分组的「技术栈」选项 */
export const SERVICE_TECH_STACK_BY_LANGUAGE = {
  go: [
    { value: 'gin', label: 'Gin' },
    { value: 'echo', label: 'Echo' },
    { value: 'fiber', label: 'Fiber' },
    { value: 'kitex', label: 'Kitex' },
    { value: 'mcube', label: 'Mcube' },
    { value: 'go-restful', label: 'go-restful' },
    { value: 'grpc', label: 'gRPC' },
    { value: 'stdlib', label: '标准库' },
    OTHER,
  ],
  javascript: [
    { value: 'node', label: 'Node.js' },
    { value: 'express', label: 'Express' },
    { value: 'koa', label: 'Koa' },
    { value: 'nestjs', label: 'NestJS' },
    { value: 'vue', label: 'Vue' },
    { value: 'react', label: 'React' },
    { value: 'nextjs', label: 'Next.js' },
    { value: 'nuxt', label: 'Nuxt' },
    { value: 'angular', label: 'Angular' },
    OTHER,
  ],
  typescript: [
    { value: 'node', label: 'Node.js' },
    { value: 'express', label: 'Express' },
    { value: 'nestjs', label: 'NestJS' },
    { value: 'vue', label: 'Vue' },
    { value: 'react', label: 'React' },
    { value: 'nextjs', label: 'Next.js' },
    { value: 'nuxt', label: 'Nuxt' },
    { value: 'angular', label: 'Angular' },
    OTHER,
  ],
  java: [
    { value: 'springboot', label: 'Spring Boot' },
    { value: 'springcloud', label: 'Spring Cloud' },
    { value: 'quarkus', label: 'Quarkus' },
    { value: 'micronaut', label: 'Micronaut' },
    OTHER,
  ],
  python: [
    { value: 'django', label: 'Django' },
    { value: 'flask', label: 'Flask' },
    { value: 'fastapi', label: 'FastAPI' },
    { value: 'tornado', label: 'Tornado' },
    OTHER,
  ],
  rust: [
    { value: 'actix', label: 'Actix' },
    { value: 'axum', label: 'Axum' },
    { value: 'rocket', label: 'Rocket' },
    OTHER,
  ],
  csharp: [
    { value: 'aspnet', label: 'ASP.NET Core' },
    { value: 'blazor', label: 'Blazor' },
    OTHER,
  ],
  cpp: [
    { value: 'cmake', label: 'CMake' },
    { value: 'qt', label: 'Qt' },
    OTHER,
  ],
  php: [
    { value: 'laravel', label: 'Laravel' },
    { value: 'symfony', label: 'Symfony' },
    { value: 'thinkphp', label: 'ThinkPHP' },
    OTHER,
  ],
  ruby: [
    { value: 'rails', label: 'Rails' },
    { value: 'sinatra', label: 'Sinatra' },
    OTHER,
  ],
  kotlin: [
    { value: 'ktor', label: 'Ktor' },
    { value: 'springboot', label: 'Spring Boot' },
    OTHER,
  ],
  swift: [
    { value: 'vapor', label: 'Vapor' },
    OTHER,
  ],
  scala: [
    { value: 'play', label: 'Play' },
    { value: 'akka', label: 'Akka' },
    OTHER,
  ],
  other: [OTHER],
}

export function techStackOptions(language) {
  if (!language) return []
  return SERVICE_TECH_STACK_BY_LANGUAGE[language] || [OTHER]
}

export function languageLabel(value) {
  if (!value) return ''
  const hit = SERVICE_LANGUAGE_OPTIONS.find((item) => item.value === value)
  return hit ? hit.label : value
}

export function techStackLabel(language, value) {
  if (!value) return ''
  const hit = techStackOptions(language).find((item) => item.value === value)
  return hit ? hit.label : value
}

export function languageTechLabel(language, techStack) {
  const lang = languageLabel(language)
  const stack = techStackLabel(language, techStack)
  if (lang && stack) return `${lang} · ${stack}`
  return lang || stack || ''
}
