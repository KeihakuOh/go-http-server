package main

import (
	"io"
	"log"
	"net"
)

func main() {
	// 1. TCPリスナーを作成
	// "tcp"はネットワークタイプ、":8080"はアドレス（全インターフェースのポート8080）
	listener, err := net.Listen("tcp", ":8080")
	if err != nil {
		log.Fatal("Failed to listen:", err)
	}
	defer listener.Close()

	log.Println("Server is listening on :8080")

	// 2. 接続を受け入れる無限ループ
	for {
		// Accept()は新しい接続があるまでブロックする
		conn, err := listener.Accept()
		if err != nil {
			log.Println("Failed to accept connection:", err)
			continue
		}

		// 接続情報をログ出力
		log.Printf("New connection from %s", conn.RemoteAddr())

		// 3. 各接続を並行処理（goroutine）
		// これにより複数のクライアントを同時に処理できる
		go handleConnection(conn)
	}
}

func handleConnection(conn net.Conn) {
	// 関数終了時に接続を閉じる
	defer func() {
		log.Printf("Closing connection from %s", conn.RemoteAddr())
		conn.Close()
	}()

	// バッファを作成（1024バイト）
	buffer := make([]byte, 1024)

	for {
		// 4. データを読み込む
		// Read()は相手がデータを送信するまでブロックする
		n, err := conn.Read(buffer)
		if err != nil {
			if err != io.EOF {
				log.Printf("Read error from %s: %v", conn.RemoteAddr(), err)
			}
			// EOFは正常な切断
			break
		}

		// 5. 受信したデータを表示
		data := buffer[:n]
		log.Printf("Received from %s: %s", conn.RemoteAddr(), data)

		// 6. エコーバック（受信したデータをそのまま返す）
		_, err = conn.Write(data)
		if err != nil {
			log.Printf("Write error to %s: %v", conn.RemoteAddr(), err)
			break
		}
	}
}
