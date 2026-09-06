package namespace

// Extras 键：可选强制 API Key 敏感读必须密封（默认关闭，不打断存量 CI）。
const ExtraForceSealedSensitive = "force_sealed_sensitive"

// ForceSealedSensitive 空间是否要求 API Key 敏感读带 Accept-Sealed: jwe。
func (n *Namespace) ForceSealedSensitive() bool {
	if n == nil || n.Extras == nil {
		return false
	}
	v := n.Extras[ExtraForceSealedSensitive]
	return v == "true" || v == "1"
}
