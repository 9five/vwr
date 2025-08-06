package handler

import valueObject "waitingRoom/internal/domain/valueObject"

type DomainItem struct {
	Domain          string `json:"domain"`
	PermittedNum    int64  `json:"permitted_num"`
	AccessPerMinute int64  `json:"access_per_minute"`
}

func (r *DomainItem) Build(qs *valueObject.QueueSetup) {
	*r = DomainItem{
		Domain:          qs.Domain,
		PermittedNum:    qs.PermittedNum,
		AccessPerMinute: qs.AccessPerMinute,
	}
}
