# 区块链数据同步Demo

这是一个使用Go语言和go-ethereum库同步以太坊区块链数据的演示程序。

## 功能特性

- 🔗 连接以太坊节点
- 📊 获取最新区块信息
- 📚 同步历史区块数据
- 👂 监听新区块（可选）
- 💰 显示交易详情
- 🔄 Wei/Ether/Gwei单位转换

## 项目结构

```
C-SynBlockchainData/
├── go.mod          # Go模块依赖管理
├── main.go         # 主程序文件
└── README.md       # 项目说明文档
```

## 安装依赖

```bash
go mod tidy
```

## 运行程序

```bash
go run main.go
```

## 程序输出示例

程序运行后会显示：

1. **最新区块信息**：包括区块号、哈希、时间戳、交易数量等
2. **最近5个区块的详细信息**：包括每个区块的基本信息和前3个交易
3. **交易详情**：发送方地址、金额、Gas价格等

## 代码说明

### 主要结构体

- `BlockchainSyncer`: 区块链同步器，封装了与以太坊节点的交互逻辑

### 核心方法

- `NewBlockchainSyncer()`: 创建新的同步器实例
- `GetLatestBlock()`: 获取最新区块
- `GetBlockByNumber()`: 根据区块号获取特定区块
- `SyncRecentBlocks()`: 同步最近的几个区块
- `MonitorNewBlocks()`: 实时监听新区块（需要WebSocket支持）
- `PrintBlockInfo()`: 格式化打印区块信息

### 工具函数

- `weiToEther()`: Wei转Ether
- `weiToGwei()`: Wei转Gwei

## 配置说明

### RPC节点配置

默认使用免费的公共RPC节点：`https://eth.llamarpc.com`

你也可以替换为其他节点：
- Infura: `https://mainnet.infura.io/v3/YOUR_PROJECT_ID`
- Alchemy: `https://eth-mainnet.alchemyapi.io/v2/YOUR_API_KEY`
- 本地节点: `http://localhost:8545`

### 启用新区块监听

如果要启用实时监听新区块功能，请取消main函数中相关代码的注释：

```go
// 取消注释以启用新区块监听
fmt.Println("\n👂 开始监听新区块...")
err = syncer.MonitorNewBlocks()
if err != nil {
    log.Printf("监听新区块失败: %v", err)
}
```

**注意**：新区块监听需要WebSocket支持，某些RPC节点可能不支持此功能。

## 依赖库

- `github.com/ethereum/go-ethereum`: 官方以太坊Go客户端库

## 注意事项

1. **网络连接**：确保网络连接正常，能够访问以太坊RPC节点
2. **API限制**：免费RPC节点通常有请求频率限制
3. **错误处理**：程序包含了基本的错误处理，但在生产环境中可能需要更完善的错误处理机制
4. **性能考虑**：同步大量历史数据时注意性能和内存使用

## 扩展建议

- 添加数据库存储功能
- 实现更复杂的交易分析
- 添加多链支持
- 实现数据可视化界面
- 添加配置文件支持