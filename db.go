// 数据库模块：封装 database/sql，当前以 MySQL 驱动为例
package zdem

import (
	"database/sql"

	_ "github.com/go-sql-driver/mysql"
)

// DB 对 sql.DB 的简单封装，提供常用方法
type DB struct {
	sql *sql.DB
}

// SQLExecutor 定义统一的 SQL 执行接口，兼容 *sql.DB 和 *sql.Tx
type SQLExecutor interface {
	Exec(query string, args ...any) (sql.Result, error)
	Query(query string, args ...any) (*sql.Rows, error)
	QueryRow(query string, args ...any) *sql.Row
}

// Tx 封装 sql.Tx，实现 SQLExecutor 接口
type Tx struct {
	sqlTx *sql.Tx
}

// 确保 DB 和 Tx 实现了 SQLExecutor 接口
var _ SQLExecutor = (*DB)(nil)
var _ SQLExecutor = (*Tx)(nil)

// GlobalDB 作为全局连接，方便示例项目使用
var GlobalDB *DB

// OpenMySQL 通过 DSN 打开 MySQL 连接
// DSN 示例：user:pass@tcp(127.0.0.1:3306)/dbname?parseTime=true&charset=utf8mb4&loc=Local
func OpenMySQL(dsn string) (*DB, error) {
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}
	// 验证连接是否可用
	if err := db.Ping(); err != nil {
		return nil, err
	}
	return &DB{sql: db}, nil
}

// InitMySQL 初始化全局连接
func InitMySQL(dsn string) error {
	db, err := OpenMySQL(dsn)
	if err != nil {
		return err
	}
	GlobalDB = db
	return nil
}

// Exec 执行写操作 SQL（INSERT/UPDATE/DELETE）
func (d *DB) Exec(query string, args ...any) (sql.Result, error) {
	return d.sql.Exec(query, args...)
}

// Query 执行查询，返回 Rows
func (d *DB) Query(query string, args ...any) (*sql.Rows, error) {
	return d.sql.Query(query, args...)
}

// QueryRow 执行查询，返回单行
func (d *DB) QueryRow(query string, args ...any) *sql.Row {
	return d.sql.QueryRow(query, args...)
}

// Close 关闭连接
func (d *DB) Close() error {
	return d.sql.Close()
}

// Begin 开启一个新事务
func (d *DB) Begin() (*Tx, error) {
	tx, err := d.sql.Begin()
	if err != nil {
		return nil, err
	}
	return &Tx{sqlTx: tx}, nil
}

// Tx 的方法实现

func (t *Tx) Exec(query string, args ...any) (sql.Result, error) {
	return t.sqlTx.Exec(query, args...)
}

func (t *Tx) Query(query string, args ...any) (*sql.Rows, error) {
	return t.sqlTx.Query(query, args...)
}

func (t *Tx) QueryRow(query string, args ...any) *sql.Row {
	return t.sqlTx.QueryRow(query, args...)
}

// Commit 提交事务
func (t *Tx) Commit() error {
	return t.sqlTx.Commit()
}

// Rollback 回滚事务
func (t *Tx) Rollback() error {
	return t.sqlTx.Rollback()
}
