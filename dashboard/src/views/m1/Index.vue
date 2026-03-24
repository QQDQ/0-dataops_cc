<template>
  <div class="m1-container" v-loading="loading" element-loading-text="加载中...">
    <!-- 侧边栏 -->
    <M1Sidebar
      ref="sidebarRef"
      :assets="state.assets"
      :templates="state.templates"
      :current-view="currentView"
      @view-change="handleViewChange"
      @node-select="handleNodeSelect"
      @template-select="handleTemplateSelect"
      @add-group="handleAddGroup"
      @add-device="handleAddDevice"
      @add-template="handleAddTemplate"
      @rename-node="handleRenameNode"
      @delete-node="handleDeleteNode"
      @delete-template="handleDeleteTemplate"
      @import-root="handleImportRoot"
      @import-group="handleImportGroup"
      @export-all="handleExportAll"
      @export-group="handleExportGroup"
      @export-device="handleExportDevice"
    />
    
    <!-- 主内容区 -->
    <div class="m1-content">
      <!-- 接入配置视图 -->
      <MqttAccessView v-if="currentView === 'access'" />

      <!-- 资产 / 模板视图 -->
      <template v-else>
        <!-- 欢迎页 -->
        <WelcomePage v-if="!state.currentNode && !state.currentTemplate" />

        <!-- 节点列表 -->
        <NodeList
          v-else-if="state.currentNode"
          :node="state.currentNode"
          :templates="state.templates"
          @edit="handleEditNode"
          @child-click="handleNodeSelect"
          @updated="handleNodeUpdated"
        />

        <!-- 模板信息 -->
        <TemplateInfo
          v-else-if="state.currentTemplate"
          :template="state.currentTemplate"
          @edit="handleEditTemplate"
          @updated="handleTemplateUpdated"
        />
      </template>
    </div>

    <!-- 添加/编辑组节点弹出框 -->
    <AddGroupDialog
      v-model="showGroupDialog"
      :node="editingNode && editingNode.type === 'group' ? editingNode : null"
      :parent-id="editingParentId"
      @submit="handleSaveNode"
    />

    <!-- 添加/编辑设备节点弹出框 -->
    <AddDeviceDialog
      v-model="showDeviceDialog"
      :node="editingNode && editingNode.type === 'device' ? editingNode : null"
      :parent-id="editingParentId"
      :templates="state.templates"
      @submit="handleSaveNode"
    />

    <!-- 添加/编辑模板弹出框 -->
    <AddTemplateDialog
      v-model="showTemplateDialog"
      :template="editingTemplate"
      @submit="handleSaveTemplate"
    />
  </div>
</template>

<script setup lang="ts">
import { reactive, ref, onMounted, nextTick } from 'vue';
import { ElMessage, ElMessageBox } from 'element-plus';
import type { AssetNode, DeviceTemplate, GroupNode, DeviceNode } from '@/types/m1';
import M1Sidebar from './components/M1Sidebar.vue';
import WelcomePage from './components/WelcomePage.vue';
import NodeList from './components/NodeList.vue';
import TemplateInfo from './components/TemplateInfo.vue';
import MqttAccessView from './components/MqttAccessView.vue';
import AddGroupDialog from './components/AddGroupDialog.vue';
import AddDeviceDialog from './components/AddDeviceDialog.vue';
import AddTemplateDialog from './components/AddTemplateDialog.vue';
import * as m1Api from '@/api/m1';

const currentView = ref<'asset' | 'template' | 'access'>('asset');
const loading = ref(false);
const sidebarRef = ref<InstanceType<typeof M1Sidebar>>();

const state = reactive({
  assets: [] as AssetNode[],
  templates: [] as DeviceTemplate[],
  currentNode: null as AssetNode | null,
  currentTemplate: null as DeviceTemplate | null,
});

