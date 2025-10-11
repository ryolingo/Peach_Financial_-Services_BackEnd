package main

import
(
	"net/http"
	"fmt"	
	"./handler"
)

func main()
{
	// ルーティングをhandlerに紐づける
	http.HandleFunc("/api/financial_data", handler.GetFinancialData)
	// サーバー起動
	log.Println("Webサーバーをポート8080で起動します...")
	log.Fatal(http.ListenAndServe(":8080", nil))
}