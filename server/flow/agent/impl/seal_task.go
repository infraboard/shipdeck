package impl

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/infraboard/shipdeck/server/flow/agent"
	"github.com/infraboard/shipdeck/server/flow/secret"
	"github.com/infraboard/shipdeck/server/flow/task"
	"github.com/infraboard/shipdeck/server/mcenter/token"
	"github.com/infraboard/shipdeck/server/mcenter/token/encryption"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
)

// sealSensitiveInputParams 在选定 Agent 后、下发前，用 Agent 绑定的 API Key 公钥密封敏感入参。
// 未绑定 enc_api_key_id 时保持明文（兼容旧 Agent），但仍打标 secret_env_deny_keys（S0）。
func sealSensitiveInputParams(ctx context.Context, agentIns *agent.Agent, in *task.Task) error {
	if agentIns == nil || in == nil {
		return nil
	}
	in.InitEmbeddedFields()

	keys := map[string]struct{}{}
	for k, tmpl := range in.InputParamsTemplate {
		if secret.ContainsSecretRef(tmpl) {
			keys[k] = struct{}{}
		}
	}
	for _, k := range []string{"DEVOPS_RUNTIME_TOKEN", task.InputKeyCallbackToken} {
		if v := strings.TrimSpace(in.InputParams[k]); v != "" {
			keys[k] = struct{}{}
		}
	}
	stampSecretEnvDenyKeys(in, keys)

	keyIDRaw := agentIns.GetEncAPIKeyID()
	if keyIDRaw == "" {
		return nil
	}
	if len(keys) == 0 {
		return nil
	}
	keyID, err := strconv.ParseUint(keyIDRaw, 10, 64)
	if err != nil || keyID == 0 {
		return exception.NewBadRequest("agent metadata.enc_api_key_id 无效: %s", keyIDRaw)
	}

	tk := token.NewToken()
	if err := datasource.DBFromCtx(ctx).Where("id = ?", keyID).First(tk).Error; err != nil {
		return exception.NewBadRequest("agent 绑定的加密 API Key %d 不存在", keyID)
	}
	if tk.CredentialKind() != token.CREDENTIAL_KIND_API_TOKEN {
		return exception.NewBadRequest("agent 绑定的凭证不是 API Key")
	}
	if tk.Status != nil && tk.Status.LockAt != nil {
		return exception.NewBadRequest("agent 绑定的加密 API Key 已吊销")
	}
	profile, err := encryption.ProfileFromToken(tk)
	if err != nil {
		return err
	}
	if !profile.Enabled || profile.PublicKey == nil {
		return exception.NewBadRequest("agent 绑定的 API Key 未启用应用层加密（请先注册公钥）")
	}
	if ready := strings.TrimSpace(agentIns.Metadata[agent.MetaEncReady]); ready != "true" {
		return exception.NewBadRequest(
			"Agent 已绑定加密 API Key，但最近注册未上报加密就绪：请配置 enc_private_key_file 并重启 Agent",
		)
	}
	if reported := strings.TrimSpace(agentIns.Metadata[agent.MetaEncReportedKid]); reported != "" && profile.Kid != "" && reported != profile.Kid {
		return exception.NewBadRequest(
			"Agent 上报 enc_kid=%s 与绑定公钥 kid=%s 不一致，请同步私钥或更新绑定",
			reported, profile.Kid,
		)
	}

	sealed := make(map[string]task.SealedParam, len(keys))
	for k := range keys {
		pt := in.InputParams[k]
		if strings.TrimSpace(pt) == "" {
			continue
		}
		sv, _, err := encryption.SealString(pt, "task_input_param", profile.Kid, profile.PublicKey)
		if err != nil {
			return exception.NewInternalServerError("seal_failed: param %s: %s", k, err.Error())
		}
		sealed[k] = task.SealedParam{Kid: sv.Kid, JWE: sv.JWE}
		in.InputParams[k] = "" // 线上下发不带明文
	}
	if len(sealed) == 0 {
		return nil
	}
	in.InputParamsSealed = sealed
	if agentIns.Metadata == nil {
		agentIns.Metadata = map[string]string{}
	}
	agentIns.Metadata[agent.MetaEncKid] = profile.Kid
	in.LogInfo(fmt.Sprintf("已对 %d 个敏感入参做应用层密封（kid=%s）", len(sealed), profile.Kid))
	return nil
}

func hasUnsealedSecrets(in *task.Task) bool {
	if in == nil {
		return false
	}
	if len(in.InputParamsSealed) > 0 {
		return false
	}
	for _, tmpl := range in.InputParamsTemplate {
		if secret.ContainsSecretRef(tmpl) {
			return true
		}
	}
	for _, k := range []string{"DEVOPS_RUNTIME_TOKEN", task.InputKeyCallbackToken} {
		if strings.TrimSpace(in.InputParams[k]) != "" {
			return true
		}
	}
	return false
}

func stampSecretEnvDenyKeys(in *task.Task, keys map[string]struct{}) {
	if in == nil {
		return
	}
	in.InitEmbeddedFields()
	if len(keys) == 0 {
		delete(in.Extras, "secret_env_deny_keys")
		return
	}
	list := make([]string, 0, len(keys))
	for k := range keys {
		list = append(list, k)
	}
	// stable order
	for i := 0; i < len(list); i++ {
		for j := i + 1; j < len(list); j++ {
			if list[j] < list[i] {
				list[i], list[j] = list[j], list[i]
			}
		}
	}
	in.Extras["secret_env_deny_keys"] = strings.Join(list, ",")
}
