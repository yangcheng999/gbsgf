package sip

import (
	"sync"
	"time"
	"unsafe"

	"github.com/gofrs/uuid"
)

var (
	CallID_Subffix string = "@gbs"
)

// 实现这个接口，可以在transactions实例销毁的时候，通知销毁外部实例的关联资源
type TxDestoryInf interface {
	TxDestory(key string) //传入tx的key
}

type transactions struct {
	txs   map[string]*Transaction
	rwm   *sync.RWMutex
	txdty TxDestoryInf
}

func (txs *transactions) newTX(key string, conn Connection) *Transaction {
	tx := NewTransaction(key, conn, txs)
	txs.rwm.Lock()
	txs.txs[key] = tx
	txs.rwm.Unlock()
	return tx
}

func (txs *transactions) getTX(key string) *Transaction {
	txs.rwm.RLock()
	tx, ok := txs.txs[key]
	if !ok {
		tx = nil
	}
	txs.rwm.RUnlock()
	return tx
}

func (txs *transactions) rmTX(tx *Transaction) {
	txs.rwm.Lock()
	delete(txs.txs, tx.key)
	txs.rwm.Unlock()
	if txs.txdty != nil {
		//销毁外部资源
		txs.txdty.TxDestory(tx.key)
	}
}

func (txs *transactions) SetTxDestory(destory TxDestoryInf) {
	txs.txdty = destory
}

// Transaction Transaction
type Transaction struct {
	conn   Connection
	key    string
	req    *Request
	resp   chan *Response
	active chan int
	txs    *transactions //保有上层管理对象实例，销毁时进行调用
	tag    interface{}   //附加值
}

// NewTransaction NewTransaction
func NewTransaction(key string, conn Connection, txs *transactions) *Transaction {
	// logrus.Traceln("new tx", key, time.Now().Format("2006-01-02 15:04:05"))
	tx := &Transaction{conn: conn, key: key, resp: make(chan *Response, 10), active: make(chan int, 1), txs: txs}
	go tx.watch()
	return tx
}

// Key Key
func (tx *Transaction) Key() string {
	return tx.key
}

func (tx *Transaction) watch() {
	for {
		select {
		case <-tx.active:
			// logrus.Traceln("active tx", tx.Key(), time.Now().Format("2006-01-02 15:04:05"))
		case <-time.After(20 * time.Second):
			tx.Close()
			// logrus.Traceln("watch closed tx", tx.key, time.Now().Format("2006-01-02 15:04:05"))
			return
		}
	}
}

func (tx *Transaction) SetTag(tag interface{}) {
	tx.tag = tag
}

// GetResponse GetResponse
func (tx *Transaction) GetResponse() *Response {
	for {
		res := <-tx.resp
		if res == nil {
			return res
		}
		tx.active <- 2
		// logrus.Traceln("response tx", tx.key, time.Now().Format("2006-01-02 15:04:05"))
		if res.StatusCode() == StatusTrying ||
			res.statusCode == StatusSwitchingProtocols ||
			res.statusCode == StatusRinging {
			// Trying and Dialog Establishement 等待下一个返回
			continue
		}
		return res
	}
}

// Close Close
func (tx *Transaction) Close() {
	// logrus.Traceln("closed tx", tx.key, time.Now().Format("2006-01-02 15:04:05"))
	tx.txs.rmTX(tx)
	close(tx.resp)
	close(tx.active)
}

// Response Response
func (tx *Transaction) receiveResponse(msg *Response) {
	defer func() {
		if r := recover(); r != nil {
			// logrus.Errorln("send to closed channel, txkey:", tx.key, "message: \n", msg.String())
		}
	}()
	// logrus.Traceln("receiveResponse tx", tx.Key(), time.Now().Format("2006-01-02 15:04:05"))
	tx.resp <- msg
	tx.active <- 1
}

type ResponseOption func(*Response)

func (tx *Transaction) Respond(res *Response, opts ...ResponseOption) error {
	// logrus.Traceln("send response,to:", res.dest.String(), "txkey:", tx.key, "message: \n", res.String())
	for _, opt := range opts {
		opt(res)
	}
	_, err := tx.conn.WriteTo([]byte(res.String()), res.dest)
	return err
}

func (tx *Transaction) Request(req *Request) error {
	tx.req = req
	str := req.String()
	s := unsafe.Slice(unsafe.StringData(str), len(str))
	// logrus.Traceln("send request,to:", req.dest.String(), "txkey:", tx.key, "message: \n", req.String())
	_, err := tx.conn.WriteTo(s, req.dest)
	return err
}

func getTXKey(msg Message) (key string) {
	callid, ok := msg.CallID()
	if ok {
		key = string(*callid)
	} else {
		//key = RandString(32) + CallID_Subffix
		key = uuid.Must(uuid.NewV4()).String() + CallID_Subffix
	}
	return
}
