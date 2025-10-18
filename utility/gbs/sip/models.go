package sip

import (
	"fmt"
	"strings"
	"time"
)

// DefaultProtocol DefaultProtocol
var DefaultProtocol = "udp"

// DefaultSipVersion DefaultSipVersion
var DefaultSipVersion = "SIP/2.0"

var DefaultExpires = 3600
var DefaultMinExpires = 600

const (
	StatusTrying             = 100
	StatusSwitchingProtocols = 101
	StatusRinging            = 180

	StatusOK = 200

	StatusMultipleChoices  = 300
	StatusMovedPermanently = 301
	StatusFound            = 302
	StatusUseProxy         = 305

	StatusBadRequest                   = 400
	StatusUnauthorized                 = 401
	StatusPaymentRequired              = 402
	StatusForbidden                    = 403
	StatusNotFound                     = 404
	StatusMethodNotAllowed             = 405
	StatusNotAcceptable                = 406
	StatusProxyAuthRequired            = 407
	StatusRequestTimeout               = 408
	StatusConflict                     = 409
	StatusGone                         = 410
	StatusLengthRequired               = 411
	StatusPreconditionFailed           = 412
	StatusRequestEntityTooLarge        = 413
	StatusRequestURITooLong            = 414
	StatusUnsupportedMediaType         = 415
	StatusRequestedRangeNotSatisfiable = 416
	StatusExpectationFailed            = 417
	StatusMisdirectedRequest           = 421
	StatusUnprocessableEntity          = 422

	StatusIntervalTooSmall         = 423 //rfc3265
	StatusTemporarilyUnavailable   = 480
	StatusSubscriptionDoesNotExist = 481 //rfc3265
	StatusLoopDetected             = 482
	StatusTooManyHops              = 483
	StatusAddressIncomplete        = 484
	StatusAmbiguous                = 485
	StatusBusyHere                 = 486
	StatusRequestTerminated        = 487
	StatusNotAcceptableHere        = 488
	StatusBadEvent                 = 489
	StatusRequestPending           = 491
	StatusUndecipherable           = 493

	StatusServerInternalError = 500
	StatusNotImplemented      = 501
	StatusBadGateway          = 502
	StatusServiceUnavailable  = 503
	StatusServerTimeout       = 504
	StatusVersionNotSupported = 505

	StatusBusyEverywhere       = 600
	StatusDecline              = 603
	StatusDoesNotExistAnywhere = 604
	StatusNotAcceptable606     = 606

	StatusForwarded = 818
)