// 弹出框状态
const showGroupDialog = ref(false);
const showDeviceDialog = ref(false);
const showTemplateDialog = ref(false);
const editingNode = ref<AssetNode | null>(null);
const editingParentId = ref<string | undefined>(undefined);
const editingTemplate = ref<DeviceTemplate | null>(null);

// 加载数据
const loadData = async () => {
  loading.value = true;
  try {
    console.log('[loadData] 开始加载数据...');
    const [assets, templatesRes] = await Promise.all([
      m1Api.getAssets(),
      m1Api.getTemplates({ page: 1, pageSize: 100 }),
    ]);
    
    console.log('[loadData] API 返回的 assets:', assets);
    console.log('[loadData] API 返回的 templatesRes:', templatesRes);
    
    // 确保 assets 是数组，并创建新数组触发响应式更新
    const newAssets = Array.isArray(assets) ? [...assets] : [];
    const newTemplates = templatesRes && Array.isArray(templatesRes.items) ? [...templatesRes.items] : [];
    
    // 强制更新数组引用以触发 Vue 响应式更新
    state.assets.splice(0, state.assets.length, ...newAssets);
    state.templates.splice(0, state.templates.length, ...newTemplates);
    
    console.log('[loadData] 加载完成，当前数据:', { 
      assetsLength: state.assets.length,
      assetsContent: JSON.parse(JSON.stringify(state.assets)),
      templatesLength: state.templates.length
    });
  } catch (error: any) {
    console.error('[loadData] 加载数据失败:', error);
    ElMessage.error('加载数据失败: ' + (error.message || '未知错误'));
    // 确保即使失败也有默认值
    state.assets.splice(0, state.assets.length);
    state.templates.splice(0, state.templates.length);
  } finally {
    loading.value = false;
  }
};

onMounted(() => {
  loadData();
});

const handleViewChange = (view: 'asset' | 'template' | 'access') => {
  currentView.value = view;
  state.currentNode = null;
  state.currentTemplate = null;
};

const handleNodeSelect = (node: AssetNode | null) => {
  // 更新右侧当前节点
  state.currentNode = node;
  state.currentTemplate = null;

  // 同步左侧树的高亮选中状态
  if (sidebarRef.value && node) {
    sidebarRef.value.setCurrentNode(node.id);
  }
};

const handleTemplateSelect = (template: DeviceTemplate) => {
  state.currentTemplate = template;
  state.currentNode = null;
};

// 生成 UUID
const generateUUID = () => {
  return 'xxxxxxxx-xxxx-4xxx-yxxx-xxxxxxxxxxxx'.replace(/[xy]/g, (c) => {
    const r = (Math.random() * 16) | 0;
    const v = c === 'x' ? r : (r & 0x3) | 0x8;
    return v.toString(16);
  });
};

const handleAddGroup = (parentId?: string) => {
  console.log('[handleAddGroup] 被调用，parentId:', parentId);
  
  // 如果没有传入 parentId，则从 Sidebar 获取当前高亮的节点
  let finalParentId = parentId;
  
  if (finalParentId === undefined && sidebarRef.value) {
    const selectedNode = sidebarRef.value.getCurrentSelectedNode();
    console.log('[handleAddGroup] 当前高亮节点:', selectedNode);
    
    if (selectedNode) {
      // 如果选中的是组节点，添加为子节点
      if (selectedNode.type === 'group') {
        finalParentId = selectedNode.id;
        console.log('[handleAddGroup] ✓ 选中了组节点，添加为子节点:', selectedNode.name);
      } else {
        // 如果选中的是设备节点，添加到根节点
        finalParentId = undefined;
        console.log('[handleAddGroup] ✓ 选中了设备节点，添加到根节点');
      }
    } else {
      // 没有选中任何节点（或已取消高亮），添加到根节点
      console.log('[handleAddGroup] ✓ 没有高亮节点，添加到根节点');
    }
  } else if (finalParentId !== undefined) {
    console.log('[handleAddGroup] ✓ 右键菜单传入了 parentId:', finalParentId);
  }
  
  // 创建一个临时的新组节点
  const newGroup: GroupNode = {
    id: generateUUID(),
    type: 'group',
    name: '',
    description: '',
    metadata: {},
    children: [],
  };
  
  // 添加标记表示这是新节点
  (newGroup as any)._isNew = true;
  
  console.log('[handleAddGroup] 准备打开对话框，newGroup:', newGroup, 'finalParentId:', finalParentId);
  
  // 先关闭可能已打开的对话框，确保状态重置
  if (showGroupDialog.value) {
    showGroupDialog.value = false;
    // 等待对话框关闭动画完成
    setTimeout(() => {
      openDialog();
    }, 300);
  } else {
    openDialog();
  }
  
  function openDialog() {
    // 打开弹出框
    editingNode.value = newGroup;
    editingParentId.value = finalParentId;
    showGroupDialog.value = true;
    console.log('[handleAddGroup] 对话框状态已设置为 true, showGroupDialog:', showGroupDialog.value);
  }
};

