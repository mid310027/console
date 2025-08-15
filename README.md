# Console 專案

這是一個包含 Go 和 Node.js 的混合專案，包含以下組件：

## 專案結構

- `agent.go` - Go 代理程式
- `server.js` - Node.js 伺服器
- `central-server.js` - 中央伺服器
- `my-dashboard/` - Vue.js 儀表板前端
- `go.mod` / `go.sum` - Go 模組依賴
- `package.json` - Node.js 依賴

## 功能

- Go 代理程式處理
- Node.js 伺服器
- Vue.js 前端儀表板
- MySQL 資料庫連接

## 安裝與執行

### Go 部分
```bash
go mod tidy
go run agent.go
```

### Node.js 部分
```bash
npm install
node server.js
```

### 前端儀表板
```bash
cd my-dashboard
npm install
npm run dev
```

## 授權

此專案為個人開發專案。 