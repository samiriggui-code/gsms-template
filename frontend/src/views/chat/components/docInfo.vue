<template>
    <!-- Sources de la réponse (AI Elements « Sources ») : une pastille discrète « N sources » sous la réponse,
         comme dans l'app Claude ; elle ouvre le panneau des références, ou la liste dépliée ici (intégration). -->
    <Sources v-if="session.knowledge_references && session.knowledge_references.length"
        class="refer gs-ui mb-2 w-full text-sm text-foreground" :class="{ 'refer-timeline': timelineMode }"
        :open="contentOnly || showReferBox" @update:open="() => {}">
        <SourcesTrigger v-if="!contentOnly" :count="session.knowledge_references.length"
            class="refer_header inline-flex h-8 max-w-full items-center gap-1.5 rounded-full border border-border bg-card px-3 text-[13px] text-muted-foreground shadow-xs transition-colors hover:bg-accent hover:text-foreground"
            @click="referBoxSwitch">
            <FileText class="size-3.5 shrink-0" aria-hidden="true" />
            <span class="refer_title truncate">{{ headerText }}</span>
            <component :is="showReferBox ? ChevronDown : ChevronRight" class="refer_show_icon size-3.5 shrink-0" aria-hidden="true" />
        </SourcesTrigger>
        <SourcesContent class="refer_box mt-2 w-full gap-1.5">
            <!-- Résultats web (non groupés) -->
            <Source v-for="(item, index) in webSearchRefs" :key="'web-' + index" :href="getWebSearchUrl(item)"
                :title="getWebSearchDisplayText(item)"
                class="doc doc-web min-w-0 rounded-xl border border-border bg-card px-3 py-2 text-foreground hover:bg-accent"
                rel="noopener noreferrer" @click.stop>
                <Globe class="size-4 shrink-0 text-muted-foreground" aria-hidden="true" />
                <span class="truncate">{{ webSearchRefs.length < 2 ? getWebSearchDisplayText(item) : `${index + 1}. ${getWebSearchDisplayText(item)}` }}</span>
            </Source>

            <!-- Références documentaires, groupées par document -->
            <div v-for="(group, gIdx) in groupedKnowledgeRefs" :key="'grp-' + gIdx"
                class="doc-group overflow-hidden rounded-xl border border-border bg-card">
                <div class="doc-group-header flex cursor-pointer items-center gap-2 px-3 py-2 hover:bg-accent" @click="toggleGroup(group.key)">
                    <FileText class="doc-group-icon size-4 shrink-0 text-muted-foreground" aria-hidden="true" />
                    <span class="doc-group-title min-w-0 flex-1 truncate font-medium" :title="group.title">{{ group.title }}</span>
                    <span class="doc-group-count shrink-0 rounded-full bg-muted px-2 py-0.5 text-xs text-muted-foreground">{{
                        $t('chat.referenceChunkCount', { count: group.chunks.length }) }}</span>
                    <GsTooltip v-if="!embeddedMode && group.knowledgeBaseId" :content="$t('chat.navigateToDocument')">
                        <a
                            class="doc-group-navigate inline-flex size-7 shrink-0 items-center justify-center rounded-full text-muted-foreground hover:bg-muted hover:text-foreground"
                            :href="getDocumentHref(group)"
                            target="_blank"
                            rel="noopener noreferrer"
                            :aria-label="$t('chat.navigateToDocument')"
                            @click.stop
                        >
                            <ExternalLink class="size-3.5" />
                        </a>
                    </GsTooltip>
                </div>
                <div class="doc-group-chunks border-t border-border" v-show="expandedGroups[group.key]">
                    <div v-for="(chunk, cIdx) in group.chunks" :key="'chunk-' + cIdx" class="doc-chunk-item px-3 py-1.5">
                        <Popover>
                            <PopoverTrigger as-child>
                                <Button variant="ghost" size="xs" class="doc-chunk-text block h-auto w-full truncate rounded-md px-1 py-0.5 text-left text-[13px] font-normal text-muted-foreground hover:bg-muted hover:text-foreground">
                                    <span class="doc-chunk-index mr-1 font-medium text-foreground">{{ $t('chat.chunkLabel', { index: cIdx + 1 }) }}</span>
                                    {{ truncateContent(chunk.content, 80) }}
                                </Button>
                            </PopoverTrigger>
                            <PopoverContent side="bottom" align="start" class="gs-ui refer-to-layer p-0">
                                <ContentPopup :content="safeProcessContent(chunk.content)" :is-html="true" />
                            </PopoverContent>
                        </Popover>
                    </div>
                </div>
            </div>
        </SourcesContent>
    </Sources>