const handleAddDevice = async (parentId: string, templateId?: string) => {
  if (templateId) {
    // 从模板创建设备：弹出输入设备名称的对话框
    try {
      const { value: deviceName } = await ElMessageBox.prompt(
        '请输入设备名称',
        '从模板创建设备',
        {
          confirmButtonText: '创建',
          cancelButtonText: '取消',
          inputPlaceholder: '设备名称',
          inputValidator: (value) => {
            if (!value || !value.trim()) {
              return '设备名称不能为空';
            }
            return true;
          },
        }
      ).catch(() => ({ value: null }));

      if (!deviceName || !deviceName.trim()) {
        return;
      }

      // 调用从模板创建设备的 API
      loading.value = true;
      try {
        const created = await m1Api.createDeviceFromTemplate(templateId, {
          name: deviceName.trim(),
          parentId: parentId,
        });

        ElMessage.success('创建成功');

        // 重新加载数据
        await loadData();

        // 等待 DOM 更新
        await nextTick();

        // 如果有父节点，展开父节点
        if (parentId && sidebarRef.value) {
          sidebarRef.value.expandNode(parentId);
        }

        // 刷新树组件
        if (sidebarRef.value) {
          sidebarRef.value.refreshTree();
        }

        // 再次等待 DOM 更新
        await nextTick();

        // 高亮新创建的节点
        if (sidebarRef.value) {
          sidebarRef.value.setCurrentNode(created.id);
        }

        // 选中新创建的节点
        state.currentNode = created;
      } catch (error: any) {
        console.error('[handleAddDevice] 从模板创建设备失败:', error);
        ElMessage.error('创建失败: ' + (error.message || '未知错误'));
      } finally {
        loading.value = false;
      }
    } catch (error) {
      // 用户取消输入，不做任何操作
      console.log('[handleAddDevice] 用户取消从模板创建设备');
    }
    return;
  }

  // 直接创建设备：创建一个临时的新设备节点
  const newDevice: DeviceNode = {
    id: generateUUID(),
    type: 'device',
    name: '',
    description: '',
    source: 'direct',
    metadata: {},
    iotData: [],
    kbTags: [],
  };

  // 添加标记表示这是新节点
  (newDevice as any)._isNew = true;

  console.log('[handleAddDevice] 创建临时设备节点，parentId:', parentId);

  // 打开弹出框
  editingNode.value = newDevice;
  editingParentId.value = parentId;
  showDeviceDialog.value = true;
};

const handleAddTemplate = () => {
  // 创建一个临时的新模板
  const newTemplate: DeviceTemplate = {
    id: generateUUID(),
    name: '',
    description: '',
    params: [], // 保留字段但不再使用
    metadata: [],
    iotData: [],
  };
  
  // 添加标记表示这是新模板
  (newTemplate as any)._isNew = true;
  
  // 打开弹出框
  editingTemplate.value = newTemplate;
  showTemplateDialog.value = true;
};

