<template>
  <el-table :data="hosts" style="width: 100%" @sort-change="onSortChange">
    <el-table-column prop="name" label="主機名稱" width="120" sortable="custom" />
    <el-table-column prop="ip" label="IP" width="140" sortable="custom" />
    <el-table-column prop="port" label="Port" width="80" sortable="custom" />
    <el-table-column prop="app" label="程式名" width="160" sortable="custom">
      <template #default="{ row }">
        {{ getFileName(row.app) }}
      </template>
    </el-table-column>
    <el-table-column prop="last_seen" label="最後回報時間" width="160" sortable="custom">
      <template #default="{ row }">
        {{ row.last_seen ? formatTime(row.last_seen) : '' }}
      </template>
    </el-table-column>
    <el-table-column label="操作" width="220">
      <template #default="{ row }">
        <div style="display: flex; gap: 8px; justify-content: center;">
          <el-button size="small" @click="$emit('restart-app', row)">重啟</el-button>
          <el-button size="small" @click="$emit('edit-host', row)">編輯</el-button>
          <el-button size="small" type="danger" @click="onDelete(row.id)">刪除</el-button>
        </div>
      </template>
    </el-table-column>
    <el-table-column label="Agent狀態" width="100">
      <template #default="{ row }">
        <el-tag :type="row.online ? 'success' : 'danger'">
          {{ row.online ? '在線' : '離線' }}
        </el-tag>
      </template>
    </el-table-column>
  </el-table>
</template>

<script setup>
const props = defineProps({
  hosts: {
    type: Array,
    required: true
  }
})

const emit = defineEmits(['restart-app', 'edit-host', 'delete-host', 'sort-change']);

const formatTime = (ts) => {
  if (!ts) return '';
  const d = new Date(Number(ts));
  return d.toLocaleTimeString('zh-TW', { hour12: false });
};

function getFileName(path) {
  if (!path) return ''
  // 支援 Windows 路徑分隔符
  return path.split(/[/\\]/).pop()
}

function onDelete(id) {
  if (confirm('確定要刪除這台主機嗎？')) {
    emit('delete-host', id);
  }
}

function onSortChange({ prop, order }) {
  emit('sort-change', { prop, order });
}
</script> 