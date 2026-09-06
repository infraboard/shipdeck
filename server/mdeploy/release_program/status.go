package releaseprogram

// AggregateProgramStatus 根据成员进度聚合 Program 状态（只读推断，不写库）。
func AggregateProgramStatus(members []ProgramMemberProgress) PROGRAM_STATUS {
	if len(members) == 0 {
		return PROGRAM_STATUS_RUNNING
	}
	hasFailed := false
	allCancelled := true
	allCompleted := true
	for _, m := range members {
		switch m.MemberStatus {
		case MEMBER_STATUS_FAILED:
			hasFailed = true
			allCancelled = false
			allCompleted = false
		case MEMBER_STATUS_CANCELLED:
			allCompleted = false
		case MEMBER_STATUS_COMPLETED:
			allCancelled = false
		default:
			allCancelled = false
			allCompleted = false
		}
	}
	if hasFailed {
		return PROGRAM_STATUS_FAILED
	}
	if allCancelled {
		return PROGRAM_STATUS_CANCELLED
	}
	if allCompleted {
		return PROGRAM_STATUS_COMPLETED
	}
	return PROGRAM_STATUS_RUNNING
}