// 编辑节点
const handleEditNode = (node: AssetNode) => {
  editingNode.value = node;
  editingParentId.value = undefined;
  
  if (node.type === 'group') {
    showGroupDialog.value = true;
  } else {
    showDeviceDialog.value = true;
  }
};

// 节点信息页内「编辑元数据 / IoT 数据 / 知识库关联」保存后刷新当前节点
const handleNodeUpdated = async () => {
  const id = state.currentNode?.id;
  if (id) {
    try {
      state.currentNode = await m1Api.getAssetById(id);
    } catch (e) {
      console.error('[handleNodeUpdated]', e);
    }
  }
};

const handleSaveNode = async (node: AssetNode, parentId?: string) => {
  try {
    // 检查是否是新节点（通过 _isNew 标记判断）
    const isNew = (node as any)._isNew;
    const finalParentId = parentId || (node as any)._parentId;
    
    if (isNew) {
      // 创建新节点
      if (node.type === 'group') {
        console.log('[handleSaveNode] 创建新组节点:', { name: node.name, parentId: finalParentId });
        const created = await m1Api.createGroup({
          name: node.name,
          description: node.description,
          metadata: node.metadata,
          parentId: finalParentId,
        });
        console.log('[handleSaveNode] 创建成功，返回:', created);
        ElMessage.success('创建成功');
        
        // 重新加载数据
        await loadData();
        console.log('[handleSaveNode] 数据加载完成');
        
        // 等待 DOM 更新
        await nextTick();
        console.log('[handleSaveNode] DOM 更新完成');
        
        // 如果是子节点，先展开父节点再刷新树
        if (finalParentId && sidebarRef.value) {
          console.log('[handleSaveNode] 展开父节点:', finalParentId);
          sidebarRef.value.expandNode(finalParentId);
        }
        
        // 刷新树组件以确保显示最新数据
        if (sidebarRef.value) {
          sidebarRef.value.refreshTree();
          console.log('[handleSaveNode] 树组件已刷新');
        }
        
        // 再次等待 DOM 更新（树刷新后）
        await nextTick();
        
        // 高亮新创建的节点
        if (sidebarRef.value) {
          sidebarRef.value.setCurrentNode(created.id);
        }
        
        // 选中新创建的节点
        state.currentNode = created;
        
        console.log('[handleSaveNode] 当前 assets 数量:', state.assets.length);
        console.log('[handleSaveNode] 完成！');
      } else if (node.type === 'device') {
        const deviceNode = node as DeviceNode;
        const created = await m1Api.createDevice({
          name: deviceNode.name,
          description: deviceNode.description,
          parentId: finalParentId,
          metadata: deviceNode.metadata,
          iotData: deviceNode.iotData,
          kbTags: deviceNode.kbTags,
          mqttPublishEnabled: deviceNode.mqttPublishEnabled,
          mqttPublishInterval: deviceNode.mqttPublishInterval,
        });
        ElMessage.success('创建成功');
        
        // 重新加载数据
        await loadData();
        
        // 等待 DOM 更新
        await nextTick();
        
        // 如果有父节点，展开父节点
        if (finalParentId && sidebarRef.value) {
          sidebarRef.value.expandNode(finalParentId);
        }
        
        // 刷新树组件
        if (sidebarRef.value) {
          sidebarRef.value.refreshTree();
        }
        
        // 再次等待 DOM 更新
        await nextTick();
        
        // 高亮新创建的节点
        if (sidebarRef.value) {
          sidebarRef.value.setCurrentNode(created.id);
        }
        
        // 选中新创建的节点
        state.currentNode = created;
      }
    } else {
      // 更新现有节点
      console.log('[handleSaveNode] 更新节点，node:', JSON.parse(JSON.stringify(node)));
      console.log('[handleSaveNode] 节点类型:', node.type);
      if (node.type === 'device') {
        const deviceNode = node as DeviceNode;
        console.log('[handleSaveNode] IoT 数据:', deviceNode.iotData);
        console.log('[handleSaveNode] kbTags:', deviceNode.kbTags);
      }
      
      // 构建更新数据，只传递需要更新的字段
      const updateData: Partial<AssetNode> = {
        name: node.name,
        alias: node.alias,
        description: node.description,
        metadata: node.metadata,
      };
      
      // 如果是设备节点，添加设备特有字段
      if (node.type === 'device') {
        const deviceNode = node as DeviceNode;
        (updateData as Partial<DeviceNode>).iotData = deviceNode.iotData || [];
        (updateData as Partial<DeviceNode>).kbTags = deviceNode.kbTags || [];
        // MQTT 发布配置
        (updateData as Partial<DeviceNode>).mqttPublishEnabled = deviceNode.mqttPublishEnabled;
        (updateData as Partial<DeviceNode>).mqttPublishInterval = deviceNode.mqttPublishInterval;
      }
      
      console.log('[handleSaveNode] 发送给后端的更新数据:', JSON.parse(JSON.stringify(updateData)));
      
      await m1Api.updateAsset(node.id, updateData);
      ElMessage.success('保存成功');
      
      // 重新加载数据以获取最新状态
      await loadData();
      
      // 等待 DOM 更新
      await nextTick();
      
      // 刷新树组件
      if (sidebarRef.value) {
        sidebarRef.value.refreshTree();
      }
      
      // 再次等待 DOM 更新
      await nextTick();
      
      // 重新选中当前节点
      const updatedNode = await m1Api.getAssetById(node.id);
      state.currentNode = updatedNode;
      
      // 高亮节点
      if (sidebarRef.value) {
        sidebarRef.value.setCurrentNode(updatedNode.id);
      }
    }
    
    // 关闭弹出框
    showGroupDialog.value = false;
    showDeviceDialog.value = false;
    editingNode.value = null;
    editingParentId.value = undefined;
  } catch (error: any) {
    console.error('[handleSaveNode] 保存失败:', error);
    ElMessage.error('保存失败: ' + (error.message || '未知错误'));
  }
};

