import { createApp } from "vue";
import { createPinia } from "pinia";
import App from "./App.vue";
import router from "./router";
import "@/assets/theme/theme.css";
// Composants shadcn-vue (Tailwind v4, sans remise à zéro globale) : voir docs/frontend-shadcn-vue.md
import "@/assets/theme/shadcn.css";
import "@/assets/theme/shadcn-look.css";
import "@/assets/theme/theme-tweakcn.css";
import "@/assets/dropdown-menu.less";
import "@/components/css/chat-hljs-dark.less";
import "@/components/css/assistant-page-fill.less";
import "@/assets/theme/platform-viewport-mobile.less";
// vue-virtual-scroller ships its own tiny stylesheet — required for
// RecycleScroller/DynamicScroller to size their viewport correctly.
// Without it the scroller computes 0 height and renders no items.
import "vue-virtual-scroller/dist/vue-virtual-scroller.css";
import i18n from "./i18n";
import { initTheme } from "@/composables/useTheme";
import { initFont } from "@/composables/useFont";
import { initWorkspaceTheme } from "@/theme/useWorkspaceTheme";
import { installAutofillGuard } from "@/utils/disable-autofill";
import { useAuthStore } from "@/stores/auth";
import { installStaleChunkReload } from "@/utils/staleChunkReload";

initTheme();
initFont();
initWorkspaceTheme();

async function bootstrap() {
  const app = createApp(App);

  // 全局错误处理：捕获未处理的组件错误，防止白屏
  app.config.errorHandler = (err, instance, info) => {
    // Log the component name, not the proxy: console overrides from browser
    // extensions throw when stringifying a component instance and hide err.
    const component = instance?.$options?.name || instance?.$options?.__name || "anonymous";
    console.error("[WeKnora] Unhandled Vue error:", err, "\nComponent:", component, "\nInfo:", info);
  };

  const pinia = createPinia();
  app.use(pinia);

  // Capabilities (can_create_tenant, auto_accept_invitation) are not cached
  // in localStorage — reconcile once before first paint when a session exists.
  const authStore = useAuthStore();
  if (localStorage.getItem("weknora_token")) {
    try {
      await authStore.refreshFromAuthMe();
    } catch {
      // best-effort; capabilities stay at defaults until the next refresh
    }
  }

  app.use(router);
  installStaleChunkReload(router);
  app.use(i18n);

  // 等首屏路由（含导航守卫、Lite 自动登录）完成后再挂载，避免先闪默认页再跳转
  await router.isReady();
  app.mount("#app");
  installAutofillGuard();
}

bootstrap();
