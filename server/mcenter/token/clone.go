package token

import "time"

// Clone 返回深拷贝，避免校验缓存与请求上下文互相改写。
func (t *Token) Clone() *Token {
	if t == nil {
		return nil
	}
	out := *t
	out.AccessTokenExpiredAt = cloneTime(t.AccessTokenExpiredAt)
	out.RefreshTokenExpiredAt = cloneTime(t.RefreshTokenExpiredAt)
	out.RefreshAt = cloneTime(t.RefreshAt)
	out.PrevAccessTokenValidUntil = cloneTime(t.PrevAccessTokenValidUntil)
	if t.Status != nil {
		st := *t.Status
		st.LockAt = cloneTime(t.Status.LockAt)
		out.Status = &st
	}
	if t.Extras != nil {
		out.Extras = make(map[string]string, len(t.Extras))
		for k, v := range t.Extras {
			out.Extras[k] = v
		}
	}
	return &out
}

func cloneTime(in *time.Time) *time.Time {
	if in == nil {
		return nil
	}
	v := *in
	return &v
}
