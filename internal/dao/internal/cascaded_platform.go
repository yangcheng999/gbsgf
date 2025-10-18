// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// CascadedPlatformDao is the data access object for the table cascaded_platform.
type CascadedPlatformDao struct {
	table    string                  // table is the underlying table name of the DAO.
	group    string                  // group is the database configuration group name of the current DAO.
	columns  CascadedPlatformColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler      // handlers for customized model modification.
}

// CascadedPlatformColumns defines and stores column names for the table cascaded_platform.
type CascadedPlatformColumns struct {
	Id                  string //
	Enable              string //
	Name                string //
	ServerGbId          string //
	ServerGbDomain      string //
	ServerIp            string //
	ServerPort          string //
	ClientIp            string //
	ClientPort          string //
	Username            string //
	Password            string //
	Expires             string //
	KeepTimeout         string //
	Transport           string //
	CivilCode           string //
	Manufacturer        string //
	Model               string //
	Address             string //
	CharacterSet        string //
	Rtcp                string //
	OnLine              string //
	RegisterWay         string //
	Secrecy             string //
	CreateTime          string //
	UpdateTime          string //
	CatalogWithPlatform string //
	CatalogWithGroup    string //
	CatalogWithRegion   string //
	AutoPushChannel     string //
}

// cascadedPlatformColumns holds the columns for the table cascaded_platform.
var cascadedPlatformColumns = CascadedPlatformColumns{
	Id:                  "id",
	Enable:              "enable",
	Name:                "name",
	ServerGbId:          "server_gb_id",
	ServerGbDomain:      "server_gb_domain",
	ServerIp:            "server_ip",
	ServerPort:          "server_port",
	ClientIp:            "client_ip",
	ClientPort:          "client_port",
	Username:            "username",
	Password:            "password",
	Expires:             "expires",
	KeepTimeout:         "keep_timeout",
	Transport:           "transport",
	CivilCode:           "civil_code",
	Manufacturer:        "manufacturer",
	Model:               "model",
	Address:             "address",
	CharacterSet:        "character_set",
	Rtcp:                "rtcp",
	OnLine:              "on_line",
	RegisterWay:         "register_way",
	Secrecy:             "secrecy",
	CreateTime:          "create_time",
	UpdateTime:          "update_time",
	CatalogWithPlatform: "catalog_with_platform",
	CatalogWithGroup:    "catalog_with_group",
	CatalogWithRegion:   "catalog_with_region",
	AutoPushChannel:     "auto_push_channel",
}

// NewCascadedPlatformDao creates and returns a new DAO object for table data access.
func NewCascadedPlatformDao(handlers ...gdb.ModelHandler) *CascadedPlatformDao {
	return &CascadedPlatformDao{
		group:    "default",
		table:    "cascaded_platform",
		columns:  cascadedPlatformColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *CascadedPlatformDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *CascadedPlatformDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *CascadedPlatformDao) Columns() CascadedPlatformColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *CascadedPlatformDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *CascadedPlatformDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *CascadedPlatformDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
