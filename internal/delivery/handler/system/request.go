package handler

import "strconv"

type QueueSetupBody struct {
	Vdomain          string `json:"domain"`
	VpermittedNum    string `json:"permitted_num"`
	VaccessPerMinute string `json:"access_per_minute"`
}

func (r *QueueSetupBody) Domain() string { return r.Vdomain }
func (r *QueueSetupBody) PermittedNum() int64 {
	result, _ := strconv.ParseInt(r.VpermittedNum, 10, 64)
	return result
}

func (r *QueueSetupBody) AccessPerMinute() int64 {
	result, _ := strconv.ParseInt(r.VaccessPerMinute, 10, 64)
	return result
}

type DelDomainBody struct {
	Vdomain string `json:"domain"`
}

func (r *DelDomainBody) Domain() string { return r.Vdomain }
