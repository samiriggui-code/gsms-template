<template>
    <!-- Comme l'app Claude : sur ordinateur l'accueil est centré ; sur téléphone la saisie est collée
         en bas (à portée de pouce), le titre occupe l'espace au-dessus. -->
    <div class="dialogue-wrap gs-ui flex min-h-0 flex-1 items-center justify-center max-md:items-stretch">
        <div
            class="dialogue-answers flex w-full max-w-[768px] flex-col items-center gap-6 px-5 max-md:min-h-full max-md:gap-3 max-md:pt-4 max-md:pr-[max(12px,env(safe-area-inset-right))] max-md:pb-[max(12px,env(safe-area-inset-bottom))] max-md:pl-[max(12px,env(safe-area-inset-left))]">
            <div class="create-chat-intro flex flex-col items-center gap-6 max-md:flex-1 max-md:justify-center max-md:gap-3">
                <ThemedIllustration name="1" class="mb-2 max-md:mb-0 max-md:h-[120px] max-md:w-[180px]" width="260px" height="170px" />
                <h1 class="m-0 text-center font-serif text-3xl font-normal tracking-tight text-foreground max-md:text-2xl md:text-4xl"
                    style="--wails-draggable: drag">{{ welcomeTitle }}</h1>
            </div>
            <div class="create-chat-composer flex w-full flex-col items-stretch gap-2 max-md:order-3">
                <div v-if="hostSandboxEnabled" class="project-dir-bar flex items-center gap-1">
                    <Button type="button" variant="outline" size="sm" class="project-dir-bar__btn max-w-full"
                        :disabled="pickingProjectDir" :title="selectedProjectDir || $t('createChat.openProject')"
                        @click="openProjectDir">
                        <Loader2Icon v-if="pickingProjectDir" class="animate-spin" />
                        <FolderIcon v-else />
                        <span class="truncate">{{
                            selectedProjectDir ? projectDirBasename(selectedProjectDir) : $t('createChat.openProject')
                        }}</span>
                    </Button>
                    <Button v-if="selectedProjectDir" type="button" variant="ghost" size="icon-sm"
                        :aria-label="$t('createChat.clearProject')" @click="clearProjectDir"><XIcon /></Button>
                </div>
                <InputField ref="inputFieldRef" @send-msg="sendMsg"></InputField>
            </div>
            <SuggestedQuestions class="max-w-[768px] px-4 max-md:order-2 max-md:px-0" :items="suggestedQuestions" :loading="sqLoading"
                :skeleton="sqInitialLoad" :render-key="sqRenderKey" @select="handleSuggestedQuestionClick"
                @refresh="fetchSuggestedQuestions(true)" />
        </div>
    </div>

    <ContextualGuide tour="chat" :when="showChatContextualGuide" />

    <!-- 知识库编辑器（创建/编辑统一组件） -->
    <KnowledgeBaseEditorModal :visible="uiStore.showKBEditorModal" :mode="uiStore.kbEditorMode"
        :kb-id="uiStore.currentKBId || undefined" :initial-type="uiStore.kbEditorType"
        @update:visible="(val) => val ? null : uiStore.closeKBEditor()" @success="handleKBEditorSuccess" />
</template>
<script setup lang="ts">
import SuggestedQuestions from '@/components/chat/SuggestedQuestions.vue'
import { Button } from '@/components/ui/button'
import { FolderIcon, Loader2Icon, XIcon } from '@lucide/vue'
import { toast } from 'vue-sonner'
import { ref, watch, onMounted, computed } from 'vue';
import ContextualGuide from '@/components/ContextualGuide.vue';
import InputField from '@/components/Input-field.vue';
import { createSessions } from "@/api/chat/index";
import { pickHostProjectDir } from '@/utils/desktopProjectDir';
import { projectDirBasename, shouldRenderHostProjectSettings, withOptionalProjectDir } from '@/utils/hostWorkspace';
import { getSuggestedQuestions } from "@/api/agent/index";
import type { SuggestedQuestion } from "@/api/agent/index";
import { questionOriginFromSuggestion, type SendMessageOptions } from '@/utils/questionOrigin';
import { useMenuStore } from '@/stores/menu';
import { useAssistantStore } from '@/stores/assistant';
import ThemedIllustration from '@/components/ThemedIllustration.vue';
import { useSettingsStore } from '@/stores/settings';
import { useUIStore } from '@/stores/ui';
import { useDeploymentCapabilitiesStore } from '@/stores/deploymentCapabilities';
import { useRoute, useRouter, onBeforeRouteLeave } from 'vue-router';
import { useI18n } from 'vue-i18n';
import KnowledgeBaseEditorModal from '@/views/knowledge/KnowledgeBaseEditorModal.vue';
import { useKnowledgeBaseCreationNavigation } from '@/hooks/useKnowledgeBaseCreationNavigation';

