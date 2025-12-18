package zdem

import (
	"database/sql"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"time"
)

// Session 负责链式调用构建 SQL
type Session struct {
	db         SQLExecutor
	tableName  string
	selectCols string
	joinSQL    strings.Builder
	whereSQL   strings.Builder
	whereArgs  []interface{}
	orderBySQL string
	limit      int
	offset     int
	dest       interface{} // 目标 struct 指针
}

// NewSession 创建一个新的 Session
func NewSession(db SQLExecutor, value interface{}) *Session {
	s := &Session{db: db}
	if value != nil {
		s.dest = value
		t := reflect.TypeOf(value)
		if t.Kind() == reflect.Ptr {
			t = t.Elem()
		}
		// 简单的表名推断：结构体名转 snake_case + s
		// 实际项目中可以增加 TableName() 接口支持自定义
		s.tableName = toSnakeCase(t.Name()) + "s"
	}
	return s
}

// Model 初始化一个 Session，并根据结构体推断表名
// 规则：User -> users, UserInfo -> user_infos
func (d *DB) Model(value interface{}) *Session {
	return NewSession(d, value)
}

// Model (Tx) 初始化一个 Session，用于事务操作
func (t *Tx) Model(value interface{}) *Session {
	return NewSession(t, value)
}

// Table 设置表名
func (d *DB) Table(tableName string) *Session {
	s := NewSession(d, nil)
	s.tableName = tableName
	return s
}

// Table (Tx) 设置表名
func (t *Tx) Table(tableName string) *Session {
	s := NewSession(t, nil)
	s.tableName = tableName
	return s
}

// Table (Session) 覆盖表名
func (s *Session) Table(tableName string) *Session {
	s.tableName = tableName
	return s
}

// Select 设置查询字段
func (s *Session) Select(cols string) *Session {
	s.selectCols = cols
	return s
}

// LeftJoin 左连接
func (s *Session) LeftJoin(table, alias, on string) *Session {
	s.joinSQL.WriteString(fmt.Sprintf(" LEFT JOIN %s AS %s ON %s", table, alias, on))
	return s
}

// Where 添加查询条件
func (s *Session) Where(desc string, args ...interface{}) *Session {
	desc = strings.TrimSpace(desc)
	// 如果 desc 以 "and " 或 "or " 开头（不区分大小写），则移除
	if len(desc) > 4 && strings.EqualFold(desc[:4], "and ") {
		desc = desc[4:]
	} else if len(desc) > 3 && strings.EqualFold(desc[:3], "or ") {
		desc = desc[3:]
	}

	if s.whereSQL.Len() == 0 {
		s.whereSQL.WriteString(" WHERE ")
	} else {
		s.whereSQL.WriteString(" AND ")
	}
	s.whereSQL.WriteString(desc)
	s.whereArgs = append(s.whereArgs, args...)
	return s
}

// And 是 Where 的别名，用于链式调用更自然
func (s *Session) And(desc string, args ...interface{}) *Session {
	return s.Where(desc, args...)
}

// OrderBy 设置排序
func (s *Session) OrderBy(order string) *Session {
	s.orderBySQL = order
	return s
}

// Page 设置分页
func (s *Session) Page(pageSize, pageNo int) *Session {
	if pageNo < 1 {
		pageNo = 1
	}
	s.limit = pageSize
	s.offset = (pageNo - 1) * pageSize
	return s
}

// Limit 设置 Limit
func (s *Session) Limit(limit int) *Session {
	s.limit = limit
	return s
}

// Offset 设置 Offset
func (s *Session) Offset(offset int) *Session {
	s.offset = offset
	return s
}

// buildSelectQuery 构建 SELECT 语句
func (s *Session) buildSelectQuery(isCount bool) string {
	var cols string
	if isCount {
		cols = "COUNT(*)"
	} else if s.selectCols != "" {
		cols = s.selectCols
	} else {
		cols = "*"
	}

	query := fmt.Sprintf("SELECT %s FROM %s", cols, s.tableName)
	if s.joinSQL.Len() > 0 {
		query += s.joinSQL.String()
	}
	if s.whereSQL.Len() > 0 {
		query += s.whereSQL.String()
	}
	if !isCount {
		if s.orderBySQL != "" {
			query += " ORDER BY " + s.orderBySQL
		}
		if s.limit > 0 {
			query += fmt.Sprintf(" LIMIT %d", s.limit)
			if s.offset > 0 {
				query += fmt.Sprintf(" OFFSET %d", s.offset)
			}
		}
	}
	return query
}

