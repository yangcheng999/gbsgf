// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// GbsgfBlacklistDao is the data access object for the table gbsgf_blacklist.
type GbsgfBlacklistDao struct {
	table    string                // table is the underlying table name of the DAO.
	group    string                // group is the database configuration group name of the current DAO.
	columns  GbsgfBlacklistColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler    // handlers for customized model modification.
}

// GbsgfBlacklistColumns defines and stores column names for the table gbsgf_blacklist.
type GbsgfBlacklistColumns struct {
	Id        string // 黑名单ID
	Ip        string // IP地址
	Remark    string // 备注
	Status    string // 状态
	CreatedAt string // 创建时间
	UpdatedAt string // 更新时间
}

// gbsgfBlacklistColumns holds the columns for the table gbsgf_blacklist.
var gbsgfBlacklistColumns = GbsgfBlacklistColumns{
	Id:        "id",
	Ip:        "ip",
	Remark:    "remark",
	Status:    "status",
	CreatedAt: "created_at",
	UpdatedAt: "updated_at",
}

// NewGbsgfBlacklistDao creates and returns a new DAO object for table data access.
func NewGbsgfBlacklistDao(handlers ...gdb.ModelHandler) *GbsgfBlacklistDao {
	return &GbsgfBlacklistDao{
		group:    "default",
		table:    "gbsgf_blacklist",
		columns:  gbsgfBlacklistColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *GbsgfBlacklistDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *GbsgfBlacklistDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *GbsgfBlacklistDao) Columns() GbsgfBlacklistColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *GbsgfBlacklistDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *GbsgfBlacklistDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *GbsgfBlacklistDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
