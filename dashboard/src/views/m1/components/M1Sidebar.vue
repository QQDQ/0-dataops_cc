<template>
  <div class="m1-sidebar">
    <!-- 视图切换器 -->
    <div class="view-switcher">
      <div
        v-for="opt in viewOptions"
        :key="opt.value"
        class="view-option"
        :class="{ active: activeView === opt.value }"
        @click="handleViewOptionClick(opt.value)"
      >
        <img :src="opt.icon" class="view-option-icon" :alt="opt.label" />
        <span class="view-option-label">{{ opt.label }}</span>
      </div>
    </div>
    
    <!-- 资产模型视图 -->
    <div v-show="activeView === 'asset'" class="sidebar-content">
      <div class="sidebar-toolbar">
        <span class="toolbar-title">资产树</span>
        <div class="toolbar-actions">
          <el-tooltip content="导入资产树" placement="bottom">
            <el-button class="toolbar-btn" size="small" @click="handleImportRoot">
              <img src="@/assets/icons/import.svg" class="action-icon-svg" alt="导入" />
            </el-button>
          </el-tooltip>
          <el-tooltip content="导出资产树" placement="bottom">
            <el-button class="toolbar-btn" size="small" @click="handleExportAll">
              <img src="@/assets/icons/export.svg" class="action-icon-svg" alt="导出" />
            </el-button>
          </el-tooltip>
          <el-tooltip content="添加组节点" placement="bottom">
            <el-button class="toolbar-btn" size="small" @click="emit('add-group')">
              <img src="@/assets/icons/add-group.svg" class="action-icon-svg" alt="添加组" />
            </el-button>
          </el-tooltip>
          <el-tooltip content="添加设备节点" placement="bottom">
            <el-button class="toolbar-btn" size="small" @click="handleAddDeviceClick">
              <img src="@/assets/icons/add-device.svg" class="action-icon-svg" alt="添加设备" />
            </el-button>
          </el-tooltip>
        </div>
      </div>
      
      <div class="search-wrapper">
        <el-input
          v-model="assetSearchText"
          placeholder="搜索资产..."
          :prefix-icon="Search"
          clearable
        />
      </div>
      
      <div class="tree-container" @click.self="handleContainerClick">
        <el-tree
          ref="treeRef"
          :key="treeKey"
          :data="filteredAssets"
          :props="treeProps"
          node-key="id"
          :expand-on-click-node="false"
          :highlight-current="true"
          :current-node-key="currentNodeKey"
          :default-expanded-keys="expandedKeys"
          @node-click="handleNodeClick"
          @node-expand="handleNodeExpand"
          @node-collapse="handleNodeCollapse"
        >
          <template #default="{ node, data }">
            <div class="tree-node-content">
              <img 
                v-if="data.type === 'group'" 
                src="@/assets/icons/group-node.svg" 
                class="node-icon-svg"
                alt="组节点"
              />
              <img 
                v-else 
                src="@/assets/icons/device-node.svg" 
                class="node-icon-svg"
                alt="设备节点"
              />
              <span class="node-label">{{ data.name }}</span>
              <el-icon 
                class="node-action-icon"
                @click.stop="handleOpenActionMenu($event, data)"
                title="更多操作"
              >
                <Operation />
              </el-icon>
            </div>
          </template>
        </el-tree>
      </div>
    </div>
    
    <!-- 模板视图 -->
    <div v-show="activeView === 'template'" class="sidebar-content">
      <div class="sidebar-toolbar">
        <span class="toolbar-title">模板库</span>
        <div class="toolbar-actions">
          <el-tooltip content="新建模板" placement="bottom">
            <el-button class="toolbar-btn" size="small" @click="emit('add-template')">
              <img src="@/assets/icons/add-group.svg" class="action-icon-svg" alt="新建模板" />
            </el-button>
          </el-tooltip>
        </div>
      </div>
      
      <div class="search-wrapper">
        <el-input
          v-model="templateSearchText"
          placeholder="搜索模板..."
          :prefix-icon="Search"
          clearable
        />
      </div>
      
      <div class="template-list">
        <div
          v-for="template in filteredTemplates"
          :key="template.id"
          class="template-item"
          @click="handleTemplateClick(template)"
        >
          <div class="template-icon">📄</div>
          <div class="template-info">
            <div class="template-name">{{ template.name }}</div>
            <div class="template-desc">{{ template.description || '无描述' }}</div>
          </div>
          <el-icon
            class="delete-icon"
            @click.stop="handleDeleteTemplate(template)"
            title="删除"
          >
            <Delete />
          </el-icon>
        </div>
        
        <el-empty v-if="filteredTemplates.length === 0" description="暂无模板" />
      </div>
    </div>
    
    <!-- 三点操作菜单（点击节点右侧三点图标弹出） -->
    <div
      v-if="contextMenuVisible"
      class="context-menu"
      :style="{ left: contextMenuPos.x + 'px', top: contextMenuPos.y + 'px' }"
    >
      <!-- 组节点：创建子组、创建设备、导入、导出、重命名、删除 -->
      <div v-if="contextMenuNode?.type === 'group'" class="context-menu-list">
        <div class="context-menu-item" @click="handleAddChildGroup">
          <el-icon><FolderAdd /></el-icon>
          <span>创建子组</span>
        </div>
        <div class="context-menu-item" @click="handleAddDeviceToGroup">
          <el-icon><Monitor /></el-icon>
          <span>创建设备</span>
        </div>
        <div class="context-menu-item" @click="handleImportGroup">
          <el-icon><Upload /></el-icon>
          <span>导入</span>
        </div>
        <div class="context-menu-item" @click="handleExportGroup">
          <el-icon><Download /></el-icon>
          <span>导出</span>
        </div>
        <div class="context-menu-item" @click="handleRenameNode">
          <el-icon><Edit /></el-icon>
          <span>重命名</span>
        </div>
        <div class="context-menu-item danger" @click="handleDeleteNode">
          <el-icon><Delete /></el-icon>
          <span>删除</span>
        </div>
      </div>
      <!-- 设备节点：重命名、导出、删除 -->
      <div v-else class="context-menu-list">
        <div class="context-menu-item" @click="handleRenameNode">
          <el-icon><Edit /></el-icon>
          <span>重命名</span>
        </div>
        <div class="context-menu-item" @click="handleExportDevice">
          <el-icon><Download /></el-icon>
          <span>导出</span>
        </div>
        <div class="context-menu-item danger" @click="handleDeleteNode">
          <el-icon><Delete /></el-icon>
          <span>删除</span>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue';
