package sip

import (
	"bytes"
	"fmt"
	"net"

	"github.com/gofrs/uuid"
)

// Request Request
type Request struct {
	message
	method    string
	recipient *URI
}

// NewRequest NewRequest
func NewRequest(
	messID MessageID,
	method string,
	recipient *URI,
	sipVersion string,
	hdrs []Header,
	body []byte,
) *Request {
	req := new(Request)
	if messID == "" {
		req.messID = MessageID(uuid.Must(uuid.NewV4()).String())
	} else {
		req.messID = messID
	}
	req.SetSipVersion(sipVersion)
	req.startLine = req.StartLine
	req.headers = newHeaders(hdrs)
	req.SetMethod(method)
	req.SetRecipient(recipient)

	if len(body) != 0 {
		req.SetBody(body, true)
	}
	return req
}

// NewRequestFromResponse NewRequestFromResponse
func NewRequestFromResponse(method string, response *Response, contact *ContactHeader) *Request {
	newRequest := NewRequest(
		response.MessageID(),
		method,
		contact.Address,
		response.SipVersion(),
		[]Header{},
		[]byte{},
	)

	CopyHeaders("Via", response, newRequest)
	viaHop, _ := newRequest.ViaHop()
	// update branch, 2xx ACK is separate Tx
	viaHop.Params.Add("branch", String{Str: GenerateBranch()})

	if len(response.GetHeaders("Route")) > 0 {
		CopyHeaders("Route", response, newRequest)
	} else {
		for _, h := range response.GetHeaders("Record-Route") {
			uris := make([]*URI, 0)
			for _, u := range h.(*RecordRouteHeader).Addresses {
				uris = append(uris, u.Clone())
			}
			newRequest.AppendHeader(&RouteHeader{
				Addresses: uris,
			})
		}
	}

	CopyHeaders("From", response, newRequest)
	CopyHeaders("To", response, newRequest)
	CopyHeaders("Call-ID", response, newRequest)
	newRequest.AppendHeader(contact) //Response一般不带Contact，要外部提前补充
	cseq, _ := response.CSeq()
	cseq.MethodName = method
	cseq.SeqNo++
	newRequest.AppendHeader(cseq)
	newRequest.SetSource(response.Destination())
	newRequest.SetDestination(response.Source())
	return newRequest
}

func (req *Request) IncreaseSeq() {
	cseq, _ := req.CSeq()
	if cseq != nil {
		cseq.SeqNo++
	}
}

// StartLine returns Request Line - RFC 2361 7.1.
func (req *Request) StartLine() string {
	var buffer bytes.Buffer

	// Every SIP request starts with a Request Line - RFC 2361 7.1.
	buffer.WriteString(
		fmt.Sprintf(
			"%s %s %s",
			req.method,
			req.Recipient(),
			req.SipVersion(),
		),
	)

	return buffer.String()
}

// Method Method
func (req *Request) Method() string {
	return req.method
}

// SetMethod SetMethod
func (req *Request) SetMethod(method string) {
	req.method = method
}

// Recipient Recipient
func (req *Request) Recipient() *URI {
	return req.recipient
}

// SetRecipient SetRecipient
func (req *Request) SetRecipient(recipient *URI) {
	req.recipient = recipient
}

// IsInvite IsInvite
func (req *Request) IsInvite() bool {
	return req.Method() == MethodInvite
}

// IsAck IsAck
func (req *Request) IsAck() bool {
	return req.Method() == MethodACK
}

// IsCancel IsCancel
func (req *Request) IsCancel() bool {
	return req.Method() == MethodCancel
}

// Source Source
func (req *Request) Source() net.Addr {
	return req.source
}

// SetSource SetSource
func (req *Request) SetSource(src net.Addr) {
	req.source = src
}

// Destination Destination
func (req *Request) Destination() net.Addr {
	return req.dest
}

// SetDestination SetDestination
func (req *Request) SetDestination(dest net.Addr) {
	req.dest = dest
}

func (req *Request) SetConnection(conn Connection) {
	req.conn = conn
}

func (req *Request) GetConnection() Connection {
	return req.conn
}

// Clone Clone
func (req *Request) Clone() Message {
	return NewRequest(
		"",
		req.Method(),
		req.Recipient().Clone(),
		req.SipVersion(),
		req.headers.CloneHeaders(),
		req.Body(),
	)
}
