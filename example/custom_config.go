package main

import (
	"fmt"
	"log"
	"os"
	"time"

	mysqlcli "binrc.com/dbcli/mysql-cli"
)

// Terminal 简单的终端实现
type Terminal struct {
	*os.File
}

func (t *Terminal) Read(p []byte) (n int, error) {
	return os.Stdin.Read(p)
}

func (t *Terminal) Write(p []byte) (n int, error) {
	return os.Stdout.Write(p)
}

func main() {
	// 创建终端
	term := &Terminal{os.Stdout}

	// 自定义配置
	config := &mysqlcli.Config{
		Host:     "localhost",
		Port:     3306,
		Username: "root",
		Password: "password",
		Database: "testdb",

		// 字符集配置
		Charset:   "utf8mb4",
		Collation: "utf8mb4_unicode_ci",

		// 超时配置
		Timeout:      15 * time.Second, // 连接超时
		ReadTimeout:  60 * time.Second, // 读取超时
		WriteTimeout: 60 * time.Second, // 写入超时

		// 连接池配置
		MaxOpenConns:    20,           // 最大连接数
		MaxIdleConns:    10,           // 最大空闲连接
		ConnMaxLifetime: 2 * time.Hour, // 连接最大生命周期

		// 其他配置
		ParseTime:         true,          // 解析时间类型
		Loc:               "Asia/Shanghai", // 时区
		AllowNativePasswd: true,          // 允许原生密码

		// TLS 配置（可选）
		// TLS: "skip-verify",

		// 自定义参数
		CustomParams: "autocommit=1&sql_mode=TRADITIONAL",
	}

	// 使用配置创建 CLI
	cli := mysqlcli.NewCLIWithConfig(term, config)

	// 连接数据库
	if err := cli.Connect(); err != nil {
		log.Fatalf("Failed to connect: %v", err)
	}
	defer cli.Close()

	fmt.Println("Connected with custom config!")

	// 启动交互式命令行
	if err := cli.Start(); err != nil {
		log.Fatalf("CLI error: %v", err)
	}
}

