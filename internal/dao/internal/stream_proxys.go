// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// StreamProxysDao is the data access object for the table stream_proxys.
type StreamProxysDao struct {
	table    string              // table is the underlying table name of the DAO.
	group    string              // group is the database configuration group name of the current DAO.
	columns  StreamProxysColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler  // handlers for customized model modification.
}

// StreamProxysColumns defines and stores column names for the table stream_proxys.
type StreamProxysColumns struct {
	Id            string //
	GbId          string //
	App           string //
	Stream        string //
	MediaServerId string //
	Url           string //
	TimeoutSec    string //
	RtpType       string //
	EnabledAudio  string //
	AutoClose     string //
	CreateTime    string //
	UpdateTime    string //
	StreamKey     string //
	Enabled       string //
}

// streamProxysColumns holds the columns for the table stream_proxys.
var streamProxysColumns = StreamProxysColumns{
	Id:            "id",
	GbId:          "gb_id",
	App:           "app",
	Stream:        "stream",
	MediaServerId: "media_server_id",
	Url:           "url",
	TimeoutSec:    "timeout_sec",
	RtpType:       "rtp_type",
	EnabledAudio:  "enabled_audio",
	AutoClose:     "auto_close",
	CreateTime:    "create_time",
	UpdateTime:    "update_time",
	StreamKey:     "stream_key",
	Enabled:       "enabled",
}

// NewStreamProxysDao creates and returns a new DAO object for table data access.
func NewStreamProxysDao(handlers ...gdb.ModelHandler) *StreamProxysDao {
	return &StreamProxysDao{
		group:    "default",
		table:    "stream_proxys",
		columns:  streamProxysColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *StreamProxysDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *StreamProxysDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *StreamProxysDao) Columns() StreamProxysColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *StreamProxysDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *StreamProxysDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *StreamProxysDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
