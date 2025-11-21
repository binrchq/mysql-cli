package mysql

import (
	"github.com/chzyer/readline"
	"github.com/brckubo/ssh"
)

// Reader 从终端读取输入
type Reader struct {
	rl *readline.Instance
}

// filterInput 过滤输入（复制自TUI）
func filterInput(r rune) (rune, bool) {
	switch r {
	case readline.CharCtrlZ:
		return r, false
	}
	return r, true
}

// NewReader 创建新的 Reader（完全复制TUI的方式）
func NewReader(term interface{}) *Reader {
	// 如果是 ssh.Session 类型，直接使用
	var sess ssh.Session
	switch v := term.(type) {
	case ssh.Session:
		sess = v
	default:
		panic("term must be ssh.Session type")
	}
	
	rl, err := readline.NewEx(&readline.Config{
		Prompt:              "",
		InterruptPrompt:     "^C",
		EOFPrompt:           "exit",
		HistorySearchFold:   true,
		FuncFilterInputRune: filterInput,
		Stdin:               sess,
		Stdout:              sess,
	})
	if err != nil {
		panic(err)
	}
	return &Reader{rl: rl}
}

// ReadLine 读取一行输入
func (r *Reader) ReadLine() (string, error) {
	return r.rl.Readline()
}

// SetPrompt 设置提示符
func (r *Reader) SetPrompt(prompt string) {
	r.rl.SetPrompt(prompt)
}

