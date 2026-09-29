# 腾讯云域名同步

将腾讯云 **已购域名**（`domain.tencentcloudapi.com`）同步到资源池，并可选拉取 **DNSPod 解析** 写入域名业务面（`POST /domain/zones/apply`）。

与 [lighthouse](../lighthouse/) 同一套 **资源同步规范**：云侧适配只在本插件（**官方 Go SDK**：`domain` + `dnspod`）；平台只做 Upsert / Apply。

> 各产品 SDK 独立版本：`domain` / `dnspod` **没有** lighthouse 的 `v1.3.149`。拉依赖请用 `GOPROXY=https://goproxy.cn,direct`（`proxy.golang.org` 在国内常超时）。

## 行为

1. `DescribeDomainNameList` → `PUT /resource/upsert`  
   - `vendor=tencent` / `type=domain` / `category=tencent_domain`  
   - `external_id` = 云侧 `DomainId`（如 `domain-8bzpdbzq`）
2. （默认）对每个 apex：`DescribeRecordList` → `POST /domain/zones/apply`  
   - 需 `facility_ref`（`kind=dns`）以便自动纳管尚未登记的 Zone  
   - `sync_records=false` 可只盘点域名

精准：`instance_ids` / `domain_names` = apex 列表（如 `mcube.top,mdev.group`）。

## 入参

| 参数 | 必填 | 说明 |
|------|------|------|
| `server_url` | 是* | 平台根地址 |
| `api_token` | 是* | API Token |
| `environment` | 是 | 环境编码 |
| `secret_id` / `secret_key` | 是 | 腾讯云 CAM（`metadata.ak` / `value`） |
| `facility_ref` | 建议 | DNS Facility Id（Apply Zone 用） |
| `region` | 否 | 默认 `ap-guangzhou`（DNSPod） |
| `sync_records` | 否 | 默认 true |
| `instance_ids` | 否 | 只同步这些 apex |
| `dry_run` / `debug` | 否 | |

\* `dry_run=true` 时可省略平台凭证。

## 构建与试跑

```bash
cd plugins/tencent_sync/domain
go test ./...
docker build --pull=false -t tencent_domain_sync:latest .

docker run --rm --network host \
  -e secret_id=AKIDxxxx \
  -e secret_key=xxxx \
  -e environment=prod \
  -e facility_ref=<dns-facility-uuid> \
  -e server_url=http://127.0.0.1:8010 \
  -e api_token=<api_token> \
  tencent_domain_sync:latest
```

Job 定义：[`domain_sync.json`](./domain_sync.json)。导入到**系统空间**并发布；标签须含 `purpose=resource_sync`、`vendor=tencent`、`category=tencent_domain`；`is_public=true`。

## 定时任务（本地联调）

1. 研发交付 → **定时任务** → 新建  
2. 目标类型 **Job**，选「腾讯云域名同步」；Agent 环境选在线标签（如 `local`）  
3. 入参覆盖：`environment`、`facility_ref`、`instance_ids`（可选 apex）  
4. 详情页 **立即触发**；触发记录会带 `task_id` 可跳转任务执行  

与环境「资产同步」共用同一 Job；定时路径会跨域展开 Secret，并按调度所属空间选 Agent。
