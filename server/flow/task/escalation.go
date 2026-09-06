package task

// ShouldEscalateParked 判断是否达到超时前告警阈值（elapsed/limit >= ratio）。
func ShouldEscalateParked(elapsedSec, limitSec int, ratio float64) bool {
	if limitSec < 60 || elapsedSec < 0 {
		return false
	}
	if ratio <= 0 || ratio >= 1 {
		ratio = 0.8
	}
	return float64(elapsedSec) >= float64(limitSec)*ratio
}
