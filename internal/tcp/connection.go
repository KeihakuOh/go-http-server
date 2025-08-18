// internal/tcp/connection.go
package tcp

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"time"
)

// Connection はTCP接続を管理する構造体
type Connection struct {
	conn         net.Conn
	reader       *bufio.Reader
	writer       *bufio.Writer
	readTimeout  time.Duration
	writeTimeout time.Duration
}

// NewConnection は新しいConnection構造体を作成
func NewConnection(conn net.Conn, readTimeout, writeTimeout time.Duration) *Connection {
	return &Connection{
		conn:         conn,
		reader:       bufio.NewReader(conn),
		writer:       bufio.NewWriter(conn),
		readTimeout:  readTimeout,
		writeTimeout: writeTimeout,
	}
}

// ReadLine は1行読み込む（タイムアウト付き）
func (c *Connection) ReadLine() (string, error) {
	// 読み込みタイムアウトを設定
	if err := c.conn.SetReadDeadline(time.Now().Add(c.readTimeout)); err != nil {
		return "", err
	}

	line, err := c.reader.ReadString('\n')
	if err != nil {
		if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
			return "", fmt.Errorf("read timeout after %v", c.readTimeout)
		}
		return "", err
	}

	return line, nil
}

// Write はデータを書き込む（タイムアウト付き）
func (c *Connection) Write(data []byte) error {
	// 書き込みタイムアウトを設定
	if err := c.conn.SetWriteDeadline(time.Now().Add(c.writeTimeout)); err != nil {
		return err
	}

	n, err := c.writer.Write(data)
	if err != nil {
		if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
			return fmt.Errorf("write timeout after %v", c.writeTimeout)
		}
		return err
	}

	if n != len(data) {
		return io.ErrShortWrite
	}

	// バッファをフラッシュ
	return c.writer.Flush()
}

// Close は接続を閉じる
func (c *Connection) Close() error {
	return c.conn.Close()
}

// RemoteAddr はリモートアドレスを返す
func (c *Connection) RemoteAddr() net.Addr {
	return c.conn.RemoteAddr()
}
