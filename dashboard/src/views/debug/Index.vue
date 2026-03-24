<template>
  <div class="debug-container">
    <div class="debug-header">
      <h2>🐛 API 调试工具</h2>
      <div class="header-actions">
        <el-tag :type="autoRefresh ? 'success' : 'info'" class="mr-2">
          {{ autoRefresh ? '自动刷新' : '手动刷新' }}
        </el-tag>
        <el-switch v-model="autoRefresh" class="mr-2" />
        <el-button type="primary" :icon="Refresh" @click="handleRefresh" size="small">
          刷新
        </el-button>
        <el-button type="danger" :icon="Delete" @click="handleClear" size="small">
          清空
        </el-button>
      </div>
    </div>

    <div class="stats-bar">
      <el-card shadow="never">
        <div class="stats-grid">
          <div class="stat-item">
            <div class="stat-label">总请求</div>
            <div class="stat-value">{{ logs.length }}</div>
          </div>
          <div class="stat-item">
            <div class="stat-label">成功</div>
            <div class="stat-value success">{{ successCount }}</div>
          </div>
          <div class="stat-item">
            <div class="stat-label">失败</div>
            <div class="stat-value error">{{ errorCount }}</div>
          </div>
          <div class="stat-item">
            <div class="stat-label">进行中</div>
            <div class="stat-value pending">{{ pendingCount }}</div>
          </div>
        </div>
      </el-card>
    </div>

    <div class="logs-container">
      <el-card shadow="never">
        <template #header>
          <div class="card-header">
            <span>API 请求日志</span>
            <el-input
              v-model="searchText"
              placeholder="搜索 URL 或方法..."
              :prefix-icon="Search"
              clearable
              style="width: 300px"
            />
          </div>
        </template>

        <el-table :data="filteredLogs" style="width: 100%" max-height="600" stripe>
          <el-table-column type="expand">
            <template #default="{ row }">
              <div class="log-detail">
                <div class="detail-section">
                  <h4>请求信息</h4>
                  <div class="detail-item">
                    <span class="label">URL:</span>
                    <span class="value">{{ row.url }}</span>
                  </div>
                  <div class="detail-item">
                    <span class="label">方法:</span>
                    <span class="value">{{ row.method.toUpperCase() }}</span>
                  </div>
                  <div class="detail-item">
                    <span class="label">时间:</span>
                    <span class="value">{{ formatTime(row.timestamp) }}</span>
                  </div>
                  <div class="detail-item" v-if="row.duration">
                    <span class="label">耗时:</span>
                    <span class="value">{{ row.duration }}ms</span>
                  </div>
                </div>

                <div class="detail-section" v-if="row.requestData">
                  <h4>请求数据</h4>
                  <pre class="json-preview">{{ formatJson(row.requestData) }}</pre>
                </div>

                <div class="detail-section" v-if="row.responseData">
                  <h4>响应数据</h4>
                  <pre class="json-preview">{{ formatJson(row.responseData) }}</pre>
                </div>

                <div class="detail-section" v-if="row.error">
                  <h4>错误信息</h4>
                  <el-alert :title="row.error" type="error" :closable="false" />
                </div>
              </div>
            </template>
          </el-table-column>

          <el-table-column label="状态" width="100">
            <template #default="{ row }">
              <el-tag :type="getStatusType(row.status)" size="small">
                {{ getStatusText(row.status) }}
              </el-tag>
            </template>
          </el-table-column>

          <el-table-column label="方法" width="80">
            <template #default="{ row }">
              <el-tag :type="getMethodType(row.method)" size="small">
                {{ row.method.toUpperCase() }}
              </el-tag>
            </template>
          </el-table-column>

          <el-table-column label="URL" min-width="300">
            <template #default="{ row }">
              <span class="url-text">{{ row.url }}</span>
            </template>
          </el-table-column>

          <el-table-column label="状态码" width="80">
            <template #default="{ row }">
              <span v-if="row.statusCode">{{ row.statusCode }}</span>
              <span v-else class="text-gray">-</span>
            </template>
          </el-table-column>

          <el-table-column label="耗时" width="80">
            <template #default="{ row }">
              <span v-if="row.duration">{{ row.duration }}ms</span>
              <span v-else class="text-gray">-</span>
            </template>
          </el-table-column>

          <el-table-column label="时间" width="100">
            <template #default="{ row }">
              {{ formatTime(row.timestamp) }}
            </template>
          </el-table-column>
        </el-table>

        <div v-if="filteredLogs.length === 0" class="empty-state">
          <el-empty description="暂无 API 请求日志">
            <el-button type="primary" @click="handleRefresh">刷新页面</el-button>
          </el-empty>
        </div>
      </el-card>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue';
import { apiLogger, type ApiLog } from '@/utils/apiLogger';
import { Refresh, Delete, Search } from '@element-plus/icons-vue';
import { ElMessage, ElMessageBox } from 'element-plus';

