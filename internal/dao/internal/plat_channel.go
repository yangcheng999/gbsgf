// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// PlatChannelDao is the data access object for the table plat_channel.
type PlatChannelDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  PlatChannelColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// PlatChannelColumns defines and stores column names for the table plat_channel.
type PlatChannelColumns struct {
	Id                 string //
	ChannelId          string //
	CustomDeviceId     string //
	CustomName         string //
	CustomManufacturer string //
	CustomModel        string //
	CustomOwner        string //
	CustomCivilCode    string //
	CustomBlock        string //
	CustomAddress      string //
	CustomParental     string //
	CustomParentId     string //
	CustomSafetyWay    string //
	CustomRegisterWay  string //
	CustomSecrecy      string //
	CustomStatus       string //
	CustomLongitude    string //
	CustomLatitude     string //
	CustomPtzType      string //
	GroupId            string //
	RegionId           string //
	SortIdx            string //
}

// platChannelColumns holds the columns for the table plat_channel.
var platChannelColumns = PlatChannelColumns{
	Id:                 "id",
	ChannelId:          "channel_id",
	CustomDeviceId:     "custom_device_id",
	CustomName:         "custom_name",
	CustomManufacturer: "custom_manufacturer",
	CustomModel:        "custom_model",
	CustomOwner:        "custom_owner",
	CustomCivilCode:    "custom_civil_code",
	CustomBlock:        "custom_block",
	CustomAddress:      "custom_address",
	CustomParental:     "custom_parental",
	CustomParentId:     "custom_parent_id",
	CustomSafetyWay:    "custom_safety_way",
	CustomRegisterWay:  "custom_register_way",
	CustomSecrecy:      "custom_secrecy",
	CustomStatus:       "custom_status",
	CustomLongitude:    "custom_longitude",
	CustomLatitude:     "custom_latitude",
	CustomPtzType:      "custom_ptz_type",
	GroupId:            "group_id",
	RegionId:           "region_id",
	SortIdx:            "sort_idx",
}

// NewPlatChannelDao creates and returns a new DAO object for table data access.
func NewPlatChannelDao(handlers ...gdb.ModelHandler) *PlatChannelDao {
	return &PlatChannelDao{
		group:    "default",
		table:    "plat_channel",
		columns:  platChannelColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *PlatChannelDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *PlatChannelDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *PlatChannelDao) Columns() PlatChannelColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *PlatChannelDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *PlatChannelDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *PlatChannelDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
