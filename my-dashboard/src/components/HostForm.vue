<template>
  <el-dialog v-model="visible_" :title="host && host.id ? '編輯主機' : '新增主機'" width="400px" @close="onClose">
    <el-form :model="form" label-width="80px">
      <el-form-item label="主機名稱">
        <el-input v-model="form.name" />
      </el-form-item>
      <el-form-item label="IP">
        <el-input v-model="form.ip" />
      </el-form-item>
      <el-form-item label="Port">
        <el-input v-model="form.port" type="number" />
      </el-form-item>
      <el-form-item label="程式名">
        <el-input v-model="form.app" />
      </el-form-item>
    </el-form>
    <template #footer>
      <el-button @click="onClose">取消</el-button>
      <el-button type="primary" @click="onSave">儲存</el-button>
    </template>
  </el-dialog>
</template>

<script setup>
import { ref, watch, computed } from 'vue'

const props = defineProps({
  visible: Boolean,
  host: Object
})
const emits = defineEmits(['update:visible', 'save'])

const visible_ = computed({
  get: () => props.visible,
  set: v => emits('update:visible', v)
})

const form = ref({
  id: '',
  name: '',
  ip: '',
  port: '',
  app: ''
})

watch(() => props.host, (val) => {
  if (val) {
    form.value = { ...val }
  } else {
    form.value = { id: '', name: '', ip: '', port: '', app: '' }
  }
}, { immediate: true })

function onSave() {
  if (!form.value.name || !form.value.ip || !form.value.port || !form.value.app) {
    return
  }
  emits('save', { ...form.value })
}
function onClose() {
  emits('update:visible', false)
}
</script> 