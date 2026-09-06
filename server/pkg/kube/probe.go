package kube

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"k8s.io/client-go/tools/clientcmd"
)

// KubeconfigInfo 从 kubeconfig 解析出的当前上下文信息。
type KubeconfigInfo struct {
	CurrentContext string `json:"current_context"`
	ClusterName    string `json:"cluster_name"`
	UserName       string `json:"user_name"`
	Server         string `json:"server"`
	Host           string `json:"host"`
	Port           int    `json:"port"`
	Protocol       string `json:"protocol"`
}

// VersionInfo Kubernetes /version 响应（精简）。
type VersionInfo struct {
	Major      string `json:"major"`
	Minor      string `json:"minor"`
	GitVersion string `json:"gitVersion"`
	Platform   string `json:"platform" description:"平台"`
}

// ProbeResult 解析 kubeconfig 并调用 ServerVersion 的结果。
type ProbeResult struct {
	Connected bool            `json:"connected"`
	Info      *KubeconfigInfo `json:"info,omitempty"`
	Version   *VersionInfo    `json:"version,omitempty"`
	Error     string          `json:"error,omitempty"`
}

// ParseKubeconfig 解析 kubeconfig YAML，返回当前 context 对应的集群入口。
func ParseKubeconfig(raw []byte) (*KubeconfigInfo, error) {
	kc, err := clientcmd.Load(raw)
	if err != nil {
		return nil, fmt.Errorf("parse kubeconfig: %w", err)
	}
	ctxName := strings.TrimSpace(kc.CurrentContext)
	if ctxName == "" {
		for name := range kc.Contexts {
			ctxName = name
			break
		}
	}
	ctx, ok := kc.Contexts[ctxName]
	if !ok || ctx == nil {
		return nil, fmt.Errorf("kubeconfig missing context %q", ctxName)
	}
	clusterName := ctx.Cluster
	userName := ctx.AuthInfo
	cluster, ok := kc.Clusters[clusterName]
	if !ok || cluster == nil {
		return nil, fmt.Errorf("kubeconfig missing cluster %q", clusterName)
	}
	server := strings.TrimSpace(cluster.Server)
	if server == "" {
		return nil, fmt.Errorf("kubeconfig missing cluster server")
	}
	host, port, protocol := splitServerURL(server)
	return &KubeconfigInfo{
		CurrentContext: ctxName,
		ClusterName:    clusterName,
		UserName:       userName,
		Server:         server,
		Host:           host,
		Port:           port,
		Protocol:       protocol,
	}, nil
}

func splitServerURL(server string) (host string, port int, protocol string) {
	server = strings.TrimSpace(server)
	protocol = "https"
	if strings.Contains(server, "://") {
		u, err := url.Parse(server)
		if err == nil && u.Host != "" {
			host = u.Hostname()
			if u.Scheme != "" {
				protocol = strings.ToLower(u.Scheme)
			}
			if p := u.Port(); p != "" {
				fmt.Sscanf(p, "%d", &port)
			} else if protocol == "https" {
				port = 443
			} else if protocol == "http" {
				port = 80
			}
			return host, port, protocol
		}
	}
	host = server
	return host, port, protocol
}

// ProbeCredential 解析 kubeconfig 并通过 ServerVersion 验证连通性。
func ProbeCredential(ctx context.Context, credential []byte) (*ProbeResult, error) {
	cred := strings.TrimSpace(string(credential))
	if cred == "" {
		return nil, fmt.Errorf("kubeconfig is empty")
	}
	if !looksLikeKubeconfig(cred) {
		return nil, fmt.Errorf("credential is not a kubeconfig YAML")
	}
	info, err := ParseKubeconfig([]byte(cred))
	if err != nil {
		return nil, err
	}
	client, err := NewClient(cred)
	if err != nil {
		return &ProbeResult{Connected: false, Info: info, Error: err.Error()}, nil
	}
	defer client.Close()
	ver, err := client.GetVersion(ctx)
	if err != nil {
		return &ProbeResult{Connected: false, Info: info, Error: err.Error()}, nil
	}
	return &ProbeResult{Connected: true, Info: info, Version: ver}, nil
}
