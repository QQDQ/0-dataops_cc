<template>
  <div class="mqtt-access-container">
    <div class="header">
      <div class="header-left">
        <h2 class="title">接入配置</h2>
        <p class="subtitle">配置并监控工业数据建模模块连接到 MQTT Broker（EMQX）。</p>
      </div>
      <div class="header-right">
        <el-button type="primary" @click="openEditDialog">编辑配置</el-button>
      </div>
    </div>

    <div class="content">
      <div class="card">
        <h3 class="card-title">连接信息</h3>
        <div class="card-body connection-grid" v-if="config">
          <div class="field">
            <span class="label">配置名称</span>
            <span class="value">{{ config.name }}</span>
          </div>
          <div class="field">
            <span class="label">Broker 地址</span>
            <span class="value">{{ config.host }}:{{ config.port }}</span>
          </div>
          <div class="field">
            <span class="label">客户端 ID</span>
            <span class="value">{{ config.clientId || '未配置' }}</span>
          </div>
          <div class="field">
            <span class="label">用户名</span>
            <span class="value">{{ config.username || '未配置' }}</span>
          </div>
          <div class="field">
            <span class="label">QoS</span>
            <span class="value">{{ config.qos ?? '未配置' }}</span>
          </div>
          <div class="field">
            <span class="label">SSL</span>
            <span class="value">{{ config.ssl ? '已开启' : '未开启' }}</span>
          </div>
          <div class="field">
            <span class="label">跳过证书验证</span>
            <span class="value">
              {{ config.ssl ? (config.insecureSkipVerify ? '是' : '否') : '未启用 SSL' }}
            </span>
          </div>
          <div class="field status-field">
            <span class="label">连接状态</span>
            <el-tag :type="statusTag.type" size="small">
              {{ statusTag.text }}
            </el-tag>
          </div>
        </div>
        <el-empty v-else description="尚未配置 MQTT 连接" :image-size="80" />
      </div>

      <div class="card">
        <h3 class="card-title">实时状态</h3>
        <div class="card-body stats-grid" v-if="stats">
          <div class="stat-item">
            <div class="stat-label">连接状态</div>
            <div class="stat-value">{{ statusTag.text }}</div>
          </div>
          <div class="stat-item">
            <div class="stat-label">订阅主题数</div>
            <div class="stat-value">{{ subscriptionCount }}</div>
          </div>
        </div>
        <el-empty v-else description="统计信息暂不可用" :image-size="80" />
      </div>
    </div>

    <el-dialog
      v-model="dialogVisible"
      class="base-dialog"
      title="EMQX 连接配置"
      width="760"
      @close="handleDialogClose"
    >
      <el-form ref="formRef" :model="form" :rules="formRules" label-position="top">
        <div class="form-row">
          <el-form-item label="配置名称" prop="name" required>
            <el-input v-model="form.name" placeholder="请输入配置名称" maxlength="50" show-word-limit />
          </el-form-item>
          <el-form-item label="服务器地址" prop="host" required>
            <el-input v-model="form.host" placeholder="例如：1.2.3.4 或 emqx.example.com" />
          </el-form-item>
        </div>

        <div class="form-row">
          <el-form-item label="服务器端口" prop="port" required>
            <el-input-number v-model="form.port" :min="1" :max="65535" style="width: 100%" />
          </el-form-item>
          <el-form-item label="客户端 ID">
            <el-input v-model="form.clientId" placeholder="为空时由系统自动生成" />
          </el-form-item>
        </div>

        <div class="form-row">
          <el-form-item label="用户名">
            <el-input v-model="form.username" placeholder="可选" />
          </el-form-item>
          <el-form-item label="密码">
            <el-input v-model="form.password" type="password" show-password placeholder="不修改请留空" />
          </el-form-item>
        </div>

        <div class="form-row">
          <el-form-item label="QoS 级别">
            <el-select v-model="form.qos" placeholder="请选择" style="width: 100%">
              <el-option :value="0" label="QoS 0" />
              <el-option :value="1" label="QoS 1" />
              <el-option :value="2" label="QoS 2" />
            </el-select>
          </el-form-item>
          <div></div>
        </div>

        <el-form-item label="SSL">
          <el-switch v-model="form.ssl" @change="handleSslToggle" />
        </el-form-item>

        <template v-if="form.ssl">
          <el-form-item label="跳过证书验证">
            <el-switch v-model="form.insecureSkipVerify" />
          </el-form-item>

          <el-form-item label="CA 根证书（rootCARaw）">
            <el-upload :show-file-list="false" :auto-upload="false" :before-upload="handleRootUpload">
              <el-button type="primary" plain>上传根证书</el-button>
              <span class="upload-file-name" v-if="rootCAFileName">
                已选择：{{ rootCAFileName }}
              </span>
              <span class="upload-file-name" v-else-if="config?.hasRootCA">已上传证书</span>
            </el-upload>
          </el-form-item>

          <el-form-item label="客户端证书（certificationRaw）">
            <el-upload :show-file-list="false" :auto-upload="false" :before-upload="handleCertUpload">
              <el-button type="primary" plain>上传客户端证书</el-button>
              <span class="upload-file-name" v-if="clientCertFileName">
                已选择：{{ clientCertFileName }}
              </span>
              <span class="upload-file-name" v-else-if="config?.hasCertification">已上传证书</span>
            </el-upload>
          </el-form-item>

          <el-form-item label="客户端私钥（privateKeyRaw）">
            <el-upload :show-file-list="false" :auto-upload="false" :before-upload="handleKeyUpload">
              <el-button type="primary" plain>上传客户端私钥</el-button>
              <span class="upload-file-name" v-if="clientKeyFileName">
                已选择：{{ clientKeyFileName }}
              </span>
              <span class="upload-file-name" v-else-if="config?.hasPrivateKey">已上传私钥</span>
            </el-upload>
          </el-form-item>
        </template>
      </el-form>

      <template #footer>
        <span class="base-dialog-footer">
          <el-button size="small" @click="handleTest" :loading="testing">测试连接</el-button>
          <el-button size="small" @click="dialogVisible = false" :disabled="submitting">取消</el-button>
          <el-button type="primary" size="small" @click="handleSubmit" :loading="submitting">
            确认
          </el-button>
        </span>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue';
