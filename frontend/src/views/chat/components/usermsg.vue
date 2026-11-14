<template>
    <div class="user_msg_container gs-ui" ref="containerRef" :class="{ 'is-embedded': embeddedMode, 'is-actions-pinned': rewindConfirmOpen }">
        <!-- 显示@的知识库和文件 -->
        <div v-if="mentioned_items && mentioned_items.length > 0" class="mentioned_items">
            <span v-for="item in mentioned_items" :key="item.id" class="mentioned_tag" :class="[
                mentionTagClass(item)
            ]">
                <span class="tag_icon">
                    <AppIcon v-if="item.type === 'kb'" :name="item.kb_type === 'faq' ? 'chat-bubble-help' : 'folder'" />
                    <AppIcon v-else :name="mentionTagIcon(item)" />
                </span>
                <span class="tag_name">{{ item.name }}</span>
            </span>
        </div>
        <!-- 显示上传的图片 -->
        <div v-if="hasImages" class="user_images">
            <img v-for="(img, idx) in props.images" :key="idx" :src="img.url" class="user_image_thumb"
                @click="previewImage($event)" />
        </div>
        <!-- 显示上传的附件 -->
        <div v-if="hasAttachments" class="user_attachments">
            <div v-for="(att, idx) in props.attachments" :key="idx"
                class="user_attachment_card"
                :class="{ 'is-previewable': canPreviewAttachment(att) }"
                @click="openAttachmentPreview(att)">
                <ArtifactFileIcon :file-name="att.file_name" />
                <div class="attachment_card_info">
                    <div class="attachment_card_name" :title="att.file_name">{{ att.file_name }}</div>
                    <div v-if="att.file_size" class="attachment_card_meta">{{ formatFileSize(att.file_size) }}</div>
                </div>
            </div>
        </div>
        <div class="user_msg">
            {{ content }}
        </div>
        <div v-if="timestamp || content || canFork || canRewind" class="user_msg_meta">
            <time v-if="timestamp" class="user_msg_time" :datetime="timestamp.datetime" :title="fullTimestamp">
                {{ timestamp.kind === 'today' ? timestamp.time : fullTimestamp }}
            </time>
            <div v-if="content || canFork || canRewind" class="user_msg_actions">
                <GsTooltip v-if="content" :content="t('agent.copy')">
                    <button type="button" class="user_msg_action" :aria-label="t('agent.copy')" @click="handleCopy">
                        <ChatActionIcon name="copy" />
                    </button>
                </GsTooltip>
                <GsTooltip v-if="canFork" :content="forkTooltip">
                    <button type="button" class="user_msg_action" :aria-label="forkTooltip" @click="emit('fork', messageId)">
                        <ChatActionIcon name="git-branch" />
                    </button>
                </GsTooltip>
                <GsTooltip v-if="canRewind" :content="rewindTooltip">
                    <button type="button" class="user_msg_action" :class="{ 'is-active': rewindConfirmOpen }" :aria-label="rewindTooltip" @click.stop="confirmRewind">
                        <ChatActionIcon name="rollback" />
                    </button>
                </GsTooltip>
            </div>
        </div>
        <div v-if="steerFailed" class="steer-failure" role="status">
            <span>{{ t('input.messages.steerFailed') }}</span>
            <GsTooltip :content="t('input.steerRetry')"><button type="button" :aria-label="t('input.steerRetry')" @click="emit('retry-steer')"><AppIcon name="refresh" /></button></GsTooltip>
            <GsTooltip :content="t('common.remove')"><button type="button" :aria-label="t('common.remove')" @click="emit('remove-steer')"><AppIcon name="close" /></button></GsTooltip>
        </div>
        <picturePreview :reviewImg="reviewImg" :reviewUrl="reviewUrl" @closePreImg="closePreImg" />
    </div>
</template>
<script setup>
import GsTooltip from '@/components/gs/GsTooltip.vue'
import AppIcon from '@/components/gs/AppIcon.vue'
import { confirmDialog } from '@/lib/confirm'
import { computed, ref, watch, onMounted, nextTick } from "vue";
import { hydrateProtectedFileImages } from '@/utils/security';
import picturePreview from '@/components/picture-preview.vue';
import ArtifactFileIcon from './ArtifactFileIcon.vue';
import ChatActionIcon from '@/components/ChatActionIcon.vue';
import { useI18n } from 'vue-i18n';
import { useChatAttachmentPreviewDrawer } from '@/composables/useChatAttachmentPreviewDrawer';
import { isPreviewableAttachment, resolveAttachmentFileType } from '@/utils/attachmentPreview';
import { SKILL_ICON } from '@/types/mention';
import { copyWithToast } from '@/utils/clipboard';
import { formatMessageTimestamp, getConversationTimestampModel } from '@/utils/messageTimestamp';
const emit = defineEmits(['retry-steer', 'remove-steer', 'fork', 'rewind']);

