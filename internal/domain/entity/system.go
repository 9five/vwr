package entity

import valueObject "waitingRoom/internal/domain/valueObject"

type Domain struct {
	QueueSetup valueObject.QueueSetup
	Counter    int64
}

func (e *Domain) Compare() int64 {
	return e.QueueSetup.PermittedNum - e.Counter
}

func (e *Domain) Excessed() bool {
	if i := e.Compare(); i <= 0 {
		return true
	}
	return false
}
