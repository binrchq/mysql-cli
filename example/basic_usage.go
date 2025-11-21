package main

import (
	"fmt"
	"log"
	"os"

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

	// 基本使用方式
	cli := mysqlcli.NewCLI(
		term,
		"localhost", // host
		3306,        // port
		"root",      // username
		"password",  // password
		"testdb",    // database
	)

	// 连接数据库
	if err := cli.Connect(); err != nil {
		log.Fatalf("Failed to connect: %v", err)
	}
	defer cli.Close()

	fmt.Println("Connected successfully!")

	// 启动交互式命令行
	if err := cli.Start(); err != nil {
		log.Fatalf("CLI error: %v", err)
	}
}