const { t } = useI18n();

const mentionTagClass = (item) => {
    if (item.type === 'kb') return item.kb_type === 'faq' ? 'faq-tag' : 'kb-tag';
    return `${item.type || 'file'}-tag`;
};

const mentionTagIcon = (item) => {
    if (item.type === 'tag') return 'tag';
    if (item.type === 'mcp') return 'tools';
    if (item.type === 'skill') return SKILL_ICON;
    return 'file';
};

const props = defineProps({
    steerFailed: { type: Boolean, default: false },
    content: {
        type: String,
        required: false
    },
    mentioned_items: {
        type: Array,
        required: false,
        default: () => []
    },
    images: {
        type: Array,
        required: false,
        default: () => []
    },
    attachments: {
        type: Array,
        required: false,
        default: () => []
    },
    channel: {
        type: String,
        required: false,
        default: ''
    },
    embeddedMode: {
        type: Boolean,
        default: false
    },
    sessionId: {
        type: String,
        default: ''
    },
    messageId: {
        type: String,
        default: ''
    },
    createdAt: {
        type: String,
        default: ''
    },
    canFork: {
        type: Boolean,
        default: false
    },
    canRewind: {
        type: Boolean,
        default: false
    }
});

const canFork = computed(() => props.canFork === true && !props.embeddedMode);
const canRewind = computed(() => props.canRewind === true && !props.embeddedMode);
const forkTooltip = computed(() => t('chat.forkFromHere'));
const timestamp = computed(() => getConversationTimestampModel(props.createdAt));
const fullTimestamp = computed(() => formatMessageTimestamp(props.createdAt));
const handleCopy = () => copyWithToast(props.content, 'common.copySuccess', 'common.copyFailed');
const rewindTooltip = computed(() => t('chat.rewind.tooltip'));
const rewindConfirmOpen = ref(false);
// Confirmation du retour arrière : les actions restent épinglées tant que la boîte est ouverte.
const confirmRewind = async () => {
    rewindConfirmOpen.value = true;
    try {
        const ok = await confirmDialog({
            title: t('chat.rewind.confirmTitle'),
            body: t('chat.rewind.confirmBody'),
            confirmText: t('chat.rewind.confirmButton'),
            cancelText: t('chat.rewind.cancelButton'),
            destructive: true,
        });
        if (ok) emit('rewind', props.messageId);
    } finally {
        rewindConfirmOpen.value = false;
    }
};

const attachmentPreviewDrawer = useChatAttachmentPreviewDrawer();

const channelLabelMap = {
    web: () => t('chat.channelWeb'),
    api: () => t('chat.channelApi'),
    im: () => t('chat.channelIm'),
};

const channelLabel = computed(() => {
    if (!props.channel) return '';
    const label = channelLabelMap[props.channel];
    return typeof label === 'function' ? label() : (label || props.channel);
});

const channelClass = computed(() => props.channel ? `channel-${props.channel}` : '');

const containerRef = ref(null);
const hasImages = computed(() => props.images && props.images.length > 0);
const hasAttachments = computed(() => props.attachments && props.attachments.length > 0);

const formatFileSize = (bytes) => {
    if (!bytes) return '';
    if (bytes < 1024) return bytes + ' B';
    if (bytes < 1024 * 1024) return (bytes / 1024).toFixed(1) + ' KB';
    return (bytes / (1024 * 1024)).toFixed(1) + ' MB';
};

const canPreviewAttachment = (attachment) => {
    return Boolean(props.sessionId) && isPreviewableAttachment(attachment);
};

const openAttachmentPreview = (attachment) => {
    if (!canPreviewAttachment(attachment) || !attachmentPreviewDrawer) return;
    attachmentPreviewDrawer.open({
        sessionId: props.sessionId,
        attachmentId: attachment.id,
        fileName: attachment.file_name,
        fileType: resolveAttachmentFileType(attachment.file_name, attachment.file_type),
    });
};

const hydrateImages = async () => {
    await nextTick();
    await hydrateProtectedFileImages(containerRef.value);
};

watch(() => props.images, hydrateImages);
onMounted(hydrateImages);

const reviewImg = ref(false);
const reviewUrl = ref('');

const previewImage = (event) => {
    const src = event.target?.src;
    if (src) {
        reviewUrl.value = src;
        reviewImg.value = true;
    }
};

const closePreImg = () => {
    reviewImg.value = false;
    reviewUrl.value = '';
};
</script>
<style scoped lang="less">
/* Pastilles des éléments cités (@) : styles partagés avec la saisie. */
@import '../../../components/css/chat-resource-chips.less';

