package main

import (
	"context"
	"crypto/x509"
	"database/sql"
	"encoding/pem"
	"fmt"
	"os"
	"strings"

	aesgcm "github.com/infraboard/mcube/v2/crypto/aes_gcm"
	"github.com/infraboard/shipdeck/server/pkg/kube"
	_ "github.com/go-sql-driver/mysql"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/tools/clientcmd"
)

func main() {
	keyB64 := getenv("ENCRYPT_KEY", "wbOcrlU8MgBtkc01AOhWxHj/7+mVZnFMIUG+UBGn11E=")
	dsn := getenv("MYSQL_DSN", "root:123456@tcp(127.0.0.1:3306)/go20")
	secretID := getenv("SECRET_ID", "4faec33e-047a-4706-852c-a682dcb5e369")
	kubePath := getenv("KUBECONFIG", os.Getenv("HOME")+"/.kube/config")
	endpoint := getenv("KUBE_ENDPOINT", "https://127.0.0.1:6443")

	aes, err := aesgcm.NewAESGCMFromBase64(keyB64)
	must(err)
	db, err := sql.Open("mysql", dsn)
	must(err)
	defer db.Close()

	var cipher sql.NullString
	must(db.QueryRow(`SELECT secret_value FROM mflow_secrets WHERE id = ?`, secretID).Scan(&cipher))
	if cipher.Valid && strings.TrimSpace(cipher.String) != "" {
		oldPlain, err := aes.DecryptFromString(cipher.String)
		must(err)
		fmt.Println("stored kubeconfig CA:", caSummary(oldPlain))
		fmt.Println("stored kubeconfig probe:", probe(endpoint, oldPlain))
	} else {
		fmt.Println("stored kubeconfig: empty")
	}

	fresh, err := os.ReadFile(kubePath)
	must(err)
	fmt.Println("local kubeconfig CA:", caSummary(string(fresh)))
	fmt.Println("local kubeconfig probe:", probe(endpoint, string(fresh)))

	newCipher, err := aes.EncryptToString(string(fresh))
	must(err)
	_, err = db.Exec(`UPDATE mflow_secrets SET secret_value = ?, update_at = NOW(3) WHERE id = ?`, newCipher, secretID)
	must(err)
	fmt.Println("updated secret", secretID)

	var again string
	must(db.QueryRow(`SELECT secret_value FROM mflow_secrets WHERE id = ?`, secretID).Scan(&again))
	plain, err := aes.DecryptFromString(again)
	must(err)
	fmt.Println("after write probe:", probe(endpoint, plain))
}

func probe(endpoint, kubeYAML string) string {
	cli, err := kube.NewClientFromCredential(endpoint, []byte(kubeYAML))
	if err != nil {
		return "client: " + err.Error()
	}
	_, err = cli.Clientset().AppsV1().Deployments("default").Get(
		context.Background(), "demo-shop-web-prod-pre", metav1.GetOptions{},
	)
	if err != nil {
		return err.Error()
	}
	return "deployment exists"
}

func caSummary(kubeYAML string) string {
	cfg, err := clientcmd.Load([]byte(kubeYAML))
	if err != nil {
		return "parse: " + err.Error()
	}
	for _, c := range cfg.Clusters {
		if c == nil || len(c.CertificateAuthorityData) == 0 {
			continue
		}
		certs, err := parseCerts(c.CertificateAuthorityData)
		if err != nil || len(certs) == 0 {
			return "ca parse: " + errString(err)
		}
		cert := certs[0]
		return cert.Subject.String() + " / " + cert.NotBefore.UTC().Format("2006-01-02")
	}
	return "no certificate-authority-data"
}

func parseCerts(raw []byte) ([]*x509.Certificate, error) {
	if block, rest := pem.Decode(raw); block != nil {
		var out []*x509.Certificate
		for block != nil {
			cert, err := x509.ParseCertificate(block.Bytes)
			if err != nil {
				return out, err
			}
			out = append(out, cert)
			block, rest = pem.Decode(rest)
		}
		if len(out) > 0 {
			return out, nil
		}
	}
	return x509.ParseCertificates(raw)
}

func errString(err error) string {
	if err == nil {
		return "unknown"
	}
	return err.Error()
}

func getenv(k, d string) string {
	if v := strings.TrimSpace(os.Getenv(k)); v != "" {
		return v
	}
	return d
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}
