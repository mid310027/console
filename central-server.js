const express = require('express');
const cors = require('cors');
const app = express();
app.use(cors());
app.use(express.json());

const agents = {}; // { hostname: { ip, lastSeen } }

app.post('/heartbeat', (req, res) => {
  const { hostname, ip } = req.body;
  if (!hostname || !ip) return res.status(400).json({ error: 'missing hostname or ip' });
  agents[hostname] = {
    ip,
    lastSeen: Date.now()
  };
  res.json({ ok: true });
});

app.get('/agents', (req, res) => {
  const now = Date.now();
  const list = Object.entries(agents).map(([hostname, info]) => ({
    hostname,
    ip: info.ip,
    lastSeen: info.lastSeen,
    online: now - info.lastSeen < 30000 // 30秒內有心跳視為在線
  }));
  res.json(list);
});

app.listen(4000, () => {
  console.log('Central status server running at http://localhost:4000');
}); 