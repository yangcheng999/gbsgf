// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// MediaServerDao is the data access object for the table media_server.
type MediaServerDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  MediaServerColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// MediaServerColumns defines and stores column names for the table media_server.
type MediaServerColumns struct {
	Id                string //
	ServerId          string //
	Ip                string //
	HookIp            string //
	SdpIp             string //
	StreamIp          string //
	Ports             string //
	AutoConfig        string //
	Secret            string //
	Type              string //
	RtpEnable         string //
	RtpportRange      string //
	SendRtpportRange  string //
	RecordAssistPort  string //
	CreateTime        string //
	UpdateTime        string //
	HookAliveInterval string //
	RecordPath        string //
	RecordDay         string //
	TranscodeSuffix   string //
	MediaServercol    string //
}

// mediaServerColumns holds the columns for the table media_server.
var mediaServerColumns = MediaServerColumns{
	Id:                "id",
	ServerId:          "server_id",
	Ip:                "ip",
	HookIp:            "hook_ip",
	SdpIp:             "sdp_ip",
	StreamIp:          "stream_ip",
	Ports:             "ports",
	AutoConfig:        "auto_config",
	Secret:            "secret",
	Type:              "type",
	RtpEnable:         "rtp_enable",
	RtpportRange:      "rtpport_range",
	SendRtpportRange:  "send_rtpport_range",
	RecordAssistPort:  "record_assist_port",
	CreateTime:        "create_time",
	UpdateTime:        "update_time",
	HookAliveInterval: "hook_alive_interval",
	RecordPath:        "record_path",
	RecordDay:         "record_day",
	TranscodeSuffix:   "transcode_suffix",
	MediaServercol:    "media_servercol",
}

// NewMediaServerDao creates and returns a new DAO object for table data access.
func NewMediaServerDao(handlers ...gdb.ModelHandler) *MediaServerDao {
	return &MediaServerDao{
		group:    "default",
		table:    "media_server",
		columns:  mediaServerColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *MediaServerDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *MediaServerDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *MediaServerDao) Columns() MediaServerColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *MediaServerDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *MediaServerDao) Ctx(ctx context.Context) *gdb.Model {
	model := dao.DB().Model(dao.table)
	for _, handler := range dao.handlers {
		model = handler(model)
	}
	return model.Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rolls back the transaction and returns the error if function f returns a non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note: Do not commit or roll back the transaction in function f,
// as it is automatically handled by this function.
func (dao *MediaServerDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
