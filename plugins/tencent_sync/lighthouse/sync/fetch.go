package sync

import (
	"fmt"

	"github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common"
	"github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/profile"
	lighthouse "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/lighthouse/v20200324"
)

const pageLimit int64 = 100

// ListResult 云侧拉取结果。
// MissingIDs 仅在指定 InstanceIDs 时有意义：请求了但 DescribeInstances 未返回（通常已删除或不存在）。
type ListResult struct {
	Instances  []*lighthouse.Instance
	MissingIDs []string
}

func newLighthouseClient(cfg *Config) (*lighthouse.Client, error) {
	credential := common.NewCredential(cfg.SecretID, cfg.SecretKey)
	cpf := profile.NewClientProfile()
	cpf.HttpProfile.Endpoint = "lighthouse.tencentcloudapi.com"
	client, err := lighthouse.NewClient(credential, cfg.Region, cpf)
	if err != nil {
		return nil, fmt.Errorf("new lighthouse client: %w", err)
	}
	return client, nil
}

// ListInstances 拉取实例：无 InstanceIDs 时分页全量；有则按 ID 精准查询并计算缺失。
func ListInstances(cfg *Config) (*ListResult, error) {
	lg := cfg.Logger()
	client, err := newLighthouseClient(cfg)
	if err != nil {
		return nil, err
	}
	lg.Debug("lighthouse client ready endpoint=lighthouse.tencentcloudapi.com region=%s", cfg.Region)
	if len(cfg.InstanceIDs) == 0 {
		all, err := listAllInstances(client, lg)
		if err != nil {
			return nil, err
		}
		return &ListResult{Instances: all}, nil
	}
	return listInstancesByIDs(client, cfg.InstanceIDs, lg)
}

// listAllInstances 分页拉取当前地域全部轻量实例。
func listAllInstances(client *lighthouse.Client, lg *Log) ([]*lighthouse.Instance, error) {
	var (
		offset int64
		all    []*lighthouse.Instance
	)
	for {
		req := lighthouse.NewDescribeInstancesRequest()
		req.Offset = common.Int64Ptr(offset)
		req.Limit = common.Int64Ptr(pageLimit)

		lg.Debug("DescribeInstances offset=%d limit=%d", offset, pageLimit)
		resp, err := client.DescribeInstances(req)
		if err != nil {
			return nil, fmt.Errorf("DescribeInstances offset=%d: %w", offset, err)
		}
		if resp == nil || resp.Response == nil {
			break
		}
		set := resp.Response.InstanceSet
		all = append(all, set...)

		total := int64(0)
		if resp.Response.TotalCount != nil {
			total = *resp.Response.TotalCount
		}
		lg.Debug("DescribeInstances page ok count=%d total=%d accumulated=%d", len(set), total, len(all))
		offset += int64(len(set))
		if len(set) == 0 || offset >= total {
			break
		}
	}
	return all, nil
}

// listInstancesByIDs 按 InstanceId 批量查询（每次最多 100）；未出现在响应中的记入 MissingIDs。
func listInstancesByIDs(client *lighthouse.Client, ids []string, lg *Log) (*ListResult, error) {
	found := make(map[string]*lighthouse.Instance, len(ids))
	for start := 0; start < len(ids); start += int(pageLimit) {
		end := start + int(pageLimit)
		if end > len(ids) {
			end = len(ids)
		}
		batch := ids[start:end]
		req := lighthouse.NewDescribeInstancesRequest()
		req.InstanceIds = common.StringPtrs(batch)
		req.Limit = common.Int64Ptr(int64(len(batch)))

		lg.Debug("DescribeInstances by_ids batch[%d:%d] size=%d", start, end, len(batch))
		resp, err := client.DescribeInstances(req)
		if err != nil {
			return nil, fmt.Errorf("DescribeInstances instance_ids[%d:%d]: %w", start, end, err)
		}
		if resp == nil || resp.Response == nil {
			continue
		}
		for _, ins := range resp.Response.InstanceSet {
			if ins == nil || ins.InstanceId == nil {
				continue
			}
			id := *ins.InstanceId
			if id != "" {
				found[id] = ins
			}
		}
		lg.Debug("DescribeInstances by_ids batch found=%d", len(resp.Response.InstanceSet))
	}

	instances := make([]*lighthouse.Instance, 0, len(found))
	missing := make([]string, 0)
	for _, id := range ids {
		if ins, ok := found[id]; ok {
			instances = append(instances, ins)
			continue
		}
		missing = append(missing, id)
	}
	return &ListResult{Instances: instances, MissingIDs: missing}, nil
}
