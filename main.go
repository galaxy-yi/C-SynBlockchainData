package main

import (
	"context"
	"fmt"
	"log"
	"math/big"
	"strings"
	"time"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
)

type BlockchainSyncer struct {
	client *ethclient.Client
	ctx    context.Context
}

// NewBlockchainSyncer 创建新的区块链同步器
func NewBlockchainSyncer(rpcURL string) (*BlockchainSyncer, error) {
	client, err := ethclient.Dial(rpcURL)
	if err != nil {
		return nil, fmt.Errorf("连接以太坊节点失败: %v", err)
	}

	return &BlockchainSyncer{
		client: client,
		ctx:    context.Background(),
	}, nil
}

// GetLatestBlock 获取最新区块信息
func (bs *BlockchainSyncer) GetLatestBlock() (*types.Block, error) {
	block, err := bs.client.BlockByNumber(bs.ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("获取最新区块失败: %v", err)
	}
	return block, nil
}

// GetBlockByNumber 根据区块号获取区块信息
func (bs *BlockchainSyncer) GetBlockByNumber(blockNumber *big.Int) (*types.Block, error) {
	block, err := bs.client.BlockByNumber(bs.ctx, blockNumber)
	if err != nil {
		return nil, fmt.Errorf("获取区块 %s 失败: %v", blockNumber.String(), err)
	}
	return block, nil
}

// PrintBlockInfo 打印区块信息
func (bs *BlockchainSyncer) PrintBlockInfo(block *types.Block) {
	fmt.Printf("\n=== 区块信息 ===\n")
	fmt.Printf("区块号: %s\n", block.Number().String())
	fmt.Printf("区块哈希: %s\n", block.Hash().Hex())
	fmt.Printf("父区块哈希: %s\n", block.ParentHash().Hex())
	fmt.Printf("时间戳: %s\n", time.Unix(int64(block.Time()), 0).Format("2006-01-02 15:04:05"))
	fmt.Printf("交易数量: %d\n", len(block.Transactions()))
	fmt.Printf("Gas使用量: %d\n", block.GasUsed())
	fmt.Printf("Gas限制: %d\n", block.GasLimit())
	fmt.Printf("矿工地址: %s\n", block.Coinbase().Hex())
	fmt.Printf("区块大小: %d bytes\n", block.Size())
}

// SyncRecentBlocks 同步最近的几个区块
func (bs *BlockchainSyncer) SyncRecentBlocks(count int) error {
	latestBlock, err := bs.GetLatestBlock()
	if err != nil {
		return err
	}

	latestBlockNumber := latestBlock.Number()
	fmt.Printf("\n开始同步最近 %d 个区块，当前最新区块号: %s\n", count, latestBlockNumber.String())

	for i := 0; i < count; i++ {
		blockNumber := new(big.Int).Sub(latestBlockNumber, big.NewInt(int64(i)))
		if blockNumber.Sign() < 0 {
			break
		}

		block, err := bs.GetBlockByNumber(blockNumber)
		if err != nil {
			log.Printf("获取区块 %s 失败: %v", blockNumber.String(), err)
			continue
		}

		bs.PrintBlockInfo(block)
		
		// 打印前3个交易的信息
		txs := block.Transactions()
		if len(txs) > 0 {
			fmt.Printf("\n--- 交易信息 (前3个) ---\n")
			maxTx := len(txs)
			if maxTx > 3 {
				maxTx = 3
			}
			for j := 0; j < maxTx; j++ {
				tx := txs[j]
				fmt.Printf("交易 %d: %s\n", j+1, tx.Hash().Hex())
				if tx.To() != nil {
					fmt.Printf("  接收方: %s\n", tx.To().Hex())
				} else {
					fmt.Printf("  接收方: 合约创建\n")
				}
				fmt.Printf("  金额: %s ETH\n", weiToEther(tx.Value()))
				fmt.Printf("  Gas价格: %s Gwei\n", weiToGwei(tx.GasPrice()))
			}
		}
		fmt.Println("\n" + strings.Repeat("-", 50))
	}

	return nil
}

// MonitorNewBlocks 监听新区块
func (bs *BlockchainSyncer) MonitorNewBlocks() error {
	fmt.Println("\n开始监听新区块...")
	
	headers := make(chan *types.Header)
	sub, err := bs.client.SubscribeNewHead(bs.ctx, headers)
	if err != nil {
		return fmt.Errorf("订阅新区块失败: %v", err)
	}
	defer sub.Unsubscribe()

	for {
		select {
		case err := <-sub.Err():
			return fmt.Errorf("订阅错误: %v", err)
		case header := <-headers:
			fmt.Printf("\n🔔 新区块通知: #%s\n", header.Number.String())
			
			// 获取完整区块信息
			block, err := bs.client.BlockByHash(bs.ctx, header.Hash())
			if err != nil {
				log.Printf("获取区块详情失败: %v", err)
				continue
			}
			
			bs.PrintBlockInfo(block)
		}
	}
}

// weiToEther 将Wei转换为Ether
func weiToEther(wei *big.Int) string {
	ether := new(big.Float).SetInt(wei)
	ether.Quo(ether, big.NewFloat(1e18))
	return ether.Text('f', 6)
}

// weiToGwei 将Wei转换为Gwei
func weiToGwei(wei *big.Int) string {
	gwei := new(big.Float).SetInt(wei)
	gwei.Quo(gwei, big.NewFloat(1e9))
	return gwei.Text('f', 2)
}

func main() {
	// 使用公共的以太坊RPC节点
	// 你也可以使用其他节点，如Infura、Alchemy等
	rpcURL := "https://eth.llamarpc.com" // 免费的以太坊RPC节点
	
	fmt.Println("🚀 区块链数据同步Demo启动")
	fmt.Printf("连接节点: %s\n", rpcURL)

	// 创建区块链同步器
	syncer, err := NewBlockchainSyncer(rpcURL)
	if err != nil {
		log.Fatalf("创建同步器失败: %v", err)
	}
	defer syncer.client.Close()

	// 获取并显示最新区块信息
	fmt.Println("\n📊 获取最新区块信息...")
	latestBlock, err := syncer.GetLatestBlock()
	if err != nil {
		log.Fatalf("获取最新区块失败: %v", err)
	}
	syncer.PrintBlockInfo(latestBlock)

	// 同步最近5个区块
	fmt.Println("\n📚 同步最近的区块数据...")
	err = syncer.SyncRecentBlocks(5)
	if err != nil {
		log.Printf("同步区块失败: %v", err)
	}

	// 可选：监听新区块（取消注释以启用）
	// fmt.Println("\n👂 开始监听新区块...")
	// err = syncer.MonitorNewBlocks()
	// if err != nil {
	// 	log.Printf("监听新区块失败: %v", err)
	// }

	fmt.Println("\n✅ Demo运行完成！")
    // 初始化go mod
    // 在终端运行:
    // go mod init blockchain-syncer
    // go get github.com/ethereum/go-ethereum
}