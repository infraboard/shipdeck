package clusterproxy

import (
	"context"
	"fmt"
	"strings"

	"github.com/infraboard/shipdeck/server/flow/agent"
)

// BindAgentToCluster 幂等地把 agent 绑定到**它所在环境的集群** ✓（A26 ✓，见 docs/OPEN_ITEMS.md ✓）。
//
// 为什么放在本包（归属）✓：`cluster_ref` 的**键名与语义**（`LabelClusterRef` ✓）与
// 「环境 → 集群身份」的解析（`ResolveClusterID` ✓）都在本包 ✓
// ⇒ "集群绑定"只有**一处**实现 ✓。安装路径只**调用**、不自己再算一遍 ✗
// （真实教训：同一条规则两处实现 ⇒ 改了其中一处不生效 ✗，见 delivery-discipline 第 1 条 ✓）。
//
// 为什么要在**组件安装**时做 ✓：集群里有两套互不相识的对象 ✓ ——
//   - 集群设施：由安装**登记** ✓（`RegisterAgentFacility` ✓）；
//   - agent 记录：由 `POST /agent` **创建** ✓（安装**不建/不改** ✗，这是设计而非缺陷 ✓）。
//
// 少了这一步，`resolveAgentForCluster` 永远找不到 agent ✗ ⇒ `Probe` 一律 `ErrUnverifiable` ✓
// ⇒ 集群内地址"无法判定" ✓ ⇒ **拒绝切流** ✓（安全侧正确 ✓，但灰度到不了 ✗，功能缺口 ✓）。
//
// 身份来源**与 agent 自己用的身份同源** ✓：`agentID` 取自
// `shipdeck_agent_key` 的 `metadata.agent_id` ✓ —— 同一个值也渲染进 agent 的
// `application.toml`（`${secret:shipdeck_agent_key.metadata.agent_id}` ✓）
// ⇒ 不存在"绑定了另一个 agent"的可能 ✓（绑错时 agent 自己也连不上 ✓）。
//
// 幂等 ✓：已是目标值就**不写库** ✓（重装是常态 ✓，避免每次安装都 UPDATE 一行 ✓）。
// 只**合并一个键** ✓：agent 上既有标签（`env` / `gateway` / …）一律保留 ✓
// —— 覆盖标签列会把 agent 从原有调度与筛选中摘掉 ✗。
func BindAgentToCluster(ctx context.Context, environmentID, agentID string) (string, error) {
	agentID = strings.TrimSpace(agentID)
	if agentID == "" {
		return "", fmt.Errorf("agent 身份为空（需在凭证密钥的 metadata.agent_id 里给出 ✓），无法绑定集群")
	}

	// **与 Probe 同一个解析** ✓（勿各算一遍 ✗）：环境 → 物理集群身份（`k8s:<host:port>` ✓）
	clusterID, err := ResolveClusterID(ctx, environmentID)
	if err != nil {
		return "", fmt.Errorf("解析环境 %s 的集群身份失败: %w", environmentID, err)
	}

	store := agentStoreForBind()
	ag, err := store.Describe(ctx, agentID)
	if err != nil {
		return "", fmt.Errorf("查询 agent %s 失败: %w", agentID, err)
	}
	if ag == nil {
		return "", fmt.Errorf("agent %s 不存在", agentID)
	}

	labels, changed := planClusterRefBind(ag.Label, clusterID)
	if !changed {
		return fmt.Sprintf("集群绑定已是最新（%s=%s）", LabelClusterRef, clusterID), nil
	}
	if err := store.UpdateLabels(ctx, agentID, labels); err != nil {
		return "", fmt.Errorf("写入 agent %s 的 %s=%s 失败: %w", agentID, LabelClusterRef, clusterID, err)
	}
	return fmt.Sprintf("已绑定集群 %s（label.%s ✓）", clusterID, LabelClusterRef), nil
}

// planClusterRefBind 计算绑定后的**完整**标签集，以及是否需要写库 ✓（纯函数 ✓，可单测 ✓）。
//
// 返回的 map 是**新副本** ✓（不就地改调用方传入的 map ✓ —— agent 的内存对象与
// 缓存里的对象共用同一份 map ✗，就地改会污染缓存 ✓）。
func planClusterRefBind(existing map[string]string, clusterID string) (map[string]string, bool) {
	clusterID = strings.TrimSpace(clusterID)
	if clusterID == "" {
		return nil, false
	}
	if strings.TrimSpace(existing[LabelClusterRef]) == clusterID {
		return nil, false
	}
	out := make(map[string]string, len(existing)+1)
	for k, v := range existing {
		out[k] = v
	}
	out[LabelClusterRef] = clusterID
	return out, true
}

// agentStore 绑定所需的 agent 读写（**单一接缝** ✓：默认走 ioc 服务 ✓，单测注入 ✓）。
type agentStore interface {
	Describe(ctx context.Context, agentID string) (*agent.Agent, error)
	UpdateLabels(ctx context.Context, agentID string, labels map[string]string) error
}

// agentStoreForBind 取 agent 读写实现（仅单测替换 ✓；生产只有一处实现 ✓，不构成两个入口 ✗）。
var agentStoreForBind = defaultAgentStoreForBind

func defaultAgentStoreForBind() agentStore { return iocAgentStore{} }

type iocAgentStore struct{}

func (iocAgentStore) Describe(ctx context.Context, agentID string) (*agent.Agent, error) {
	return agent.GetService().DescribeAgent(ctx, agent.NewDescribeAgentRequestById(agentID))
}

// UpdateLabels 只改**标签一列** ✓。
//
// 其余字段留零值 ⇒ GORM `Updates`（结构体）会**跳过**零值字段 ✓
// ⇒ 不会顺手把 description / enabled / max_running_tasks 清空 ✗
// （这几个字段分别是 string / *bool / *int ✓，零值/ nil 都被跳过 ✓）。
func (iocAgentStore) UpdateLabels(ctx context.Context, agentID string, labels map[string]string) error {
	req := agent.NewUpdateAgentRequest()
	req.DescribeAgentRequest = *agent.NewDescribeAgentRequestById(agentID)
	req.Label = labels
	_, err := agent.GetService().UpdateAgent(ctx, req)
	return err
}
