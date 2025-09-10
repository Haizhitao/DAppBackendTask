package code

import (
	"context"
	"fmt"
	"github.com/ethereum/go-ethereum/ethclient"
	"log"
	"math/big"
)

const blockId = 9174835

func BlockInfo(rpcUrl string) {
	client, err := ethclient.Dial(rpcUrl)
	if err != nil {
		log.Fatal(err)
	}
	//获取指定区块号的区块信息
	block, err := client.BlockByNumber(context.Background(), big.NewInt(blockId))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(block.Time())              //时间戳
	fmt.Println(block.Hash().Hex())        //区块哈希
	fmt.Println(len(block.Transactions())) //交易数量
}

//打印结果
//1757515512
//0x53c544d19c88b3d39f13bb9dc1e7c7b7c4a07aaba5a9a0305a6c1b117a6a79fd
//1025