// logSQL 记录 SQL 执行日志，如果执行超过 500ms 则标记为慢查询
func (s *Session) logSQL(sql string, args []interface{}) {
	if GlobalConfig.Debug {
		// Info("[ZDEM-ORM] SQL: %s | Args: %v", sql, args)
		// 使用内部方法跳过 Caller 显示，避免暴露 orm.go
		if msg := DefaultLogger.formatLog(INFO, -1, "[ZDEM-ORM] SQL: %s | Args: %v", sql, args); msg != "" {
			DefaultLogger.logger.Println(msg)
		}
	}
}

// logSQLFinish 在执行后调用，记录耗时
func (s *Session) logSQLFinish(sql string, args []interface{}, start time.Time) {
	cost := time.Since(start)
	if cost > 500*time.Millisecond {
		// Error("[ZDEM-SLOW-SQL] %v | SQL: %s | Args: %v", cost, sql, args)
		if msg := DefaultLogger.formatLog(ERROR, -1, "[ZDEM-SLOW-SQL] %v | SQL: %s | Args: %v", cost, sql, args); msg != "" {
			DefaultLogger.logger.Println(msg)
		}
	} else if GlobalConfig.Debug {
		// Info("[ZDEM-ORM] Done | Cost: %v", cost)
		if msg := DefaultLogger.formatLog(INFO, -1, "[ZDEM-ORM] Done | Cost: %v", cost); msg != "" {
			DefaultLogger.logger.Println(msg)
		}
	}
}

// Count 查询数量
func (s *Session) Count() (int64, error) {
	query := s.buildSelectQuery(true)
	s.logSQL(query, s.whereArgs)
	start := time.Now()
	defer s.logSQLFinish(query, s.whereArgs, start)

	var count int64
	err := s.db.QueryRow(query, s.whereArgs...).Scan(&count)
	if err != nil {
		return 0, err
	}
	return count, nil
}

// ModelRows 执行查询并返回 *Rows 包装对象
func (s *Session) ModelRows() (*Rows, error) {
	query := s.buildSelectQuery(false)
	s.logSQL(query, s.whereArgs)
	start := time.Now()
	defer s.logSQLFinish(query, s.whereArgs, start)

	rows, err := s.db.Query(query, s.whereArgs...)
	if err != nil {
		return nil, err
	}
	return &Rows{rows: rows}, nil
}

// Rows 包装 sql.Rows，提供 Scan 方法
type Rows struct {
	rows *sql.Rows
}

// Next 包装 sql.Rows.Next
func (r *Rows) Next() bool {
	return r.rows.Next()
}

// Close 包装 sql.Rows.Close
func (r *Rows) Close() error {
	return r.rows.Close()
}

// Scan 将当前行扫描到结构体中
func (r *Rows) Scan(dest interface{}) error {
	destValue := reflect.Indirect(reflect.ValueOf(dest))
	if destValue.Kind() != reflect.Struct {
		return errors.New("dest must be a struct pointer")
	}

	columns, err := r.rows.Columns()
	if err != nil {
		return err
	}

	// 建立字段映射：column_name -> Field Value
	fieldMap := make(map[string]reflect.Value)
	for i := 0; i < destValue.NumField(); i++ {
		field := destValue.Type().Field(i)

		// 1. 尝试获取 db 标签 (用户需求)
		tag := field.Tag.Get("db")
		if tag != "" {
			// db 标签可能包含选项，如 "id;autoincr"，只取第一部分
			parts := strings.Split(tag, ";")
			if len(parts) > 0 {
				fieldMap[parts[0]] = destValue.Field(i)
			}
			continue
		}

		// 2. 尝试获取 zdem 标签 (框架原有)
		tag = field.Tag.Get("zdem")
		if tag != "" {
			fieldMap[tag] = destValue.Field(i)
			continue
		}

		// 3. 默认蛇形命名
		fieldMap[toSnakeCase(field.Name)] = destValue.Field(i)
	}

	// 构造 Scan 参数
	scanArgs := make([]interface{}, len(columns))
	for i, col := range columns {
		if val, ok := fieldMap[col]; ok {
			scanArgs[i] = val.Addr().Interface()
		} else {
			var ignore interface{}
			scanArgs[i] = &ignore
		}
	}

	return r.rows.Scan(scanArgs...)
}