const logs = ref<ApiLog[]>([]);
const searchText = ref('');
const autoRefresh = ref(true);
let unsubscribe: (() => void) | null = null;

// 统计数据
const successCount = computed(() => logs.value.filter((l) => l.status === 'success').length);
const errorCount = computed(() => logs.value.filter((l) => l.status === 'error').length);
const pendingCount = computed(() => logs.value.filter((l) => l.status === 'pending').length);

// 过滤日志
const filteredLogs = computed(() => {
  if (!searchText.value) return logs.value;
  const keyword = searchText.value.toLowerCase();
  return logs.value.filter(
    (log) =>
      log.url.toLowerCase().includes(keyword) ||
      log.method.toLowerCase().includes(keyword)
  );
});

// 格式化时间
const formatTime = (timestamp: number) => {
  const date = new Date(timestamp);
  return date.toLocaleTimeString('zh-CN', { hour12: false });
};

// 格式化 JSON
const formatJson = (data: any) => {
  try {
    return JSON.stringify(data, null, 2);
  } catch {
    return String(data);
  }
};

// 获取状态类型
const getStatusType = (status: string) => {
  switch (status) {
    case 'success':
      return 'success';
    case 'error':
      return 'danger';
    case 'pending':
      return 'warning';
    default:
      return 'info';
  }
};

// 获取状态文本
const getStatusText = (status: string) => {
  switch (status) {
    case 'success':
      return '成功';
    case 'error':
      return '失败';
    case 'pending':
      return '进行中';
    default:
      return '未知';
  }
};

// 获取方法类型
const getMethodType = (method: string) => {
  const m = method.toLowerCase();
  switch (m) {
    case 'get':
      return 'success';
    case 'post':
      return 'primary';
    case 'put':
      return 'warning';
    case 'delete':
      return 'danger';
    default:
      return 'info';
  }
};

// 刷新日志
const handleRefresh = () => {
  logs.value = apiLogger.getLogs();
  ElMessage.success('已刷新');
};

// 清空日志
const handleClear = async () => {
  try {
    await ElMessageBox.confirm('确定要清空所有日志吗？', '提示', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning',
    });
    apiLogger.clearLogs();
    ElMessage.success('已清空');
  } catch {
    // 用户取消
  }
};

onMounted(() => {
  // 订阅日志更新
  unsubscribe = apiLogger.subscribe((newLogs) => {
    if (autoRefresh.value) {
      logs.value = newLogs;
    }
  });
});

onUnmounted(() => {
  // 取消订阅
  if (unsubscribe) {
    unsubscribe();
  }
});
</script>

<style lang="scss" scoped>
.debug-container {
  height: 100%;
  display: flex;
  flex-direction: column;
  background: #f6f8fa;
  padding: 20px;
}

.debug-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;

  h2 {
    margin: 0;
    font-size: 24px;
    font-weight: 600;
    color: #0f172a;
  }

  .header-actions {
    display: flex;
    align-items: center;
    gap: 10px;

    .mr-2 {
      margin-right: 8px;
    }
  }
}

.stats-bar {
  margin-bottom: 20px;

  .stats-grid {
    display: grid;
    grid-template-columns: repeat(4, 1fr);
    gap: 20px;

    .stat-item {
      text-align: center;

      .stat-label {
        font-size: 14px;
        color: #64748b;
        margin-bottom: 8px;
      }

      .stat-value {
        font-size: 32px;
        font-weight: 600;
        color: #0f172a;

        &.success {
          color: #22c55e;
        }

        &.error {
          color: #ef4444;
        }

        &.pending {
          color: #f59e0b;
        }
      }
    }
  }
}

.logs-container {
  flex: 1;
  overflow: auto;

  .card-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
  }
}

.log-detail {
  padding: 20px;
  background: #f8fafc;

  .detail-section {
    margin-bottom: 20px;

    &:last-child {
      margin-bottom: 0;
    }

    h4 {
      margin: 0 0 10px 0;
      font-size: 14px;
      font-weight: 600;
      color: #475569;
    }

    .detail-item {
      margin-bottom: 8px;
      font-size: 14px;

      .label {
        display: inline-block;
        width: 80px;
        color: #64748b;
        font-weight: 500;
      }

      .value {
        color: #0f172a;
      }
    }

    .json-preview {
      background: #ffffff;
      border: 1px solid #e2e8f0;
      border-radius: 6px;
      padding: 12px;
      font-size: 12px;
      line-height: 1.6;
      color: #334155;
      overflow-x: auto;
      max-height: 400px;
    }
  }
}

.url-text {
  font-family: 'Monaco', 'Menlo', 'Ubuntu Mono', monospace;
  font-size: 13px;
}

.text-gray {
  color: #94a3b8;
}

.empty-state {
  padding: 40px 0;
}
</style>