const router = useRouter();
const route = useRoute();
const usemenuStore = useMenuStore();
const settingsStore = useSettingsStore();
onBeforeRouteLeave((to) => {
    // The first send carries the draft into its new session; abandoning the
    // composer must not make this a default for the next conversation.
    if (!to.path.startsWith('/platform/chat/') || !usemenuStore.isFirstSession) {
        settingsStore.reasoningEffortOverride = '';
    }
});
const uiStore = useUIStore();
const deploymentCapabilities = useDeploymentCapabilitiesStore();
const { t } = useI18n();
// The welcome line uses the name the workspace gave its assistant, so the
// product never introduces itself as "WeKnora" once it has been renamed.
const assistantStore = useAssistantStore();
const welcomeTitle = computed(() =>
    assistantStore.displayName
        ? t('createChat.titleNamed', { name: assistantStore.displayName })
        : t('createChat.title'),
);
onMounted(() => {
    if (!assistantStore.workspaceConfig) void assistantStore.loadWorkspaceConfig();
});
const { navigateToKnowledgeBaseList } = useKnowledgeBaseCreationNavigation();

const hostSandboxEnabled = computed(() =>
    shouldRenderHostProjectSettings(deploymentCapabilities.isSupported('settings.sandbox.host')),
);
const selectedProjectDir = ref('');
const pickingProjectDir = ref(false);

const showChatContextualGuide = computed(() => {
    return route.name === 'globalCreatChat' || route.name === 'kbCreatChat';
});

// ===== 推荐问题 =====
const suggestedQuestions = ref<SuggestedQuestion[]>([]);
const sqLoading = ref(true);
// The skeleton reserves space only until the first answer arrives. Later
// refetches keep the current content in place, so the composer below does not
// jump each time the agent or @mention selection changes.
const sqInitialLoad = ref(true);
const sqRenderKey = ref(0);
let suggestedQuestionsFetchId = 0;
let lastSuggestedQuestionsKey = '';
let debounceTimer: ReturnType<typeof setTimeout> | null = null;

const sameSuggestedQuestions = (a: SuggestedQuestion[], b: SuggestedQuestion[]) =>
    a.length === b.length && a.every((item, i) => item.question === b[i].question && item.source === b[i].source);

const fetchSuggestedQuestions = async (force = false) => {
    const agentId = settingsStore.selectedAgentId;
    const params = settingsStore.getSuggestedQuestionsParams();
    const requestKey = JSON.stringify([agentId, params]);
    if (!force && requestKey === lastSuggestedQuestionsKey) return;
    lastSuggestedQuestionsKey = requestKey;

    const fetchId = ++suggestedQuestionsFetchId;
    sqLoading.value = true;
    try {
        if (!agentId) {
            suggestedQuestions.value = [];
            return;
        }
        const res = await getSuggestedQuestions(agentId, params);
        if (fetchId === suggestedQuestionsFetchId) {
            const next = res?.data?.questions || [];
            if (!sameSuggestedQuestions(suggestedQuestions.value, next)) {
                sqRenderKey.value++;
                suggestedQuestions.value = next;
            }
        }
    } catch (err) {
        console.warn('[SuggestedQuestions] Failed to fetch:', err);
        if (fetchId === suggestedQuestionsFetchId) {
            lastSuggestedQuestionsKey = '';
            suggestedQuestions.value = [];
        }
    } finally {
        if (fetchId === suggestedQuestionsFetchId) {
            sqLoading.value = false;
            sqInitialLoad.value = false;
        }
    }
};

