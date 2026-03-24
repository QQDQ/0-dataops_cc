<template>
  <div class="config-container">
    <div class="config-header">
      <div>
        <h2 class="config-title">模板设计器</h2>
        <p class="config-subtitle">{{ localTemplate.name || '新建模板' }}</p>
      </div>
      <el-button type="primary" @click="handleSave">保存模板</el-button>
    </div>
    
    <el-tabs v-model="activeTab" class="config-tabs">
      <!-- 常规 Tab -->
      <el-tab-pane label="常规" name="general">
        <div class="tab-content">
          <el-form :model="localTemplate" label-width="100px">
            <el-form-item label="模板名称">
              <el-input v-model="localTemplate.name" placeholder="请输入模板名称" />
            </el-form-item>
            
            <el-form-item label="描述">
              <el-input
                v-model="localTemplate.description"
                type="textarea"
                :rows="3"
                placeholder="请输入模板描述"
              />
            </el-form-item>
          </el-form>
        </div>
      </el-tab-pane>
      
      <!-- 模板参数 Tab -->
      <el-tab-pane label="模板参数" name="params">
        <div class="tab-content">
          <el-alert
            title="参数用于在实例化设备时动态替换。使用 ${参数名} 语法在元数据和 IoT 数据配置中引用参数。"
            type="info"
            :closable="false"
            style="margin-bottom: 16px"
          />
          
          <el-button :icon="Plus" @click="handleAddParam">添加参数</el-button>
          
          <el-table :data="localTemplate.params" style="margin-top: 16px" border>
            <el-table-column label="参数名" width="250">
              <template #default="{ row }">
                <el-input v-model="row.name" placeholder="例如: Device_Name" />
              </template>
            </el-table-column>
            
            <el-table-column label="默认值">
              <template #default="{ row }">
                <el-input v-model="row.defaultValue" placeholder="可选" />
              </template>
            </el-table-column>
            
            <el-table-column label="操作" width="100" align="center">
              <template #default="{ $index }">
                <el-button
                  type="danger"
                  :icon="Delete"
                  size="small"
                  @click="handleDeleteParam($index)"
                />
              </template>
            </el-table-column>
          </el-table>
        </div>
      </el-tab-pane>
      
      <!-- 元数据 Tab -->
      <el-tab-pane label="元数据" name="metadata">
        <div class="tab-content">
          <el-button :icon="Plus" @click="handleAddMetadata">添加元数据</el-button>
          
          <el-table :data="localTemplate.metadata" style="margin-top: 16px" border>
            <el-table-column label="Key" width="200">
              <template #default="{ row }">
                <el-input v-model="row.key" />
              </template>
            </el-table-column>
            
            <el-table-column label="Value">
              <template #default="{ row }">
                <el-input v-model="row.value" />
              </template>
            </el-table-column>
            
            <el-table-column label="操作" width="100" align="center">
              <template #default="{ $index }">
                <el-button
                  type="danger"
                  :icon="Delete"
                  size="small"
                  @click="handleDeleteMetadata($index)"
                />
              </template>
            </el-table-column>
          </el-table>
        </div>
      </el-tab-pane>
      
      <!-- IoT 数据 Tab -->
      <el-tab-pane label="IoT 数据" name="iot-data">
        <div class="tab-content">
          <el-button :icon="Plus" @click="showAddIotDialog = true">添加 IoT 数据</el-button>
          
          <el-table :data="localTemplate.iotData" style="margin-top: 16px" border>
            <el-table-column label="名称" prop="name" width="150" />
            <el-table-column label="类型" width="150">
              <template #default="{ row }">
                {{ getIotTypeText(row.type) }}
              </template>
            </el-table-column>
            <el-table-column label="映射详情" prop="mapping" show-overflow-tooltip />
            <el-table-column label="描述" prop="description" show-overflow-tooltip />
            <el-table-column label="操作" width="120" align="center">
              <template #default="{ $index }">
                <el-button
                  type="danger"
                  :icon="Delete"
                  size="small"
                  @click="handleDeleteIotData($index)"
                />
              </template>
            </el-table-column>
          </el-table>
        </div>
      </el-tab-pane>
    </el-tabs>
    
    <!-- 添加 IoT 数据对话框 (复用 DeviceConfig 的逻辑) -->
    <el-dialog
      v-model="showAddIotDialog"
      title="添加 IoT 数据"
      width="600px"
    >
      <el-form :model="iotForm" label-width="120px">
        <el-form-item label="数据类型">
          <el-radio-group v-model="iotForm.type">
            <el-radio label="measurement">测量数据</el-radio>
            <el-radio label="computed-formula">计算-公式</el-radio>
            <el-radio label="computed-window">计算-时间窗口</el-radio>
          </el-radio-group>
        </el-form-item>
        
        <el-form-item label="名称">
          <el-input v-model="iotForm.name" placeholder="例如: Temperature" />
        </el-form-item>
        
        <el-form-item label="描述">
          <el-input
            v-model="iotForm.description"
            type="textarea"
            :rows="2"
            placeholder="请输入描述信息（可选）"
            maxlength="200"
            show-word-limit
          />
        </el-form-item>
        
        <template v-if="iotForm.type === 'measurement'">
          <el-form-item label="数据类型">
            <el-select v-model="iotForm.dataType">
              <el-option label="Integer" value="Integer" />
              <el-option label="Double" value="Double" />
              <el-option label="Boolean" value="Boolean" />
              <el-option label="String" value="String" />
            </el-select>
          </el-form-item>
          
          <el-form-item label="MQTT Topic">
            <el-input
              v-model="iotForm.mapping"
              placeholder="例如: factory/${Area_Name}/${Device_Name}/temp"
            />
            <template #append>
              <span style="font-size: 12px">支持 ${参数名}</span>
            </template>
          </el-form-item>
        </template>
        
        <template v-else-if="iotForm.type === 'computed-formula'">
          <el-form-item label="计算公式">
            <el-input
              v-model="iotForm.mapping"
              placeholder="例如: ([Temperature] * 1.8) + 32"
            />
          </el-form-item>
        </template>
        
        <template v-else-if="iotForm.type === 'computed-window'">
          <el-form-item label="源数据点">
            <el-select v-model="iotForm.sourcePoint">
              <el-option
                v-for="point in measurementPoints"
                :key="point.name"
                :label="point.name"
                :value="point.name"
              />
            </el-select>
          </el-form-item>
          
          <el-form-item label="聚合函数">
            <el-select v-model="iotForm.aggFunc">
              <el-option label="AVG (平均值)" value="AVG" />
              <el-option label="MIN (最小值)" value="MIN" />
              <el-option label="MAX (最大值)" value="MAX" />
              <el-option label="SUM (求和)" value="SUM" />
              <el-option label="COUNT (计数)" value="COUNT" />
            </el-select>
          </el-form-item>
          
          <el-form-item label="时间窗口">
            <el-input v-model="iotForm.window" placeholder="例如: 5m, 1h, 1d" />
          </el-form-item>
        </template>
      </el-form>
      
      <template #footer>
        <el-button @click="showAddIotDialog = false">取消</el-button>
        <el-button type="primary" @click="handleAddIotData">添加</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, watch } from 'vue';
