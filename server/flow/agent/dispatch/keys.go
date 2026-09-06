package dispatch

func CmdSubject(agentID string) string {
	return "flow.agent.cmd." + agentID
}

func ackKey(corrID string) string {
	return "agent:dispatch:ack:" + corrID
}