import { ElMessage, type FormInstance, type FormRules, UploadFile } from 'element-plus';
import {
  getMqttConfig,
  getMqttStats,
  createMqttConfig,
  updateMqttConfig,
  testMqttConnection,
  type MqttConfig,
  type MqttStats,
  type TestMqttResult,
} from '@/api/m1';

const config = ref<MqttConfig | null>(null);
const stats = ref<MqttStats | null>(null);
const loading = ref(false);

const dialogVisible = ref(false);
const formRef = ref<FormInstance>();
const submitting = ref(false);
const testing = ref(false);

const form = reactive<MqttConfig>({
  name: '',
  host: '',
  port: 1883,
  username: '',
  password: '',
  clientId: '',
  qos: 0,
  ssl: false,
  insecureSkipVerify: false,
  certificationRaw: '',
  privateKeyRaw: '',
  rootCARaw: '',
});

const formRules: FormRules = {
  name: [{ required: true, message: '请输入配置名称', trigger: 'blur' }],
  host: [{ required: true, message: '请输入服务器地址', trigger: 'blur' }],
  port: [{ required: true, message: '请输入端口号', trigger: 'change' }],
};

const rootCAFileName = ref('');
const clientCertFileName = ref('');
const clientKeyFileName = ref('');

const statusTag = computed(() => {
  const status = stats.value?.status || config.value?.status || 'not_configured';
  switch (status) {
    case 'connected':
      return { type: 'success' as const, text: '已连接' };
    case 'error':
      return { type: 'danger' as const, text: '连接异常' };
    case 'disconnected':
      return { type: 'warning' as const, text: '未连接' };
    default:
      return { type: 'info' as const, text: '未配置' };
  }
});

const subscriptionCount = computed(() => {
  if (stats.value?.subscribedTopics == null) {
    return '--';
  }
  return stats.value.subscribedTopics;
});

const populateForm = (cfg: MqttConfig | null) => {
  if (cfg) {
    form.name = cfg.name;
    form.host = cfg.host;
    form.port = cfg.port;
    form.username = cfg.username || '';
    form.password = '';
    form.clientId = cfg.clientId || '';
    form.qos = cfg.qos ?? 0;
    form.ssl = !!cfg.ssl;
    form.insecureSkipVerify = !!cfg.insecureSkipVerify;
    form.certificationRaw = '';
    form.privateKeyRaw = '';
    form.rootCARaw = '';
    rootCAFileName.value = cfg.hasRootCA ? '已上传证书' : '';
    clientCertFileName.value = cfg.hasCertification ? '已上传证书' : '';
    clientKeyFileName.value = cfg.hasPrivateKey ? '已上传私钥' : '';
  } else {
    form.name = '';
    form.host = '';
    form.port = 1883;
    form.username = '';
    form.password = '';
    form.clientId = '';
    form.qos = 0;
    form.ssl = false;
    form.insecureSkipVerify = false;
    form.certificationRaw = '';
    form.privateKeyRaw = '';
    form.rootCARaw = '';
    rootCAFileName.value = '';
    clientCertFileName.value = '';
    clientKeyFileName.value = '';
  }
};

const loadAll = async () => {
  loading.value = true;
  try {
    const cfg = await getMqttConfig();
    config.value = cfg;
    populateForm(cfg);
    stats.value = await getMqttStats().catch(() => null);
  } catch (error: any) {
    console.error('[MqttAccessView] 加载 MQTT 配置失败:', error);
  } finally {
    loading.value = false;
  }
};

onMounted(() => {
  loadAll();
});

const openEditDialog = () => {
  populateForm(config.value);
  dialogVisible.value = true;
};

const handleDialogClose = () => {
  formRef.value?.clearValidate();
};