// 编辑模板
const handleEditTemplate = (template: DeviceTemplate) => {
  editingTemplate.value = template;
  showTemplateDialog.value = true;
};

// 模板信息页内「编辑元数据 / IoT 数据 / 知识库关联」保存后刷新当前模板，并同步更新模板列表（避免「添加设备 -> 从模板选择」时仍用旧数据）
const handleTemplateUpdated = async () => {
  const id = state.currentTemplate?.id;
  if (id) {
    try {
      const updated = await m1Api.getTemplateById(id);
      state.currentTemplate = updated;
      const idx = state.templates.findIndex((t) => t.id === id);
      if (idx !== -1) {
        state.templates.splice(idx, 1, updated);
      }
    } catch (e) {
      console.error('[handleTemplateUpdated]', e);
    }
  }
};

const handleSaveTemplate = async (template: DeviceTemplate) => {
  try {
    // 检查是否是新模板（通过 _isNew 标记判断）
    const isNew = (template as any)._isNew;
    
    if (isNew) {
      // 创建新模板
      const created = await m1Api.createTemplate({
        name: template.name,
        description: template.description,
        params: [], // 不再使用模板参数
        metadata: template.metadata,
        iotData: template.iotData,
        kbTags: template.kbTags,
      });
      ElMessage.success('创建成功');
      
      // 重新加载数据
      await loadData();
      
      // 选中新创建的模板
      state.currentTemplate = created;
    } else {
      // 更新现有模板
      await m1Api.updateTemplate(template.id, template);
      ElMessage.success('保存成功');
      
      // 重新加载数据以获取最新状态
      await loadData();
      
      // 重新选中当前模板
      const updatedTemplate = await m1Api.getTemplateById(template.id);
      state.currentTemplate = updatedTemplate;
    }
    
    // 关闭弹出框
    showTemplateDialog.value = false;
    editingTemplate.value = null;
  } catch (error: any) {
    console.error('[handleSaveTemplate] 保存失败:', error);
    ElMessage.error('保存失败: ' + (error.message || '未知错误'));
  }
};