import type { AssetNode, DeviceTemplate } from '@/types/m1';
import { Plus, Search, FolderAdd, Monitor, Edit, Delete, Upload, Download, Operation } from '@element-plus/icons-vue';
import { ElMessage, ElMessageBox } from 'element-plus';
import type { ElTree } from 'element-plus';
import assetModelIcon from '@/assets/icons/asset-model.svg';
import templateIcon from '@/assets/icons/template.svg';
import accessConfigIcon from '@/assets/icons/access-config.svg';

interface Props {
  assets?: AssetNode[];
  templates?: DeviceTemplate[];
  currentView: 'asset' | 'template' | 'access';
}

const props = defineProps<Props>();

const emit = defineEmits<{
  'view-change': [view: 'asset' | 'template'];
  'node-select': [node: AssetNode | null];
  'template-select': [template: DeviceTemplate];
  'add-group': [parentId?: string];
  'add-device': [parentId: string, templateId?: string];
  'add-template': [];
  'rename-node': [node: AssetNode, newName: string];
  'delete-node': [node: AssetNode];
  'delete-template': [template: DeviceTemplate];
  'import-root': [];
  'import-group': [groupPath: string];
  'export-all': [];
  'export-group': [groupPath: string];
  'export-device': [devicePath: string];
}>();

