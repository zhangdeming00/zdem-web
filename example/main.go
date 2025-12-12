package main

import (
	"fmt"
	"io/ioutil"
	"gitee.com/zhang-deming-666/zdem-web"
)

type User struct {
	Id    int64  `zdem:"id"`
	Name  string `zdem:"user_name"`
	Email string `zdem:"email_addr"`
}

func main() {
	// 开启 Debug 模式
	zdem.SetDebug(true)
	
	r := zdem.New()
	r.Use(zdem.Logger())

	// 请根据实际情况修改 DSN
	dsn := "root:root@tcp(127.0.0.1:3306)/zdem_test?parseTime=true&charset=utf8mb4&loc=Local"
	// 初始化数据库（如果连接失败仅打印错误，方便无数据库环境演示）
	if err := zdem.InitMySQL(dsn); err != nil {
		fmt.Printf("[Warning] Database init failed: %v\n", err)
	} else {
		fmt.Println("[Info] Database connected successfully")
	}

	// 静态页面
	r.GET("/", func(c *zdem.Context) {
		content, err := ioutil.ReadFile("example/index.html")
		if err != nil {
			c.String(500, "Load index.html error: %v", err)
			return
		}
		c.SetHeader("Content-Type", "text/html; charset=utf-8")
		c.Status(200)
		c.Writer.Write(content)
	})

	api := r.Group("/api/users")
	
	// 查询列表
	api.GET("/", func(c *zdem.Context) {
		var users []User
		if zdem.GlobalDB == nil {
			c.Json(500, zdem.H{"error": "db not connected"})
			return
		}
		if err := zdem.GlobalDB.Model(&users).Find(); err != nil {
			c.Json(500, zdem.H{"error": err.Error()})
			return
		}
		c.Json(200, zdem.H{"data": users})
	})

	// 创建用户
	api.POST("/", func(c *zdem.Context) {
		var u User
		if err := c.BindJSON(&u); err != nil {
			c.Json(400, zdem.H{"error": err.Error()})
			return
		}
		if err := zdem.GlobalDB.Model(&u).Create(); err != nil {
			c.Json(500, zdem.H{"error": err.Error()})
			return
		}
		c.Json(200, zdem.H{"message": "created", "id": u.Id})
	})

	// 更新用户
	api.PUT("/:id", func(c *zdem.Context) {
		id := c.Param("id")
		var u User
		if err := c.BindJSON(&u); err != nil {
			c.Json(400, zdem.H{"error": err.Error()})
			return
		}
		// 演示：只更新 JSON 中提供的字段，这里假设全量更新
		if err := zdem.GlobalDB.Model(&u).Where("id = ?", id).Update(u); err != nil {
			c.Json(500, zdem.H{"error": err.Error()})
			return
		}
		c.Json(200, zdem.H{"message": "updated"})
	})

	// 删除用户
	api.DELETE("/:id", func(c *zdem.Context) {
		id := c.Param("id")
		if err := zdem.GlobalDB.Model(&User{}).Where("id = ?", id).Delete(); err != nil {
			c.Json(500, zdem.H{"error": err.Error()})
			return
		}
		c.Json(200, zdem.H{"message": "deleted"})
	})

	// 事务演示
	r.GET("/tx-demo", func(c *zdem.Context) {
		if zdem.GlobalDB == nil {
			c.Json(500, zdem.H{"error": "db not connected"})
			return
		}
		
		// 1. 开启事务
		tx, err := zdem.GlobalDB.Begin()
		if err != nil {
			c.Json(500, zdem.H{"error": "begin tx failed"})
			return
		}
		// 确保回滚（Commit 后 Rollback 无效）
		defer tx.Rollback()

		// 2. 事务操作：创建用户
		u := User{Name: "tx_user", Email: "tx@test.com"}
		// 注意使用 tx.Model
		if err := tx.Model(&u).Create(); err != nil {
			c.Json(500, zdem.H{"error": "create failed: " + err.Error()})
			return
		}

		// 3. 事务操作：修改用户
		if err := tx.Model(&u).Where("id = ?", u.Id).Update(zdem.H{"user_name": "tx_user_updated"}); err != nil {
			c.Json(500, zdem.H{"error": "update failed: " + err.Error()})
			return
		}

		// 4. 提交事务
		if err := tx.Commit(); err != nil {
			c.Json(500, zdem.H{"error": "commit failed"})
			return
		}

		c.Json(200, zdem.H{"message": "transaction success", "new_user_id": u.Id, "note": "Created and Updated in Transaction"})
	})

	fmt.Println("Server running at http://localhost:8080")
	r.Run(":8080")
}