// 防抖包装，切换知识库/文件时300ms内不重复请求
const debouncedFetch = () => {
    if (debounceTimer) clearTimeout(debounceTimer);
    debounceTimer = setTimeout(() => { fetchSuggestedQuestions(); }, 300);
};

// 监听 Agent / 知识库 / 文件 / 标签 @mention；MCP 与 Skill 不影响推荐范围
watch(
    () => ({
        agentId: settingsStore.selectedAgentId,
        kbs: settingsStore.settings.selectedKnowledgeBases,
        files: settingsStore.settings.selectedFiles,
        tags: settingsStore.settings.selectedTags,
    }),
    debouncedFetch,
    { deep: true },
);

onMounted(() => {
    fetchSuggestedQuestions();
});

const inputFieldRef = ref();

// The suggestion's source rides with this send to the new session's first
// request, so the agent searches it before answering.
const handleSuggestedQuestionClick = (item: SuggestedQuestion) => {
    inputFieldRef.value?.triggerSend(item.question, { questionOrigin: questionOriginFromSuggestion(item) });
};

const sendMsg = (value: string, modelId: string, mentionedItems: any[], imageFiles: any[] = [], attachmentFiles: any[] = [], options: SendMessageOptions = {}) => {
    createNewSession(value, modelId, mentionedItems, imageFiles, attachmentFiles, options);
}

async function createNewSession(value: string, modelId: string, mentionedItems: any[] = [], imageFiles: any[] = [], attachmentFiles: any[] = [], options: SendMessageOptions = {}) {
    const selectedKbs = settingsStore.settings.selectedKnowledgeBases || [];
    const selectedFiles = settingsStore.settings.selectedFiles || [];

    // 构建 session 数据，包含 Agent 配置
    const sessionData: any = {};

    // 添加 Agent 配置（知识库信息在 agent_config 中）
    sessionData.agent_config = {
        enabled: true,
        max_iterations: settingsStore.agentConfig.maxIterations,
        temperature: settingsStore.agentConfig.temperature,
        knowledge_bases: selectedKbs,  // 所有选中的知识库
        knowledge_ids: selectedFiles,  // 所有选中的普通知识/文件
        allowed_tools: settingsStore.agentConfig.allowedTools
    };

    try {
        const res = await createSessions(withOptionalProjectDir(sessionData, selectedProjectDir.value));
        if (res.data && res.data.id) {
            await navigateToSession(res.data.id, value, modelId, mentionedItems, imageFiles, attachmentFiles, options);
        } else {
            console.error('[createChat] Failed to create session');
            toast.error(t('createChat.messages.createFailed'));
        }
    } catch (error) {
        console.error('[createChat] Create session error:', error);
        toast.error(t('createChat.messages.createError'));
    }
}

const navigateToSession = async (sessionId: string, value: string, modelId: string, mentionedItems: any[], imageFiles: any[] = [], attachmentFiles: any[] = [], options: SendMessageOptions = {}) => {
    const now = new Date().toISOString();
    let obj = {
        title: t('createChat.newSessionTitle'),
        path: `chat/${sessionId}`,
        id: sessionId,
        isMore: false,
        isNoTitle: true,
        created_at: now,
        updated_at: now
    };
    usemenuStore.updataMenuChildren(obj);
    usemenuStore.changeIsFirstSession(true);
    usemenuStore.changeFirstQuery(value, mentionedItems, modelId, imageFiles, attachmentFiles, options.questionOrigin ?? null);
    router.push(`/platform/chat/${sessionId}`);
}

const handleKBEditorSuccess = (kbId: string) => {
    navigateToKnowledgeBaseList(kbId)
}

function clearProjectDir() {
    selectedProjectDir.value = '';
}

async function openProjectDir() {
    if (pickingProjectDir.value) return;
    pickingProjectDir.value = true;
    try {
        const picked = await pickHostProjectDir();
        if (picked) selectedProjectDir.value = picked;
    } catch (e: any) {
        toast.error(e?.message || t('createChat.pickFailed'));
    } finally {
        pickingProjectDir.value = false;
    }
}

</script>
