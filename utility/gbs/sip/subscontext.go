package sip

type SubsReqHandlerFunc func(*SubsReqContext) bool //true：订阅机制生效

const (
	SubscribeEventSubffix   = "Subscribe"
	UnsubscribeEventSubffix = "Unsubscribe"
)

type SubsReqContext struct {
	Request *Request
	Tx      *Transaction
	Expires int
}

// 订阅处理key
func genSubsEventKey(event string) string {
	return event + "_" + SubscribeEventSubffix
}

// 解除订阅处理Key
func genUnsubsEventKey(event string) string {
	return event + "_" + UnsubscribeEventSubffix
}

func (c *SubsReqContext) String(status int, msg string) {
	_ = c.Tx.Respond(NewResponseFromRequest("", c.Request, status, msg, nil))
}