const treeRef = ref<InstanceType<typeof ElTree>>();
const activeView = ref<'asset' | 'template' | 'access'>(props.currentView);
const assetSearchText = ref('');
const templateSearchText = ref('');
const currentNodeKey = ref<string | null>(null);
const expandedKeys = ref<string[]>([]);
const treeKey = ref(0); // 用于强制刷新树组件
const contextMenuVisible = ref(false);
const contextMenuPos = ref({ x: 0, y: 0 });
const contextMenuNode = ref<AssetNode | null>(null);

const viewOptions = [
  { label: '资产模型', value: 'asset', icon: assetModelIcon },
  { label: '模板', value: 'template', icon: templateIcon },
  { label: '接入配置', value: 'access', icon: accessConfigIcon },
];

const treeProps = {
  children: 'children',
  label: 'name',
};

const filteredAssets = computed(() => {
  const assets = props.assets || [];
  console.log('[M1Sidebar] filteredAssets 计算:', {
    assets: assets,
    assetsLength: assets.length,
    searchText: assetSearchText.value
  });
  if (!assetSearchText.value) return assets;
  
  const filterTree = (nodes: AssetNode[]): AssetNode[] => {
    return nodes.reduce((acc: AssetNode[], node) => {
      const nameMatch = node.name.toLowerCase().includes(assetSearchText.value.toLowerCase());
      const children = node.type === 'group' ? filterTree(node.children) : [];
      
      if (nameMatch || children.length > 0) {
        acc.push({
          ...node,
          ...(node.type === 'group' && { children }),
        });
      }
      
      return acc;
    }, []);
  };
  
  return filterTree(assets);
});

const filteredTemplates = computed(() => {
  const templates = props.templates || [];
  if (!templateSearchText.value) return templates;
  return templates.filter((t) =>
    t.name.toLowerCase().includes(templateSearchText.value.toLowerCase())
  );
});

const handleViewChange = (value: string | number) => {
  activeView.value = value as 'asset' | 'template' | 'access';
  emit('view-change', value as 'asset' | 'template' | 'access');
};

const handleViewOptionClick = (value: string) => {
  handleViewChange(value);
};

const handleNodeClick = (data: AssetNode) => {
  currentNodeKey.value = data.id;
  emit('node-select', data);
  console.log('[M1Sidebar] 节点被选中:', data.name, data.id);
};

const handleContainerClick = () => {
  // 点击容器空白处，取消选中
  currentNodeKey.value = null;
  if (treeRef.value) {
    treeRef.value.setCurrentKey(null);
  }
  emit('node-select', null);
  console.log('[M1Sidebar] 取消选中');
};

const handleNodeExpand = (data: AssetNode) => {
  // 用户手动展开节点时，记录到展开列表
  if (!expandedKeys.value.includes(data.id)) {
    expandedKeys.value.push(data.id);
    console.log('[M1Sidebar] 用户展开节点:', data.name, '当前展开:', expandedKeys.value);
  }
};

const handleNodeCollapse = (data: AssetNode) => {
  // 用户手动收起节点时，从展开列表移除
  const index = expandedKeys.value.indexOf(data.id);
  if (index > -1) {
    expandedKeys.value.splice(index, 1);
    console.log('[M1Sidebar] 用户收起节点:', data.name, '当前展开:', expandedKeys.value);
  }
};

const handleTemplateClick = (template: DeviceTemplate) => {
  emit('template-select', template);
};

const handleDeleteTemplate = async (template: DeviceTemplate) => {
  try {
    await ElMessageBox.confirm(
      '确定要删除该模板吗？删除模板不会影响已创建的设备节点。',
      '确认删除',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning',
      }
    );
    
    emit('delete-template', template);
  } catch {
    // 用户取消删除
    console.log('[M1Sidebar] 用户取消删除模板');
  }
};

const handleDeleteClick = async (node: AssetNode) => {
  try {
    // 根据节点类型生成不同的确认消息
    const message = node.type === 'device' 
      ? '确认删除该设备节点？' 
      : '确认删除该组节点及其所有子节点？';
    
    await ElMessageBox.confirm(message, '确认删除', {
      confirmButtonText: '确认',
      cancelButtonText: '取消',
      type: 'warning',
      confirmButtonClass: 'el-button--danger',
    });
    
    // 用户确认删除，触发事件
    emit('delete-node', node);
  } catch {
    // 用户取消删除，不做任何操作
    console.log('[M1Sidebar] 用户取消删除');
  }
};

