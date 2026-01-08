package model

// FinancialData は解析された財務データを保持する構造体です
// json:"sales" の部分は、この構造体をJSONに変換する際に、
// フィールド名を "sales" や "profit" のように小文字のスネークケースにすることを指定しています。
type FinancialData struct {
	CompanyName string `json:"company_name"`
	SubmitDate  string `json:"submit_date"`
	Sales  int `json:"sales"`
	Profit int `json:"profit"`
}



