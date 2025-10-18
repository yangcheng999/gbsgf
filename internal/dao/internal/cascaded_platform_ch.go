// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// CascadedPlatformChDao is the data access object for the table cascaded_platform_ch.
type CascadedPlatformChDao struct {
	table    string                    // table is the underlying table name of the DAO.
	group    string                    // group is the database configuration group name of the current DAO.
	columns  CascadedPlatformChColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler        // handlers for customized model modification.
}

// CascadedPlatformChColumns defines and stores column names for the table cascaded_platform_ch.
type CascadedPlatformChColumns struct {
	Id         string //
	CasPlatId  string //
	PlatChanId string //
}

// cascadedPlatformChColumns holds the columns for the table cascaded_platform_ch.
var cascadedPlatformChColumns = CascadedPlatformChColumns{
	Id:         "id",
	CasPlatId:  "cas_plat_id",
	PlatChanId: "plat_chan_id",
}

// NewCascadedPlatformChDao creates and returns a new DAO object for table data access.
func NewCascadedPlatformChDao(handlers ...gdb.ModelHandler) *CascadedPlatformChDao {
	return &CascadedPlatformChDao{
		group:    "default",
		table:    "cascaded_platform_ch",
		columns:  cascadedPlatformChColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *CascadedPlatformChDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *CascadedPlatformChDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *CascadedPlatformChDao) Columns() CascadedPlatformChColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *CascadedPlatformChDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *CascadedPlatformChDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *CascadedPlatformChDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
