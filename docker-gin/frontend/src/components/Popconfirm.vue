<template>
  <div class="popconfirm-wrapper">
    <div @click="visible = !visible">
      <slot name="trigger" />
    </div>
    <div class="popconfirm-popup" v-if="visible">
      <div class="popconfirm-arrow"></div>
      <div class="popconfirm-body">
        <div class="popconfirm-message">{{ message }}</div>
        <div class="popconfirm-actions">
          <button class="btn btn-cancel" @click="visible = false">取消</button>
          <button class="btn btn-confirm" @click="handleConfirm">确定</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script>
export default {
  name: 'Popconfirm',
  props: {
    message: { type: String, default: '确定要执行此操作吗？' },
  },
  emits: ['confirm'],
  data() {
    return {
      visible: false,
    }
  },
  methods: {
    handleConfirm() {
      this.visible = false
      this.$emit('confirm')
    },
  },
}
</script>

<style scoped>
.popconfirm-wrapper {
  position: relative;
  display: inline-block;
}

.popconfirm-popup {
  position: absolute;
  top: calc(100% + 8px);
  left: 50%;
  transform: translateX(-50%);
  z-index: 1000;
}

.popconfirm-body {
  background: #fff;
  border-radius: 8px;
  box-shadow: 0 4px 16px rgba(0, 0, 0, 0.15);
  padding: 14px 16px 12px;
  min-width: 220px;
}

.popconfirm-message {
  font-size: 14px;
  color: #303133;
  margin-bottom: 12px;
  text-align: center;
}

.popconfirm-actions {
  display: flex;
  gap: 8px;
  justify-content: center;
}

.btn-cancel {
  background: #f0f2f5;
  color: #606266;
  padding: 4px 16px;
  border: none;
  border-radius: 4px;
  cursor: pointer;
  font-size: 13px;
}

.btn-cancel:hover {
  background: #e4e7ed;
}

.btn-confirm {
  background: #f56c6c;
  color: #fff;
  padding: 4px 16px;
  border: none;
  border-radius: 4px;
  cursor: pointer;
  font-size: 13px;
}

.btn-confirm:hover {
  background: #e04040;
}
</style>