const handleDeleteTemplate = async (template: DeviceTemplate) => {
  try {
    // 第一次确认已在侧边栏完成，这里直接执行删除
    // 调用删除 API
    await m1Api.deleteTemplate(template.id);
    
    ElMessage.success('删除成功');
    
    // 如果删除的是当前选中的模板，清空右侧面板
    if (state.currentTemplate && state.currentTemplate.id === template.id) {
      state.currentTemplate = null;
    }
    
    // 重新加载数据
    await loadData();
  } catch (error: any) {
    if (error !== 'cancel') {
      console.error('[handleDeleteTemplate] 删除失败:', error);
      ElMessage.error('删除失败: ' + (error.message || '未知错误'));
    }
  }
};

// 重命名节点（三点菜单 -> 重命名）
const handleRenameNode = async (node: AssetNode, newName: string) => {
  try {
    loading.value = true;
    await m1Api.updateAsset(node.id, { name: newName });
    ElMessage.success('重命名成功');
    await loadData();
    await nextTick();
    if (sidebarRef.value) {
      sidebarRef.value.refreshTree();
    }
    if (state.currentNode?.id === node.id) {
      const findNode = (list: AssetNode[], id: string): AssetNode | null => {
        for (const n of list) {
          if (n.id === id) return n;
          if (n.type === 'group' && (n as GroupNode).children?.length) {
            const found = findNode((n as GroupNode).children!, id);
            if (found) return found;
          }
        }
        return null;
      };
      const updated = findNode(state.assets, node.id);
      if (updated) state.currentNode = updated;
    }
  } catch (error: any) {
    console.error('[handleRenameNode] 重命名失败:', error);
    ElMessage.error('重命名失败: ' + (error.message || '未知错误'));
  } finally {
    loading.value = false;
  }
};

const handleDeleteNode = async (node: AssetNode) => {
  try {
    console.log('[handleDeleteNode] 删除节点:', node.name, node.id);
    
    // 调用删除 API
    await m1Api.deleteAsset(node.id);
    
    ElMessage.success('删除成功');
    
    // 如果删除的是当前选中的节点，清空右侧面板
    if (state.currentNode && state.currentNode.id === node.id) {
      state.currentNode = null;
    }
    
    // 重新加载数据
    await loadData();
    
    // 等待 DOM 更新
    await nextTick();
    
    // 刷新树组件
    if (sidebarRef.value) {
      sidebarRef.value.refreshTree();
    }
    
    console.log('[handleDeleteNode] 删除完成');
  } catch (error: any) {
    console.error('[handleDeleteNode] 删除失败:', error);
    ElMessage.error('删除失败: ' + (error.message || '未知错误'));
  }
};

// ===================== 导入导出功能 =====================

// 导出资产树到 JSON 文件
const downloadJson = (data: any, filename: string) => {
  const jsonStr = JSON.stringify(data, null, 2);
  const blob = new Blob([jsonStr], { type: 'application/json' });
  const url = URL.createObjectURL(blob);
  const link = document.createElement('a');
  link.href = url;
  link.download = filename;
  document.body.appendChild(link);
  link.click();
  document.body.removeChild(link);
  URL.revokeObjectURL(url);
};

// 导出整个资产树
const handleExportAll = async () => {
  try {
    loading.value = true;
    // 使用已有的 assets 数据，不需要再调用 API
    const data = state.assets;
    const timestamp = new Date().toISOString().slice(0, 10);
    const filename = `asset_tree_export_${timestamp}.json`;
    downloadJson(data, filename);
    ElMessage.success('导出成功');
  } catch (error: any) {
    console.error('[handleExportAll] 导出失败:', error);
    ElMessage.error('导出失败: ' + (error.message || '未知错误'));
  } finally {
    loading.value = false;
  }
};

