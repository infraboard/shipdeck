# 空间 AI 资源中心

> **状态**：**已落地**（P0～P13，2026-09）。本文为设计说明与语义依据。
> **冻结**：空间中央托管；MCP 接入后自然语言检索/安装；规范按作业角色分发；**角色基线（通用）+ 空间覆盖（专用），空间赢**；不把正文写入 IAM `Role`。  
> **上位**：产品说明（日常在 IDE 跟 AI 交付；关键时刻人确认）· [AI_INTEGRATION_DESIGN.md](../../docs/AI_INTEGRATION_DESIGN.md)  
> **身份**：[AI_AGENT_AUTHZ_DESIGN.md](./AI_AGENT_AUTHZ_DESIGN.md) · [AI_READER_SETUP.md](./AI_READER_SETUP.md)  
> **接入**：[mcp/MCP.md](./mcp/MCP.md)  
> **对标**：[Tencent teamai-cli](https://github.com/Tencent/teamai-cli)（学资源分层，真源改到空间控制面）

---

## 0. 评估结论（先看这个）

你给的方向 **对，而且比「再做一个 TeamAI CLI」更贴 ShipDeck**：

- 隔离单元用 **项目空间**，不另造 Team / 个人 scope。
- **中央托管**共享资源，而不是再维护一个 Git Team Repo。
- 成员日常 **接上 MCP 之后用自然语言** 搜规范、装套装，而不是学一套 `pull` / `push`。

需要改的不是方向，是三处容易做成玩具的地方：

1. **先有接线，才能自然语言。** MCP / Key 不能靠「让 AI 帮忙装」完成——那是鸡生蛋。第一公里仍在控制台（或无密钥模板），接上之后才进入 NL。
2. **「安装」不是平台写成员磁盘。** 平台不能、也不该远程改 Cursor。正确契约是：平台返回 **安装计划**（写哪些文件、写到哪、哪一版）；**本机 Agent 才是安装器**，人确认后落盘。自然语言是触发器，计划是合同。
3. **不是所有资源都该装到本地。** 行业已经分成两速（见 §1）。规范要钉进工作区才会在「写这段代码」时自动生效；门禁、Runbook、质量报告应该 **每次会话检索**，装一份就会过期。

一句话定调：

> **空间是仓，ShipDeck 是目录，MCP 是检索面，本机 Agent 是安装器。**  
> 中央托管保证全队看到同一份；自然语言保证成员不用学第二套 CLI；**执法（身份、门禁、审批）仍然不在资源文件里。**

---

## 1. 行业在解决什么，最佳实践是什么

「团队希望每个 Agent 按同一套方式干活」在 2025–2026 已经收敛成三类做法，不是一种。

### 1.1 行业三条路

| 路 | 代表 | 真源 | 成员怎么拿到 | 强 | 弱 |
|----|------|------|--------------|----|----|
| **A. 仓内约定文件** | `AGENTS.md`、`.cursor/rules`、`CLAUDE.md`、`.github/copilot-instructions.md` | 业务 Git | clone 即有 | IDE **每轮自动注入**，不依赖 MCP | 跨仓/跨工具碎片化；密钥不能放；改规范要等 PR |
| **B. CLI 同步 harness** | [teamai-cli](https://github.com/Tencent/teamai-cli) | Git Team Repo | `init` / `pull` 写入各工具原生路径 | 多客户端、skills/rules/MCP 一次声明 | 多一个 CLI 和 Team 仓；文档承认解析后的 token **会落盘** |
| **C. 运行时检索** | MCP Tools/Resources、Copilot Space、企业知识 MCP | 平台 / 知识库 | Agent 调工具，本轮进上下文 | 永远新；权限跟身份走 | **不调工具就等于没有规范**；写代码时经常忘了搜 |

TeamAI 自己其实已经拆了三层，这是该学的概念，不是它的 Git 实现：

| TeamAI 概念 | 它要解决的问题 | 落到磁盘了吗 |
|-------------|----------------|--------------|
| Team Execution（skills / rules / MCP） | 每个 Agent **默认**按团队方式工作 | 是，`pull` 写入 `.cursor` / `.claude` |
| Team Context（docs / recall） | 需要时能搜到团队知识 | 检索，不靠全量塞进 rule |
| Team Improvement | session → 新能力 | 我们 v1 不做 |

### 1.2 必须接受的「双速」

Cursor / Claude / Codex 只会 **自动**加载工作区里的规则文件；它们 **不会**在每次写函数前自动把你的 MCP 知识库读一遍。所以：

| 速 | 什么必须这样 | 为什么 |
|----|--------------|--------|
| **钉住（pin）** | 项目 AI 开发规范、代码风格、禁止跳过测试、提交前检查清单 | 不钉进 `AGENTS.md` / `.cursor/rules`，Agent 写代码时根本不会来问 ShipDeck |
| **现取（live）** | Runbook、怎么问门禁、某次失败怎么处理、当前质量红线摘要 | 钉一份就会过期；且已有 Context Pack / 知识条目 |
| **永不发放** | API Key、Secret、个人 PAT | 中央托管身份，本机环境变量 |

TeamAI 用 CLI 同时做了 pin（rules/skills）和 live（recall）。我们用 **一个中央目录 + 两种消费方式**，不要做成「全部 NL 安装」或「全部每次现搜」。

### 1.3 对你方案的判词

| 你的主张 | 判词 |
|----------|------|
| 隔离 = 项目空间 | **采用。** 与现网 Namespace / 不做个人 Agent 一致。 |
| ShipDeck 中央管理共享资源 | **采用。** 真源在控制面，Git 只是可选导出。 |
| 接入后能搜到贡献资源 | **采用，且应作为主路径。** 这是相对 TeamAI 的产品差：身份已经在 MCP 上，检索应免费附带。 |
| 自然语言「安装项目共享资源 / 开发规范」 | **采用，但收口为「套装 + 安装计划」。** 禁止让模型自由发挥写路径。 |
| 核心模型 = 中央托管 + 自然语言 | **采用，补一句：第一公里仍是控制台接线；自然语言是第二公里。** |

不采用的隐含做法：

- 不做 Team Repo 作为真源，也不做 `teamai pull` 的再实现。
- 不把现有 `ai_knowledge` 丢掉另起 Wiki；知识是资源的一种 `kind`。
- 不把身份策略做成「可安装资源」（L3 不能靠 NL 装上）。
- **规范跟作业角色走，不跟 L0～L3 绑死。** 只读 Key 的研发仍要开发规范；档位只决定能调哪些 API，不决定该遵守哪套习惯。

---

## 2. 我们自己的概念模型

不用 Team Repo / Scope / Harness 当产品词。空间里只有这些对象：

```text
平台（ShipDeck）
├── 作业角色基线  audience = all/dev/test/ops     ← 通用：工种习惯，不进 IAM 角色表
│     standard / playbook / 可选 skill
│
项目空间 Namespace                                ← 隔离与消费边界（Key、门禁、知识仍在这）
├── 身份策略、接线契约
└── 空间专用资源                                  ← 覆盖：本项目门禁数字、语言、Runbook
      按同一套 audience 挂载，合并时空间赢
```

### 2.1 词汇表

| 概念 | 含义 | 不是 |
|------|------|------|
| **托管层 owner_scope** | `role` 角色基线（通用）· `namespace` 空间覆盖（专用） | 把正文写进 IAM `Role` 表 |
| **空间** | 租户边界：Key、门禁、知识、空间覆盖都绑在这里 | Team、个人 HOME |
| **空间 AI 资源** | 中央托管的一条可版本化内容 | 随便贴的 Markdown 网盘 |
| **类型 kind** | catalog 枚举：`standard` / `skill` / `playbook` / `knowledge` / `mcp_snippet` | 前端再写一份 OPTIONS |
| **消费 consume** | `live` 现取 · `pin` 钉住 · `both` | 「全部安装」或「全部只搜」 |
| **作业角色 audience** | 这套规范/技能是给谁用的：`dev` / `test` / `ops` / `all` | `ai_reader`、L2、人类 `biz_*` 权限本身 |
| **当前作业角色** | 本机当前钉住的那一套；同时只激活一套，避免规则互殴 | 把三套 rule 全写进 `.cursor/rules` 一起 alwaysApply |
| **套装 bundle** | 一组资源的产品名，如「研发套装」「测试规范」 | 把目录打包 zip 丢给用户 |
| **安装计划** | 按 **客户端 × 作业角色** 展开的文件列表 | 服务端 ssh 写盘、或「你自己看着办」 |
| **项目智能体** | 空间 SA + API Key | CI Agent / 个人 PAT |
| **页内助手** | 用户会话；live 资源按登录者空间角色默认 audience | 不走 MCP 安装计划 |

### 2.2 资源类型（kind，后端 catalog）

| kind | 产品名 | 默认 consume | 典型内容 | 钉到工作区时落点（Cursor 例） |
|------|--------|--------------|----------|-------------------------------|
| `standard` | 项目 AI 规范 | `pin`（建议 `both`） | 按作业角色：提交约定、质量红线、禁止跳过门禁 | `.cursor/rules/shipdeck-{audience}.mdc` |
| `skill` | 项目技能 | `pin` | 该角色可复用的作业步骤 | `.cursor/skills/shipdeck-{audience}-<name>/SKILL.md` |
| `playbook` | 交付提问手册 | `live` | 何时问 ShipDeck、何时回控制台、提问卡 | 可选再 pin 成 rule |
| `knowledge` | 运维知识 | `live` | **复用现网 `ai_knowledge`**，不双写 | 不钉 |
| `mcp_snippet` | 其它 MCP 声明 | 导出 / 少用 pin | 额外 MCP，无密钥 | 仅模板；Key 永不进计划 |

平台内置、空间不可删：

- `playbook` × `all`：ShipDeck 提问手册（何时问平台、何时回控制台）
- `standard` × `all`：全员底线（Key 不进仓、不跳过门禁、高危等人）
- `standard` × `dev` / `test` / `ops`：三份角色规范骨架，空间改正文

### 2.3 和 TeamAI 概念对照（方便评审，不对外用）

| TeamAI | 我们 | 差异 |
|--------|------|------|
| Team Repo | **空间资源中心** | 真源在 DB/控制面，不是 Git |
| `teamai pull` | 自然语言 + **安装计划** | 无第二 CLI；本机 Agent 写盘 |
| Rules | `standard`（pin，**按 audience 分文件**） | 只做交付/协作规范 |
| Skills | `skill`（按 audience） | 不承诺同步 Claude/Qoder/ZCode 全家 |
| 角色/命名空间技能 | **作业角色 audience** | 不新造 RBAC；不跟 L0～L3 混用 |
| Docs / recall | `knowledge` + `playbook` **live 检索** | 已有知识库与 Context Pack |
| MCP yaml | 接线契约 + 可选 `mcp_snippet` | 平台 MCP 钉死；Key 不解析落盘 |
| Session digest | 不做 v1 | 质量画像 / 审计另走 |

### 2.4 作业角色：规范跟谁走

研发、测试、运维要的 **习惯不同**，这是真需求。错误做法是把资源绑在 `ai_reader` / `ai_ops` 上——默认推荐就是只读 Key，那样几乎所有人都只能看到「只读手册」，开发规范反而装不上。

拆成两根轴，冻结：

| 轴 | 回答的问题 | 真源 | 能否 NL 改变 |
|----|------------|------|----------------|
| **作业角色 audience** | 我这轮在以谁的身份干活，该遵守哪套 standard / skill / rule | catalog：`dev` / `test` / `ops` / `all` | 能。说「按测试规范安装 / 切换到运维」即换当前作业角色 |
| **能力档位 purpose** | 这把 Key **允许调用**哪些 API | SA 上的 `ai_*` 角色（L0～L3） | **不能。** 升档走控制台 |

TeamAI 用 skill 命名空间按角色分发 harness；我们学「按角色分发」，不学「角色 = 权限」。

#### 2.4.1 audience 目录（禁止前端写死）

`GET /assistant/catalog` 增加 `ai_audiences`：

| value | 产品名 | 人类空间角色（仅映射，不新造） | 智能体档位（仅 **默认提示**） |
|-------|--------|--------------------------------|------------------------------|
| `all` | 全员 | 任何成员 | 任何 Key |
| `dev` | 研发 | `biz_dev` | `L2` / `L2r` 提示为研发；**L0 仍可声明自己是研发** |
| `test` | 测试 | `biz_test` | `Lt` 提示为测试 |
| `ops` | 运维 | `biz_ops` | `L3` 提示为运维 |

资源字段：`audiences: ["dev"]` 或 `["dev","test"]` 或 `["all"]`。空视为 `all`。

#### 2.4.2 默认怎么猜，NL 怎么覆盖

| 入口 | 默认 audience | 覆盖 |
|------|----------------|------|
| 页内助手 | 登录用户在该空间的 `biz_*`（多个则取并集做 live；pin 不适用） | 用户说「按运维看」 |
| MCP | SA 若是 `ai_tester` → 提示 `test`；`ai_ops` → `ops`；`ai_dev_*` → `dev`；**仅 `ai_reader` → 不猜**，search 列出三套并请人说身份 | 「我是研发，安装研发套装」 |
| 安装计划 | **必须带 audience**（或 bundle 已绑定角色）。缺省时返回 400 + 可选列表，禁止默默把三套全钉上 | |

只读智能体是主推路径，因此 **L0 ≠ 没有规范**。L0 研发装的是 `dev` 的 standard/playbook；写/跑仍 403 或 202，规范里应写「改流水线定义请升 L2 / 回控制台」，而不是把研发规范藏起来。

#### 2.4.3 当前作业角色：同时只激活一套

测试规范说「没有证据不要催发布」，运维规范说「切流量必须等人批后再做」。两套 **alwaysApply** 叠在同一工作区，Agent 会互殴。

因此 pin 的粒度是 **common + 当前一套**：

| 文件（Cursor 例） | 何时存在 |
|--------------------|----------|
| `.cursor/rules/shipdeck-all.mdc` | 任何套装都写 |
| `.cursor/rules/shipdeck-dev.mdc` | 当前作业角色 = 研发 |
| `.cursor/skills/shipdeck-dev-*/` | 同上，仅该角色技能 |

`get_space_ai_apply_plan(audience=test)` 的合同：

1. upsert `shipdeck-all` + `shipdeck-test`（及 test skills）
2. **停用** 其它作业角色文件：`alwaysApply: false` 或从计划列出 `remove`（白名单内的 `shipdeck-dev.mdc` 等）
3. 返回 `active_audience=test`

禁止一次计划写入 `dev+test+ops` 三套 alwaysApply。人要换角色：再说「切换到运维作业」→ 新计划。

live 检索可以返回 `all` + 指定角色 +（可选）其它角色的标题，避免测试同学完全看不见运维手册的存在；**正文默认只展开当前角色 + 全员**。

#### 2.4.4 角色 × 资源画布（空间管理员在控制台看到的）

| | 全员 `all` | 研发 `dev` | 测试 `test` | 运维 `ops` |
|--|------------|------------|-------------|------------|
| standard（rule） | Key 不进仓；不跳过门禁 | 覆盖率/SAST 不过不催发；改 Job 走定义档 | 先看报告与门禁；核验批可跑 | 切流量等人批；值班先看发布会话 |
| playbook | 何时问 ShipDeck | 问失败任务、未覆盖行 | 问质量报告、Lt 能力 | 问发布/实例；高危回控制台 |
| skill（v1 可空） | — | 补测、修门禁失败 | 复跑核验、读报告 | 只描述「提交审批」步骤，不教绕过 |
| knowledge | 通用 Runbook | 构建失败 | 质量红线 | 发布回滚 |

同一 MCP；差别是 **挂在哪条 audience**。表中原则属角色基线，数字与 Runbook 由空间覆盖。

#### 2.4.5 档位不够时规范仍要在

`ops` 的 skill「如何发起切流量」可以对 L0 Key 返回，但正文必须是 **回控制台 / 等人批**，不能写成可执行绕过。工具层继续 403。可选字段 `grant_hint`（非过滤器）：`needs_purpose=L3` 仅用于文案和安装计划里的 warning，**不用于隐藏该角色的 standard**。

### 2.5 资源放哪：角色通用 vs 空间专用

「规范跟角色走，那就不该放空间」——前半对，后半不该推成「整包挂到 IAM 角色上」。

先分清现网两个「角色」：

| | IAM 角色（`biz_dev` 等） | 作业角色 audience |
|--|-------------------------|-------------------|
| 是什么 | **权限包模板**：全局定义、按空间绑定（见 [AUTHZ_DESIGN](../mcenter/AUTHZ_DESIGN.md) §4.1） | **工种**：研发/测试/运维怎么干活 |
| 全局的是 | 定义（各空间看到同一份权限包） | 工种习惯大部分相同 |
| 空间的是 | 绑定（张三在本空间是不是研发） | 本项目的红线、语言、Runbook |

把 Markdown 写进 `Role` 表会把 IAM 和内容搅在一起：空间管理员不能改角色定义（已拍板），于是「本项目覆盖率 80%」要么改不动，要么改了污染所有空间。

#### 2.5.1 行业怎么分层

| 产品 | 通用层 | 项目层 | 冲突 |
|------|--------|--------|------|
| TeamAI | user scope | project scope | 项目覆盖 user |
| Cursor | User Rules | `.cursor/rules` | 项目更贴当前仓 |
| GitHub Copilot | Org / 用户 instructions | `.github/copilot-instructions.md` | 仓级覆盖 |
| ESLint / Checkstyle | shareable config | 仓库 `.eslintrc` | `extends` + 本地覆盖 |
| k8s | ClusterRole | Role | 绑定决定生效范围，内容仍分层 |

共性：**工种默认值向上收，项目特例向下放，消费时合并，近的赢。** 没有把「这个仓库怎么发版」写进 ClusterRole 的。

#### 2.5.2 本方案：两层托管，按角色分发

**采用你说的第二种：角色上绑定通用，项目上管理专用。** 不采用「只放角色」或「只放空间」。

| 层 | `owner_scope` | 谁改 | 写什么 | 例子 |
|----|-------------|------|--------|------|
| **平台 / 角色基线** | `role`（逻辑挂在 `all`/`dev`/`test`/`ops`，**不是** Role.perms） | 平台管理员；空间只读 | 工种通用习惯、ShipDeck 提问方式、禁止跳过门禁的原则 | 「测试先看质量报告」「切流量必须等人批」 |
| **空间覆盖** | `namespace` | 空间管理员 | 本项目数字、语言、服务、Runbook、额外 skill | 「本空间覆盖率 80%」「支付服务回滚看知识条目 X」 |

现网没有独立「组织」租户。公司级「我们测试都比平台更严」v1 **没有落点**——不要假装挂在 `biz_test` 上就能让某客户全空间生效而不影响其它客户。若以后有 Org，插在平台与空间之间，仍按 audience 分发。

接线、Key、质量门禁、`ai_knowledge` **仍在空间**。MCP 从某空间接入，检索 = 角色基线 ∪ 本空间覆盖。

#### 2.5.2a 空间专用还要不要分角色

**要带 `audiences`，不要强制每个空间都建三套。**

空间覆盖和角色基线用 **同一套作业角色**，合并键仍是 `kind + audience + 逻辑名`。否则「本空间覆盖率 80%」会灌进测试和运维的 rule，和「测试先看报告、运维先看发布」叠在一起。

但空间管理员的日常不是填一张 4×N 空表：

| 这条空间资源给谁 | 怎么填 | 其它角色怎么办 |
|------------------|--------|----------------|
| 全项目都要遵守 | `audiences: [all]` | 研发装套装时进 `shipdeck-all.mdc` |
| 只影响一个工种 | `dev` / `test` / `ops` 之一 | 没写的角色 **继续继承基线**，不必建空条目 |
| 研发和测试都要、运维不要 | `[dev, test]` | 运维不合并这条 |

产品默认：新建空间覆盖时 audience 预填 `all`（本项目事实：语言、仓库结构、联系人）。只有「只给某工种」才改成单角色。

**禁止**为了「对齐基线」而在空间里复制三份相同正文。没有覆盖 = 该角色纯用基线，这是空空间也能搜到规范的原因。

```text
安装 audience=dev 时合并：
  shipdeck-all.mdc  = 角色基线 all  ∪  空间 all
  shipdeck-dev.mdc   = 角色基线 dev ∪  空间 dev   （空间赢）
  不读空间 test/ops 覆盖
```

#### 2.5.3 合并规则（冻结）

对同一 `kind + audience + 逻辑名`（如 `standard/dev`）：

1. 先取代码内置，再叠平台覆盖（`namespace=_platform`），再叠空间覆盖。
2. **空间赢**：可覆盖正文，可 `disabled` 关掉某条基线技能（须显式，禁止静默吞掉全员底线里的安全条款）。
3. 全员底线（`all` 的 Key 不进仓、不教绕过审批）空间 **不能删**，只能追加。平台管理员可改基线正文。
4. 安装计划产出仍是 `shipdeck-all.mdc` + `shipdeck-{audience}.mdc`，另按角色 upsert skills；文件内用分段标明来源（平台 / 本空间），避免两个 alwaysApply 文件互相抢。

search 返回带 `scope=role|namespace` 以及 `platform_edited`，成员能看出哪条是项目加的、哪条被平台改过。

#### 2.5.4 控制台落点

- **平台设置**（全局管理员）：`/settings/ai-baselines` 编辑角色基线。不要做进「角色权限」页，避免和 IAM 自定义角色搞混。Org 层 v1 不做。
- **空间 AI / 助手**：只编辑本空间覆盖；列表默认展示「继承自角色」+「本项目」。

空间管理员 **不** 在成员角色绑定里改规范。绑定仍只决定谁是研发；规范内容分层托管。

#### 2.5.5 三种放法为什么淘汰两个

| 做法 | 判词 |
|------|------|
| 只放空间、每项目复制三套工种文 | 工种习惯改一次要碰所有空间；新空间空 |
| 只挂 IAM 角色，空间无覆盖 | 支付线和官网共享同一份「覆盖率」；Runbook 泄漏或无法写项目细节；IAM 角色页被 Markdown 撑爆 |
| **角色基线 + 空间覆盖** | 工种一次改、项目可特化；隔离仍在 Namespace |

---

## 3. 两条公里（产品路径）

```text
第一公里（接线，控制台，一次）
  开通智能体 → 签发自己的 Key → 下载 shipdeck-mcp → 写入客户端 MCP 配置
  成功标志：客户端 Connected，能调 get_my_capabilities

第二公里（资源，IDE 自然语言，日常）
  「这个空间有哪些共享资源」
  「我是研发，安装研发套装」
  「切换到测试作业」
  「按空间规范检查这次改动」
  「发布失败按空间手册处理」
```

第一公里失败，第二公里不存在。工作台仍保留最短接线（现有 `AgentClientSetupPanel`），这不是倒退，是启动器。

成员侧主路径（第二公里）示例：

```text
你：我是研发，安装这个空间的 AI 开发规范

Agent：
  1. 调 search_space_ai_resources（audience=dev，含 all）
  2. 调 get_space_ai_apply_plan（client=cursor, audience=dev）
  3. 展示将写入/停用的文件与版本 → 你确认
  4. 写入 shipdeck-all + shipdeck-dev；停用 test/ops 文件
  5. 提示 Reload；之后写代码按研发规范，不必再搜
```

```text
你：流水线 12 挂了，按空间手册看

Agent：
  调 search + get（live，kind=playbook|knowledge）
  再调 get_context_pack / get_pipeline_task
  不写磁盘
```

---

## 4. 安装计划：让 NL 变得可靠

平台 **不提供** `install_to_disk` 这种假工具（写不了成员电脑）。提供结构化计划，客户端目录来自 `GET /assistant/catalog.agent_clients`，禁止前端写死路径表。

```json
{
  "namespace": "your-space",
  "client": "cursor",
  "audience": "dev",
  "bundle": "role_dev",
  "active_audience": "dev",
  "revision": 4,
  "files": [
    {
      "path": ".cursor/rules/shipdeck-all.mdc",
      "mode": "upsert",
      "content": "...",
      "resource_ids": ["res_standard_all"],
      "revision": 3
    },
    {
      "path": ".cursor/rules/shipdeck-dev.mdc",
      "mode": "upsert",
      "content": "...",
      "resource_ids": ["res_standard_dev"],
      "revision": 4
    },
    {
      "path": ".cursor/rules/shipdeck-test.mdc",
      "mode": "disable",
      "note": "停用其它作业角色，避免规则互殴"
    },
    {
      "path": ".shipdeck/mcp/shipdeck-dev-extra.json",
      "mode": "create_only",
      "note": "额外 MCP 声明；已存在则跳过"
    }
  ],
  "warnings": [
    "不要把 SHIPDECK_API_KEY 写入这些文件",
    "当前 Key 为只读：改流水线定义需升 L2 或回控制台"
  ]
}
```

约束：

- 路径必须是 **工作区相对路径** 白名单（`.cursor/rules/shipdeck-*.mdc`、`.cursor/skills/shipdeck-*`、`AGENTS.md` 等 catalog 落点）。禁止 `~/.ssh`、禁止绝对路径出仓。
- `mode`：`upsert` / `create_only` / `disable`。角色文件名冻结为 `shipdeck-{audience}`，避免 `rules-2.mdc`。
- `consume=live` 的条目不进 `files`；`mcp_snippet` 默认 `create_only`。
- 计划 **不含** API Key。
- 同一套装按 `client × audience` 展开；缺 `audience` 不生成计划（`onboarding` 无角色只装全员除外）。
- 一次计划只激活一个非 `all` 作业角色。

---

## 5. MCP：资源中心的检索面

在现有 shipdeck MCP 上加三个只读工具（名称可在实现时进 catalog 文案，语义冻结）：

| 工具 | 成员怎么说 | 做什么 |
|------|------------|--------|
| `search_space_ai_resources` | 「有哪些共享资源 / 我是测试有哪些规范」 | 按 kind / audience / bundle 列出；默认 `all` + 当前/请求角色 |
| `get_space_ai_resource` | 「把研发规范全文给我」 | 拉一条正文；越权角色仍可读标题，正文按策略可返回（规范不是秘密） |
| `get_space_ai_apply_plan` | 「安装研发套装 / 切换到运维」 | `client` + `audience`（或角色 bundle）→ 安装计划 |

权限：与 `ai.assistant:read` 同级，API Key 默认可调。写资源仍走控制台（管理员），不把「改全队规范」开放给默认 L0。

`get_my_capabilities` 应带：`suggested_audience`（能猜则给）、`ai_audiences` 列表、以及「可以说：我是研发/测试/运维」。

页内助手：live 按登录者 `biz_*` 过滤；**不**对浏览器暴露安装计划。

---

## 6. 控制台：中央管理长什么样

空间 **AI / 助手** Tab 从「只引导接线」扩成两块（仍不新开顶层菜单）：

1. **接线** — 现有项目智能体 + Key + MCP 下载（第一公里）。
2. **空间共享资源** — 列表分「继承自角色基线」（只读）与「本项目」；按作业角色筛。

全局管理员另有 **作业规范** 页（`/settings/ai-baselines`）改角色基线（不要做进 IAM 角色权限页）。Org 层 v1 不插。

编辑页必填 `audiences`（catalog 多选）。复杂编辑走独立页，禁止 Modal 堆 Markdown。

| 动作 | 路由意向 |
|------|--------|
| 编辑默认开发规范 | `/project/:id/ai/resources/:rid/edit` |
| 新建技能 / 手册 | `/project/:id/ai/resources/create` |
| 运维知识 | 仍用现网知识列表；在资源中心显示为 `kind=knowledge` 只读聚合 |

套装 v1 平台预置即可，空间先不必自建套装编辑器：

| bundle | 一句话 | audience | 含什么 |
|-------|--------|----------|--------|
| `role_dev` | 「安装研发套装」 | `dev` | `all` + `dev` 的 standard / playbook / skill |
| `role_test` | 「安装测试套装」 | `test` | `all` + `test` |
| `role_ops` | 「安装运维套装」 | `ops` | `all` + `ops` |
| `onboarding` | 「安装项目共享资源」 | **仍要人指定或猜角色**；猜不到则只装 `all` 并列出三套套装 | 仅全员底线，避免误装错角色 |
| （无） | 「有哪些资源」 | — | 只 search，不写盘 |

身份策略（允许档位）可仍做规范卡上的次要配置，**不要**和资源列表混成一张表。

---

## 7. 和现网怎么接（避免三套知识）

| 现网 | 本方案中的角色 |
|------|----------------|
| `ai_knowledge` | `kind=knowledge`，live；不搬库 |
| Context Pack 注入 Runbook | 失败页 / 发布页继续自动带；IDE 侧也可 search |
| 项目智能体 SA + Key | 第一公里不变 |
| `AgentClientSetupPanel` | 只负责接线；第二公里改由 MCP 工具 |
| `agent_purposes` / 硬禁 | 身份策略，资源中心改不了 |
| `flow/agent` | 无关 |
| 前端 OPTIONS | kind / bundle / consume / **audience** / 落点全部 catalog |

存储：

- 资源表带 `owner_scope`（`role` | `namespace`）+ `kind` `audiences` `consume` `revision` `enabled` `body`。
- `owner_scope=role` 时代码内置不入库；平台改稿写入保留空间 `_platform`。`owner_scope=namespace` 时必填租户空间。
- `knowledge` 行可以是视图（指向 `ai_knowledge_entries`）；项目专用为主。
- 套装先做代码内置 catalog（按角色三套 + onboarding），合并时自动并入角色基线。

---

## 8. 明确不做

- 个人 scope、个人 Agent、PAT 接 MCP。
- TeamAI 式全工具 hooks / packages / session digest / KB 健康仪表。
- 平台解析 Key 写入任何计划或 Git。
- 远程启用/禁用某人 Cursor。
- 用规范文件绕过门禁或审批。
- 让 L0 Key 改全队资源。
- 「一句话安装」却不返回安装计划、让模型自己选路径。
- **把 audience 做成第二套权限。** 看不到运维规范 ≠ 不能调运维 API；反过来 L3 也不自动等于该装运维 rule。
- 一次把三套角色 rule 全部 alwaysApply。
- **把规范正文写进 IAM `Role` 记录。** 角色基线用独立资源、`owner_scope=role`。
- 把 CI Runner、`env_name` 塞进资源中心。

与 TeamAI **共存**：空间若已用 TeamAI 管语言技能，ShipDeck 只托管 **交付相关** 的 `standard` / `playbook` / `knowledge`。用 `POST /ai_resource/export`（或 MCP `export_space_ai_resources`）导出无密钥片段到 Team Repo（路径均在 `shipdeck/`）；不要互相覆盖对方的 skills 目录。

---

## 9. 分期

| 阶段 | 交付 | 怎样算过 |
|------|------|----------|
| **P0 中央目录 + 现取** | **已落地**：角色基线内置；MCP `search_space_ai_resources` / `get_space_ai_resource`；空间 Tab + 列表看出继承 vs 本项目 | 新空间未写规范时，问「我是测试有哪些规范」仍能取到角色基线；空间覆盖后同一逻辑名空间赢 |
| **P1 按角色安装** | **已落地**：`role_*` 套装 + `POST /ai_resource/apply-plan` / MCP `get_space_ai_apply_plan`（基线与覆盖已合并进两个 pin 文件；停用其它作业角色） | 装研发套装后 all+dev 生效；文件内能区分平台段与空间段 |
| **P2 接线与策略** | **已落地**：工作台 MCP JSON 含 `SHIPDECK_CLIENT`（全客户端同一套 env）；`get_my_capabilities.suggested_audience`；空间 `allowed_purposes` 可禁 L3 | L0 研发仍能装 `role_dev`；空间可禁 L3（已有账号不自动吊销） |
| **P3 平台基线 + 按角色 skill** | **已落地**：作业规范页改 `_platform`；内置 skill 按角色安装；Org 层不做 | 平台改稿空间只读继承；装研发套装只 upsert all+dev skill，停用其它工种 skill |
| **P4 live 知识 + 页内角色** | **已落地**：资源中心只读聚合 `ai_knowledge`；页内助手按 `biz_*` 现取提问手册（不暴露安装计划）；L0 Key 安装计划带升档提示 | 搜资源能看到 Runbook；页内助手带对应工种手册；知识不进 pin 文件 |
| **P5 入职套装 + MCP 模板 + grant_hint** | **已落地**：`onboarding` 猜不到角色只装 `all`；`mcp_snippet` 钉到 `.shipdeck/mcp/`（不覆盖用户 MCP JSON）；`grant_hint` 只出 warning | 「安装项目共享资源」不误装工种；snippet 无 Key；L0 计划能看到 L3 hint 但不藏资源 |
| **P6 底线执法 + 检索可见性** | **已落地**：全员底线不能停用/删条款；空间可显式停用其它基线技能；指定工种检索对其它工种只回标题；安装计划带 `revision` | 覆盖 all standard 去掉「门禁」被拒；停用研发 skill 后安装计划 disable 该路径；测试检索能看见运维标题但无正文 |
| **P7 页内角色覆盖** | **已落地**：hints/`按运维看` 覆盖 live 手册；多种 `biz_*` 并集现取；猜不到只挂全员手册 | 研发说「按运维看」手册换成 ops；同时是研发+测试时两套正文都在、运维只给标题 |
| **P8 consume + create_only + Tab** | **已落地**：安装计划尊重 `consume`（live 不钉）；`mcp_snippet` 用 `create_only`；空间 AI Tab 知识跳转与第二公里例句 | 默认 playbook 不再进 rule 文件；重装套装不覆盖已有 snippet；Tab 点知识进知识页 |
| **P9 表单 consume + 列表打磨** | **已落地**：catalog 下发 consumes；空间/平台表单可改消费方式；列表删除收进「更多」；平台底线与设计 JSON 对齐 | 管理员能把手册改成 both 再钉盘；删除不直出操作列 |
| **P10 控制台安装预览** | **已落地**：空间资源列表 Drawer 调 `apply-plan` dry-run；平台列表补消费列；空间 AI Tab 预览露出 consume / 已停用 | 不接 MCP 也能看到将写入的 path、mode、warnings、revision |
| **P11 无密钥导出 + 页内角色芯片** | **已落地**：`POST /ai_resource/export` + MCP `export_space_ai_resources`（`shipdeck/` 路径）；空间列表导出 Drawer；`AssistantDrawer` 作业角色芯片 → `hints.audience` | Team Repo 能拿到无 Key 片段且不撞 TeamAI skills；页内一点「运维」即换手册 |
| **P12 第二公里控制台闭合** | **已落地**：共享 `SpaceAiPlanExportDrawers`；项目 AI Tab 可预览/导出；会话 dry-run 按 L0 露出 `grant_hint`；列表升档标签；平台 CTA 改为「新建基线条目」 | 详情 Tab 不必进管理页也能看安装计划；控制台预览能看到 L3 hint |
| **P13 只读查看 + pin_layouts** | **已落地**：继承基线独立查看页（主操作查看、覆盖次要）；`ai_resource/catalog.pin_layouts` 进前端；表单/计划 Drawer 展示落点；助手芯片不含全员 | 点继承项不再误进可编辑覆盖表；改 DefaultPinLayouts 后 UI 跟着变 |

P0 验证「中央托管 + 能搜」。P1 才验证你说的「自然语言安装」。P2 补第一公里一致性。不要颠倒：没有检索面就做安装，会退回复制粘贴。

---

## 10. 验收

1. **空间覆盖**改一版本项目研发规范 → live 立即空间赢；未 pin 成员下一句即新版。
2. **空空间**仍能搜到角色基线（测试先看报告等），不必先复制三套文。
3. **新成员**接上 MCP → 「我是研发，安装研发套装」→ `shipdeck-all` + `shipdeck-dev`，含基线+覆盖，无 Key。
4. **换角色**「切换到运维」→ 只激活 ops；两套 alwaysApply 不得并存。
5. **L0 研发**能装 `role_dev`；写接口仍失败。
6. **L0** 不能改角色基线或空间资源；改基线须平台管理员，改覆盖须空间管理员。
7. **负例**：安装不带 audience 且猜不出 → `bundle=onboarding` 只 pin 全员底线并列出三套套装，不误装工种。空 bundle 且空 audience 仍拒绝。把规范写进 IAM 角色页 → 产品不提供该入口。

---

## 11. 和产品定调的关系

- **先进**：资源在空间中央，改一处全队下一轮能搜到；不必等 Git PR 同步 harness。
- **强大**：接上之后用自然语言完成「我是谁 / 装哪套 / 按手册办事」；研发、测试、运维各有规范，互不混装。
- **可控**：第一公里身份仍在控制台；安装有白名单计划；门禁与审批不在 Markdown 里。

TeamAI 用 Git + CLI 让 Agent 变齐；我们用 **空间目录 + MCP 检索 + 安装计划** 做同一件事里 **属于交付平台的那一段**。技能市场仍可留给 TeamAI 或各 IDE；ShipDeck 做真源和执法，以及成员已经连上之后那句最省事的话。
