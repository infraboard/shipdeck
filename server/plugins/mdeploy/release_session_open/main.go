package main

import (
	"fmt"
	"os"

	"github.com/infraboard/shipdeck/server/plugins/mdeploy/common"
)

func main() {
	cfg := loadSessionConfig()
	out, err := Run(cfg)
	if werr := common.WriteOutputEnv(outKV(out, err)); werr != nil {
		fmt.Fprintf(os.Stderr, "[release_session_open] write output: %v\n", werr)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "[release_session_open] %v\n", err)
		os.Exit(1)
	}
}

func outKV(out map[string]string, err error) map[string]string {
	if out == nil {
		out = map[string]string{}
	}
	if err != nil {
		out["plugin_status"] = "failed"
		out["error"] = err.Error()
	} else {
		out["plugin_status"] = "ok"
	}
	return out
}