// 导出组节点
const handleExportGroup = async (groupPath: string) => {
  try {
    loading.value = true;
    const data = await m1Api.exportGroup(groupPath);
    const filename = `${groupPath.replace(/\./g, '_')}_export.json`;
    downloadJson(data, filename);
    ElMessage.success('导出成功');
  } catch (error: any) {
    console.error('[handleExportGroup] 导出失败:', error);
    ElMessage.error('导出失败: ' + (error.message || '未知错误'));
  } finally {
    loading.value = false;
  }
};

// 导出设备节点
const handleExportDevice = async (devicePath: string) => {
  try {
    loading.value = true;
    const data = await m1Api.exportDevice(devicePath);
    const filename = `${devicePath.replace(/\./g, '_')}_export.json`;
    downloadJson(data, filename);
    ElMessage.success('导出成功');
  } catch (error: any) {
    console.error('[handleExportDevice] 导出失败:', error);
    ElMessage.error('导出失败: ' + (error.message || '未知错误'));
  } finally {
    loading.value = false;
  }
};

// 读取 JSON 文件
const readJsonFile = (): Promise<any> => {
  return new Promise((resolve, reject) => {
    const input = document.createElement('input');
    input.type = 'file';
    input.accept = '.json';
    input.onchange = (e: Event) => {
      const file = (e.target as HTMLInputElement).files?.[0];
      if (!file) {
        reject(new Error('未选择文件'));
        return;
      }
      const reader = new FileReader();
      reader.onload = (event) => {
        try {
          const data = JSON.parse(event.target?.result as string);
          resolve(data);
        } catch (parseError) {
          reject(new Error('JSON 文件格式错误'));
        }
      };
      reader.onerror = () => reject(new Error('文件读取失败'));
      reader.readAsText(file);
    };
    input.click();
  });
};

// 导入到根节点（替换整个资产树）
const handleImportRoot = async () => {
  try {
    const confirm = await ElMessageBox.confirm(
      '导入将替换现有的所有资产节点，确定继续？',
      '导入资产树',
      {
        confirmButtonText: '选择文件',
        cancelButtonText: '取消',
        type: 'warning',
      }
    );
    
    if (confirm !== 'confirm') return;
    
    const data = await readJsonFile();
    const nodes = Array.isArray(data) ? data : [data];
    
    loading.value = true;
    await m1Api.importRoot(nodes);
    ElMessage.success('导入成功');
    
    // 重新加载数据
    await loadData();
    
    // 清空当前选中
    state.currentNode = null;
    
    // 刷新树
    await nextTick();
    if (sidebarRef.value) {
      sidebarRef.value.refreshTree();
    }
  } catch (error: any) {
    if (error !== 'cancel' && error?.message !== '未选择文件') {
      console.error('[handleImportRoot] 导入失败:', error);
      ElMessage.error('导入失败: ' + (error.message || '未知错误'));
    }
  } finally {
    loading.value = false;
  }
};

// 导入到指定组节点下
const handleImportGroup = async (groupPath: string) => {
  try {
    const data = await readJsonFile();
    const nodes = Array.isArray(data) ? data : [data];
    
    loading.value = true;
    await m1Api.importToGroup(groupPath, nodes);
    ElMessage.success('导入成功');
    
    // 重新加载数据
    await loadData();
    
    // 刷新树
    await nextTick();
    if (sidebarRef.value) {
      sidebarRef.value.refreshTree();
    }
  } catch (error: any) {
    if (error?.message !== '未选择文件') {
      console.error('[handleImportGroup] 导入失败:', error);
      ElMessage.error('导入失败: ' + (error.message || '未知错误'));
    }
  } finally {
    loading.value = false;
  }
};
</script>

<style lang="scss" scoped>
.m1-container {
  height: 100%;
  display: flex;
  background: #f6f8fa;
}

.m1-content {
  flex: 1;
  overflow: auto;
  padding: 0 24px 0 24px;
}
</style>