const handleAddDeviceClick = () => {
  const selectedNode = getCurrentSelectedNode();
  
  if (!selectedNode) {
    ElMessage.warning('请先选择一个组节点');
    return;
  }
  
  if (selectedNode.type !== 'group') {
    ElMessage.warning('设备节点必须在组节点下创建，请选择一个组节点');
    return;
  }
  
  // 在选中的组节点下添加设备
  emit('add-device', selectedNode.id);
  console.log('[M1Sidebar] 在组节点下添加设备:', selectedNode.name);
};

// 暴露方法给父组件调用
const getCurrentSelectedNode = (): AssetNode | null => {
  if (!currentNodeKey.value || !props.assets) return null;
  
  // 递归查找当前选中的节点
  const findNode = (nodes: AssetNode[], id: string): AssetNode | null => {
    for (const node of nodes) {
      if (node.id === id) return node;
      if (node.type === 'group' && node.children) {
        const found = findNode(node.children, id);
        if (found) return found;
      }
    }
    return null;
  };
  
  return findNode(props.assets, currentNodeKey.value);
};

// 暴露方法：展开指定节点
const expandNode = (nodeId: string) => {
  console.log('[M1Sidebar] 请求展开节点:', nodeId);
  // 添加到展开列表中（如果还没有）
  if (!expandedKeys.value.includes(nodeId)) {
    expandedKeys.value.push(nodeId);
    console.log('[M1Sidebar] 已添加到展开列表，当前展开的节点:', expandedKeys.value);
  }
};

// 暴露方法：高亮指定节点
const setCurrentNode = (nodeId: string) => {
  currentNodeKey.value = nodeId;
  console.log('[M1Sidebar] 设置当前节点:', nodeId);
};

// 暴露方法：刷新树组件
const refreshTree = () => {
  treeKey.value++;
  console.log('[M1Sidebar] 刷新树组件, new key:', treeKey.value);
};

defineExpose({
  getCurrentSelectedNode,
  expandNode,
  setCurrentNode,
  refreshTree,
});

/** 点击节点右侧三点图标，打开操作菜单 */
const handleOpenActionMenu = (event: MouseEvent, data: AssetNode) => {
  event.preventDefault();
  event.stopPropagation();
  contextMenuVisible.value = true;
  contextMenuPos.value = { x: event.clientX, y: event.clientY };
  contextMenuNode.value = data;
  setTimeout(() => {
    document.addEventListener('click', closeContextMenu);
  }, 100);
};

const closeContextMenu = () => {
  contextMenuVisible.value = false;
  document.removeEventListener('click', closeContextMenu);
};

const handleAddChildGroup = () => {
  if (contextMenuNode.value) {
    emit('add-group', contextMenuNode.value.id);
  }
  closeContextMenu();
};

const handleAddDeviceToGroup = () => {
  if (contextMenuNode.value) {
    emit('add-device', contextMenuNode.value.id);
  }
  closeContextMenu();
};

const handleAddDeviceFromTemplate = async () => {
  if (!contextMenuNode.value) return;
  
  const parentId = contextMenuNode.value.id;
  closeContextMenu();
  
  // 如果没有模板，提示用户
  if (!props.templates || props.templates.length === 0) {
    ElMessage.warning('暂无可用模板，请先创建模板');
    return;
  }
  
  // 弹出模板选择对话框
  try {
    const { value: templateId } = await ElMessageBox.prompt('请选择要使用的模板', '从模板创建设备', {
      confirmButtonText: '下一步',
      cancelButtonText: '取消',
      inputType: 'select',
      inputOptions: props.templates.reduce((acc, template) => {
        acc[template.id] = template.name;
        return acc;
      }, {} as Record<string, string>),
      inputPlaceholder: '请选择模板',
      inputValidator: (value) => {
        if (!value) {
          return '请选择模板';
        }
        return true;
      },
    }).catch(() => ({ value: null }));
    
    if (templateId) {
      emit('add-device', parentId, templateId);
    }
  } catch (error) {
    // 用户取消，不做任何操作
    console.log('[handleAddDeviceFromTemplate] 用户取消选择模板');
  }
};