.mentioned_items { .chat-mentioned-items(flex-end); }
.mentioned_tag { .chat-mentioned-tag(); }
</style>



<style scoped>
/* Comme l'app Claude : la question est une bulle sobre alignée à droite, la réponse occupe la largeur. */
.user_msg_container {
    position: relative;
    display: flex;
    flex-direction: column;
    align-items: flex-end;
    gap: 6px;
    width: 100%;
}

.user_msg {
    width: max-content;
    max-width: min(80%, 720px);
    margin-left: auto;
    padding: 10px 16px;
    border-radius: calc(var(--radius) + 8px);
    background: var(--muted);
    color: var(--foreground);
    font-size: var(--app-text-xl);
    line-height: 1.6;
    text-align: left;
    white-space: pre-wrap;
    word-break: break-word;
    overflow-wrap: anywhere;
    box-sizing: border-box;
}

.user_msg_container.is-embedded .user_msg { max-width: 100%; }

.user_images,
.user_attachments {
    display: flex;
    flex-wrap: wrap;
    justify-content: flex-end;
    gap: 8px;
    max-width: 100%;
}

.user_attachment_card {
    display: flex;
    align-items: center;
    gap: 10px;
    box-sizing: border-box;
    width: 240px;
    max-width: 100%;
    padding: 8px 12px 8px 8px;
    border: 1px solid var(--border);
    border-radius: calc(var(--radius) + 4px);
    background: var(--card);
    cursor: default;
}

.user_attachment_card.is-previewable { cursor: pointer; transition: background-color 150ms ease; }
.user_attachment_card.is-previewable:hover { background: var(--accent); }

.attachment_card_info { display: flex; flex: 1; flex-direction: column; min-width: 0; }

.attachment_card_name {
    overflow: hidden;
    color: var(--foreground);
    font-size: var(--app-text-md);
    font-weight: 500;
    line-height: 1.35;
    text-overflow: ellipsis;
    white-space: nowrap;
}

.attachment_card_meta {
    margin-top: 2px;
    color: var(--muted-foreground);
    font-size: var(--app-text-sm);
    line-height: 1.3;
    white-space: nowrap;
}

.user_image_thumb {
    width: 120px;
    height: 120px;
    object-fit: cover;
    border: 1px solid var(--border);
    border-radius: calc(var(--radius) + 4px);
    cursor: pointer;
    transition: opacity 150ms ease;
}

.user_image_thumb:hover { opacity: 0.85; }

.steer-failure { display: flex; align-items: center; justify-content: flex-end; gap: 4px; font-size: var(--app-text-sm); color: var(--muted-foreground); margin-bottom: 4px; }
.steer-failure { margin-top: 6px; color: var(--destructive); }
.steer-failure button { display: inline-flex; align-items: center; justify-content: center; width: 26px; height: 26px; border: 0; border-radius: calc(var(--radius) - 2px); background: transparent; color: inherit; cursor: pointer; }
.steer-failure button:hover { background: var(--accent); }

.user_msg_meta {
    display: flex;
    align-items: center;
    justify-content: flex-end;
    gap: 8px;
    min-height: 28px;
    padding-right: 4px;
    color: var(--muted-foreground);
    opacity: 0;
    pointer-events: none;
    transition: opacity 140ms ease;
}

.user_msg_time {
    font-size: var(--app-text-sm);
    font-variant-numeric: tabular-nums;
    line-height: 20px;
}

.user_msg_actions {
    display: flex;
    align-items: center;
    gap: 2px;
    color: var(--muted-foreground);
}

.user_msg_container:hover .user_msg_meta,
.user_msg_container:focus-within .user_msg_meta,
.user_msg_container.is-actions-pinned .user_msg_meta {
    opacity: 1;
    pointer-events: auto;
}

.user_msg_action {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 28px;
    height: 28px;
    padding: 0;
    border: 0;
    border-radius: calc(var(--radius) - 2px);
    background: transparent;
    color: inherit;
    font-size: var(--app-text-xl);
    cursor: pointer;
}

.user_msg_action :deep(.chat-action-icon) {
    display: block;
    width: 16px;
    height: 16px;
    flex-shrink: 0;
}

.user_msg_action:hover,
.user_msg_action.is-active {
    color: var(--foreground);
    background: var(--accent);
}

.user_msg_action:focus-visible {
    outline: 2px solid var(--ring);
    outline-offset: 2px;
}

@media (hover: none) {
    .user_msg_meta {
        opacity: 1;
        pointer-events: auto;
    }
}

@media (prefers-reduced-motion: reduce) {
    .user_msg_meta {
        transition: none;
    }
}
</style>