// StatusText returns a text for the SIP status code. It returns the empty
// string if the code is unknown.
func StatusText(code int) string {
	switch code {
	case StatusTrying:
		return "Trying"
	case StatusSwitchingProtocols:
		return "Switching Protocols"
	case StatusRinging:
		return "Ringing"
	case StatusOK:
		return "OK"
	case StatusMultipleChoices:
		return "Multiple Choices"
	case StatusMovedPermanently:
		return "Moved Permanently"
	case StatusFound:
		return "Found"
	case StatusUseProxy:
		return "Use Proxy"
	case StatusBadRequest:
		return "Bad Request"
	case StatusUnauthorized:
		return "Unauthorized"
	case StatusPaymentRequired:
		return "Payment Required"
	case StatusForbidden:
		return "Forbidden"
	case StatusNotFound:
		return "Not Found"
	case StatusMethodNotAllowed:
		return "Method Not Allowed"
	case StatusNotAcceptable:
		return "Not Acceptable"
	case StatusProxyAuthRequired:
		return "Proxy Authentication Required"
	case StatusRequestTimeout:
		return "Request Timeout"
	case StatusConflict:
		return "Conflict"
	case StatusGone:
		return "Gone"
	case StatusLengthRequired:
		return "Length Required"
	case StatusPreconditionFailed:
		return "Precondition Failed"
	case StatusRequestEntityTooLarge:
		return "Request Entity Too Large"
	case StatusRequestURITooLong:
		return "Request URI Too Long"
	case StatusUnsupportedMediaType:
		return "Unsupported Media Type"
	case StatusRequestedRangeNotSatisfiable:
		return "Requested Range Not Satisfiable"
	case StatusExpectationFailed:
		return "Expectation Failed"
	case StatusMisdirectedRequest:
		return "Misdirected Request"
	case StatusUnprocessableEntity:
		return "Unprocessable Entity"
	case StatusIntervalTooSmall:
		return "Interval too small"
	case StatusTemporarilyUnavailable:
		return "Temporarily Unavailable"
	case StatusSubscriptionDoesNotExist:
		return "Subscription does not exist"
	case StatusLoopDetected:
		return "Loop Detected"
	case StatusTooManyHops:
		return "Too Many Hops"
	case StatusAddressIncomplete:
		return "Address Incomplete"
	case StatusAmbiguous:
		return "Ambiguous"
	case StatusBusyHere:
		return "Busy Here"
	case StatusRequestTerminated:
		return "Request Terminated"
	case StatusNotAcceptableHere:
		return "Not Acceptable Here"
	case StatusBadEvent:
		return "Bad Event"
	case StatusRequestPending:
		return "Request Pending"
	case StatusUndecipherable:
		return "Undecipherable"
	case StatusServerInternalError:
		return "Server Internal Error"
	case StatusNotImplemented:
		return "Not Implemented"
	case StatusBadGateway:
		return "Bad Gateway"
	case StatusServiceUnavailable:
		return "Service Unavailable"
	case StatusServerTimeout:
		return "Server Time-out"
	case StatusVersionNotSupported:
		return "Version Not Supported"
	case StatusBusyEverywhere:
		return "Busy Everywhere"
	case StatusDecline:
		return "Decline"
	case StatusDoesNotExistAnywhere:
		return "Does Not Exists Anywhere"
	case StatusNotAcceptable606:
		return "Not Acceptable"
	case StatusForwarded:
		return "Call is Being Forwarded"
	default:
		return ""
	}
}

const (
	CmdTypeKeepalive      = "Keepalive"
	CmdTypeCatalog        = "Catalog"
	CmdTypeDeviceInfo     = "DeviceInfo"
	CmdTypeConfigDownload = "ConfigDownload"
	CmdTypeDeviceConfig   = "DeviceConfig"
	//TODO: DeviceStatus
)

// Port number
type Port uint16

// NewPort NewPort
func NewPort(port int) *Port {
	newPort := Port(port)
	return &newPort
}

// Clone clone
func (port *Port) Clone() *Port {
	if port == nil {
		return nil
	}
	newPort := *port
	return &newPort
}

func (port *Port) String() string {
	if port == nil {
		return ""
	}
	return fmt.Sprintf("%d", *port)
}

// Equals Equals
func (port *Port) Equals(other interface{}) bool {
	if p, ok := other.(*Port); ok {
		return Uint16PtrEq((*uint16)(port), (*uint16)(p))
	}

	return false
}

// MaybeString  wrapper
type MaybeString interface {
	String() string
	Equals(other interface{}) bool
}

// String string
type String struct {
	Str string
}

func (str String) String() string {
	return str.Str
}

// Equals Equals
func (str String) Equals(other interface{}) bool {
	if v, ok := other.(String); ok {
		return str.Str == v.Str
	}

	return false
}

// ContentTypeSDP SDP contenttype
var ContentTypeSDP = ContentType("application/sdp")

// ContentTypeXML XML contenttype
var ContentTypeXML = ContentType("Application/MANSCDP+xml")

