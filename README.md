# Solana Wallet Monitor

[![License](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![Go](https://img.shields.io/badge/Go-1.25.4-00ADD8.svg)](https://golang.org/)
[![Java](https://img.shields.io/badge/Java-17-orange.svg)](https://openjdk.java.net/)
[![Spring Boot](https://img.shields.io/badge/Spring%20Boot-3.1.3-brightgreen.svg)](https://spring.io/projects/spring-boot)

A real-time Solana blockchain wallet monitoring system that tracks transactions, captures on-chain data, and provides RESTful APIs for business applications. Built for hackathon competitions with a focus on performance, reliability, and scalability.

## 🚀 Features

- **Real-time Monitoring**: Listen to Solana blockchain transactions via WebSocket in real-time
- **Transaction Parsing**: Extract detailed transaction information including sender, receiver, and amount
- **Data Persistence**: Store transaction records in MySQL database for historical analysis
- **RESTful API**: Provide clean APIs for querying transaction data
- **Microservices Architecture**: Separated Go service (blockchain interaction) and Java service (business logic)
- **Docker Support**: Easy deployment with Docker Compose

## 🏗️ Architecture

```
┌─────────────────┐         ┌──────────────────┐         ┌─────────────┐
│  Solana Network │◄────────│   Go Service     │────────►│ Java Service│
│  (WebSocket)    │         │  (Monitor)       │ HTTP    │ (Business)  │
└─────────────────┘         └──────────────────┘         └──────┬──────┘
                                                                 │
                                                                 ▼
                                                          ┌─────────────┐
                                                          │   MySQL     │
                                                          │  Database   │
                                                          └─────────────┘
```

### Technology Stack

**Go Service** (Blockchain Layer):
- Go 1.25.4
- [gagliardetto/solana-go](https://github.com/gagliardetto/solana-go) - Solana SDK
- WebSocket for real-time transaction subscription
- RPC client for transaction detail queries

**Java Service** (Application Layer):
- Spring Boot 3.1.3
- MyBatis for database operations
- Java 17
- RESTful API design

**Database**:
- MySQL 8.0 (Production)
- H2 (Development)

**Infrastructure**:
- Docker & Docker Compose
- Solana DevNet/MainNet RPC endpoints

## 📋 Prerequisites

- Go 1.25.4 or higher
- Java 17 or higher
- Maven 3.6+
- Docker & Docker Compose
- MySQL 8.0 (or use Docker)

## 🛠️ Installation

### 1. Clone the Repository

```bash
git clone https://github.com/yourusername/solana-wallet-monitor.git
cd solana-wallet-monitor
```

### 2. Start Database with Docker

```bash
docker-compose up -d
```

This will start a MySQL container with:
- Database: `solana_monitor`
- Username: `monitor_user`
- Password: `monitor_password`
- Port: `3306`

### 3. Configure Go Service

Edit `go-service/cmd/main.go`:

```go
const watchAddress = "YOUR_SOLANA_WALLET_ADDRESS"
const javaApiUrl = "http://localhost:8080/api/transactions/save"
```

### 4. Run Go Service

```bash
cd go-service
go run cmd/main.go
```

### 5. Run Java Service

```bash
cd java-service
mvn spring-boot:run
```

The application will be available at:
- Java API: http://localhost:8080
- Go Monitor: Console output with real-time transaction logs

## 📡 API Documentation

### Save Transaction

**Endpoint**: `POST /api/transactions/save`

**Request Body**:
```json
{
  "address": "NW2QeKTdDebSwkQKcqhnnjfa3kfxcKwTQfxDHKdeAap",
  "tx_hash": "5j7s...xyz",
  "from_addr": "SenderWalletAddress",
  "to_addr": "ReceiverWalletAddress",
  "amount": 1.5
}
```

**Response**:
```json
{
  "code": 200,
  "message": "Transaction saved successfully",
  "data": null
}
```

### Query Transactions

**Endpoint**: `GET /api/transactions`

**Query Parameters**:
- `address` (optional): Filter by wallet address
- `limit` (optional): Number of records (default: 100)
- `offset` (optional): Pagination offset (default: 0)

**Response**:
```json
{
  "code": 200,
  "message": "Success",
  "data": [
    {
      "id": 1,
      "address": "NW2QeKTdDebSwkQKcqhnnjfa3kfxcKwTQfxDHKdeAap",
      "txHash": "5j7s...xyz",
      "fromAddr": "SenderWalletAddress",
      "toAddr": "ReceiverWalletAddress",
      "amount": 1.5,
      "timestamp": "2024-01-01T00:00:00Z"
    }
  ]
}
```

## 📂 Project Structure

```
solana-wallet-monitor/
├── docker-compose.yml          # Docker orchestration
├── init-scripts/               # Database initialization scripts
│   └── 01_init.sql
├── go-service/                 # Go blockchain monitoring service
│   ├── cmd/
│   │   ├── main.go            # Main entry point
│   │   └── genarate/          # Wallet generation utilities
│   ├── go.mod
│   └── go.sum
├── java-service/              # Java business logic service
│   ├── src/
│   │   └── main/
│   │       ├── java/
│   │       │   └── com/monitor/
│   │       │       ├── MonitorApplication.java
│   │       │       ├── controller/
│   │       │       ├── entity/
│   │       │       ├── mapper/
│   │       │       └── service/
│   │       └── resources/
│   │           └── application.yml
│   └── pom.xml
└── README.md
```

## 🔧 Configuration

### Go Service Configuration

In `go-service/cmd/main.go`:

```go
// Solana network endpoint
const watchAddress = "YOUR_WALLET_ADDRESS"

// Java API endpoint
const javaApiUrl = "http://localhost:8080/api/transactions/save"

// WebSocket connection
ws.Connect(ctx, "wss://api.devnet.solana.com") // DevNet
// ws.Connect(ctx, "wss://api.mainnet-beta.solana.com") // MainNet
```

### Java Service Configuration

In `java-service/src/main/resources/application.yml`:

```yaml
server:
  port: 8080

spring:
  datasource:
    url: jdbc:mysql://localhost:3306/solana_monitor?useUnicode=true&characterEncoding=utf8mb4
    username: monitor_user
    password: monitor_password
```

## 🧪 Testing

### Test Go Service

```bash
cd go-service
go test ./...
```

### Test Java Service

```bash
cd java-service
mvn test
```

## 📊 Use Cases

- **Wallet Activity Tracking**: Monitor specific wallet addresses for incoming/outgoing transactions
- **DeFi Analytics**: Track liquidity pool changes and token transfers
- **Trading Bots**: Real-time transaction data for automated trading strategies
- **Compliance Monitoring**: Audit trail for regulatory compliance
- **Portfolio Management**: Aggregate transaction history for portfolio analysis

## 🤝 Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/AmazingFeature`)
3. Commit your changes (`git commit -m 'Add some AmazingFeature'`)
4. Push to the branch (`git push origin feature/AmazingFeature`)
5. Open a Pull Request

## 📝 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 🙏 Acknowledgments

- [Solana](https://solana.com/) - High-performance blockchain platform
- [gagliardetto/solana-go](https://github.com/gagliardetto/solana-go) - Excellent Go SDK for Solana
- [Spring Boot](https://spring.io/projects/spring-boot) - Rapid application development framework

## 📧 Contact

For questions or support, please open an issue on GitHub.

---

**Built with ❤️ for the Solana ecosystem**
