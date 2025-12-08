## <Frontend>

### 1. Bun のインストール

1. 公式インストーラの実行
   ```bash
   curl -fsSL https://bun.sh/install | bash
   ```
2. シェルの初期化ファイル（例: `~/.zshrc`）へ以下を追記して PATH を通す
   ```bash
   export BUN_INSTALL="$HOME/.bun"
   export PATH="$BUN_INSTALL/bin:$PATH"
   ```
3. 確認
   ```bash
   bun --version
   ```

### 2. 依存関係のインストール

```bash
cd frontend
bun install
```

### 3. 開発サーバーの起動

```bash
bun run dev
```

### 付録: O スコア計算ロジック（抜粋）

```go
// CalculateOScore は FinancialData から Oスコアを計算します。
// (注: XBRLデータパース時にゼロ除算が発生しないよう事前チェックが必要です)
func CalculateOScore(data FinancialData) (OScoreResult, error) {

	// --- ゼロ除算の防止 ---
	// 計算に使用する分母が0の場合は、計算不能としてエラーを返す
	if data.Assets == 0 || data.CurrentAssets == 0 || data.TotalLiabilities == 0 {
		// log.Printf("計算不能 (分母がゼロ): %s", data.Prefecture)
		return OScoreResult{}, fmt.Errorf("zero division error: Assets, CurrentAssets, or TotalLiabilities is zero")
	}

	// --- Oスコア 9変数の計算 ---
	vars := OScoreVariables{}

	// 1. SIZE (総資産の対数) - 安全のため自然対数(Log)を使用
	// 規模が小さいほどリスクが高い（係数はマイナスになることが多い）
	vars.SIZE = math.Log(data.Assets)

	// 2. TLTA (負債比率)
	vars.TLTA = data.TotalLiabilities / data.Assets

	// 3. WCTA (運転資本比率)
	// (流動資産 - 流動負債) / 総資産
	vars.WCTA = (data.CurrentAssets - data.CurrentLiabilities) / data.Assets

	// 4. CLCA (流動負債 / 流動資産)
	vars.CLCA = data.CurrentLiabilities / data.CurrentAssets

	// 5. OENEG (債務超過ダミー)
	// 純資産がマイナス（債務超過）なら 1、そうでなければ 0
	if data.NetAssets < 0 {
		vars.OENEG = 1.0
	} else {
		vars.OENEG = 0.0
	}

	// 6. NITA (総資産利益率)
	vars.NITA = data.NetIncome / data.Assets

	// 7. FUTL (営業CF / 負債総額)
	vars.FUTL = data.OperatingCF / data.TotalLiabilities

	// 8. INTWO (連続赤字ダミー)
	// 当期も前期も赤字なら 1、そうでなければ 0
	if data.NetIncome < 0 && data.NetIncomePrev < 0 {
		vars.INTWO = 1.0
	} else {
		vars.INTWO = 0.0
	}

	// 9. CHIN (利益の変動性)
	// (NI_t - NI_{t-1}) / (|NI_t| + |NI_{t-1}|)
	// 分母が0になるケース（当期も前期も利益0）を考慮
	niSumAbs := math.Abs(data.NetIncome) + math.Abs(data.NetIncomePrev)
	if niSumAbs == 0 {
		vars.CHIN = 0.0 // 利益変動なしとみなす
	} else {
		vars.CHIN = (data.NetIncome - data.NetIncomePrev) / niSumAbs
	}

	// --- Oスコアの計算 (対数オッズ) ---
	// (注: 係数はOhlson(1980)の原論文の値。研究に合わせて調整可能)
	const (
		Intercept = -1.32
		C_SIZE    = -0.407
		C_TLTA    = 6.03
		C_WCTA    = -1.43
		C_CLCA    = 0.0757
		C_OENEG   = -2.37
		C_NITA    = -1.83
		C_FUTL    = 0.285
		C_INTWO   = -1.72
		C_CHIN    = -0.521
	)

	score := Intercept +
		(C_SIZE * vars.SIZE) +
		(C_TLTA * vars.TLTA) +
		(C_WCTA * vars.WCTA) +
		(C_CLCA * vars.CLCA) +
		(C_OENEG * vars.OENEG) +
		(C_NITA * vars.NITA) +
		(C_FUTL * vars.FUTL) +
		(C_INTWO * vars.INTWO) +
		(C_CHIN * vars.CHIN)

	// --- 倒産確率 (Probability) への変換 ---
	// P = 1 / (1 + e^(-Score))  (シグモイド関数)
	probability := 1.0 / (1.0 + math.Exp(-score))

	// 結果をまとめて返す
	result := OScoreResult{
		CompanyData: data,
		Variables:   vars,
		Score:       score,
		Probability: probability,
	}

	return result, nil
}
```

``` go
// --- SAF score 計算 ---
	X1 := 利益剰余金合計 / 総資産 * 100
	X2 := 税引前当期利益 / 総資産 * 100
	X3 := 棚卸資産 * 12 / 売上高
	X4 := 支払利息 / 売上高 * 100
	SAF := 0.01036*X1 + 0.02682*X2 + 0.06610*X3 + 0.02368*X4 + 0.70773

```
棚卸資産が見つからないときは
完成品 + 仕掛品 + 原材料の値で概算してます