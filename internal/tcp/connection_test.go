// internal/tcp/connection_test.go
package tcp

import (
	"net"
	"testing"
	"time"
)

func TestConnection(t *testing.T) {
	// net.Pipeを使用してメモリ内でTCP接続をシミュレート
	server, client := net.Pipe()
	defer server.Close()
	defer client.Close()

	// サーバー側のConnection
	serverConn := NewConnection(server, 5*time.Second, 5*time.Second)

	// クライアント側のConnection
	clientConn := NewConnection(client, 5*time.Second, 5*time.Second)

	// テストデータ
	testMessage := "Hello, TCP!\n"

	// クライアントから送信
	go func() {
		err := clientConn.Write([]byte(testMessage))
		if err != nil {
			t.Errorf("Failed to write: %v", err)
		}
	}()

	// サーバーで受信
	received, err := serverConn.ReadLine()
	if err != nil {
		t.Fatalf("Failed to read: %v", err)
	}

	if received != testMessage {
		t.Errorf("Expected %q, got %q", testMessage, received)
	}
}

func TestConnectionTimeout(t *testing.T) {
	server, client := net.Pipe()
	defer server.Close()
	defer client.Close()

	// 短いタイムアウトを設定
	conn := NewConnection(server, 100*time.Millisecond, 100*time.Millisecond)

	// タイムアウトをテスト
	_, err := conn.ReadLine()
	if err == nil {
		t.Error("Expected timeout error, got nil")
	}

	if !isTimeout(err) {
		t.Errorf("Expected timeout error, got: %v", err)
	}
}

func isTimeout(err error) bool {
	if netErr, ok := err.(net.Error); ok {
		return netErr.Timeout()
	}
	// カスタムタイムアウトエラーメッセージをチェック
	return err != nil && (err.Error() == "read timeout after 100ms" || err.Error() == "write timeout after 100ms")
}
