package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/gagliardetto/solana-go"
)

func main() {
	// 生成一个新的钱包（包含公钥和私钥）
	wallet := solana.NewWallet()

	// 打印公钥地址（这就是你要监控的地址）
	fmt.Println("========================================")
	fmt.Println("✅ 你的监控地址（Watch Address）：")
	fmt.Println("")
	fmt.Println(wallet.PublicKey().String())
	fmt.Println("")
	fmt.Println("========================================")

	// 私钥也要保存好，以后可能需要用到
	privateKey := wallet.PrivateKey
	fmt.Println("📁 私钥（请保存好，不要泄露）：")
	fmt.Println(privateKey)

	// 可选：保存到文件
	saveToFile(wallet)
}

func saveToFile(wallet *solana.Wallet) {
	// 保存私钥到文件，方便以后使用
	keypairData := struct {
		PublicKey  string `json:"public_key"`
		PrivateKey string `json:"private_key"`
	}{
		PublicKey:  wallet.PublicKey().String(),
		PrivateKey: wallet.PrivateKey.String(),
	}

	data, _ := json.MarshalIndent(keypairData, "", "  ")
	os.WriteFile("my_wallet.json", data, 0600)
	fmt.Println("💾 钱包信息已保存到 my_wallet.json")
}