// Get 查询单条记录并填充到 dest (Model 传入的结构体)
// 用法：dbs.Model(&user).Where("id = ?", 1).Get()
// 或者：dbs.Model(nil).Table("users").Where(...).Get(&user)
func (s *Session) Get(dest ...interface{}) error {
	target := s.dest
	if len(dest) > 0 {
		target = dest[0]
	}
	if target == nil {
		return errors.New("model or dest cannot be nil")
	}

	s.Limit(1)
	rows, err := s.ModelRows()
	if err != nil {
		return err
	}
	defer rows.Close()

	if !rows.Next() {
		return errors.New("record not found")
	}

	return rows.Scan(target)
}

// Find 查询多条记录
// 用法：var users []User; dbs.Model(&users).Where(...).Find()
func (s *Session) Find(dest ...interface{}) error {
	target := s.dest
	if len(dest) > 0 {
		target = dest[0]
	}

	destSlice := reflect.Indirect(reflect.ValueOf(target))
	if destSlice.Kind() != reflect.Slice {
		return errors.New("dest must be a slice")
	}
	elemType := destSlice.Type().Elem()

	// 如果 Model 传的是 &[]User，表名推断可能不准，这里再次修正（如果是 Slice，取元素名）
	if s.tableName == "" || strings.HasPrefix(s.tableName, "[]") {
		// 修正表名逻辑：如果 Model 传的是切片，取元素类型
		baseType := elemType
		if baseType.Kind() == reflect.Ptr {
			baseType = baseType.Elem()
		}
		s.tableName = toSnakeCase(baseType.Name()) + "s"
	}

	rows, err := s.ModelRows()
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		elemPtr := reflect.New(elemType)
		if elemType.Kind() != reflect.Ptr {
			// 如果是 []User，elemPtr 是 *User
			// Scan 需要 *User
		} else {
			// 如果是 []*User，elemPtr 是 **User，我们需要 *User
			elemPtr = reflect.New(elemType.Elem())
		}

		// 统一获取 *User 进行 Scan
		scanTarget := elemPtr
		if scanTarget.Kind() == reflect.Ptr && scanTarget.Elem().Kind() == reflect.Ptr {
			// 针对 []*User 的情况，Scan 需要的是 Struct 的指针
			// 这里逻辑稍微复杂，为了简化，我们假设 scanTarget 最终都能拿到 Struct 指针
			scanTarget = scanTarget.Elem() // 获取 *User
		}

		// 注意：reflect.New(Type) 返回的是 *Type
		// 如果 Type 是 User，返回 *User。 Scan(*User) OK。
		// 如果 Type 是 *User，返回 **User。 Scan(**User) 报错，Scan 需要 *Struct。

		var valToScan interface{}
		if elemType.Kind() == reflect.Ptr {
			// elemType 是 *User
			// elemPtr 是 **User
			// 我们需要创建一个 User 实例，然后 Scan 到它
			realElem := reflect.New(elemType.Elem()) // *User
			valToScan = realElem.Interface()
			elemPtr = realElem // 将 *User 赋值给 **User 所指向的值？不对
			// 对于 []*User，我们需要 append *User
			// Scan 接受 struct 指针

			if err := rows.Scan(valToScan); err != nil {
				return err
			}
			destSlice.Set(reflect.Append(destSlice, realElem))
		} else {
			// elemType 是 User
			// elemPtr 是 *User
			valToScan = elemPtr.Interface()
			if err := rows.Scan(valToScan); err != nil {
				return err
			}
			destSlice.Set(reflect.Append(destSlice, elemPtr.Elem()))
		}
	}
	return nil
}

