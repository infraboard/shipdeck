package presence

import "fmt"

const (
	defaultLeaseSec = 90
)

func sessionKey(agentID string) string {
	return "agent:session:" + agentID
}

func sessionScanPattern() string {
	return "agent:session:*"
}

func idxKey(namespace, env string) string {
	return fmt.Sprintf("agent:idx:%s:%s", namespace, env)
}

func runningKey(agentID string) string {
	return "agent:running:" + agentID
}

func idxScanPattern(namespace string) string {
	return fmt.Sprintf("agent:idx:%s:*", namespace)
}

func envGateKey(namespace, env string) string {
	return fmt.Sprintf("agent:envgate:%s:%s", namespace, env)
}

func waitKey(namespace, env string) string {
	return fmt.Sprintf("agent:wait:%s:%s", namespace, env)
}

func waitScanPattern() string {
	return "agent:wait:*"
}

func goneKey(agentID string) string {
	return "agent:gone:" + agentID
}