</template>
<script setup>
import GsTooltip from '@/components/gs/GsTooltip.vue'
import { ChevronDown, ChevronRight, ExternalLink, FileText, Globe } from '@lucide/vue'
import { Source, Sources, SourcesContent, SourcesTrigger } from '@/components/ai-elements/sources'
import { Button } from '@/components/ui/button'
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover'
import { computed, ref, reactive } from "vue";
import { useRouter } from 'vue-router';
import { useI18n } from 'vue-i18n';
import { sanitizeHTML } from '@/utils/security';
import ContentPopup from './tool-results/ContentPopup.vue';
import { useChatReferencesDrawer } from '@/composables/useChatReferencesDrawer';

const router = useRouter();
const { t } = useI18n();
const referencesDrawer = useChatReferencesDrawer();

const props = defineProps({
    content: {
        type: String,
        required: false
    },
    session: {
        type: Object,
        required: false
    },
    embeddedMode: {
        type: Boolean,
        default: false
    },
    timelineMode: {
        type: Boolean,
        default: false
    },
    contentOnly: {
        type: Boolean,
        default: false
    }
});

const showReferBox = ref(false);
const expandedGroups = reactive({});

const referBoxSwitch = () => {
    const refs = props.session?.knowledge_references;
    if (referencesDrawer && refs?.length) {
        referencesDrawer.open({ references: refs });
        return;
    }
    showReferBox.value = !showReferBox.value;
};

const toggleGroup = (key) => {
    expandedGroups[key] = !expandedGroups[key];
};

const webSearchRefs = computed(() => {
    if (!props.session?.knowledge_references) return [];
    return props.session.knowledge_references.filter(item => item.chunk_type === 'web_search');
});

const knowledgeRefs = computed(() => {
    if (!props.session?.knowledge_references) return [];
    return props.session.knowledge_references.filter(item => item.chunk_type !== 'web_search');
});

const groupedKnowledgeRefs = computed(() => {
    const refs = knowledgeRefs.value;
    if (!refs.length) return [];

    const groupMap = new Map();
    for (const item of refs) {
        const key = item.knowledge_id || item.knowledge_title || item.id;
        if (!groupMap.has(key)) {
            groupMap.set(key, {
                key,
                title: item.knowledge_title || item.knowledge_filename || key,
                knowledgeId: item.knowledge_id,
                knowledgeBaseId: item.knowledge_base_id,
                chunks: [],
            });
        }
        groupMap.get(key).chunks.push(item);
    }
    return Array.from(groupMap.values());
});

const headerText = computed(() => {
    const total = props.session?.knowledge_references?.length ?? 0;
    const docCount = groupedKnowledgeRefs.value.length;
    const webCount = webSearchRefs.value.length;
    if (docCount > 0 && webCount > 0) {
        return t('chat.referencesDocAndWebCount', { docCount, webCount });
    }
    if (docCount > 0) {
        return t('chat.referencesDocCount', { count: docCount });
    }
    if (webCount > 0) {
        return t('chat.referencesWebCount', { count: webCount });
    }
    return t('chat.referencesTitle', { count: total });
});

const safeProcessContent = (content) => {
    if (!content) return '';
    const sanitized = sanitizeHTML(content);
    return sanitized.replace(/\n/g, '<br/>');
};

const truncateContent = (content, maxLen) => {
    if (!content) return '';
    const text = content.replace(/\n/g, ' ').trim();
    if (text.length <= maxLen) return text;
    return text.slice(0, maxLen) + '...';
};

const getDocumentHref = (group) => {
    if (!group.knowledgeBaseId) return '';
    const query = {};
    if (group.knowledgeId) {
        query.knowledge_id = group.knowledgeId;
    }
    return router.resolve({
        path: `/platform/knowledge-bases/${group.knowledgeBaseId}`,
        query
    }).href;
};

const getWebSearchUrl = (item) => {
    if (item.metadata?.url) {
        return item.metadata.url;
    }
    if (item.id && (item.id.startsWith('http://') || item.id.startsWith('https://'))) {
        return item.id;
    }
    return '#';
};

const getWebSearchDisplayText = (item) => {
    if (item.knowledge_title) {
        return item.knowledge_title;
    }
    if (item.metadata?.title) {
        return item.metadata.title;
    }
    const url = getWebSearchUrl(item);
    if (url && url !== '#') {
        try {
            const urlObj = new URL(url);
            return urlObj.hostname;
        } catch {
            return url;
        }
    }
    return 'Web Search Result';
};
</script>
