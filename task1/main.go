package main

import (
	"github.com/Haizhitao/DAppBackendTask/task1/code"
	"github.com/joho/godotenv"
	"log"
	"os"
)

func main() {
	//从配置中获取rpc接口地址和私钥
	err := godotenv.Load(".env")
	if err != nil {
		log.Println("未找到 .evn 文件")
	}
	rpcUrl := getEnv("RPC_URL", "")
	privateKey := getEnv("PRIVATE_KEY", "")
	_ = privateKey
	_ = rpcUrl

	//查询区块信息
	//code.BlockInfo(rpcUrl)

	//发送交易
	//交易地址：0x765f0724824770e55c9b8ffaabaef728742a45e96c59db0a2a396b794692166a
	//code.TransferEth(rpcUrl, privateKey)

	//计数器合约交互
	//1. 部署合约
	//合约地址：0x21Eb85A49130F6D759d9C539a78d4FF78280F2Ac
	//code.DeployCounter(rpcUrl, privateKey)

	//2. 执行合约 (增加计数)
	//tx hash:  0x89dad4f0adcde88ea1d75961aa7554405a44ec8d0c22fc972433760557a76b93
	//current count:  2
	code.ExecCounter(rpcUrl, privateKey)

}

func getEnv(key string, defaultValue string) string {
	v := os.Getenv(key)
	if v == "" {
		return defaultValue
	}
	return v
}
