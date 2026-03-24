import { createStore } from 'vuex';

export interface RootState {
  sidebarCollapsed: boolean;
  isSideNavCollapse: boolean; // 侧边栏折叠状态（兼容参考项目）
  currentUser: any;
}

export default createStore<RootState>({
  state: {
    sidebarCollapsed: false,
    isSideNavCollapse: false,
    currentUser: {
      name: 'admin',
      avatar: '',
    },
  },
  mutations: {
    TOGGLE_SIDEBAR(state) {
      state.sidebarCollapsed = !state.sidebarCollapsed;
      state.isSideNavCollapse = !state.isSideNavCollapse;
    },
    SET_SIDEBAR_COLLAPSED(state, value: boolean) {
      state.sidebarCollapsed = value;
      state.isSideNavCollapse = value;
    },
    SET_SIDE_NAV_COLLAPSE(state, value: boolean) {
      state.isSideNavCollapse = value;
      state.sidebarCollapsed = value;
    },
  },
  actions: {
    toggleSidebar({ commit }) {
      commit('TOGGLE_SIDEBAR');
    },
  },
  modules: {},
});

