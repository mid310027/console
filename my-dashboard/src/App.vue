<script setup>
import { ref, onMounted, computed } from 'vue'
import HostTable from './components/HostTable.vue'
import HostForm from './components/HostForm.vue'
import { ElMessage } from 'element-plus'

const API_BASE = 'http://localhost:3000/api/hosts'
const AGENT_STATUS_API = 'http://localhost:3000/agents'
const hosts = ref([])
const formVisible = ref(false)
const editingHost = ref(null)
const sortState = ref({ prop: 'name', order: 'ascending' });
const sortedHosts = computed(() => {
  if (!hosts.value) return [];
  const arr = [...hosts.value];
  const { prop, order } = sortState.value;
  arr.sort((a, b) => {
    if (a[prop] === b[prop]) return 0;
    if (prop === 'last_seen') {
      // 時間戳排序
      return order === 'ascending' ? (Number(a[prop]||0) - Number(b[prop]||0)) : (Number(b[prop]||0) - Number(a[prop]||0));
    } else {
      // 其他欄位字串排序
      if (order === 'ascending') {
        return a[prop] > b[prop] ? 1 : -1;
      } else {
        return a[prop] < b[prop] ? 1 : -1;
      }
    }
  });
  return arr;
});

const formatTime = (ts) => {
  if (!ts) return '';
  const d = new Date(Number(ts));
  return d.toLocaleTimeString('zh-TW', { hour12: false });
};

async function loadHosts() {
  try {
    const res = await fetch(API_BASE)
    hosts.value = await res.json()
  } catch (e) {
    ElMessage.error('無法載入主機清單')
  }
}
async function updateAgentStatus() {
  try {
    const res = await fetch(AGENT_STATUS_API)
    const statusList = await res.json()
    hosts.value.forEach(h => {
      const found = statusList.find(s => s.ip === h.ip)
      h.online = found ? found.online : false
    })
  } catch (e) {
    hosts.value.forEach(h => { h.online = false })
  }
}
function openAddDialog() {
  editingHost.value = null
  formVisible.value = true
}
function onEditHost(host) {
  editingHost.value = { ...host }
  formVisible.value = true
}
async function onDeleteHost(id) {
  try {
    await fetch(`${API_BASE}/${id}`, { method: 'DELETE' })
    ElMessage.success('已刪除主機')
    await loadHosts()
  } catch (e) {
    ElMessage.error('刪除失敗')
  }
}
async function onSaveHost(host) {
  try {
    if (host.id) {
      await fetch(`${API_BASE}/${host.id}`, {
        method: 'PUT',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(host)
      })
      ElMessage.success('已更新主機')
    } else {
      await fetch(API_BASE, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(host)
      })
      ElMessage.success('已新增主機')
    }
    await loadHosts()
    formVisible.value = false
  } catch (e) {
    ElMessage.error('儲存失敗')
  }
}
async function onRestartApp(host) {
  try {
    const res = await fetch(`http://${host.ip}:${host.port}/restart?app=${encodeURIComponent(host.app)}`, {
      method: 'POST',
    });
    if (!res.ok) {
      ElMessage.error('Agent執行失敗');
      return;
    }
    const result = await res.json();
    if (result.error) {
      if (result.notFound && !result.started) {
        ElMessage.error('無此進程，且找不到程式，重啟失敗');
      } else if (result.killed && !result.started) {
        ElMessage.error('已關閉程式，但找不到程式，重啟失敗');
      } else {
        ElMessage.error('重啟失敗: ' + result.error);
      }
      return;
    }
    if (result.notFound && result.started) {
      ElMessage.warning('無此進程，繼續重啟程式，並重啟成功');
    } else if (result.killed && result.started) {
      ElMessage.success('已關閉程式，並重啟成功');
    } else {
      ElMessage.info('未知狀態');
    }
  } catch (e) {
    ElMessage.error('連不到Agent');
  }
}
function onSortChange({ prop, order }) {
  sortState.value = { prop, order };
}
onMounted(() => {
  loadHosts();
  setInterval(loadHosts, 5000); // 每5秒自動刷新
  updateAgentStatus()
  setInterval(updateAgentStatus, 5000)
})
</script>

<template>
  <el-container style="height: 100vh;">
    <el-header>
      <h2>Windows 主機中控面板</h2>
    </el-header>
    <el-main>
      <el-button type="primary" @click="openAddDialog" style="margin-top: 20px;">新增主機</el-button>
      <HostTable
        :hosts="sortedHosts"
        @restart-app="onRestartApp"
        @edit-host="onEditHost"
        @delete-host="onDeleteHost"
        @sort-change="onSortChange"
      />
      <HostForm
        v-model:visible="formVisible"
        :host="editingHost"
        @save="onSaveHost"
      />
    </el-main>
  </el-container>
</template>

<style scoped>
.logo {
  height: 6em;
  padding: 1.5em;
  will-change: filter;
  transition: filter 300ms;
}
.logo:hover {
  filter: drop-shadow(0 0 2em #646cffaa);
}
.logo.vue:hover {
  filter: drop-shadow(0 0 2em #42b883aa);
}
</style>

