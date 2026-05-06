package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/rpc"
	ws "github.com/gagliardetto/solana-go/rpc/ws"
)

// 你自己的地址
const watchAddress = "NW2QeKTdDebSwkQKcqhnnjfa3kfxcKwTQfxDHKdeAap"
const javaApiUrl = "http://localhost:8080/api/transactions/save"

// ✅ 你的 JSON 格式完全不变！
type TransactionData struct {
	Address  string  `json:"address"`
	TxHash   string  `json:"tx_hash"`
	FromAddr string  `json:"from_addr"`
	ToAddr   string  `json:"to_addr"`
	Amount   float64 `json:"amount"`
}

func main() {
	fmt.Println("========================================")
	fmt.Println("✅ Solana 链上监听服务启动")
	fmt.Println("✅ 监听地址：", watchAddress)
	fmt.Println("========================================")

	ctx := context.Background()

	// 连接 WebSocket
	client, err := ws.Connect(ctx, "wss://api.devnet.solana.com")
	if err != nil {
		log.Fatal("连接失败:", err)
	}
	defer client.Close()

	// 创建 RPC 客户端用于查询交易详情
	rpcClient := rpc.New(rpc.DevNet_RPC)

	pubKey, err := solana.PublicKeyFromBase58(watchAddress)
	if err != nil {
		log.Fatal("地址解析失败:", err)
	}

	// 订阅日志(监听包含该地址的所有交易)
	sub, err := client.LogsSubscribeMentions(pubKey, rpc.CommitmentConfirmed)
	if err != nil {
		log.Fatal("订阅失败:", err)
	}
	defer sub.Unsubscribe()

	fmt.Println("✅ 监听已启动，等待交易...")

	// 开始监听
	for {
		resp, err := sub.Recv(ctx)
		if err != nil {
			log.Println("接收失败，重连中...", err)
			time.Sleep(2 * time.Second)

			// 重连
			client, err = ws.Connect(ctx, "wss://api.devnet.solana.com")
			if err != nil {
				continue
			}
			sub, err = client.LogsSubscribeMentions(pubKey, rpc.CommitmentConfirmed)
			if err != nil {
				continue
			}
			continue
		}

		// 收到交易日志
		txSignature := resp.Value.Signature
		fmt.Println("\n🔥 检测到链上交易！")
		fmt.Println("📝 签名:", txSignature)
		fmt.Println("🔗 查看: https://explorer.solana.com/tx/" + txSignature.String() + "?cluster=devnet")

		// 查询交易详情
		time.Sleep(500 * time.Millisecond) // 等待交易确认

		txResult, err := rpcClient.GetTransaction(ctx, txSignature, &rpc.GetTransactionOpts{
			Encoding: solana.EncodingJSONParsed,
		})

		if err != nil {
			fmt.Printf("⚠️  查询交易详情失败: %v\n", err)
			continue
		}

		// 解析交易数据
		transactionData := parseTransaction(txResult, pubKey, watchAddress)
		if transactionData != nil {
			fmt.Printf("💰 转账金额: %.8f SOL\n", transactionData.Amount)
			fmt.Printf("📤 发送方: %s\n", transactionData.FromAddr)
			fmt.Printf("📥 接收方: %s\n", transactionData.ToAddr)

			// 发送到 Java API
			sendToJava(*transactionData)
		} else {
			fmt.Println("ℹ️  非 SOL 转账交易，跳过")
		}
	}
}

// 解析交易数据，提取转账信息
func parseTransaction(txResult *rpc.GetTransactionResult, watchPubKey solana.PublicKey, watchAddress string) *TransactionData {
	if txResult == nil {
		return nil
	}

	// 将交易结果转换为 JSON 进行解析
	jsonData, err := json.Marshal(txResult)
	if err != nil {
		fmt.Printf("⚠️  JSON序列化失败: %v\n", err)
		return nil
	}

	// 解析 JSON 数据
	var result map[string]interface{}
	if err := json.Unmarshal(jsonData, &result); err != nil {
		fmt.Printf("⚠️  JSON反序列化失败: %v\n", err)
		return nil
	}

	// 获取 transaction 字段
	transaction, ok := result["transaction"].(map[string]interface{})
	if !ok {
		return nil
	}

	// 获取 signatures
	signatures, ok := transaction["signatures"].([]interface{})
	if !ok || len(signatures) == 0 {
		return nil
	}
	txHash, _ := signatures[0].(string)

	// 获取 message
	message, ok := transaction["message"].(map[string]interface{})
	if !ok {
		return nil
	}

	// 获取 instructions
	instructions, ok := message["instructions"].([]interface{})
	if !ok {
		return nil
	}

	// 遍历指令，查找系统程序的转账指令
	for _, instr := range instructions {
		instruction, ok := instr.(map[string]interface{})
		if !ok {
			continue
		}

		// 检查是否是系统程序
		program, _ := instruction["program"].(string)
		if program != "system" {
			continue
		}

		// 解析转账信息
		parsed, ok := instruction["parsed"].(map[string]interface{})
		if !ok {
			continue
		}

		infoType, _ := parsed["type"].(string)
		if infoType != "transfer" {
			continue
		}

		info, ok := parsed["info"].(map[string]interface{})
		if !ok {
			continue
		}

		// 提取发送方和接收方
		fromAddr, _ := info["source"].(string)
		toAddr, _ := info["destination"].(string)

		// 提取金额(lamports)
		var amount float64
		if lamports, ok := info["lamports"].(float64); ok {
			amount = lamports / 1e9 // 转换为 SOL
		}

		// 只处理涉及监听地址的交易
		if fromAddr == watchAddress || toAddr == watchAddress {
			return &TransactionData{
				Address:  watchAddress,
				TxHash:   txHash,
				FromAddr: fromAddr,
				ToAddr:   toAddr,
				Amount:   amount,
			}
		}
	}

	return nil
}

// 你的发送逻辑完全不变
func sendToJava(data TransactionData) {
	jsonData, _ := json.Marshal(data)
	req, _ := http.NewRequest("POST", javaApiUrl, bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Do(req)

	if err != nil {
		fmt.Println("❌ 发送失败")
		return
	}
	defer resp.Body.Close()

	fmt.Println("✅ 真实链上数据已发送到 Java！")
}
