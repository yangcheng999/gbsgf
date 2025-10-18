// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// PlatGroupDao is the data access object for the table plat_group.
type PlatGroupDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  PlatGroupColumns   // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// PlatGroupColumns defines and stores column names for the table plat_group.
type PlatGroupColumns struct {
	Id              string //
	ParentId        string //
	Name            string //
	Code            string //
	SortIdx         string //
	GroupType       string //
	BusinessGroupId string //
}

// platGroupColumns holds the columns for the table plat_group.
var platGroupColumns = PlatGroupColumns{
	Id:              "id",
	ParentId:        "parent_id",
	Name:            "name",
	Code:            "code",
	SortIdx:         "sort_idx",
	GroupType:       "group_type",
	BusinessGroupId: "business_group_id",
}

// NewPlatGroupDao creates and returns a new DAO object for table data access.
func NewPlatGroupDao(handlers ...gdb.ModelHandler) *PlatGroupDao {
	return &PlatGroupDao{
		group:    "default",
		table:    "plat_group",
		columns:  platGroupColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *PlatGroupDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *PlatGroupDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *PlatGroupDao) Columns() PlatGroupColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *PlatGroupDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *PlatGroupDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *PlatGroupDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