// Create 插入数据
// 用法：user := User{Name: "xx"}; dbs.Model(&user).Create()
func (s *Session) Create() error {
	target := s.dest
	val := reflect.Indirect(reflect.ValueOf(target))

	var cols []string
	var vars []string
	var args []interface{}

	for i := 0; i < val.NumField(); i++ {
		field := val.Type().Field(i)
		// 忽略 ID 自增字段（简单判断：名字叫 ID 且值为 0）
		if field.Name == "Id" || field.Name == "ID" {
			idVal := val.Field(i).Int() // 假设是 Int
			if idVal == 0 {
				continue
			}
		}

		columnName := field.Tag.Get("zdem")
		if columnName == "" {
			columnName = field.Tag.Get("db")
			if columnName != "" {
				columnName = strings.Split(columnName, ";")[0]
			}
		}
		if columnName == "" {
			columnName = toSnakeCase(field.Name)
		}
		cols = append(cols, columnName)
		vars = append(vars, "?")
		args = append(args, val.Field(i).Interface())
	}

	sqlStr := fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s)", s.tableName, strings.Join(cols, ", "), strings.Join(vars, ", "))
	s.logSQL(sqlStr, args)
	start := time.Now()
	defer s.logSQLFinish(sqlStr, args, start)

	res, err := s.db.Exec(sqlStr, args...)
	if err != nil {
		return err
	}

	// 回填 ID
	id, err := res.LastInsertId()
	if err == nil {
		// 尝试设置 ID 字段
		idField := val.FieldByName("Id")
		if !idField.IsValid() {
			idField = val.FieldByName("ID")
		}
		if idField.IsValid() && idField.CanSet() {
			idField.SetInt(id)
		}
	}
	return nil
}

// Update 更新数据
// 用法：dbs.Model(&user).Where("id=?", 1).Update(map[string]interface{}{"name": "new"})
// 或者：dbs.Model(&user).Update(user) // 全量更新（除 ID）
func (s *Session) Update(data interface{}) error {
	var sets []string
	var args []interface{}

	val := reflect.ValueOf(data)
	if val.Kind() == reflect.Map {
		// Map 更新
		iter := val.MapRange()
		for iter.Next() {
			k := iter.Key().String()
			v := iter.Value().Interface()
			sets = append(sets, fmt.Sprintf("%s = ?", k))
			args = append(args, v)
		}
	} else if val.Kind() == reflect.Ptr || val.Kind() == reflect.Struct {
		// Struct 更新
		val = reflect.Indirect(val)
		for i := 0; i < val.NumField(); i++ {
			field := val.Type().Field(i)
			if field.Name == "Id" || field.Name == "ID" {
				continue
			}
			columnName := field.Tag.Get("zdem")
			if columnName == "" {
				columnName = field.Tag.Get("db")
				if columnName != "" {
					columnName = strings.Split(columnName, ";")[0]
				}
			}
			if columnName == "" {
				columnName = toSnakeCase(field.Name)
			}
			sets = append(sets, fmt.Sprintf("%s = ?", columnName))
			args = append(args, val.Field(i).Interface())
		}
	}

	args = append(args, s.whereArgs...) // 追加 Where 参数

	sqlStr := fmt.Sprintf("UPDATE %s SET %s%s", s.tableName, strings.Join(sets, ", "), s.whereSQL.String())
	s.logSQL(sqlStr, args)
	start := time.Now()
	defer s.logSQLFinish(sqlStr, args, start)

	_, err := s.db.Exec(sqlStr, args...)
	return err
}

// Delete 删除数据
func (s *Session) Delete() error {
	sqlStr := fmt.Sprintf("DELETE FROM %s%s", s.tableName, s.whereSQL.String())
	s.logSQL(sqlStr, s.whereArgs)
	start := time.Now()
	defer s.logSQLFinish(sqlStr, s.whereArgs, start)

	_, err := s.db.Exec(sqlStr, s.whereArgs...)
	return err
}

// 工具：驼峰转蛇形 UserInfo -> user_info
func toSnakeCase(str string) string {
	var matchFirstCap = true
	var sb strings.Builder
	for i, c := range str {
		if c >= 'A' && c <= 'Z' {
			if !matchFirstCap && i > 0 {
				sb.WriteRune('_')
			}
			sb.WriteRune(c + 32)
			matchFirstCap = false
		} else {
			sb.WriteRune(c)
			matchFirstCap = true
		}
	}
	return sb.String()
}
