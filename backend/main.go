package main

import (
	"financial-app/handler"
	"log"
	"net/http"
	"os"
	"strings"
)

// loadEnv tries to read environment variables from "env" or ".env" file in the working directory.
func loadEnv() {
	candidates := []string{"env", ".env"}
	for _, fname := range candidates {
		b, err := os.ReadFile(fname)
		if err != nil {
			continue
		}
		lines := strings.Split(string(b), "\n")
		count := 0
		for _, ln := range lines {
			line := strings.TrimSpace(ln)
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			if idx := strings.Index(line, "="); idx > 0 {
				key := strings.TrimSpace(line[:idx])
				val := strings.TrimSpace(line[idx+1:])
				// trim optional surrounding quotes
				if len(val) >= 2 {
					if (val[0] == '"' && val[len(val)-1] == '"') || (val[0] == '\'' && val[len(val)-1] == '\'') {
						val = val[1 : len(val)-1]
					}
				}
				if key != "" {
					_ = os.Setenv(key, val)
					count++
				}
			}
		}
		log.Printf("Loaded %d env vars from %s", count, fname)
		break
	}
}

func main() {
	// Load env variables from local file if present (supports "env" or ".env")
	loadEnv()
	if k := os.Getenv("API_KEY"); k != "" {
		log.Printf("API_KEY loaded (len=%d)", len(k))
	} else {
		log.Printf("API_KEY not found in environment; requests will fail until it's set")
	}

	// "/api/financial_data" URLへのアクセスがあったら、handler.GetFinancialData関数を呼び出すよ
	http.HandleFunc("/api/financial_data", handler.GetFinancialData)
	
	// "/api/financial_data_batch" URLへのアクセスがあったら、handler.GetFinancialDataBatch関数を呼び出す
	http.HandleFunc("/api/financial_data_batch", handler.GetFinancialDataBatch)
	
	// "/api/financial_data_batch_textile" URLへのアクセスがあったら、handler.GetFinancialDataBatchTextile関数を呼び出す
	http.HandleFunc("/api/financial_data_batch_textile", handler.GetFinancialDataBatchTextile)

	// サーバーをポート8080で起動
	log.Println("Webサーバーをポート8080で起動...")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal("サーバーの起動に失敗: ", err)
	}
}