var (
	// CatalogXML 获取设备列表xml样式
	CatalogXML = `<?xml version="1.0" encoding="GB2312"?>
<Query>
<CmdType>Catalog</CmdType>
<SN>%d</SN>
<DeviceID>%s</DeviceID>
</Query>
`
	// RecordInfoXML 获取录像文件列表xml样式
	RecordInfoXML = `<?xml version="1.0" encoding="GB2312"?>
<Query>
<CmdType>RecordInfo</CmdType>
<SN>%d</SN>
<DeviceID>%s</DeviceID>
<StartTime>%s</StartTime>
<EndTime>%s</EndTime>
<Secrecy>0</Secrecy>
<Type>time</Type>
</Query>
`
	// DeviceInfoXML 查询设备详情xml样式
	DeviceInfoXML = `<?xml version="1.0" encoding="GB2312"?>
<Query>
<CmdType>DeviceInfo</CmdType>
<SN>%d</SN>
<DeviceID>%s</DeviceID>
</Query>
`

	//移动订阅请求
	MobilePositionSubsReqXML = `<?xml version="1.0" encoding="GB2312"?>
<Query>
<CmdType>MobilePosition</CmdType>
<SN>%d</SN>
<DeviceID>%s</DeviceID>
<Interval>%d</Interval>
</Query>
`

	CatalogSubsReqXML = `<?xml version="1.0" encoding="GB2312"?>
<Query>
<CmdType>Catalog</CmdType>
<SN>%d</SN>
<DeviceID>%s</DeviceID>
</Query>
`
	//移动订阅回复
	MobilePositionRespXML = `<?xml version="1.0" encoding="GB2312"?>
<Response>
<CmdType>MobilePosition</CmdType>
<SN>%d</SN>
<DeviceID>%s</DeviceID>
<Result>OK</Result>
</Response>
`

	//保活通知
	KeepaliveNotifyXML = `<?xml version="1.0" encoding="GB2312"?>
<Notify>
<CmdType>Keepalive</CmdType>
<SN>%d</SN>
<DeviceID>%s</DeviceID>
<Status>OK</Status>
</Notify>
`

	//保活通知
	PtzCtrlXML = `<?xml version="1.0" encoding="GB2312"?>
<Control>
<CmdType>DeviceControl</CmdType>
<SN>%d</SN>
<DeviceID>%s</DeviceID>
<PTZCmd>%s</PTZCmd>
<Info>
<ControlPriority>5</ControlPriority>
</Info>
</Control>
`
)

// GetDeviceInfoXML 获取设备详情指令
func GetDeviceInfoXML(id string) ([]byte, int64) {
	sn := GetNewSN()
	return []byte(fmt.Sprintf(DeviceInfoXML, sn, id)), sn
}

// GetCatalogXML 获取NVR下设备列表指令
func GetCatalogXML(id string) ([]byte, int64) {
	sn := GetNewSN()
	return []byte(fmt.Sprintf(CatalogXML, sn, id)), sn
}

// GetRecordInfoXML 获取录像文件列表指令
func GetRecordInfoXML(id string, sceqNo int, start, end int64) []byte {
	return []byte(fmt.Sprintf(RecordInfoXML, sceqNo, id, time.Unix(start, 0).Format("2006-01-02T15:04:05"), time.Unix(end, 0).Format("2006-01-02T15:04:05")))
}

func GetMobilePositionSubsReqXML(deviceID string, sn int64, interval int) string {
	return fmt.Sprintf(MobilePositionSubsReqXML, sn, deviceID, interval)
}

func GetMobilePositionRespXML(sn int64, deviceID string) string {
	return fmt.Sprintf(MobilePositionRespXML, sn, deviceID)
}

func GetCatalogSubsReqXML(deviceID string) string {
	sn := GetNewSN()
	return fmt.Sprintf(CatalogSubsReqXML, sn, deviceID)
}

// GetCatalogXML 获取NVR下设备列表指令
func GetKeepaliveNotifyXML(id string) ([]byte, int64) {
	sn := GetNewSN()
	return []byte(fmt.Sprintf(KeepaliveNotifyXML, sn, id)), sn
}

func GetPtzCtrlXML(deviceID string, cmdStr string) ([]byte, int64) {
	sn := GetNewSN()
	return []byte(fmt.Sprintf(PtzCtrlXML, sn, deviceID, cmdStr)), sn
}

// RFC3261BranchMagicCookie RFC3261BranchMagicCookie
const RFC3261BranchMagicCookie = "z9hG4bK"

// GenerateBranch returns random unique branch ID.
func GenerateBranch() string {
	return strings.Join([]string{
		RFC3261BranchMagicCookie,
		RandString(32),
	}, "")
}