const handleSslToggle = () => {
  if (!form.ssl) {
    form.insecureSkipVerify = false;
    form.certificationRaw = '';
    form.privateKeyRaw = '';
    form.rootCARaw = '';
    rootCAFileName.value = '';
    clientCertFileName.value = '';
    clientKeyFileName.value = '';
  }
};

const buildPayload = (): MqttConfig => {
  return {
    name: form.name,
    host: form.host,
    port: form.port,
    username: form.username || undefined,
    password: form.password || undefined,
    clientId: form.clientId || undefined,
    qos: form.qos,
    ssl: form.ssl,
    insecureSkipVerify: form.ssl ? form.insecureSkipVerify : false,
    certificationRaw: form.ssl && form.certificationRaw ? form.certificationRaw : undefined,
    privateKeyRaw: form.ssl && form.privateKeyRaw ? form.privateKeyRaw : undefined,
    rootCARaw: form.ssl && form.rootCARaw ? form.rootCARaw : undefined,
  };
};

const handleSubmit = async () => {
  if (!formRef.value) return;
  const valid = await formRef.value.validate().catch(() => false);
  if (!valid) return;

  submitting.value = true;
  try {
    const payload = buildPayload();
    let saved: MqttConfig;
    if (config.value?.id) {
      saved = await updateMqttConfig(config.value.id, payload);
    } else {
      saved = await createMqttConfig(payload);
    }
    config.value = saved;
    populateForm(saved);
    ElMessage.success('保存成功');
    dialogVisible.value = false;
    stats.value = await getMqttStats().catch(() => null);
  } catch (error: any) {
    console.error('[MqttAccessView] 保存 MQTT 配置失败:', error);
    ElMessage.error('保存失败：' + (error?.message || '未知错误'));
  } finally {
    submitting.value = false;
  }
};

const handleTest = async () => {
  if (!formRef.value) return;
  const valid = await formRef.value.validate().catch(() => false);
  if (!valid) return;

  testing.value = true;
  try {
    const payload = buildPayload();
    const res: TestMqttResult = await testMqttConnection(payload);
    if (res.connected) {
      ElMessage.success(`连接成功，延迟：${res.latency || '未知'}`);
      stats.value = await getMqttStats().catch(() => null);
    } else {
      ElMessage.error(res.error || '连接失败');
    }
  } catch (error: any) {
    console.error('[MqttAccessView] 测试连接失败:', error);
    ElMessage.error('测试连接失败：' + (error?.message || '未知错误'));
  } finally {
    testing.value = false;
  }
};

const toBase64 = (raw?: File) =>
  new Promise<string>((resolve, reject) => {
    if (!raw) {
      resolve('');
      return;
    }
    const reader = new FileReader();
    reader.onload = () => {
      const result = reader.result as string;
      resolve(result.split(',').pop() || '');
    };
    reader.onerror = () => reject(reader.error);
    reader.readAsDataURL(raw);
  });

const handleRootUpload = async (file: UploadFile) => {
  form.rootCARaw = await toBase64(file.raw ?? undefined);
  rootCAFileName.value = file.name;
  return false;
};

const handleCertUpload = async (file: UploadFile) => {
  form.certificationRaw = await toBase64(file.raw ?? undefined);
  clientCertFileName.value = file.name;
  return false;
};

const handleKeyUpload = async (file: UploadFile) => {
  form.privateKeyRaw = await toBase64(file.raw ?? undefined);
  clientKeyFileName.value = file.name;
  return false;
};
</script>

<style lang="scss" scoped>
.mqtt-access-container {
  background: #ffffff;
  border-radius: 12px;
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.1);
  height: 100%;
  display: flex;
  flex-direction: column;
  padding: 24px 32px;
}

.header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 24px;
}

.header-left {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.title {
  font-size: 20px;
  font-weight: 600;
  color: #0f172a;
  margin: 0;
}

.subtitle {
  font-size: 13px;
  color: #64748b;
  margin: 0;
}

.header-right {
  display: flex;
  align-items: center;
}

.content {
  display: flex;
  flex-direction: column;
  gap: 16px;
  flex: 1;
}

.card {
  background: #f9fafb;
  border-radius: 12px;
  border: 1px solid #e5e7eb;
  padding: 16px 20px;
  display: flex;
  flex-direction: column;
}

.card-title {
  font-size: 15px;
  font-weight: 600;
  color: #111827;
  margin: 0 0 12px 0;
}

.card-body {
  flex: 1;
}

.connection-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px 24px;
}

.field {
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.status-field {
  align-items: flex-start;
}

.label {
  font-size: 12px;
  color: #6b7280;
}

.value {
  font-size: 14px;
  color: #111827;
  word-break: break-all;
}

.stats-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 16px;
}

.stat-item {
  background: #ffffff;
  border-radius: 10px;
  padding: 12px 14px;
  border: 1px solid #e5e7eb;
}

.stat-label {
  font-size: 12px;
  color: #6b7280;
  margin-bottom: 4px;
}

.stat-value {
  font-size: 18px;
  font-weight: 600;
  color: #111827;
}

.form-row {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 0 16px;
}

.upload-file-name {
  margin-left: 12px;
  font-size: 12px;
  color: #6b7280;
}
</style>
