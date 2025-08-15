const express = require('express');
const cors = require('cors');
const { Pool } = require('pg');
const app = express();
app.use(cors());
app.use(express.json());

// PostgreSQL 主機清單
const pool = new Pool({
  user: 'postgres',      // <--- 請改成你的帳號
  host: 'localhost',
  database: 'postgres', // <--- 請改成你的資料庫名稱
  password: 'VA903b8866888', // <--- 請改成你的密碼
  port: 5432,
});

// 主機清單 API
app.get('/api/hosts', async (req, res) => {
  const result = await pool.query('SELECT * FROM hosts ORDER BY id');
  const now = Date.now();
  // 加入 online 狀態
  const hosts = result.rows.map(row => ({
    ...row,
    online: row.last_seen && (now - Number(row.last_seen) < 15000)
  }));
  res.json(hosts);
});

app.post('/api/hosts', async (req, res) => {
  const { name, ip, port, app: appName } = req.body;
  const result = await pool.query(
    'INSERT INTO hosts (name, ip, port, app) VALUES ($1, $2, $3, $4) RETURNING *',
    [name, ip, port, appName]
  );
  res.json(result.rows[0]);
});

app.put('/api/hosts/:id', async (req, res) => {
  const { id } = req.params;
  const { name, ip, port, app: appName } = req.body;
  const result = await pool.query(
    'UPDATE hosts SET name=$1, ip=$2, port=$3, app=$4 WHERE id=$5 RETURNING *',
    [name, ip, port, appName, id]
  );
  res.json(result.rows[0]);
});

app.delete('/api/hosts/:id', async (req, res) => {
  const { id } = req.params;
  await pool.query('DELETE FROM hosts WHERE id=$1', [id]);
  res.json({ ok: true });
});

// 中央狀態伺服器功能
const agents = {}; // { hostname: { ip, lastSeen } }

app.post('/heartbeat', async (req, res) => {
  const { hostname, ip } = req.body;
  if (!hostname || !ip) return res.status(400).json({ error: 'missing hostname or ip' });
  agents[hostname] = {
    ip,
    lastSeen: Date.now()
  };
  // 更新 hosts 資料表的 last_seen 欄位
  await pool.query('UPDATE hosts SET last_seen = $1 WHERE ip = $2', [Date.now(), ip]);
  res.json({ ok: true });
});

app.get('/agents', (req, res) => {
  const now = Date.now();
  const list = Object.entries(agents).map(([hostname, info]) => ({
    hostname,
    ip: info.ip,
    lastSeen: info.lastSeen,
    online: now - info.lastSeen < 15000 // 15秒內有心跳視為在線
  }));
  res.json(list);
});

app.listen(3000, () => {
  console.log('Unified API server running at http://localhost:3000');
}); 