const handleRenameNode = async () => {
  if (!contextMenuNode.value) return;
  const node = contextMenuNode.value;
  closeContextMenu();
  const { value: newName } = await ElMessageBox.prompt('请输入新名称', '重命名', {
    confirmButtonText: '确定',
    cancelButtonText: '取消',
    inputValue: node.name,
  }).catch(() => ({ value: null }));
  if (newName && newName.trim()) {
    emit('rename-node', node, newName.trim());
  }
};

const handleDeleteNode = async () => {
  if (!contextMenuNode.value) return;
  
  const node = contextMenuNode.value;
  closeContextMenu();
  
  // 调用统一的删除处理
  handleDeleteClick(node);
};

// 导入导出相关函数
const handleImportRoot = () => {
  emit('import-root');
};

const handleExportAll = () => {
  // 导出整个资产树
  if (props.assets && props.assets.length > 0) {
    emit('export-all');
  } else {
    ElMessage.warning('没有可导出的资产');
  }
};

const handleImportGroup = () => {
  if (!contextMenuNode.value) return;
  const node = contextMenuNode.value;
  closeContextMenu();
  
  // 使用 devicePath（点号分隔）
  const groupPath = node.devicePath || (node.namespace?.replace(/\//g, '.') || node.name);
  emit('import-group', groupPath);
};

const handleExportGroup = () => {
  if (!contextMenuNode.value) return;
  const node = contextMenuNode.value;
  closeContextMenu();
  
  // 使用 devicePath（点号分隔）
  const groupPath = node.devicePath || (node.namespace?.replace(/\//g, '.') || node.name);
  emit('export-group', groupPath);
};

const handleExportDevice = () => {
  if (!contextMenuNode.value) return;
  const node = contextMenuNode.value;
  closeContextMenu();
  
  // 使用 devicePath（点号分隔）
  const devicePath = node.devicePath || (node.namespace?.replace(/\//g, '.') || node.name);
  emit('export-device', devicePath);
};
</script>

<style lang="scss" scoped>
@import '@/styles/neuronex-variables.scss';

.m1-sidebar {
  width: 320px;
  background: $--header-bg;
  border-right: 1px solid $--border-color;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.view-switcher {
  padding: 12px 16px;
  border-bottom: 1px solid $--border-color;
  display: flex;
  align-items: stretch;
  gap: 4px;
}

.view-option {
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  padding: 6px 8px;
  border-radius: 6px;
  font-size: 13px;
  color: var(--el-text-color-regular);
  cursor: pointer;
  transition: background-color 0.2s, color 0.2s;

  &:hover {
    background-color: var(--el-fill-color-light);
    color: var(--el-text-color-primary);
  }

  &.active {
    background-color: var(--el-color-primary-light-9);
    color: var(--el-color-primary);
  }
}

.view-option-icon {
  width: 18px;
  height: 18px;
  flex-shrink: 0;
}

.view-option-label {
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.sidebar-content {
  flex: 1;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.sidebar-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 16px 20px;
  border-bottom: 1px solid $--border-color;
}

.toolbar-title {
  font-size: 13px;
  font-weight: 600;
  color: $--text-color-thirdary;
  text-transform: uppercase;
  letter-spacing: 0.5px;
}

.toolbar-actions {
  display: flex;
  align-items: center;
  gap: 2px;

  .toolbar-btn {
    width: 32px;
    height: 32px;
    min-width: 32px;
    padding: 0;
    border-radius: 6px;
    background: $--base-card-header-bg-color;
    border: 1px solid $--border-color;
    color: $--text-color-secondary;
    transition: background-color 0.2s, border-color 0.2s, color 0.2s;

    &:hover {
      background: $--border-color;
      border-color: $--color-border-primary;
      color: $--page-title-color;
    }

    .el-icon {
      font-size: 16px;
    }

    .action-icon-svg {
      width: 16px;
      height: 16px;
    }
  }
}

.search-wrapper {
  padding: 12px 20px;
}

.tree-container {
  flex: 1;
  overflow-y: auto;
  padding: 8px 12px;
  
  // 增强选中节点的高亮样式（移除右移效果）
  :deep(.el-tree-node.is-current > .el-tree-node__content) {
    background-color: $--menu-active-bg-color !important;
    color: $--color-primary;
  }

  :deep(.el-tree-node__content:hover) {
    background-color: $--base-card-header-bg-color;
  }
}

.tree-node-content {
  flex: 1;
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 4px 0;
  position: relative;
}

.node-icon {
  font-size: 16px;
}

.node-icon-svg {
  width: 18px;
  height: 18px;
  flex-shrink: 0;
}

.action-icon-svg {
  width: 16px;
  height: 16px;
}

.node-label {
  flex: 1;
  font-size: 14px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.delete-icon {
  font-size: 16px;
  color: $--text-color-thirdary;
  cursor: pointer;
  opacity: 0;
  transition: opacity 0.2s, color 0.2s, transform 0.2s;
  margin-left: auto;

  &:hover {
    color: $--red-color;
    transform: scale(1.1);
  }
}

.tree-node-content:hover .delete-icon {
  opacity: 1;
}

.node-action-icon {
  font-size: 16px;
  color: $--text-color-thirdary;
  cursor: pointer;
  opacity: 0;
  transition: opacity 0.2s, color 0.2s;
  margin-left: auto;
  padding: 2px;

  &:hover {
    color: $--text-color-secondary;
    opacity: 1;
  }
}

.tree-node-content:hover .node-action-icon {
  opacity: 1;
}

.template-list {
  flex: 1;
  overflow-y: auto;
  padding: 8px 20px;
}

.template-item {
  display: flex;
  gap: 12px;
  padding: 12px;
  margin-bottom: 8px;
  background: $--base-card-header-bg-color;
  border: 1px solid $--border-color;
  border-radius: $--border-radius-normal;
  cursor: pointer;
  transition: border-color 0.2s, box-shadow 0.2s;
  position: relative;

  &:hover {
    border-color: $--color-primary;
    box-shadow: 0 2px 8px rgba(24, 155, 254, 0.12);

    .delete-icon {
      opacity: 1;
    }
  }
}

.delete-icon {
  position: absolute;
  right: 12px;
  top: 50%;
  transform: translateY(-50%);
  font-size: 16px;
  color: $--text-color-thirdary;
  cursor: pointer;
  opacity: 0;
  transition: opacity 0.2s, color 0.2s, transform 0.2s;

  &:hover {
    color: $--red-color;
    transform: translateY(-50%) scale(1.1);
  }
}

.template-icon {
  font-size: 24px;
}

.template-info {
  flex: 1;
  min-width: 0;
}

.template-name {
  font-size: 14px;
  font-weight: 500;
  color: $--page-title-color;
  margin-bottom: 4px;
}

.template-desc {
  font-size: 12px;
  color: $--text-color-thirdary;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.context-menu {
  position: fixed;
  background: $--header-bg;
  border: 1px solid $--border-color;
  border-radius: $--border-radius-normal;
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.15);
  padding: 8px;
  z-index: 9999;
  min-width: 180px;
}

.context-menu-list {
  display: flex;
  flex-direction: column;
}

.context-menu-item {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 10px 12px;
  font-size: 14px;
  color: $--page-title-color;
  cursor: pointer;
  border-radius: 6px;
  transition: background-color 0.15s;

  &:hover {
    background: $--base-card-header-bg-color;
  }

  &.danger {
    color: $--red-color;

    &:hover {
      background: rgba(235, 78, 61, 0.08);
    }
  }
}
</style>

