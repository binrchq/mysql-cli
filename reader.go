package mysql

import (
	"io"

	"github.com/chzyer/readline"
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

// NewReader 创建新的 Reader
func NewReader(term Terminal) *Reader {
	var stdin io.ReadCloser
	var stdout io.WriteCloser

	// 类型断言，确保实现了完整的接口
	if rc, ok := term.(io.ReadCloser); ok {
		stdin = rc
	} else {
		// 如果只实现了 io.Reader，包装成 io.ReadCloser
		stdin = io.NopCloser(term)
	}

	if wc, ok := term.(io.WriteCloser); ok {
		stdout = wc
	} else {
		// 如果只实现了 io.Writer，包装成 io.WriteCloser
		stdout = writeCloserWrapper{w: term}
	}

	rl, err := readline.NewEx(&readline.Config{
		Prompt:              "",
		InterruptPrompt:     "^C",
		EOFPrompt:           "exit",
		HistorySearchFold:   true,
		FuncFilterInputRune: filterInput,
		Stdin:               stdin,
		Stdout:              stdout,
	})
	if err != nil {
		panic(err)
	}
	return &Reader{rl: rl}
}

// writeCloserWrapper 包装 io.Writer 实现 io.WriteCloser
type writeCloserWrapper struct {
	w io.Writer
}

func (w writeCloserWrapper) Write(p []byte) (n int, err error) {
	return w.w.Write(p)
}

func (w writeCloserWrapper) Close() error {
	return nil
}

// ReadLine 读取一行输入
func (r *Reader) ReadLine() (string, error) {
	return r.rl.Readline()
}

// SetPrompt 设置提示符
func (r *Reader) SetPrompt(prompt string) {
	r.rl.SetPrompt(prompt)
}
