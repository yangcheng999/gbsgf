// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// DeviceDao is the data access object for the table device.
type DeviceDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  DeviceColumns      // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// DeviceColumns defines and stores column names for the table device.
type DeviceColumns struct {
	Id                               string //
	DeviceId                         string //
	Name                             string //
	Manufacturer                     string //
	Model                            string //
	Firmware                         string //
	Transport                        string //
	StreamMode                       string //
	OnLine                           string //
	RegisterTime                     string //
	KeepaliveTime                    string //
	Ip                               string //
	Port                             string //
	CreateTime                       string //
	UpdateTime                       string //
	Expires                          string //
	SubscribeCycleForCatalog         string //
	SubscribeCycleForMobilePosition  string //
	MobilePositionSubmissionInterval string //
	SubscribeCycleForAlarm           string //
	HostAddress                      string //
	Charset                          string //
	SsrcCheck                        string //
	GeoCoordSys                      string //
	MediaServerId                    string //
	CustomName                       string //
	SdpIp                            string //
	LocalIp                          string //
	Password                         string //
	AsMessageChannel                 string //
	HeartBeatInterval                string //
	HeartBeatCount                   string //
	PositionCapability               string //
	BroadcastPushAfterAck            string //
	ServerId                         string //
	ChShowType                       string //
	AreaId                           string //
}

// deviceColumns holds the columns for the table device.
var deviceColumns = DeviceColumns{
	Id:                               "id",
	DeviceId:                         "device_id",
	Name:                             "name",
	Manufacturer:                     "manufacturer",
	Model:                            "model",
	Firmware:                         "firmware",
	Transport:                        "transport",
	StreamMode:                       "stream_mode",
	OnLine:                           "on_line",
	RegisterTime:                     "register_time",
	KeepaliveTime:                    "keepalive_time",
	Ip:                               "ip",
	Port:                             "port",
	CreateTime:                       "create_time",
	UpdateTime:                       "update_time",
	Expires:                          "expires",
	SubscribeCycleForCatalog:         "subscribe_cycle_for_catalog",
	SubscribeCycleForMobilePosition:  "subscribe_cycle_for_mobile_position",
	MobilePositionSubmissionInterval: "mobile_position_submission_interval",
	SubscribeCycleForAlarm:           "subscribe_cycle_for_alarm",
	HostAddress:                      "host_address",
	Charset:                          "charset",
	SsrcCheck:                        "ssrc_check",
	GeoCoordSys:                      "geo_coord_sys",
	MediaServerId:                    "media_server_id",
	CustomName:                       "custom_name",
	SdpIp:                            "sdp_ip",
	LocalIp:                          "local_ip",
	Password:                         "password",
	AsMessageChannel:                 "as_message_channel",
	HeartBeatInterval:                "heart_beat_interval",
	HeartBeatCount:                   "heart_beat_count",
	PositionCapability:               "position_capability",
	BroadcastPushAfterAck:            "broadcast_push_after_ack",
	ServerId:                         "server_id",
	ChShowType:                       "ch_show_type",
	AreaId:                           "area_id",
}

// NewDeviceDao creates and returns a new DAO object for table data access.
func NewDeviceDao(handlers ...gdb.ModelHandler) *DeviceDao {
	return &DeviceDao{
		group:    "default",
		table:    "device",
		columns:  deviceColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *DeviceDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *DeviceDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *DeviceDao) Columns() DeviceColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *DeviceDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *DeviceDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *DeviceDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
