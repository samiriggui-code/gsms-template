<template>
    <!-- Réflexion repliable (AI Elements « Reasoning »), comme dans l'app Claude : une ligne discrète
         « Réflexion… » qui scintille (Shimmer) pendant la réflexion, puis « Réflexion terminée » repliable ;
         le texte de réflexion est en gris, avec un filet à gauche. Jetons du thème uniquement. -->
    <Reasoning class="deep-think gs-ui not-prose mb-3 w-full" :open="!isFold || !!deepSession?.thinking" :default-open="false"
        :is-streaming="!!deepSession?.thinking" :disabled="!!deepSession?.thinking" @update:open="onOpenChange">
        <ReasoningTrigger class="think-header group/think inline-flex w-auto items-center gap-1.5 rounded-md py-1 text-sm text-muted-foreground hover:text-foreground disabled:cursor-default">
            <Lightbulb class="size-4 shrink-0" aria-hidden="true" />
            <Shimmer v-if="deepSession.thinking" as="span" :duration="1.6" class="thinking-text">{{ $t('chat.thinking') }}</Shimmer>
            <span v-else class="done-text">{{ $t('chat.deepThoughtCompleted') }}</span>
            <ChevronDown v-if="!deepSession.thinking" class="size-4 shrink-0 transition-transform duration-200 motion-reduce:transition-none" :class="isFold ? '' : 'rotate-180'" aria-hidden="true" />
        </ReasoningTrigger>
        <CollapsibleContent class="think-content data-[state=closed]:animate-out data-[state=open]:animate-in data-[state=closed]:fade-out-0 data-[state=open]:fade-in-0 motion-reduce:animate-none">
            <div ref="contentInnerRef"
                class="content-inner mt-1.5 max-h-52 overflow-y-auto border-l-2 border-border py-0.5 pl-3 text-sm leading-relaxed whitespace-pre-wrap break-words text-muted-foreground">{{ deepSession.thinkContent }}</div>
        </CollapsibleContent>
    </Reasoning>
</template>
<script setup>
import { watch, ref, onMounted, nextTick } from 'vue';
// Import direct des fichiers : l'index de reasoning charge aussi ReasoningContent (rendu markdown) dont on n'a pas besoin.
import Reasoning from '@/components/ai-elements/reasoning/Reasoning.vue';
import ReasoningTrigger from '@/components/ai-elements/reasoning/ReasoningTrigger.vue';
import Shimmer from '@/components/ai-elements/shimmer/Shimmer.vue';
import { CollapsibleContent } from '@/components/ui/collapsible';
import { ChevronDown, Lightbulb } from '@lucide/vue';
import { useI18n } from 'vue-i18n';

const isFold = ref(false)
const contentInnerRef = ref(null)
const { t } = useI18n()
const props = defineProps({
    // 必填项
    deepSession: {
        type: Object,
        required: false
    }
});

// 初始化时检查：如果 thinking 已完成（从历史记录加载），默认折叠
onMounted(() => {
    if (props.deepSession?.thinking === false) {
        isFold.value = true;
    }
});

// 监听 thinking 状态变化，自动折叠
watch(
    () => props.deepSession?.thinking,
    (newVal, oldVal) => {
        // 当 thinking 从 true 变为 false 时，自动折叠 thinking 内容
        // 只在流式输出场景下触发（oldVal 为 true）
        if (oldVal === true && newVal === false) {
            isFold.value = true;
        }
    }
);

// 监听内容变化，自动滚动到底部
watch(
    () => props.deepSession?.thinkContent,
    () => {
        // 只在 thinking 进行中时滚动
        if (props.deepSession?.thinking) {
            nextTick(() => {
                if (contentInnerRef.value) {
                    contentInnerRef.value.scrollTop = contentInnerRef.value.scrollHeight;
                }
            });
        }
    }
);

// Le déclencheur est désactivé pendant la réflexion ; ensuite il replie/déplie comme l'ancien en-tête.
const onOpenChange = (open) => {
    if (props.deepSession?.thinking) return;
    isFold.value = !open;
}

</script>
