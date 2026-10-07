package kube

import (
	"context"
	"fmt"
	"strings"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// ServicePortInfo 一个 Service 端口的实际落地信息。
type ServicePortInfo struct {
	Name       string
	Port       int32
	NodePort   int32
	TargetPort int32
	Protocol   corev1.Protocol
}

// ServiceEndpoint Service 的对外入口信息。
//
// 为什么必须从集群读、而不是按参数"推"：
//   - NodePort 模式下端口是 k8s **分配**的（不指定就不由我们决定），
//   - LoadBalancer 模式下对外地址由云厂商/控制器**回填**到 status。
//
// 自己推一个出来，登记到设施上的地址很可能根本连不通。
type ServiceEndpoint struct {
	Name      string
	Namespace string
	Type      corev1.ServiceType
	ClusterIP string
	// LoadBalancerHost 从 status.loadBalancer.ingress 取 ip 或 hostname。
	LoadBalancerHost string
	// Ports 按端口名索引（与清单里的 name 对应，如 admin/dataplane/metrics）。
	Ports map[string]ServicePortInfo
}

// Port 按名字取端口信息。
func (e *ServiceEndpoint) Port(name string) (ServicePortInfo, bool) {
	if e == nil {
		return ServicePortInfo{}, false
	}
	p, ok := e.Ports[strings.TrimSpace(name)]
	return p, ok
}

// DescribeServiceEndpoint 读取 Service 的入口信息。
func (c *Client) DescribeServiceEndpoint(ctx context.Context, ns, name string) (*ServiceEndpoint, error) {
	if c == nil || c.client == nil {
		return nil, fmt.Errorf("kubernetes client is nil")
	}
	ns = strings.TrimSpace(ns)
	if ns == "" {
		ns = "default"
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, fmt.Errorf("service name is required")
	}
	svc, err := c.client.CoreV1().Services(ns).Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		return nil, err
	}

	out := &ServiceEndpoint{
		Name:      svc.Name,
		Namespace: svc.Namespace,
		Type:      svc.Spec.Type,
		ClusterIP: svc.Spec.ClusterIP,
		Ports:     make(map[string]ServicePortInfo, len(svc.Spec.Ports)),
	}
	for _, p := range svc.Spec.Ports {
		target := int32(0)
		if p.TargetPort.Type == 0 { // Int
			target = p.TargetPort.IntVal
		}
		out.Ports[p.Name] = ServicePortInfo{
			Name:       p.Name,
			Port:       p.Port,
			NodePort:   p.NodePort,
			TargetPort: target,
			Protocol:   p.Protocol,
		}
	}
	for _, ing := range svc.Status.LoadBalancer.Ingress {
		if h := strings.TrimSpace(ing.IP); h != "" {
			out.LoadBalancerHost = h
			break
		}
		if h := strings.TrimSpace(ing.Hostname); h != "" {
			out.LoadBalancerHost = h
			break
		}
	}
	return out, nil
}
