<template>
  <IntegrationLandingLayout
    :title="$t('integrations.cli.title')"
    :subtitle="$t('integrations.cli.subtitle')"
    variant="cli"
  >
    <template #actions>
      <IntegrationExternalCta
        :label="$t('integrations.cli.docs')"
        :hint="$t('integrations.cli.docsHint')"
        @click="openDocs"
      >
        <template #icon><AppIcon name="code" /></template>
      </IntegrationExternalCta>
    </template>

    <template #main>
      <div class="landing-group">
        <section class="setting-drawer__section">
          <h4 class="setting-drawer__section-title">{{ $t('integrations.cli.quickstart') }}</h4>
          <ol class="landing-steps">
            <li v-for="(step, index) in steps" :key="step.key" class="landing-step">
              <span class="landing-step-num">{{ index + 1 }}</span>
              <div class="landing-step-body">
                <div class="landing-step-title">{{ $t(`integrations.cli.${step.key}Title`) }}</div>
                <p class="landing-step-desc">{{ $t(`integrations.cli.${step.key}Desc`) }}</p>
                <template v-if="step.key === 'install'">
                  <ToggleGroup v-if="availablePlatforms.length" type="single" variant="outline" size="sm" :spacing="1.5"
                    :model-value="platform" class="cli-platforms flex-wrap" :aria-label="$t('integrations.cli.platformLabel')"
                    @update:model-value="(v) => { if (v) platform = v as CLIPlatform }">
                    <ToggleGroupItem v-for="p in availablePlatforms" :key="p" :value="p"
                      class="data-[state=on]:border-primary data-[state=on]:bg-primary data-[state=on]:text-primary-foreground">
                      {{ $t(`integrations.cli.platforms.${p}`) }}
                    </ToggleGroupItem>
                  </ToggleGroup>
                  <p v-else-if="downloadsLoaded" class="landing-step-desc cli-unavailable">
                    {{ $t('integrations.cli.noBinaries') }}
                  </p>
                  <Button v-if="availablePlatforms.includes(platform)" as="a" variant="link" size="sm"
                    class="mb-2 h-auto gap-1.5 p-0 text-xs font-normal" :href="downloadUrl" download>
                    <AppIcon name="download" :size="16" class="size-4" />
                    {{ $t('integrations.cli.downloadFor', { platform: $t(`integrations.cli.platforms.${platform}`) }) }}
                  </Button>
                </template>
                <div class="landing-step-embed code-toolbar">
                  <pre class="code-toolbar__code">{{ step.command }}</pre>
                  <Button variant="ghost" size="icon-sm" :title="$t('integrations.cli.copy')" :aria-label="$t('integrations.cli.copy')" @click="copy(step.command)" class="code-toolbar__copy">
                    <AppIcon name="file-copy" :size="16" />
                  </Button>
                </div>
              </div>
            </li>
          </ol>
        </section>
      </div>
    </template>

    <template #aside>
      <div class="landing-group">
        <section v-for="example in examples" :key="example.key" class="setting-drawer__section">
          <h4 class="setting-drawer__section-title">{{ $t(`integrations.cli.${example.key}Title`) }}</h4>
          <p class="field-desc">{{ $t(`integrations.cli.${example.key}Desc`) }}</p>
          <div class="code-toolbar">
            <pre class="code-toolbar__code">{{ example.command }}</pre>
            <Button variant="ghost" size="icon-sm" :title="$t('integrations.cli.copy')" :aria-label="$t('integrations.cli.copy')" @click="copy(example.command)" class="code-toolbar__copy">
              <AppIcon name="file-copy" :size="16" />
            </Button>
          </div>
        </section>
      </div>
    </template>
  </IntegrationLandingLayout>
</template>

<script setup lang="ts">
import { Button } from '@/components/ui/button'
import { ToggleGroup, ToggleGroupItem } from '@/components/ui/toggle-group'
import AppIcon from '@/components/gs/AppIcon.vue'
import { computed, onMounted, ref } from 'vue'
import { useApiBaseUrlDisplay } from '@/composables/useApiBaseUrlDisplay'
import { copyWithToast } from '@/utils/clipboard'
import { docsUrl } from '@/utils/docsUrl'
import { get } from '@/utils/request'
import IntegrationLandingLayout from './IntegrationLandingLayout.vue'
import IntegrationExternalCta from './IntegrationExternalCta.vue'
import {
  CLI_PLATFORMS,
  buildCLIConnectCommand,
  buildCLIInstallCommand,
  cliDownloadUrl,
  detectCLIPlatform,
  type CLIPlatform,
} from './cliIntegration'

const { apiBaseUrlDisplay } = useApiBaseUrlDisplay()

// The server ships the CLI for each platform; the page offers the ones it has.
const platform = ref<CLIPlatform>(detectCLIPlatform(navigator.userAgent))
const availablePlatforms = ref<CLIPlatform[]>([])
const downloadsLoaded = ref(false)
const downloadUrl = computed(() => cliDownloadUrl(apiBaseUrlDisplay.value, platform.value))

onMounted(async () => {
  try {
    const res = await get<{ data: { id: string }[] }>('/api/v1/cli/downloads')
    const ids = new Set((res.data || []).map((p) => p.id))
    availablePlatforms.value = CLI_PLATFORMS.filter((p) => ids.has(p))
    if (availablePlatforms.value.length && !availablePlatforms.value.includes(platform.value)) {
      platform.value = availablePlatforms.value[0]
    }
  } catch {
    availablePlatforms.value = []
  } finally {
    downloadsLoaded.value = true
  }
})

const steps = computed(() => [
  {
    key: 'install',
    command: availablePlatforms.value.length
      ? buildCLIInstallCommand(apiBaseUrlDisplay.value, platform.value)
      : 'cd cli\ngo build -o weknora .',
  },
  { key: 'connect', command: buildCLIConnectCommand(apiBaseUrlDisplay.value, window.location.origin) },
  { key: 'verify', command: 'weknora doctor\nweknora kb list' },
])
const examples = [
  {
    key: 'commands',
    command: 'weknora doc upload ./document.pdf --kb "KB_ID"\nweknora search chunks "query" --kb "KB_ID"\nweknora chat "question" --kb "KB_ID" --format text\nweknora agent list',
  },
  {
    key: 'mcp',
    command: JSON.stringify({
      mcpServers: {
        weknora: { command: 'weknora', args: ['--profile', 'weknora', 'mcp', 'serve'] },
      },
    }, null, 2),
  },
]

const copy = (command: string) => copyWithToast(command, 'integrations.cli.copied')
const openDocs = () => {
  window.open(docsUrl('cli'), '_blank', 'noopener,noreferrer')
}
</script>

<style lang="less" scoped>
.cli-platforms {
  margin: 8px 0;
}

.cli-unavailable {
  color: var(--td-warning-color);
}
</style>
