package sync

import (
	"fmt"
	"strings"

	"github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common"
	"github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/profile"
	tcdomain "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/domain/v20180808"
	dnspod "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/dnspod/v20210323"
)

type CloudDomain struct {
	DomainID   string
	DomainName string
	BuyStatus  string
	CreateDate string
	ExpireDate string
	AutoRenew  int64
	Tld        string
}

type CloudRecord struct {
	RecordID string
	Name     string
	Type     string
	Value    string
	TTL      uint64
	Line     string
	Status   string
}

func newDomainClient(cfg *Config) (*tcdomain.Client, error) {
	cred := common.NewCredential(cfg.SecretID, cfg.SecretKey)
	cpf := profile.NewClientProfile()
	cpf.HttpProfile.Endpoint = "domain.tencentcloudapi.com"
	// Domain 产品地域可空（与官方样例一致）
	return tcdomain.NewClient(cred, "", cpf)
}

func newDNSPodClient(cfg *Config) (*dnspod.Client, error) {
	cred := common.NewCredential(cfg.SecretID, cfg.SecretKey)
	cpf := profile.NewClientProfile()
	cpf.HttpProfile.Endpoint = "dnspod.tencentcloudapi.com"
	region := cfg.Region
	if region == "" {
		region = "ap-guangzhou"
	}
	return dnspod.NewClient(cred, region, cpf)
}

// ListDomains 调用 Domain 产品 DescribeDomainNameList。
func ListDomains(cfg *Config, filter []string) ([]CloudDomain, error) {
	client, err := newDomainClient(cfg)
	if err != nil {
		return nil, fmt.Errorf("new domain client: %w", err)
	}
	want := map[string]struct{}{}
	for _, n := range filter {
		n = strings.ToLower(strings.TrimSuffix(strings.TrimSpace(n), "."))
		if n != "" {
			want[n] = struct{}{}
		}
	}
	var (
		offset uint64
		limit  uint64 = 100
		all    []CloudDomain
	)
	for {
		req := tcdomain.NewDescribeDomainNameListRequest()
		req.Offset = common.Uint64Ptr(offset)
		req.Limit = common.Uint64Ptr(limit)
		resp, err := client.DescribeDomainNameList(req)
		if err != nil {
			return nil, fmt.Errorf("DescribeDomainNameList offset=%d: %w", offset, err)
		}
		if resp == nil || resp.Response == nil {
			break
		}
		for _, d := range resp.Response.DomainSet {
			if d == nil || d.DomainName == nil {
				continue
			}
			name := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(*d.DomainName), "."))
			if len(want) > 0 {
				if _, ok := want[name]; !ok {
					continue
				}
			}
			item := CloudDomain{DomainName: name}
			if d.DomainId != nil {
				item.DomainID = *d.DomainId
			}
			if d.BuyStatus != nil {
				item.BuyStatus = *d.BuyStatus
			}
			if d.CreationDate != nil {
				item.CreateDate = *d.CreationDate
			}
			if d.ExpirationDate != nil {
				item.ExpireDate = *d.ExpirationDate
			}
			if d.AutoRenew != nil {
				item.AutoRenew = int64(*d.AutoRenew)
			}
			if d.Tld != nil {
				item.Tld = *d.Tld
			}
			all = append(all, item)
		}
		total := uint64(0)
		if resp.Response.TotalCount != nil {
			total = *resp.Response.TotalCount
		}
		offset += uint64(len(resp.Response.DomainSet))
		if len(resp.Response.DomainSet) == 0 || offset >= total {
			break
		}
	}
	return all, nil
}

// ListRecords 调用 DNSPod DescribeRecordList。
func ListRecords(cfg *Config, apex string) ([]CloudRecord, error) {
	apex = strings.ToLower(strings.TrimSuffix(strings.TrimSpace(apex), "."))
	client, err := newDNSPodClient(cfg)
	if err != nil {
		return nil, fmt.Errorf("new dnspod client: %w", err)
	}
	var (
		offset uint64
		limit  uint64 = 100
		all    []CloudRecord
	)
	for {
		req := dnspod.NewDescribeRecordListRequest()
		req.Domain = common.StringPtr(apex)
		req.Offset = common.Uint64Ptr(offset)
		req.Limit = common.Uint64Ptr(limit)
		resp, err := client.DescribeRecordList(req)
		if err != nil {
			// 已购域名但未在 DNSPod 添加解析：按空 Zone 处理，不阻断同步
			if isDNSPodDomainNotExists(err) {
				return []CloudRecord{}, nil
			}
			return nil, fmt.Errorf("DescribeRecordList domain=%s offset=%d: %w", apex, offset, err)
		}
		if resp == nil || resp.Response == nil {
			break
		}
		for _, r := range resp.Response.RecordList {
			if r == nil {
				continue
			}
			item := CloudRecord{}
			if r.RecordId != nil {
				item.RecordID = fmt.Sprintf("%d", *r.RecordId)
			}
			if r.Name != nil {
				item.Name = *r.Name
			}
			if r.Type != nil {
				item.Type = strings.ToUpper(*r.Type)
			}
			if r.Value != nil {
				item.Value = *r.Value
			}
			if r.TTL != nil {
				item.TTL = *r.TTL
			}
			if r.Line != nil {
				item.Line = *r.Line
			}
			if r.Status != nil {
				item.Status = *r.Status
			}
			all = append(all, item)
		}
		total := uint64(0)
		if resp.Response.RecordCountInfo != nil && resp.Response.RecordCountInfo.TotalCount != nil {
			total = *resp.Response.RecordCountInfo.TotalCount
		}
		offset += uint64(len(resp.Response.RecordList))
		if len(resp.Response.RecordList) == 0 || offset >= total {
			break
		}
	}
	return all, nil
}

// isDNSPodDomainNotExists：已购域名未在 DNSPod 添加解析时的典型错误。
func isDNSPodDomainNotExists(err error) bool {
	if err == nil {
		return false
	}
	s := err.Error()
	return strings.Contains(s, "InvalidParameterValue.DomainNotExists") ||
		strings.Contains(s, "DomainNotExists")
}
