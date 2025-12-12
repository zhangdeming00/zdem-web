package zdem

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
)

// Session 负责链式调用构建 SQL
type Session struct {
	db        SQLExecutor
	tableName string
	whereSQL  strings.Builder
	whereArgs []interface{}
	dest      interface{} // 目标 struct 指针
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

// Where 添加查询条件
func (s *Session) Where(desc string, args ...interface{}) *Session {
	if s.whereSQL.Len() == 0 {
		s.whereSQL.WriteString(" WHERE ")
	} else {
		s.whereSQL.WriteString(" AND ")
	}
	s.whereSQL.WriteString(desc)
	s.whereArgs = append(s.whereArgs, args...)
	return s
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

	query := "SELECT * FROM " + s.tableName + s.whereSQL.String()
	if GlobalConfig.Debug {
		fmt.Printf("[ZDEM-ORM] SQL: %s | Args: %v\n", query, s.whereArgs)
	}
	rows, err := s.db.Query(query, s.whereArgs...)
	if err != nil {
		return err
	}
	defer rows.Close()

	if !rows.Next() {
		return errors.New("record not found")
	}

	// 利用反射将 columns 映射到 struct fields
	columns, _ := rows.Columns()
	destValue := reflect.Indirect(reflect.ValueOf(target))

	// 创建用于 Scan 的 slice
	scanArgs := make([]interface{}, len(columns))
	fieldMap := make(map[string]reflect.Value)

	// 预先建立字段映射：db_column -> field_value
	for i := 0; i < destValue.NumField(); i++ {
		field := destValue.Type().Field(i)
		// 优先使用 tag：`zdem:"column_name"`
		fieldName := field.Tag.Get("zdem")
		if fieldName == "" {
			fieldName = toSnakeCase(field.Name)
		}
		fieldMap[fieldName] = destValue.Field(i)
	}

	for i, col := range columns {
		if val, ok := fieldMap[col]; ok {
			scanArgs[i] = val.Addr().Interface()
		} else {
			// 如果结构体没有这个字段，就 Scan 到一个空接口丢弃
			var ignore interface{}
			scanArgs[i] = &ignore
		}
	}

	return rows.Scan(scanArgs...)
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
	// 获取切片元素的类型（例如 User）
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

	query := "SELECT * FROM " + s.tableName + s.whereSQL.String()
	if GlobalConfig.Debug {
		fmt.Printf("[ZDEM-ORM] SQL: %s | Args: %v\n", query, s.whereArgs)
	}
	rows, err := s.db.Query(query, s.whereArgs...)
	if err != nil {
		return err
	}
	defer rows.Close()

	columns, _ := rows.Columns()

	for rows.Next() {
		// 创建一个新的元素实例：new(User)
		elemPtr := reflect.New(elemType)
		if elemType.Kind() != reflect.Ptr {
			// 如果是 []User，elemPtr 是 *User
			// 扫描逻辑需要 *User
		}

		elemVal := reflect.Indirect(elemPtr) // User 结构体值

		scanArgs := make([]interface{}, len(columns))
		fieldMap := make(map[string]reflect.Value)

		// 映射字段
		baseVal := elemVal
		if baseVal.Kind() == reflect.Ptr {
			baseVal = baseVal.Elem()
		}

		for i := 0; i < baseVal.NumField(); i++ {
			field := baseVal.Type().Field(i)
			fieldName := field.Tag.Get("zdem")
			if fieldName == "" {
				fieldName = toSnakeCase(field.Name)
			}
			fieldMap[fieldName] = baseVal.Field(i)
		}

		for i, col := range columns {
			if val, ok := fieldMap[col]; ok {
				scanArgs[i] = val.Addr().Interface()
			} else {
				var ignore interface{}
				scanArgs[i] = &ignore
			}
		}

		if err := rows.Scan(scanArgs...); err != nil {
			return err
		}

		// 将新元素追加到切片
		if elemType.Kind() == reflect.Ptr {
			// [] *User
			destSlice.Set(reflect.Append(destSlice, elemPtr))
		} else {
			// [] User
			destSlice.Set(reflect.Append(destSlice, elemVal))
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
			columnName = toSnakeCase(field.Name)
		}
		cols = append(cols, columnName)
		vars = append(vars, "?")
		args = append(args, val.Field(i).Interface())
	}

	sqlStr := fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s)", s.tableName, strings.Join(cols, ", "), strings.Join(vars, ", "))
	if GlobalConfig.Debug {
		fmt.Printf("[ZDEM-ORM] SQL: %s | Args: %v\n", sqlStr, args)
	}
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
				columnName = toSnakeCase(field.Name)
			}
			sets = append(sets, fmt.Sprintf("%s = ?", columnName))
			args = append(args, val.Field(i).Interface())
		}
	}

	args = append(args, s.whereArgs...) // 追加 Where 参数

	sqlStr := fmt.Sprintf("UPDATE %s SET %s%s", s.tableName, strings.Join(sets, ", "), s.whereSQL.String())
	if GlobalConfig.Debug {
		fmt.Printf("[ZDEM-ORM] SQL: %s | Args: %v\n", sqlStr, args)
	}
	_, err := s.db.Exec(sqlStr, args...)
	return err
}

// Delete 删除数据
func (s *Session) Delete() error {
	sqlStr := fmt.Sprintf("DELETE FROM %s%s", s.tableName, s.whereSQL.String())
	if GlobalConfig.Debug {
		fmt.Printf("[ZDEM-ORM] SQL: %s | Args: %v\n", sqlStr, s.whereArgs)
	}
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
