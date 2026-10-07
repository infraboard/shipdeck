package main

import (
	"fmt"
	"os"

	"github.com/infraboard/mcube/v2/ioc/config/application"
	"github.com/infraboard/shipdeck/server/flow/agent"
)

func main() {
	if k := os.Getenv("ENCRYPT_KEY"); k != "" {
		application.Get().EncryptKey = k
	}
	enc, err := agent.EncryptAgentKey(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, "ERR:", err)
		os.Exit(1)
	}
	fmt.Println(enc)
}
