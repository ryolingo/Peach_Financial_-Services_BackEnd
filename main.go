package main

import (
	"log"
	"net/http"
	"financial-app/handler"
)

func main() {
	// "/api/financial_data" URLへのアクセスがあったら、handler.GetFinancialData関数を呼び出すよ
	http.HandleFunc("/api/financial_data", handler.GetFinancialData)

	// サーバーをポート8080で起動
	log.Println("Webサーバーをポート8080で起動...")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal("サーバーの起動に失敗: ", err)
	}
}