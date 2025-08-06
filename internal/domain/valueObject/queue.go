package valueobject

type QueueSetup struct {
	Domain          string
	PermittedNum    int64
	AccessPerMinute int64
	// QueueMethod
}

type QueueMethod uint

const (
	QUEUE_METHOD_FIFO       QueueMethod = 0
	QUEUE_METHOD_RANDOM     QueueMethod = 1
	QUEUE_METHOD_REJECT_ALL QueueMethod = 2
	QUEUE_METHOD_ACCEPT_ALL QueueMethod = 3
)