import type { DeviceTemplate, IotDataPoint } from '@/types/m1';
import { Plus, Delete } from '@element-plus/icons-vue';
import { ElMessage } from 'element-plus';

interface Props {
  template: DeviceTemplate;
}

const props = defineProps<Props>();
const emit = defineEmits<{
  (e: 'save', template: DeviceTemplate): void;
}>();

const activeTab = ref('general');
const localTemplate = reactive<DeviceTemplate>({ ...props.template });
const showAddIotDialog = ref(false);

const measurementPoints = computed(() =>
  localTemplate.iotData.filter((d) => d.type === 'measurement')
);

const iotForm = reactive({
  type: 'measurement' as 'measurement' | 'computed-formula' | 'computed-window',
  name: '',
  description: '',
  dataType: 'Double',
  mapping: '',
  sourcePoint: '',
  aggFunc: 'AVG',
  window: '',
});

watch(() => props.template, (newTemplate) => {
  Object.assign(localTemplate, newTemplate);
}, { deep: true });

const getIotTypeText = (type: string) => {
  const typeMap: Record<string, string> = {
    measurement: '测量数据',
    'computed-formula': '计算-公式',
    'computed-window': '计算-时间窗口',
  };
  return typeMap[type] || type;
};

const handleAddParam = () => {
  localTemplate.params.push({ name: '', defaultValue: '' });
};

const handleDeleteParam = (index: number) => {
  localTemplate.params.splice(index, 1);
};

const handleAddMetadata = () => {
  localTemplate.metadata.push({ key: '', value: '' });
};

const handleDeleteMetadata = (index: number) => {
  localTemplate.metadata.splice(index, 1);
};

const handleAddIotData = () => {
  if (!iotForm.name) {
    ElMessage.warning('请输入数据点名称');
    return;
  }
  
  let mapping = iotForm.mapping;
  
  if (iotForm.type === 'computed-window') {
    mapping = `${iotForm.aggFunc}([${iotForm.sourcePoint}], ${iotForm.window})`;
  }
  
  const newPoint: IotDataPoint = {
    name: iotForm.name,
    type: iotForm.type,
    dataType: iotForm.type === 'measurement' ? iotForm.dataType : 'Double',
    mapping,
    ...(iotForm.description && iotForm.description.trim() && { description: iotForm.description.trim() }),
  };
  
  localTemplate.iotData.push(newPoint);
  showAddIotDialog.value = false;
  
  // 重置表单
  Object.assign(iotForm, {
    type: 'measurement',
    name: '',
    description: '',
    dataType: 'Double',
    mapping: '',
    sourcePoint: '',
    aggFunc: 'AVG',
    window: '',
  });
};

const handleDeleteIotData = (index: number) => {
  localTemplate.iotData.splice(index, 1);
};

const handleSave = () => {
  if (!localTemplate.name) {
    ElMessage.warning('请输入模板名称');
    return;
  }
  
  emit('save', localTemplate);
  ElMessage.success('模板保存成功');
};
</script>

<style lang="scss" scoped>
.config-container {
  background: #ffffff;
  border-radius: 12px;
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.1);
  overflow: hidden;
}

.config-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 24px 32px;
  border-bottom: 1px solid #e2e8f0;
}

.config-title {
  font-size: 20px;
  font-weight: 600;
  color: #0f172a;
  margin-bottom: 4px;
}

.config-subtitle {
  font-size: 14px;
  color: #64748b;
}

.config-tabs {
  :deep(.el-tabs__header) {
    padding: 0 32px;
    margin: 0;
  }
  
  :deep(.el-tabs__nav-wrap::after) {
    height: 1px;
  }
}

.tab-content {
  padding: 32px;
}
</style>

