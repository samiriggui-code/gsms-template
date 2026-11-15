<template>
  <SettingDrawer
    class="sandbox-config-drawer"
    :visible="visible"
    :title="record ? $t('settings.sandbox.editTitle') : $t('settings.sandbox.createTitle')"
    :description="stepDescription"
    icon="code"
    width="680px"
    :min-width="560"
    :max-width="920"
    storage-key="setting-drawer:width:sandbox-config-v2"
    :confirm-loading="saving || checking || templatesLoading"
    :confirm-disabled="primaryDisabled"
    :confirm-text="primaryText"
    @confirm="handlePrimaryAction"
    @cancel="close"
    @update:visible="(v: boolean) => emit('update:visible', v)"
  >
    <template #footer-left>
      <Button v-if="wizardStep > 0" variant="outline" @click="previousStep">
        {{ $t('settings.sandbox.back') }}
      </Button>
      <GsConfirm
        v-if="canDeepCheck"
        :content="$t('settings.sandbox.deepCheckConfirm')"
        @confirm="runCheck(true)"
      >
        <Button variant="outline" :disabled="checking">
          <Spinner v-if="checking" />
          {{ lastCheckWasDeep ? $t('settings.sandbox.recheck') : $t('settings.sandbox.deepCheck') }}
        </Button>
      </GsConfirm>
    </template>

    <template #header-extra>
      <nav class="sandbox-steps" :aria-label="$t('settings.sandbox.setupProgress')">
        <component
          :is="canJumpTo(index) ? 'button' : 'div'"
          v-for="(item, index) in wizardSteps"
          :key="item.key"
          :type="canJumpTo(index) ? 'button' : undefined"
          :class="['sandbox-step', {
            'is-active': wizardStep === index,
            'is-done': wizardStep > index,
            'is-clickable': canJumpTo(index),
          }]"
          :aria-current="wizardStep === index ? 'step' : undefined"
          @click="goToStep(index)"
        >
          <span class="sandbox-step__marker">
            <Check v-if="wizardStep > index" class="sandbox-step__check" />
            <template v-else>{{ index + 1 }}</template>
          </span>
          <span class="sandbox-step__title">{{ item.title }}</span>
          <span v-if="index < wizardSteps.length - 1" class="sandbox-step__line" aria-hidden="true" />
        </component>
      </nav>
    </template>

    <!--
      Identity-change refusals must sit at the top: the form is long and the
      admin otherwise saves, sees nothing, and assumes the click did nothing.
    -->
    <div v-if="conflict" ref="conflictAlertRef" class="blocked blocked-top">
      <Alert v-if="conflict.code === 'sandboxes_still_live'" class="compact-alert is-warning">
        <TriangleAlert />
        <AlertTitle class="compact-alert__title">
          {{ $t('settings.sandbox.sandboxesStillLive', { count: conflict.inventory?.sandbox_count ?? 0 }) }}
        </AlertTitle>
        <AlertDescription class="compact-alert__description">
          <p v-if="affectedSessionCount">{{ $t('settings.sandbox.affectedSessions', { count: affectedSessionCount }) }}</p>
          <p v-if="conflict.inventory?.agent_names?.length">
            {{ $t('settings.sandbox.affectedAgents', { names: conflict.inventory.agent_names.join('、') }) }}
          </p>
          <p>{{ $t('settings.sandbox.blockedHint') }}</p>
        </AlertDescription>
      </Alert>
      <Alert v-else-if="conflict.code === 'skill_snapshot_blocks_template'" class="compact-alert is-warning">
        <TriangleAlert />
        <AlertDescription class="compact-alert__message">{{ $t('settings.sandbox.templateLockedBySkills') }}</AlertDescription>
      </Alert>
      <Alert v-else class="compact-alert is-warning">
        <TriangleAlert />
        <AlertTitle class="compact-alert__title">{{ $t('settings.sandbox.unverifiableBlocked') }}</AlertTitle>
        <AlertDescription class="compact-alert__description">
          <p>{{ $t('settings.sandbox.unverifiableSaveHint') }}</p>
        </AlertDescription>
      </Alert>
    </div>

    <div class="sandbox-editor-form">
      <section v-if="currentStepKey === 'connection'" class="setting-drawer__section">
        <h4 class="setting-drawer__section-title">{{ $t('settings.sandbox.sectionBasic') }}</h4>
        <Field class="sandbox-field">
          <FieldLabel class="sandbox-field__label">{{ $t('settings.sandbox.backendType') }}</FieldLabel>
          <Select :model-value="backend" :disabled="retargetFrozen"
            @update:model-value="(v) => selectBackend(String(v ?? ''))">
            <SelectTrigger class="backend-select" :aria-label="$t('settings.sandbox.backendType')">
              <SelectValue :placeholder="$t('settings.sandbox.backendTypePlaceholder')">
                <span v-if="backend" class="backend-current">
                  <SandboxBackendBadge :type="backend" size="xs" />
                  <span>{{ backendLabel(backend) }}</span>
                </span>
                <span v-else class="backend-current__placeholder">
                  {{ $t('settings.sandbox.backendTypePlaceholder') }}
                </span>
              </SelectValue>
            </SelectTrigger>
            <SelectContent>
              <SelectItem v-for="opt in backendOptions" :key="opt" :value="opt" class="backend-option">
                <span class="backend-choice">
                  <SandboxBackendBadge :type="opt" size="sm" />
                  <span class="backend-choice__text">
                    <span class="backend-choice__name">{{ backendLabel(opt) }}</span>
                    <span class="backend-choice__desc">
                      {{ $t(`settings.sandbox.backendDescriptions.${opt}`) }}
                    </span>
                  </span>
                </span>
              </SelectItem>
            </SelectContent>
          </Select>
          <p v-if="backend" class="section-help section-help--field">
            {{ $t(`settings.sandbox.backendDescriptions.${backend}`) }}
          </p>
        </Field>
        <Alert v-if="backend === 'docker' && !dockerBackendEnabled" class="compact-alert is-warning">
          <TriangleAlert />
          <AlertTitle class="compact-alert__title">{{ $t('settings.sandbox.dockerDisabledAlert') }}</AlertTitle>
          <AlertDescription class="compact-alert__description">
            <p>{{ $t('settings.sandbox.dockerDisabledHint') }}</p>
          </AlertDescription>
        </Alert>
        <Field class="sandbox-field">
          <FieldLabel class="sandbox-field__label">{{ $t('settings.sandbox.configName') }}</FieldLabel>
          <Input v-model="name" :placeholder="$t('settings.sandbox.configNamePlaceholder')"
            :aria-invalid="nameError ? true : undefined" />
          <FieldError v-if="nameError" class="sandbox-field__tip">{{ nameError }}</FieldError>
        </Field>
        <Field class="sandbox-field">
          <FieldLabel class="sandbox-field__label">{{ $t('settings.sandbox.configDescription') }}</FieldLabel>
          <Input v-model="description" :placeholder="$t('settings.sandbox.configDescriptionPlaceholder')" />
        </Field>
      </section>

      <section v-if="currentStepKey === 'connection' && isRemoteBackend" class="setting-drawer__section">
        <h4 class="setting-drawer__section-title">{{ $t('settings.sandbox.sectionConnection') }}</h4>
        <Alert v-if="hasSkillSnapshot" class="identity-hint compact-alert is-info">
          <Info />
          <AlertDescription class="compact-alert__message">{{ $t('settings.sandbox.connectionLockedBySkills') }}</AlertDescription>
        </Alert>
        <Alert v-else-if="hasInFlightSkill" class="identity-hint compact-alert is-info">
          <Info />
          <AlertDescription class="compact-alert__message">{{ $t('settings.sandbox.connectionLockedByInFlight') }}</AlertDescription>
        </Alert>
        <Alert v-else-if="record" class="identity-hint compact-alert is-info">
          <Info />
          <AlertDescription class="compact-alert__message">{{ $t('settings.sandbox.identityFieldHint') }}</AlertDescription>
        </Alert>

        <template v-if="backend === 'cube'">
          <Field class="sandbox-field">
            <FieldLabel class="sandbox-field__label">{{ requiredLabel('apiUrl') }}</FieldLabel>
            <Input v-model="cube.api_url" placeholder="http://cube.example.com:33000"
              :aria-invalid="fieldStatus('api_url') === 'error' ? true : undefined"
              :disabled="retargetFrozen" @input="onConnectionInput('api_url')" />
            <FieldError v-if="fieldTip('api_url')" class="sandbox-field__tip">{{ fieldTip('api_url') }}</FieldError>
          </Field>
          <div class="form-grid form-grid--two">
            <Field class="sandbox-field">
              <FieldLabel class="sandbox-field__label">{{ requiredLabel('proxyUrl') }}</FieldLabel>
              <Input v-model="cube.proxy_url" placeholder="http://cube.example.com:80"
                :aria-invalid="fieldStatus('proxy_url') === 'error' ? true : undefined"
                :disabled="retargetFrozen" @input="onConnectionInput('proxy_url')" />
              <FieldError v-if="fieldTip('proxy_url')" class="sandbox-field__tip">{{ fieldTip('proxy_url') }}</FieldError>
            </Field>
            <Field class="sandbox-field">
              <FieldLabel class="sandbox-field__label">{{ requiredLabel('sandboxDomain') }}</FieldLabel>
              <Input v-model="cube.sandbox_domain" placeholder="cube.app"
                :aria-invalid="fieldStatus('sandbox_domain') === 'error' ? true : undefined"
                :disabled="retargetFrozen" @input="onConnectionInput('sandbox_domain')" />
              <FieldError v-if="fieldTip('sandbox_domain')" class="sandbox-field__tip">
                {{ fieldTip('sandbox_domain') }}
              </FieldError>
            </Field>
          </div>
          <Field class="sandbox-field">
            <FieldLabel class="sandbox-field__label">{{ $t('settings.sandbox.apiKey') }}</FieldLabel>
            <Input v-model="cube.api_key" type="password" :placeholder="secretInputPlaceholder('cube')"
              :disabled="retargetFrozen" @input="invalidateConnection" />
            <div class="field-hints">
              <p class="section-help">
                {{ storedSecrets.cube
                  ? $t('settings.sandbox.secretConfigured')
                  : $t('settings.sandbox.cubeApiKeyOptional') }}
              </p>
              <a class="inline-guide-link" :href="clusterGuideUrl" target="_blank" rel="noopener noreferrer">
                <LinkIcon class="inline-guide-link__icon" />
                {{ $t('settings.sandbox.cubeApiKeyWhere') }}
              </a>
            </div>
          </Field>
          <Field class="sandbox-field">
            <FieldLabel class="sandbox-field__label">{{ $t('settings.sandbox.cubeDnsServers') }}</FieldLabel>
            <TagsInput :model-value="cube.dns_servers || []" :disabled="retargetFrozen" class="dns-tags"
              @update:model-value="onDnsServersChange">
              <TagsInputItem v-for="entry in cube.dns_servers || []" :key="entry" :value="entry">
                <TagsInputItemText />
                <TagsInputItemDelete />
              </TagsInputItem>
              <TagsInputInput :placeholder="$t('settings.sandbox.cubeDnsServersPlaceholder')"
                :aria-label="$t('settings.sandbox.cubeDnsServers')" />
              <Button v-if="cube.dns_servers?.length && !retargetFrozen" type="button" variant="ghost"
                size="icon-xs" class="dns-tags__clear" :aria-label="$t('common.clear')"
                @click="onDnsServersChange([])">
                <X />
              </Button>
            </TagsInput>
            <FieldDescription class="sandbox-field__help">{{ $t('settings.sandbox.cubeDnsServersHelp') }}</FieldDescription>
          </Field>
        </template>

        <template v-else-if="backend === 'e2b'">
          <Field class="sandbox-field">
            <FieldLabel class="sandbox-field__label">{{ requiredLabel('apiKey') }}</FieldLabel>
            <Input v-model="e2b.api_key" type="password" :placeholder="secretInputPlaceholder('e2b')"
              :aria-invalid="fieldStatus('api_key') === 'error' ? true : undefined"
              :disabled="retargetFrozen" @input="onConnectionInput('api_key')" />
            <FieldError v-if="fieldTip('api_key')" class="sandbox-field__tip">{{ fieldTip('api_key') }}</FieldError>
            <div class="field-hints">
              <p class="section-help">
                {{ storedSecrets.e2b
                  ? $t('settings.sandbox.secretConfigured')
                  : $t('settings.sandbox.e2bApiKeyHelp') }}
              </p>
              <a class="inline-guide-link" :href="e2bApiKeysUrl" target="_blank" rel="noopener noreferrer">
                <LinkIcon class="inline-guide-link__icon" />
                {{ $t('settings.sandbox.e2bApiKeyWhere') }}
              </a>
            </div>
          </Field>
          <div class="form-grid form-grid--two">
            <Field class="sandbox-field">
              <FieldLabel class="sandbox-field__label">{{ $t('settings.sandbox.apiUrl') }}</FieldLabel>
              <Input v-model="e2b.api_url" placeholder="https://api.e2b.app"
                :disabled="retargetFrozen" @input="invalidateConnection" />
              <FieldDescription class="sandbox-field__help">{{ $t('settings.sandbox.e2bApiUrlOptional') }}</FieldDescription>
            </Field>
            <Field class="sandbox-field">
              <FieldLabel class="sandbox-field__label">{{ $t('settings.sandbox.sandboxDomain') }}</FieldLabel>
              <Input v-model="e2b.sandbox_domain" placeholder="e2b.app"
                :disabled="retargetFrozen" @input="invalidateConnection" />
              <FieldDescription class="sandbox-field__help">{{ $t('settings.sandbox.e2bDomainOptional') }}</FieldDescription>
            </Field>
          </div>
          <Field class="sandbox-field">
            <FieldLabel class="sandbox-field__label">{{ $t('settings.sandbox.proxyUrl') }}</FieldLabel>
            <Input v-model="e2b.proxy_url" placeholder="http://sandbox-gateway.example.com"
              :disabled="retargetFrozen" @input="invalidateConnection" />
            <FieldDescription class="sandbox-field__help">{{ $t('settings.sandbox.e2bProxyUrlOptional') }}</FieldDescription>
          </Field>
        </template>
        <div class="private-endpoint-row">
          <div>
            <p class="private-endpoint-row__title">{{ $t('settings.sandbox.allowPrivateEndpoints') }}</p>
            <p class="section-help">{{ $t('settings.sandbox.allowPrivateEndpointsHint') }}</p>
          </div>
          <Switch
            v-model="allowPrivateEndpoints"
            :disabled="retargetFrozen"
            :aria-label="$t('settings.sandbox.allowPrivateEndpoints')"
            @update:model-value="invalidateConnection"
          />
        </div>
      </section>

      <section v-if="currentStepKey === 'connection' && !isRemoteBackend" class="setting-drawer__section">
        <h4 class="setting-drawer__section-title">{{ $t('settings.sandbox.sectionRuntimeEnvironment') }}</h4>
        <div class="weknora-template-card is-active">
          <SandboxBackendBadge type="docker" />
          <div class="weknora-template-card__content">
            <div class="weknora-template-card__title-row">
              <span class="weknora-template-card__title">{{ $t('settings.sandbox.weknoraDockerImage') }}</span>
              <Badge variant="info">{{ $t('settings.sandbox.recommendedTag') }}</Badge>
            </div>
            <p>{{ $t('settings.sandbox.weknoraDockerImageHint') }}</p>
          </div>
        </div>
        <Field class="sandbox-field">
          <FieldLabel class="sandbox-field__label">{{ requiredLabel('dockerImage') }}</FieldLabel>
          <Input v-model="docker.image" :placeholder="defaultDockerImage"
            :aria-invalid="fieldStatus('image') === 'error' ? true : undefined"
            :disabled="retargetFrozen" @input="onFieldInput('image')" />
          <FieldError v-if="fieldTip('image')" class="sandbox-field__tip">{{ fieldTip('image') }}</FieldError>
          <p v-if="retargetFrozen" class="section-help section-help--field">
            {{ hasSkillSnapshot
              ? $t('settings.sandbox.templateLockedBySkills')
              : $t('settings.sandbox.templateLockedByInFlight') }}
          </p>
        </Field>
        <Field class="sandbox-field">
          <FieldLabel class="sandbox-field__label">{{ $t('settings.sandbox.dockerHost') }}</FieldLabel>
          <Input v-model="docker.host" placeholder="unix:///var/run/docker.sock"
            :disabled="retargetFrozen" @input="onFieldInput('host')" />
          <FieldDescription class="sandbox-field__help">{{ $t('settings.sandbox.dockerHostHelp') }}</FieldDescription>
        </Field>
        <Field class="sandbox-field">
          <FieldLabel class="sandbox-field__label">{{ $t('settings.sandbox.dockerTlsCertPath') }}</FieldLabel>
          <Input v-model="docker.tls_cert_path" placeholder="/etc/weknora/docker-certs"
            :disabled="retargetFrozen" @input="onFieldInput('tls_cert_path')" />
          <FieldDescription class="sandbox-field__help">{{ $t('settings.sandbox.dockerTlsCertPathHelp') }}</FieldDescription>
        </Field>
        <Alert class="compact-alert is-warning">
          <TriangleAlert />
          <AlertDescription class="compact-alert__message">{{ $t('settings.sandbox.dockerHostRisk') }}</AlertDescription>
        </Alert>
        <div class="private-endpoint-row">
          <div>
            <p class="private-endpoint-row__title">{{ $t('settings.sandbox.allowPrivateEndpoints') }}</p>
            <p class="section-help">{{ $t('settings.sandbox.allowPrivateEndpointsHint') }}</p>
          </div>
          <Switch
            v-model="allowPrivateEndpoints"
            :disabled="retargetFrozen"
            :aria-label="$t('settings.sandbox.allowPrivateEndpoints')"
            @update:model-value="invalidateConnection"
          />
        </div>
      </section>

      <section v-if="currentStepKey === 'template'" class="setting-drawer__section">
        <div class="section-title-row">
          <h4 class="setting-drawer__section-title">{{ $t('settings.sandbox.sectionTemplate') }}</h4>
          <Button variant="ghost" size="sm" :disabled="templatesLoading" @click="loadTemplates()">
            <Spinner v-if="templatesLoading" />
            <RefreshCw v-else />
            {{ $t('settings.sandbox.refreshTemplates') }}
          </Button>
        </div>
        <Alert v-if="hasSkillSnapshot" class="compact-alert is-info">
          <Info />
          <AlertDescription class="compact-alert__message">{{ $t('settings.sandbox.templateLockedBySkills') }}</AlertDescription>
        </Alert>
        <Alert v-else-if="hasInFlightSkill" class="compact-alert is-info">
          <Info />
          <AlertDescription class="compact-alert__message">{{ $t('settings.sandbox.templateLockedByInFlight') }}</AlertDescription>
        </Alert>
        <div v-if="templatesLoading && !templatesLoaded" class="template-loading">
          <Spinner />
          <span>{{ $t('settings.sandbox.loadingTemplates') }}</span>
        </div>
        <div v-else class="template-list" role="radiogroup" :aria-label="$t('settings.sandbox.sectionTemplate')">
          <div v-if="canCreateStandard" class="template-row template-row--offer">
            <div class="template-row__main">
              <div class="template-row__head">
                <span class="template-row__title">{{ $t('settings.sandbox.weknoraStandardTemplate') }}</span>
                <Badge variant="info" class="template-row__tag">
                  {{ $t('settings.sandbox.recommendedTag') }}
                </Badge>
                <span class="template-row__spacer" />
                <Button variant="outline" size="sm" :disabled="templatesLoading"
                  @click="createStandardTemplate">
                  <Spinner v-if="templatesLoading" />
                  {{ $t('settings.sandbox.createStandardTemplate') }}
                </Button>
              </div>
              <p class="template-row__hint">{{ $t('settings.sandbox.createStandardTemplateHint') }}</p>
            </div>
          </div>
          <div v-if="canCreateDesktop" class="template-row template-row--offer">
            <div class="template-row__main">
              <div class="template-row__head">
                <span class="template-row__title">{{ $t('settings.sandbox.weknoraDesktopTemplate') }}</span>
                <Badge variant="warning" class="template-row__tag">
                  {{ $t('settings.sandbox.desktopTemplateTag') }}
                </Badge>
                <span class="template-row__spacer" />
                <Button variant="outline" size="sm" :disabled="templatesLoading"
                  @click="createDesktopTemplate">
                  <Spinner v-if="templatesLoading" />
                  {{ $t('settings.sandbox.createDesktopTemplate') }}
                </Button>
              </div>
              <p class="template-row__hint">{{ $t('settings.sandbox.createDesktopTemplateHint') }}</p>
            </div>
          </div>
          <div
            v-for="item in templates"
            :key="item.id"
            class="template-row"
            :class="{
              'is-active': currentTemplateId === item.id,
              'is-pending': isTemplatePending(item),
              'is-disabled': !isTemplateSelectable(item) || (retargetFrozen && currentTemplateId !== item.id),
            }"
            role="radio"
            :aria-checked="currentTemplateId === item.id"
            :aria-disabled="!isTemplateSelectable(item) || (retargetFrozen && currentTemplateId !== item.id)"
            :tabindex="isTemplateSelectable(item) && !(retargetFrozen && currentTemplateId !== item.id) ? 0 : -1"
            @click="onTemplateCardClick(item)"
            @keydown.enter.prevent="onTemplateCardClick(item)"
            @keydown.space.prevent="onTemplateCardClick(item)"
          >
            <span class="template-row__marker" aria-hidden="true" />
            <div class="template-row__main">
              <div class="template-row__head">
                <span class="template-row__title" :title="templateDisplayName(item)">
                  {{ templateDisplayName(item) }}
                </span>
                <Badge v-if="item.standard" variant="info" class="template-row__tag">
                  {{ $t('settings.sandbox.recommendedTag') }}
                </Badge>
                <Badge v-else-if="item.desktop" variant="warning" class="template-row__tag">
                  {{ $t('settings.sandbox.desktopTemplateTag') }}
                </Badge>
                <span class="template-row__spacer" />
                <Badge :variant="tagVariant(templateStatusTheme(item))" class="template-row__tag">
                  {{ templateStatusLabel(item) }}
                </Badge>
                <span v-if="canRebuildTemplate(item)" class="template-row__rebuild" @click.stop>
                  <GsConfirm
                    :content="item.desktop
                      ? $t('settings.sandbox.replaceDesktopTemplateConfirm')
                      : $t('settings.sandbox.replaceStandardTemplateConfirm')"
                    @confirm="replaceFirstPartyTemplate(item)"
                  >
                    <Button variant="ghost" size="sm" class="template-row__rebuild-btn" :disabled="templatesLoading">
                      <Spinner v-if="templatesLoading" />
                      {{ $t('settings.sandbox.replaceStandardTemplate') }}
                    </Button>
                  </GsConfirm>
                </span>
              </div>
              <dl v-if="templateFieldRows(item).length" class="template-row__fields">
                <div v-for="field in templateFieldRows(item)" :key="field.key" class="template-row__field">
                  <dt>{{ field.label }}</dt>
                  <dd :class="{ 'is-mono': field.mono }" :title="field.value">{{ field.value }}</dd>
                </div>
              </dl>
              <p v-if="isTemplateUntagged(item)" class="template-row__hint template-row__hint--error">
                {{ $t('settings.sandbox.templateUntaggedHint') }}
              </p>
              <p v-else-if="templateFailureReason(item)" class="template-row__hint template-row__hint--error">
                {{ templateFailureReason(item) }}
              </p>
              <p v-else-if="isTemplatePending(item) && (item.standard || item.desktop)" class="template-row__hint">
                {{ $t('settings.sandbox.templateBuildingHint') }}
              </p>
            </div>
          </div>
          <div
            v-if="templatesLoaded && !templates.length && !canCreateStandard && !templatesError"
            class="env-empty"
          >
            {{ $t('settings.sandbox.noTemplates') }}
          </div>
        </div>
        <Alert v-if="templatesError" class="compact-alert is-warning">
          <TriangleAlert />
          <AlertDescription class="compact-alert__message">{{ templatesError }}</AlertDescription>
        </Alert>
        <a class="inline-guide-link" :href="clusterGuideUrl" target="_blank" rel="noopener noreferrer">
          <LinkIcon class="inline-guide-link__icon" />
          {{ $t('settings.sandbox.howToBuildTemplate') }}
        </a>
      </section>

      <section v-if="currentStepKey === 'runtime'" class="setting-drawer__section">
        <h4 class="setting-drawer__section-title">{{ $t('settings.sandbox.sectionRuntime') }}</h4>
        <div class="runtime-fields">
          <!--
            Each number keeps its own label and its own sentence — the reason
            these were one-per-row originally was that three unlabelled numbers
            side by side shared a single footnote. Moving the sentence into the
            field's own description keeps that fixed while halving the height.
          -->
          <div class="form-grid form-grid--two">
            <template v-if="isRemoteBackend">
              <Field class="sandbox-field">
                <FieldLabel class="sandbox-field__label">{{ $t('settings.sandbox.httpTimeout') }}</FieldLabel>
                <Input v-if="backend === 'cube'" type="number" :model-value="cube.http_timeout_sec" :min="0"
                  placeholder="30"
                  @update:model-value="(v) => (cube.http_timeout_sec = toNumberInput(v, 0))" />
                <Input v-else type="number" :model-value="e2b.http_timeout_sec" :min="0" placeholder="30"
                  @update:model-value="(v) => (e2b.http_timeout_sec = toNumberInput(v, 0))" />
                <FieldDescription class="sandbox-field__help">{{ $t('settings.sandbox.httpTimeoutHelp') }}</FieldDescription>
              </Field>
              <Field class="sandbox-field">
                <FieldLabel class="sandbox-field__label">{{ $t('settings.sandbox.sandboxTtl') }}</FieldLabel>
                <Input v-if="backend === 'cube'" type="number" :model-value="cube.cube_sandbox_ttl_seconds"
                  :min="0" placeholder="1800"
                  @update:model-value="(v) => (cube.cube_sandbox_ttl_seconds = toNumberInput(v, 0))" />
                <Input v-else type="number" :model-value="e2b.e2b_sandbox_ttl_seconds" :min="0" placeholder="300"
                  @update:model-value="(v) => (e2b.e2b_sandbox_ttl_seconds = toNumberInput(v, 0))" />
                <FieldDescription class="sandbox-field__help">{{ $t('settings.sandbox.sandboxTtlHelp') }}</FieldDescription>
              </Field>
            </template>
            <!--
              Docker has no provider-side timeout at all: an abandoned container
              keeps its memory and CPU share on the daemon host until WeKnora
              reclaims it, so the idle TTL and the resource caps are the only
              things bounding what one workspace can hold.
            -->
            <template v-if="backend === 'docker'">
              <Field class="sandbox-field">
                <FieldLabel class="sandbox-field__label">{{ $t('settings.sandbox.dockerIdleTtl') }}</FieldLabel>
                <Input type="number" :model-value="docker.idle_ttl_seconds" :min="0" placeholder="1800"
                  @update:model-value="(v) => (docker.idle_ttl_seconds = toNumberInput(v, 0))" />
                <FieldDescription class="sandbox-field__help">{{ $t('settings.sandbox.dockerIdleTtlHelp') }}</FieldDescription>
              </Field>
              <Field class="sandbox-field">
                <FieldLabel class="sandbox-field__label">{{ $t('settings.sandbox.dockerCpuLimit') }}</FieldLabel>
                <Input type="number" :model-value="docker.cpu_limit" :min="0" :step="0.5" placeholder="2"
                  @update:model-value="(v) => (docker.cpu_limit = toNumberInput(v, 0))" />
                <FieldDescription class="sandbox-field__help">{{ $t('settings.sandbox.dockerCpuLimitHelp') }}</FieldDescription>
              </Field>
              <Field class="sandbox-field">
                <FieldLabel class="sandbox-field__label">{{ $t('settings.sandbox.dockerMemoryLimit') }}</FieldLabel>
                <Input type="number" :model-value="docker.memory_limit_mb" :min="0" placeholder="2048"
                  @update:model-value="(v) => (docker.memory_limit_mb = toNumberInput(v, 0))" />
                <FieldDescription class="sandbox-field__help">{{ $t('settings.sandbox.dockerMemoryLimitHelp') }}</FieldDescription>
              </Field>
              <Field class="sandbox-field">
                <FieldLabel class="sandbox-field__label">{{ $t('settings.sandbox.dockerPidsLimit') }}</FieldLabel>
                <Input type="number" :model-value="docker.pids_limit" :min="0" placeholder="512"
                  @update:model-value="(v) => (docker.pids_limit = toNumberInput(v, 0))" />
                <FieldDescription class="sandbox-field__help">{{ $t('settings.sandbox.dockerPidsLimitHelp') }}</FieldDescription>
              </Field>
            </template>
            <Field class="sandbox-field">
              <FieldLabel class="sandbox-field__label">{{ $t('settings.sandbox.defaultTimeout') }}</FieldLabel>
              <Input type="number" :model-value="defaultTimeoutSec" :min="0" placeholder="60"
                @update:model-value="(v) => (defaultTimeoutSec = toNumberInput(v, 0))" />
              <FieldDescription class="sandbox-field__help">{{ $t('settings.sandbox.defaultTimeoutHelp') }}</FieldDescription>
            </Field>
            <Field class="sandbox-field">
              <FieldLabel class="sandbox-field__label">{{ $t('settings.sandbox.terminalIdleDisconnect') }}</FieldLabel>
              <Input type="number" :model-value="terminalIdleDisconnectSec" :min="0" :max="86400" placeholder="900"
                @update:model-value="(v) => (terminalIdleDisconnectSec = toNumberInput(v, 0, 86400))" />
              <FieldDescription class="sandbox-field__help">{{ $t('settings.sandbox.terminalIdleDisconnectHelp') }}</FieldDescription>
            </Field>
          </div>
        </div>
      </section>

      <section v-if="currentStepKey === 'runtime'" class="setting-drawer__section">
        <h4 class="setting-drawer__section-title">{{ $t('settings.sandbox.sectionNetwork') }}</h4>
        <p class="section-help section-help--under-title">
          {{ $t('settings.sandbox.networkHint') }}
        </p>

        <template v-if="backend !== 'docker'">
          <Field class="sandbox-field">
            <FieldLabel class="sandbox-field__label">{{ $t('settings.sandbox.egressDefault') }}</FieldLabel>
            <RadioGroup :model-value="denyEgressByDefault ? 'deny' : 'allow'" class="radio-row"
              :aria-label="$t('settings.sandbox.egressDefault')"
              @update:model-value="(v) => (denyEgressByDefault = v === 'deny')">
              <Label class="radio-option">
                <RadioGroupItem value="allow" />
                {{ $t('settings.sandbox.egressAllowAll') }}
              </Label>
              <Label class="radio-option">
                <RadioGroupItem value="deny" />
                {{ $t('settings.sandbox.egressDenyAll') }}
              </Label>
            </RadioGroup>
            <FieldDescription class="sandbox-field__help">{{ $t('settings.sandbox.egressPrecedence') }}</FieldDescription>
          </Field>
        </template>

        <template v-if="backend === 'docker'">
          <Field class="sandbox-field">
            <FieldLabel class="sandbox-field__label">{{ $t('settings.sandbox.dockerNetworkMode') }}</FieldLabel>
            <GsSelect
              :model-value="docker.network_mode"
              :options="dockerNetworkOptions"
              :placeholder="$t('settings.sandbox.dockerNetworkBridge')"
              :aria-label="$t('settings.sandbox.dockerNetworkMode')"
              clearable
              @update:model-value="(v) => (docker.network_mode = v ? String(v) : undefined)"
            />
            <FieldDescription class="sandbox-field__help">{{ $t('settings.sandbox.dockerNetworkModeHelp') }}</FieldDescription>
          </Field>
        </template>

        <template v-else>
          <div class="net-list">
            <div class="section-title-row">
              <span class="net-list__title">{{ $t('settings.sandbox.allowOut') }}</span>
              <Button variant="ghost" size="sm" @click="allowOutRows.push('')">
                <Plus />
                {{ $t('settings.sandbox.addTarget') }}
              </Button>
            </div>
            <div v-for="(_, index) in allowOutRows" :key="`allow-${index}`" class="net-row">
              <Input v-model="allowOutRows[index]"
                :placeholder="$t('settings.sandbox.allowOutPlaceholder')" />
              <Button variant="ghost" size="icon-sm"
                :aria-label="$t('common.delete')" @click="allowOutRows.splice(index, 1)">
                <X />
              </Button>
            </div>
            <p class="section-help">{{ $t('settings.sandbox.allowOutHelp') }}</p>
            <Alert v-if="domainAllowNeedsDenyAll" class="compact-alert is-warning">
              <TriangleAlert />
              <AlertDescription class="compact-alert__message">
                {{ $t('settings.sandbox.domainAllowNeedsDenyAll') }}
              </AlertDescription>
            </Alert>
          </div>

          <div class="net-list">
            <div class="section-title-row">
              <span class="net-list__title">{{ $t('settings.sandbox.denyOut') }}</span>
              <Button variant="ghost" size="sm" @click="denyOutRows.push('')">
                <Plus />
                {{ $t('settings.sandbox.addTarget') }}
              </Button>
            </div>
            <div v-for="(_, index) in denyOutRows" :key="`deny-${index}`" class="net-row">
              <Input v-model="denyOutRows[index]"
                :placeholder="$t('settings.sandbox.denyOutPlaceholder')" />
              <Button variant="ghost" size="icon-sm"
                :aria-label="$t('common.delete')" @click="denyOutRows.splice(index, 1)">
                <X />
              </Button>
            </div>
            <p class="section-help">{{ $t('settings.sandbox.denyOutHelp') }}</p>
          </div>
        </template>

        <div v-if="backend === 'cube'" class="net-list">
          <div class="section-title-row">
            <span class="net-list__title">{{ $t('settings.sandbox.cubeL7Rules') }}</span>
            <Button variant="ghost" size="sm" @click="addCubeRule()">
              <Plus />
              {{ $t('settings.sandbox.addRule') }}
            </Button>
          </div>
          <p class="section-help">{{ $t('settings.sandbox.cubeL7RulesHelp') }}</p>
          <div v-for="(rule, index) in cubeRules" :key="rule.key"
            class="net-rule net-rule--collapsible" :class="{ 'is-open': rule.expanded }">
            <div class="net-rule__bar">
              <button
                type="button"
                class="net-rule__toggle"
                :aria-expanded="rule.expanded"
                :aria-label="rule.expanded
                  ? $t('settings.sandbox.collapseRule')
                  : $t('settings.sandbox.expandRule')"
                @click="rule.expanded = !rule.expanded"
              >
                <component :is="rule.expanded ? ChevronDown : ChevronRight" class="net-rule__icon" />
                <span class="net-rule__name" :class="{ 'is-empty': !rule.name.trim() }">
                  {{ rule.name.trim() || $t('settings.sandbox.ruleUntitled') }}
                </span>
              </button>
              <div class="net-rule__actions">
                <button type="button" class="net-rule__move"
                  :disabled="index === 0"
                  :aria-label="$t('settings.sandbox.moveRuleUp')"
                  @click="moveCubeRule(index, -1)">
                  <ChevronUp class="net-rule__icon" />
                </button>
                <button type="button" class="net-rule__move"
                  :disabled="index === cubeRules.length - 1"
                  :aria-label="$t('settings.sandbox.moveRuleDown')"
                  @click="moveCubeRule(index, 1)">
                  <ChevronDown class="net-rule__icon" />
                </button>
                <button type="button" class="net-rule__remove"
                  :aria-label="$t('common.delete')" @click="cubeRules.splice(index, 1)">
                  <X class="net-rule__icon" />
                </button>
              </div>
            </div>
            <div v-if="rule.expanded" class="net-rule__body">
              <div class="form-grid form-grid--two">
                <Field class="sandbox-field">
                  <FieldLabel class="sandbox-field__label">{{ $t('settings.sandbox.ruleName') }}</FieldLabel>
                  <Input v-model="rule.name" placeholder="allow-payment-api" />
                </Field>
                <Field class="sandbox-field">
                  <FieldLabel class="sandbox-field__label">{{ $t('settings.sandbox.ruleScheme') }}</FieldLabel>
                  <GsSelect
                    :model-value="rule.scheme"
                    :options="ruleSchemeOptions"
                    :aria-label="$t('settings.sandbox.ruleScheme')"
                    clearable
                    @update:model-value="(v) => (rule.scheme = v ? String(v) : undefined)"
                  />
                </Field>
                <Field class="sandbox-field">
                  <FieldLabel class="sandbox-field__label">{{ $t('settings.sandbox.ruleSni') }}</FieldLabel>
                  <Input v-model="rule.sni" placeholder="api.example.com" />
                </Field>
                <Field class="sandbox-field">
                  <FieldLabel class="sandbox-field__label">{{ $t('settings.sandbox.ruleHost') }}</FieldLabel>
                  <Input v-model="rule.host" placeholder="api.example.com" />
                </Field>
                <Field class="sandbox-field">
                  <FieldLabel class="sandbox-field__label">{{ $t('settings.sandbox.ruleMethods') }}</FieldLabel>
                  <Input v-model="rule.methodsText" placeholder="POST, GET" />
                </Field>
                <Field class="sandbox-field">
                  <FieldLabel class="sandbox-field__label">{{ $t('settings.sandbox.rulePath') }}</FieldLabel>
                  <Input v-model="rule.path" placeholder="/v1/*" />
                </Field>
                <Field class="sandbox-field">
                  <FieldLabel class="sandbox-field__label">{{ $t('settings.sandbox.ruleAction') }}</FieldLabel>
                  <GsSelect
                    :model-value="rule.deny"
                    :options="ruleActionOptions"
                    :aria-label="$t('settings.sandbox.ruleAction')"
                    @update:model-value="(v) => (rule.deny = v === true)"
                  />
                </Field>
                <Field class="sandbox-field">
                  <FieldLabel class="sandbox-field__label">{{ $t('settings.sandbox.ruleAudit') }}</FieldLabel>
                  <GsSelect
                    :model-value="rule.audit"
                    :options="ruleAuditOptions"
                    :aria-label="$t('settings.sandbox.ruleAudit')"
                    clearable
                    @update:model-value="(v) => (rule.audit = v ? String(v) : undefined)"
                  />
                </Field>
              </div>
              <div v-if="!rule.deny" class="net-inject">
                <span class="net-list__title">{{ $t('settings.sandbox.ruleInject') }}</span>
                <div v-for="(inject, injectIndex) in rule.inject" :key="`inject-${injectIndex}`"
                  class="net-row net-row--triple">
                  <Input v-model="inject.header" :placeholder="$t('settings.sandbox.headerName')" />
                  <Input v-model="inject.secret" type="password"
                    :placeholder="isStoredNetworkSecretRecoverable(
                      inject,
                      inject.originalRuleName,
                      inject.originalHeader,
                      rule.name,
                      inject.header,
                    )
                      ? $t('settings.sandbox.secretKeepHint')
                      : $t('settings.sandbox.headerValue')" />
                  <Input v-model="inject.format" placeholder="Bearer ${SECRET}" />
                  <Button variant="ghost" size="icon-sm"
                    :aria-label="$t('common.delete')" @click="rule.inject.splice(injectIndex, 1)">
                    <X />
                  </Button>
                </div>
                <Button variant="ghost" size="sm"
                  @click="rule.inject.push({ header: '', secret: '', format: '' })">
                  <Plus />
                  {{ $t('settings.sandbox.addHeader') }}
                </Button>
              </div>
            </div>
          </div>
        </div>

        <div v-if="backend === 'e2b'" class="net-list">
          <div class="section-title-row">
            <span class="net-list__title">{{ $t('settings.sandbox.e2bHostRules') }}</span>
            <Button variant="ghost" size="sm" @click="addE2BHostRule()">
              <Plus />
              {{ $t('settings.sandbox.addRule') }}
            </Button>
          </div>
          <p class="section-help">{{ $t('settings.sandbox.e2bHostRulesHelp') }}</p>
          <div v-for="(rule, index) in e2bHostRules" :key="`e2b-rule-${index}`"
            class="net-rule net-rule--collapsible" :class="{ 'is-open': rule.expanded }">
            <div class="net-rule__bar">
              <button
                type="button"
                class="net-rule__toggle"
                :aria-expanded="rule.expanded"
                :aria-label="rule.expanded
                  ? $t('settings.sandbox.collapseRule')
                  : $t('settings.sandbox.expandRule')"
                @click="rule.expanded = !rule.expanded"
              >
                <component :is="rule.expanded ? ChevronDown : ChevronRight" class="net-rule__icon" />
                <span class="net-rule__name" :class="{ 'is-empty': !rule.host.trim() }">
                  {{ rule.host.trim() || $t('settings.sandbox.ruleUntitled') }}
                </span>
              </button>
              <button type="button" class="net-rule__remove"
                :aria-label="$t('common.delete')" @click="e2bHostRules.splice(index, 1)">
                <X class="net-rule__icon" />
              </button>
            </div>
            <div v-if="rule.expanded" class="net-rule__body">
              <Field class="sandbox-field">
                <FieldLabel class="sandbox-field__label">{{ $t('settings.sandbox.ruleHost') }}</FieldLabel>
                <Input v-model="rule.host" placeholder="api.example.com" />
              </Field>
              <div v-for="(header, headerIndex) in rule.headers" :key="`header-${headerIndex}`"
                class="net-row net-row--double">
                <Input v-model="header.name" :placeholder="$t('settings.sandbox.headerName')" />
                <Input v-model="header.value" type="password"
                  :placeholder="isStoredNetworkSecretRecoverable(
                    header,
                    header.originalHost,
                    header.originalName,
                    rule.host,
                    header.name,
                  )
                    ? $t('settings.sandbox.secretKeepHint')
                    : $t('settings.sandbox.headerValue')" />
                <Button variant="ghost" size="icon-sm"
                  :aria-label="$t('common.delete')" @click="rule.headers.splice(headerIndex, 1)">
                  <X />
                </Button>
              </div>
              <Button variant="ghost" size="sm"
                @click="rule.headers.push({ name: '', value: '' })">
                <Plus />
                {{ $t('settings.sandbox.addHeader') }}
              </Button>
            </div>
          </div>
        </div>
      </section>

      <section v-if="currentStepKey === 'runtime'" class="setting-drawer__section">
        <div class="section-title-row">
          <h4 class="setting-drawer__section-title">{{ $t('settings.sandbox.sectionEnvironment') }}</h4>
          <Button variant="ghost" size="sm" @click="envRows.push({ key: '', value: '' })">
            <Plus />
            {{ $t('settings.sandbox.addRow') }}
          </Button>
        </div>
        <p class="section-help section-help--under-title">{{ $t('settings.sandbox.envVarsHint') }}</p>
        <div v-if="envRows.length" class="env-rows">
          <div v-for="(row, index) in envRows" :key="index" class="env-row">
            <Input v-model="row.key" :placeholder="$t('settings.sandbox.envKey')" class="env-key" />
            <Input v-model="row.value" type="password"
              :placeholder="row.stored ? $t('settings.sandbox.secretKeepHint') : $t('settings.sandbox.envValue')"
              class="env-value" />
            <Button variant="ghost" size="icon-sm" :aria-label="$t('common.delete')"
              @click="envRows.splice(index, 1)">
              <X />
            </Button>
          </div>
        </div>
        <div v-else class="env-empty">{{ $t('settings.sandbox.noEnvVars') }}</div>
      </section>

      <section v-if="currentStepKey === 'runtime' && allocationMode === 'session'" class="setting-drawer__section">
        <h4 class="setting-drawer__section-title">{{ $t('settings.sandbox.skillRollout') }}</h4>
        <p class="section-help section-help--under-title">{{ $t('settings.sandbox.skillRolloutHint') }}</p>
        <RadioGroup :model-value="skillRollout" class="skill-rollout-group"
          :aria-label="$t('settings.sandbox.skillRollout')"
          @update:model-value="(v) => (skillRollout = v === 'new_session' ? 'new_session' : 'next_turn')">
          <Label class="radio-option">
            <RadioGroupItem value="next_turn" />
            {{ $t('settings.sandbox.skillRolloutNextTurn') }}
          </Label>
          <Label class="radio-option">
            <RadioGroupItem value="new_session" />
            {{ $t('settings.sandbox.skillRolloutNewSession') }}
          </Label>
        </RadioGroup>
      </section>

      <section v-if="currentStepKey === 'runtime'" class="setting-drawer__section">
        <h4 class="setting-drawer__section-title">{{ $t('settings.sandbox.allocationMode') }}</h4>
        <p class="section-help section-help--under-title">{{ $t('settings.sandbox.allocationModeHint') }}</p>
        <RadioGroup :model-value="allocationMode" class="allocation-mode-group"
          :aria-label="$t('settings.sandbox.allocationMode')"
          @update:model-value="(v) => (allocationMode = v === 'user' ? 'user' : 'session')">
          <Label class="radio-option">
            <RadioGroupItem value="session" />
            {{ $t('settings.sandbox.allocationModeSession') }}
          </Label>
          <Label class="radio-option">
            <RadioGroupItem value="user" :disabled="!userAllocationSupported && allocationMode !== 'user'" />
            {{ $t('settings.sandbox.allocationModeUser') }}
          </Label>
        </RadioGroup>
        <p v-if="!userAllocationSupported" class="section-help">{{ $t('settings.sandbox.allocationModeUnavailable') }}</p>
        <template v-if="allocationMode === 'user'">
          <div ref="userAllocationPanelRef">
          <Field class="sandbox-field">
            <FieldLabel class="sandbox-field__label">{{ $t('settings.sandbox.userSandboxRetentionDays') }}</FieldLabel>
            <Input type="number" :model-value="userSandboxRetentionDays" :min="1" :max="90" :step="1"
              @update:model-value="(v) => (userSandboxRetentionDays = toNumberInput(v, 1, 90))" />
          </Field>
          <p class="section-help">{{ $t('settings.sandbox.userSandboxRetentionHint') }}</p>
          </div>
        </template>
      </section>
    </div>

    <div
      v-if="checkResult && showCheckResult"
      ref="checkResultRef"
      class="check-result"
    >
      <p :class="['check-result__title', checkResult.ok ? 'is-success' : 'is-error']">
        <component :is="checkResult.ok ? CircleCheckBig : CircleX" class="check-icon" />
        {{ checkResult.ok ? $t('settings.sandbox.checkPassed') : $t('settings.sandbox.checkFailed') }}
      </p>
      <p class="check-result__subtitle">{{ checkScopeHint }}</p>
      <ul class="check-list">
        <li v-for="item in reportedChecks" :key="item.name" class="check-item">
          <component :is="item.ok === true ? CircleCheckBig
            : item.ok === false ? CircleX : CircleMinus"
            :class="['check-icon', item.ok === true ? 'ok' : item.ok === false ? 'err' : 'skip']" />
          <span class="check-name">{{ checkLabel(item.name) }}</span>
          <span v-if="item.latency_ms" class="check-latency">{{ item.latency_ms }} ms</span>
          <span v-if="checkDetail(item)" class="check-message">{{ checkDetail(item) }}</span>
        </li>
      </ul>
      <p v-if="pendingCheckNames.length" class="check-result__hint">
        {{ $t('settings.sandbox.checkPendingHint', { names: pendingCheckNames.join('、') }) }}
      </p>
    </div>

  </SettingDrawer>
</template>

<script setup lang="ts">
import { computed, nextTick, onUnmounted, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { toast } from 'vue-sonner'
import {
  Check,
  ChevronDown,
  ChevronRight,
  ChevronUp,
  CircleCheckBig,
  CircleMinus,
  CircleX,
  Info,
  Link as LinkIcon,
  Plus,
  RefreshCw,
  TriangleAlert,
  X,
} from '@lucide/vue'
import SettingDrawer from '@/components/settings/SettingDrawer.vue'
import SandboxBackendBadge from '@/components/settings/SandboxBackendBadge.vue'
import GsConfirm from '@/components/gs/GsConfirm.vue'
import GsSelect from '@/components/gs/GsSelect.vue'
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Field, FieldDescription, FieldError, FieldLabel } from '@/components/ui/field'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Spinner } from '@/components/ui/spinner'
import { Switch } from '@/components/ui/switch'
import {
  TagsInput,
  TagsInputInput,
  TagsInputItem,
  TagsInputItemDelete,
  TagsInputItemText,
} from '@/components/ui/tags-input'
import { tagVariant } from '@/lib/tagVariant'
import { useDeploymentCapabilitiesStore } from '@/stores/deploymentCapabilities'
import { docsUrl } from '@/utils/docsUrl'
import {
  checkSandboxConfig,
  createSandboxConfig,
  parseSandboxConflict,
  updateSandboxConfigById,
  querySandboxTemplates,
  listConfigSkills,
  type SandboxCheckItem,
  type SandboxCheckResult,
  type SandboxConfig,
  type SandboxConfigRecord,
  type SandboxConflict,
  type SandboxCubeConfig,
  type SandboxE2BConfig,
  type SandboxDockerConfig,
  type SandboxNetworkPolicy,
  type SandboxTemplate,
  isNamedSandboxBackend,
  NAMED_SANDBOX_BACKEND_TYPES,
} from '@/api/system'

type SandboxStepKey = 'connection' | 'template' | 'runtime'

const props = defineProps<{
  visible: boolean
  record: SandboxConfigRecord | null
  presetType?: string
}>()

const emit = defineEmits<{
  (e: 'update:visible', value: boolean): void
  (e: 'saved'): void
}>()

const { t } = useI18n()
const deploymentCapabilities = useDeploymentCapabilitiesStore()
const dockerBackendEnabled = computed(() =>
  deploymentCapabilities.isSupported('settings.sandbox.docker'),
)
// isSupported reads isDeploymentCapabilitySupported with the loaded map.
// User allocation fails closed until the deployment reports it as supported.
const userAllocationSupported = computed(() =>
  deploymentCapabilities.isSupported('settings.sandbox.user_allocation'),
)

// The backend echoes stored secrets as this placeholder. It never leaves the
// form as visible text: inputs stay empty and say "configured", and the
// placeholder is only re-attached on submit so the stored value survives.
const secretPlaceholder = '***'
const isMaskedSecret = (value?: string) => value === secretPlaceholder

// Mirrors DefaultDockerImage on the server, including why it tracks main
// instead of latest: the latest tag still carries an image whose /workspace
// the sandbox account cannot write.
const defaultDockerImage = 'wechatopenai/weknora-sandbox:main'

const clusterGuideUrl = docsUrl('sandboxDeployment')
const e2bApiKeysUrl = 'https://e2b.dev/dashboard?tab=keys'

const backendOptions = computed(() => {
  const types = [...NAMED_SANDBOX_BACKEND_TYPES]
  if (dockerBackendEnabled.value || backend.value === 'docker') return types
  return types.filter((type) => type !== 'docker')
})

const saving = ref(false)
const checking = ref(false)
const checkResult = ref<SandboxCheckResult | null>(null)
// Distinguishes "run the deep probes" from "run them again" on the panel button.
const lastCheckWasDeep = ref(false)
const conflict = ref<SandboxConflict | null>(null)
const conflictAlertRef = ref<HTMLElement | null>(null)
const checkResultRef = ref<HTMLElement | null>(null)
const nameError = ref('')

const name = ref('')
const description = ref('')
const backend = ref('')
// undefined rather than 0 so the input renders empty and shows its placeholder,
// matching the HTTP timeout / TTL fields. A literal 0 would read as a real value.
const defaultTimeoutSec = ref<number | undefined>(undefined)
const terminalIdleDisconnectSec = ref<number | undefined>(undefined)
const allowPrivateEndpoints = ref(false)
const cube = reactive<SandboxCubeConfig>({})
const e2b = reactive<SandboxE2BConfig>({})
const docker = reactive<SandboxDockerConfig>({})
// Tracks which secrets the tenant already has stored, so an empty input can
// mean "keep the saved key" instead of "no key configured".
const storedSecrets = reactive({ cube: false, e2b: false })
const envRows = ref<{ key: string; value: string; stored?: boolean }[]>([])
const skillRollout = ref<'next_turn' | 'new_session'>('next_turn')
const allocationMode = ref<'session' | 'user'>('session')
const userAllocationPanelRef = ref<HTMLElement | null>(null)

// The retention field is rendered below the fold. Selecting shared mode
// grows the form; without a scroll the admin can save and never see it.
watch(allocationMode, (mode, previous) => {
  if (mode !== 'user' || previous === 'user') return
  void nextTick(() => {
    requestAnimationFrame(() => {
      userAllocationPanelRef.value?.scrollIntoView({ behavior: 'smooth', block: 'end', inline: 'nearest' })
    })
  })
})
const userSandboxRetentionDays = ref<number | undefined>(7)
// Both defaults are the zero value on the server too: egress allowed, inbound
// requiring the per-sandbox credential. Inbound is not editable in this form.
const denyEgressByDefault = ref(false)
const allowOutRows = ref<string[]>([])
const denyOutRows = ref<string[]>([])

type CubeRuleForm = {
  key: string
  name: string
  scheme?: string
  sni?: string
  host?: string
  methodsText: string
  path?: string
  deny: boolean
  audit?: string
  expanded: boolean
  inject: {
    header: string
    secret: string
    format: string
    stored?: boolean
    originalRuleName?: string
    originalHeader?: string
  }[]
}
type E2BRuleForm = {
  host: string
  expanded: boolean
  headers: {
    name: string
    value: string
    stored?: boolean
    originalHost?: string
    originalName?: string
  }[]
}
const cubeRules = ref<CubeRuleForm[]>([])
const e2bHostRules = ref<E2BRuleForm[]>([])
let cubeRuleKeySeq = 0

function newCubeRuleKey(): string {
  cubeRuleKeySeq += 1
  return `cube-rule-${cubeRuleKeySeq}`
}

function isStoredNetworkSecretRecoverable(
  row: { stored?: boolean },
  originalParentIdentity: string | undefined,
  originalChildIdentity: string | undefined,
  currentParentIdentity: string,
  currentChildIdentity: string,
): boolean {
  return row.stored === true
    && originalParentIdentity === currentParentIdentity.trim()
    && originalChildIdentity === currentChildIdentity.trim()
}

function addCubeRule() {
  for (const rule of cubeRules.value) rule.expanded = false
  cubeRules.value.push({
    key: newCubeRuleKey(),
    name: '', scheme: 'https', sni: '', host: '',
    methodsText: '', path: '', deny: false, audit: '', expanded: true, inject: [],
  })
}

function moveCubeRule(index: number, delta: number) {
  const next = index + delta
  if (next < 0 || next >= cubeRules.value.length) return
  const [row] = cubeRules.value.splice(index, 1)
  cubeRules.value.splice(next, 0, row)
}

function addE2BHostRule() {
  for (const rule of e2bHostRules.value) rule.expanded = false
  e2bHostRules.value.push({ host: '', expanded: true, headers: [] })
}

// Both providers refuse a domain allow-list without a deny-all fallback, and
// for a good reason: destinations never resolved through the sandbox's DNS
// stay reachable, so the list would be decorative. Warn here rather than
// letting the save round-trip fail.
const domainAllowNeedsDenyAll = computed(() => {
  if (denyEgressByDefault.value) return false
  if (denyOutRows.value.some((row) => denyOutRowCoversAllIPv4(row))) return false
  return allowOutRows.value.some((row) => {
    const value = row.trim()
    if (!value) return false
    return !/^[0-9./]+$/.test(value)
  })
})

// Mirrors types.DenyOutCoversAllIPv4: net.ParseCIDR collapses any IPv4 /0
// onto 0.0.0.0/0, so 1.2.3.4/0 is a real deny-all, not a false warning.
function denyOutRowCoversAllIPv4(row: string): boolean {
  const value = row.trim()
  if (value === '0.0.0.0/0') return true
  return /^\d{1,3}(?:\.\d{1,3}){3}\/0$/.test(value)
}
const inFlightFromSkills = ref(false)
const templates = ref<SandboxTemplate[]>([])
const templatesLoading = ref(false)
const templatesLoaded = ref(false)
const templatesError = ref('')
const wizardStep = ref(0)
let templatePollTimer: ReturnType<typeof setTimeout> | undefined

// Remote backends additionally expose a template catalog and control-plane
// settings. Cube, E2B and Docker still share the same save/check API.
const isRemoteBackend = computed(() => backend.value === 'cube' || backend.value === 'e2b')
const hasImageCatalog = computed(() => isRemoteBackend.value || backend.value === 'docker')
const currentTemplateId = computed(() => (
  backend.value === 'cube' ? cube.template_id : backend.value === 'e2b' ? e2b.template_id : ''
)?.trim() || '')
const selectedTemplate = computed(() => templates.value.find((item) => item.id === currentTemplateId.value))
const clusterStandardTemplate = computed(() => templates.value.find((item) => item.standard && item.id))
const clusterDesktopTemplate = computed(() => templates.value.find((item) => item.desktop && item.id))
const canCreateStandard = computed(() => (
  isRemoteBackend.value && templatesLoaded.value && !clusterStandardTemplate.value && !retargetFrozen.value
))
const canCreateDesktop = computed(() => (
  isRemoteBackend.value && templatesLoaded.value && !clusterDesktopTemplate.value && !retargetFrozen.value
))
const wizardSteps = computed<Array<{ key: SandboxStepKey; title: string }>>(() => {
  const steps: Array<{ key: SandboxStepKey; title: string }> = [
    { key: 'connection', title: t('settings.sandbox.stepConnection') },
  ]
  if (isRemoteBackend.value) {
    steps.push({ key: 'template', title: t('settings.sandbox.stepTemplate') })
  }
  steps.push({ key: 'runtime', title: t('settings.sandbox.stepRuntime') })
  return steps
})
const currentStepKey = computed<SandboxStepKey>(() => wizardSteps.value[wizardStep.value]?.key || 'connection')
const stepDescription = computed(() => t(`settings.sandbox.stepDescriptions.${currentStepKey.value}`))
const primaryText = computed(() => {
  if (currentStepKey.value === 'connection') return t('settings.sandbox.connectAndContinue')
  if (currentStepKey.value === 'template') return t('common.next')
  return t('common.save')
})
// Deep check needs the fields that actually get probed. Docker collects
// the image on the connection step; Cube/E2B still have an empty template_id
// there, so the action waits until the template step.
const canDeepCheck = computed(() => {
  if (backend.value === 'docker' && !dockerBackendEnabled.value) return false
  if (currentStepKey.value === 'template') return true
  return currentStepKey.value === 'connection' && !isRemoteBackend.value
})
const showCheckResult = computed(() => canDeepCheck.value)
const primaryDisabled = computed(() => (
  (backend.value === 'docker' && !dockerBackendEnabled.value)
  || (
    currentStepKey.value === 'template'
    && (!selectedTemplate.value || !isTemplateSelectable(selectedTemplate.value))
  )
))

// savedRecord is the config this drawer is editing, including one it just
// created: a second press of save must update that config rather than create
// another one if the admin walks back through the wizard before closing.
const savedRecord = ref<SandboxConfigRecord | null>(null)
const effectiveRecord = computed(() => savedRecord.value || props.record)
const hasSkillSnapshot = computed(() => (
  Boolean(effectiveRecord.value?.config?.skill_image?.snapshot_id?.trim())
))
const hasInFlightSkill = computed(() => inFlightFromSkills.value)
const retargetFrozen = computed(() => hasSkillSnapshot.value || hasInFlightSkill.value)

// Jumping is what separates editing from creating. A config that does not exist
// yet has to be built in order — its connection has to check out before there
// are templates to choose from. Once it exists, every step is just a page of
// its settings, so all of them open directly; steps already visited stay
// clickable during creation so the rail works as a way back.
function canJumpTo(index: number): boolean {
  if (index === wizardStep.value) return false
  return Boolean(effectiveRecord.value) || index < wizardStep.value
}

function goToStep(index: number) {
  if (!canJumpTo(index)) return
  wizardStep.value = index
  if (currentStepKey.value !== 'template') {
    stopTemplatePolling()
    return
  }
  // Landing on the template step without having passed through the connection
  // step still has to ask the cluster what it offers; a step already loaded
  // just resumes its poll, as walking back through it always has.
  if (templatesLoaded.value) scheduleTemplatePolling()
  else void loadTemplates()
}
const hasPendingTemplates = computed(() => templates.value.some(isTemplatePending))

const backendLabel = (value: string) => t(`settings.sandbox.backends.${value}`)
const checkLabel = (probe: string) => t(`settings.sandbox.checks.${probe}`, probe)

// Probes deferred to the opt-in deep check are expected, not a problem, so they
// are pulled out of the result list and explained once.
const PENDING_SKIP_REASON = 'needs_deep_check'

const reportedChecks = computed(() => (checkResult.value?.checks || []).filter(
  (item) => item.ok !== null || item.reason !== PENDING_SKIP_REASON,
))

const pendingCheckNames = computed(() => (checkResult.value?.checks || [])
  .filter((item) => item.ok === null && item.reason === PENDING_SKIP_REASON)
  .map((item) => checkLabel(item.name)))

const EGRESS_RESTRICTED_REASON = 'egress_restricted_by_policy'
const egressRestrictedByPolicy = computed(() => (checkResult.value?.checks || []).some(
  (item) => item.reason === EGRESS_RESTRICTED_REASON,
))

// Says which layer the verdict covers, so "检测通过" is not read as "everything
// works" after a connection-only probe, or after egress was skipped because
// the config denies outbound access by policy.
const checkScopeHint = computed(() => {
  if (pendingCheckNames.value.length) return t('settings.sandbox.checkScopeConnection')
  if (egressRestrictedByPolicy.value) return t('settings.sandbox.checkScopePolicyRestricted')
  return t('settings.sandbox.checkScopeFull')
})

function checkDetail(item: SandboxCheckItem): string {
  if (item.message) return item.message
  if (!item.reason) return ''
  return t(`settings.sandbox.skipReasons.${item.reason}`, item.reason)
}
const secretInputPlaceholder = (target: 'cube' | 'e2b') => (
  storedSecrets[target] ? t('settings.sandbox.secretKeepHint') : t('settings.sandbox.apiKeyPlaceholder')
)

// Number inputs hand back strings. An emptied field means "use the default",
// so it maps to undefined (the payload drops it) rather than to 0 or to "".
// Out-of-range values are clamped the way the old numeric input did.
function toNumberInput(value: string | number, min?: number, max?: number): number | undefined {
  if (value === '' || value === null || value === undefined) return undefined
  let n = typeof value === 'number' ? value : Number(value)
  if (!Number.isFinite(n)) return undefined
  if (min !== undefined && n < min) n = min
  if (max !== undefined && n > max) n = max
  return n
}

function onDnsServersChange(values: unknown[]) {
  cube.dns_servers = values.map((value) => String(value).trim()).filter(Boolean)
  invalidateConnection()
}

const dockerNetworkOptions = computed(() => [
  { value: 'bridge', label: t('settings.sandbox.dockerNetworkBridge') },
  { value: 'none', label: t('settings.sandbox.dockerNetworkNone') },
])
const ruleSchemeOptions = [
  { value: 'https', label: 'https' },
  { value: 'http', label: 'http' },
]
const ruleActionOptions = computed(() => [
  { value: false, label: t('settings.sandbox.ruleAllow') },
  { value: true, label: t('settings.sandbox.ruleDeny') },
])
const ruleAuditOptions = [
  { value: 'metadata', label: 'metadata' },
  { value: 'full', label: 'full' },
  { value: 'none', label: 'none' },
]

// Mirrors sandbox.MissingRequiredFields on the server. Duplicated on purpose:
// the server stays the authority, this only spares the admin a round-trip and
// points at the offending input instead of showing one combined message.
const REQUIRED_FIELDS: Record<string, string[]> = {
  cube: ['api_url', 'proxy_url', 'sandbox_domain', 'template_id'],
  e2b: ['api_key', 'template_id'],
  docker: ['image'],
}

const fieldErrors = ref<Record<string, string>>({})

const fieldStatus = (field: string) => (fieldErrors.value[field] ? 'error' : undefined)
const fieldTip = (field: string) => fieldErrors.value[field] || undefined

const requiredLabel = (labelKey: string) => `${t(`settings.sandbox.${labelKey}`)} *`

// Clearing on input rather than re-validating keeps the error from flickering
// back while the admin is still halfway through typing a URL.
function onFieldInput(field: string) {
  delete fieldErrors.value[field]
  invalidateCheck()
}

function onConnectionInput(field: string) {
  delete fieldErrors.value[field]
  invalidateConnection()
}

// Snapshot of the active backend block as it will be submitted, so a secret the
// admin left blank on purpose still counts as filled in.
function submittedBackendValues(): Record<string, unknown> {
  if (backend.value === 'cube') return withStoredSecret({ ...cube }, storedSecrets.cube)
  if (backend.value === 'e2b') return withStoredSecret({ ...e2b }, storedSecrets.e2b)
  return { ...docker }
}

function validateRequiredFields(includeTemplate = true): boolean {
  const required = (REQUIRED_FIELDS[backend.value] || []).filter((field) => includeTemplate || field !== 'template_id')
  const values = submittedBackendValues()
  const errors: Record<string, string> = {}
  for (const field of required) {
    const value = values[field]
    if (typeof value !== 'string' || value.trim() === '') {
      errors[field] = t('settings.sandbox.fieldRequired')
    }
  }
  fieldErrors.value = errors
  return Object.keys(errors).length === 0
}

const affectedSessionCount = computed(() => conflict.value?.inventory?.session_ids?.length || 0)

function defaultBackendType(): string {
  const fromRecord = props.record?.config?.sandbox_type || props.presetType || ''
  if (isNamedSandboxBackend(fromRecord)) return fromRecord
  return 'cube'
}

function reset() {
  stopTemplatePolling()
  const cfg: SandboxConfig = props.record?.config || {}
  name.value = props.record?.name || ''
  description.value = props.record?.description || ''
  backend.value = isNamedSandboxBackend(cfg.sandbox_type || '')
    ? cfg.sandbox_type!
    : defaultBackendType()
  defaultTimeoutSec.value = cfg.default_timeout_sec || undefined
  terminalIdleDisconnectSec.value = cfg.terminal_idle_disconnect_sec || undefined
  allowPrivateEndpoints.value = cfg.allow_private_endpoints === true
  // Replace rather than merge: a reused reactive object would otherwise carry
  // the previously edited config's fields into the next one opened.
  Object.keys(cube).forEach((key) => delete (cube as Record<string, unknown>)[key])
  Object.keys(e2b).forEach((key) => delete (e2b as Record<string, unknown>)[key])
  Object.keys(docker).forEach((key) => delete (docker as Record<string, unknown>)[key])
  Object.assign(cube, cfg.cube || {})
  Object.assign(e2b, cfg.e2b || {})
  Object.assign(docker, cfg.docker || {})
  if (!Array.isArray(cube.dns_servers)) cube.dns_servers = []
  if (backend.value === 'docker' && !docker.image) {
    docker.image = defaultDockerImage
  }
  storedSecrets.cube = isMaskedSecret(cube.api_key)
  storedSecrets.e2b = isMaskedSecret(e2b.api_key)
  if (storedSecrets.cube) cube.api_key = ''
  if (storedSecrets.e2b) e2b.api_key = ''
  envRows.value = Object.entries(cfg.env_vars || {}).map(([key, value]) => (
    isMaskedSecret(value) ? { key, value: '', stored: true } : { key, value }
  ))
  skillRollout.value = cfg.skill_rollout === 'new_session' ? 'new_session' : 'next_turn'
  allocationMode.value = cfg.allocation_mode === 'user' ? 'user' : 'session'
  // Stored 0 means "use the default". The merge treats 0 as omitted, so the
  // editor shows and sends 7 when the admin wants that default.
  userSandboxRetentionDays.value = cfg.user_sandbox_empty_retention_days || 7
  const net = cfg.network || {}
  denyEgressByDefault.value = net.deny_egress_by_default === true
  allowOutRows.value = [...(net.allow_out || [])]
  denyOutRows.value = [...(net.deny_out || [])]
  cubeRules.value = (net.cube_rules || []).map((rule) => ({
    key: newCubeRuleKey(),
    name: rule.name || '',
    scheme: rule.scheme || '',
    sni: rule.sni || '',
    host: rule.host || '',
    methodsText: (rule.methods || []).join(', '),
    path: rule.path || '',
    deny: rule.deny === true,
    audit: rule.audit || '',
    expanded: false,
    inject: (rule.inject || []).map((inject) => ({
      header: inject.header || '',
      // A stored secret arrives masked; keep the input empty and say
      // "configured", exactly like the env var rows do.
      secret: isMaskedSecret(inject.secret) ? '' : (inject.secret || ''),
      format: inject.format || '',
      stored: isMaskedSecret(inject.secret),
      originalRuleName: rule.name?.trim() || '',
      originalHeader: inject.header?.trim() || '',
    })),
  }))
  e2bHostRules.value = (net.e2b_host_rules || []).map((rule) => ({
    host: rule.host || '',
    expanded: false,
    headers: Object.entries(rule.headers || {}).map(([name, value]) => ({
      name,
      value: isMaskedSecret(value) ? '' : value,
      stored: isMaskedSecret(value),
      originalHost: rule.host?.trim() || '',
      originalName: name.trim(),
    })),
  }))
  checkResult.value = null
  conflict.value = null
  nameError.value = ''
  fieldErrors.value = {}
  templates.value = []
  templatesLoaded.value = false
  templatesError.value = ''
  savedRecord.value = null
  wizardStep.value = 0
}

function selectBackend(value: string) {
  if (backend.value === value) return
  backend.value = value
  if (value === 'docker' && !docker.image) {
    docker.image = defaultDockerImage
  }
  onBackendChange()
}

async function refreshInFlightSkill() {
  const id = props.record?.id
  if (!id) {
    inFlightFromSkills.value = false
    return
  }
  try {
    const res = await listConfigSkills(id)
    inFlightFromSkills.value = (res?.data || []).some(
      (skill) => skill.status === 'installing' || skill.status === 'removing',
    )
  } catch {
    inFlightFromSkills.value = false
  }
}

watch(() => props.visible, (open) => {
  if (open) {
    void deploymentCapabilities.ensureLoaded()
    reset()
    void refreshInFlightSkill()
  } else {
    stopTemplatePolling()
    inFlightFromSkills.value = false
  }
})

function connectionReady(): boolean {
  if (!isRemoteBackend.value) return true
  const required = backend.value === 'cube'
    ? ['api_url', 'proxy_url', 'sandbox_domain']
    : ['api_key']
  const values = submittedBackendValues()
  const errors: Record<string, string> = {}
  for (const field of required) {
    if (typeof values[field] !== 'string' || String(values[field]).trim() === '') {
      errors[field] = t('settings.sandbox.fieldRequired')
    }
  }
  fieldErrors.value = { ...fieldErrors.value, ...errors }
  return Object.keys(errors).length === 0
}

function selectTemplate(value: string | number) {
  if (backend.value === 'cube') cube.template_id = String(value)
  else e2b.template_id = String(value)
  onFieldInput('template_id')
}

function clearTemplateSelection() {
  if (backend.value === 'cube') cube.template_id = ''
  if (backend.value === 'e2b') e2b.template_id = ''
  delete fieldErrors.value.template_id
}

function onTemplateCardClick(item: SandboxTemplate) {
  if (retargetFrozen.value && item.id !== currentTemplateId.value) return
  if (!isTemplateSelectable(item)) return
  selectTemplate(item.id)
}

function canRebuildTemplate(item: SandboxTemplate): boolean {
  return Boolean((item.standard || item.desktop) && item.id) && !isTemplatePending(item) && !retargetFrozen.value
}

function templateDisplayName(item: SandboxTemplate): string {
  if (item.standard) return t('settings.sandbox.weknoraStandardTemplate')
  const name = item.name?.trim() || ''
  const id = item.id?.trim() || ''
  if (!name || name === id) return t('settings.sandbox.templateUnnamed')
  return name
}

function formatTemplateTime(value?: string): string {
  const raw = value?.trim()
  if (!raw) return ''
  const ms = Date.parse(raw)
  if (Number.isNaN(ms)) return raw
  return new Date(ms).toLocaleString()
}

function templateFieldRows(item: SandboxTemplate): Array<{ key: string; label: string; value: string; mono?: boolean }> {
  const rows: Array<{ key: string; label: string; value: string; mono?: boolean }> = []
  const image = item.image?.trim()
  if (image) {
    rows.push({ key: 'image', label: t('settings.sandbox.templateFieldImage'), value: image, mono: true })
  }
  const version = item.version?.trim()
  if (version) {
    rows.push({ key: 'version', label: t('settings.sandbox.templateFieldVersion'), value: version })
  }
  const id = item.id?.trim()
  if (id) {
    rows.push({ key: 'id', label: t('settings.sandbox.templateFieldId'), value: id, mono: true })
  }
  const created = formatTemplateTime(item.created_at)
  if (created) {
    rows.push({ key: 'created', label: t('settings.sandbox.templateFieldCreated'), value: created })
  }
  const instanceType = item.instance_type?.trim()
  if (instanceType) {
    rows.push({ key: 'instance', label: t('settings.sandbox.templateFieldInstance'), value: instanceType })
  }
  const networkType = item.network_type?.trim()
  if (networkType) {
    rows.push({ key: 'network', label: t('settings.sandbox.templateFieldNetwork'), value: networkType })
  }
  if (item.allow_internet_access === true) {
    rows.push({
      key: 'internet',
      label: t('settings.sandbox.templateFieldInternet'),
      value: t('settings.sandbox.templateInternetOn'),
    })
  } else if (item.allow_internet_access === false) {
    rows.push({
      key: 'internet',
      label: t('settings.sandbox.templateFieldInternet'),
      value: t('settings.sandbox.templateInternetOff'),
    })
  }
  return rows
}

function isTemplateSelectable(item: SandboxTemplate): boolean {
  const status = item.status?.trim().toLowerCase()
  if (!status) return true
  return ['ready', 'available', 'complete', 'completed', 'success', 'succeeded'].includes(status)
}

function isTemplatePending(item: SandboxTemplate): boolean {
  const status = item.status?.trim().toLowerCase()
  return ['building', 'waiting', 'pending', 'queued', 'processing', 'running'].includes(status || '')
}

// The backend reports this when a template's builds finished without the tag
// sandbox creation resolves, so it can never be spawned as it stands.
function isTemplateUntagged(item: SandboxTemplate): boolean {
  return item.status?.trim().toLowerCase() === 'untagged'
}

function isTemplateFailed(item: SandboxTemplate): boolean {
  const status = item.status?.trim().toLowerCase()
  return ['failed', 'failure', 'error', 'cancelled', 'canceled'].includes(status || '')
}

// A red "failed" badge on its own leaves no way to tell a registry credential
// problem from a node that ran out of disk, so the provider's own message is
// shown verbatim when it sends one.
function templateFailureReason(item: SandboxTemplate): string {
  if (!isTemplateFailed(item)) return ''
  const reason = item.error?.trim()
  return reason ? t('settings.sandbox.templateFailedReason', { reason }) : ''
}

function templateStatusTheme(item: SandboxTemplate): 'success' | 'warning' | 'danger' | 'default' {
  if (isTemplateSelectable(item)) return 'success'
  if (isTemplateUntagged(item)) return 'danger'
  if (isTemplatePending(item)) return 'warning'
  if (isTemplateFailed(item)) return 'danger'
  return 'default'
}

function templateStatusLabel(item: SandboxTemplate): string {
  if (isTemplateSelectable(item)) return t('settings.sandbox.templateStatuses.ready')
  if (isTemplateUntagged(item)) return t('settings.sandbox.templateStatuses.untagged')
  if (isTemplatePending(item)) return t('settings.sandbox.templateStatuses.building')
  if (isTemplateFailed(item)) return t('settings.sandbox.templateStatuses.failed')
  return t('settings.sandbox.templateStatuses.unknown')
}

function stopTemplatePolling() {
  if (templatePollTimer) clearTimeout(templatePollTimer)
  templatePollTimer = undefined
}

function scheduleTemplatePolling() {
  stopTemplatePolling()
  if (!props.visible || currentStepKey.value !== 'template' || !hasPendingTemplates.value) return
  templatePollTimer = setTimeout(() => {
    void loadTemplates({ silent: true })
  }, 3000)
}

async function loadTemplates(opts: {
  ensureStandard?: boolean
  ensureDesktop?: boolean
  silent?: boolean
  replaceStandard?: boolean
  replaceDesktop?: boolean
} = {}): Promise<boolean> {
  if (!hasImageCatalog.value) return true
  if (!connectionReady()) return false
  if (!opts.silent) templatesLoading.value = true
  templatesError.value = ''
  try {
    // Cube/E2B: listing ensures the published CLI image when it is missing.
    // Desktop is opt-in: XFCE images are much heavier, so they are created
    // only when the admin clicks the desktop offer row.
    const ensureFirstParty = isRemoteBackend.value
    const res = await querySandboxTemplates({
      config: collectPayload(),
      config_id: effectiveRecord.value?.id,
      ensure_standard: opts.ensureStandard || (ensureFirstParty && !opts.replaceStandard && !opts.replaceDesktop && !opts.ensureDesktop),
      ensure_desktop: Boolean(opts.ensureDesktop),
      replace_standard: opts.replaceStandard,
      replace_desktop: opts.replaceDesktop,
    })
    templates.value = res.data?.templates || []
    templatesLoaded.value = true
    const standardID = res.data?.standard_template_id
    const desktopID = res.data?.desktop_template_id
    const current = templates.value.find((item) => item.id === currentTemplateId.value)
    if (opts.replaceDesktop && desktopID) {
      selectTemplate(desktopID)
    } else if (opts.replaceStandard && standardID) {
      selectTemplate(standardID)
    } else if (opts.ensureDesktop && desktopID) {
      const next = templates.value.find((item) => item.id === desktopID)
      if (next && (isTemplateSelectable(next) || isTemplatePending(next))) {
        selectTemplate(desktopID)
      }
    } else if (opts.ensureStandard && standardID) {
      const next = templates.value.find((item) => item.id === standardID)
      if (next && (isTemplateSelectable(next) || isTemplatePending(next))) {
        selectTemplate(standardID)
      }
    } else if (
      currentTemplateId.value
      && (!current || (!isTemplateSelectable(current) && !isTemplatePending(current)))
      && !retargetFrozen.value
    ) {
      clearTemplateSelection()
    }
    if (!currentTemplateId.value && !retargetFrozen.value) {
      const firstPartyReady = templates.value.filter((item) => (
        (item.standard || item.desktop) && isTemplateSelectable(item)
      ))
      if (firstPartyReady.length === 1) selectTemplate(firstPartyReady[0].id)
    }
    if (res.data?.provisioned && !opts.silent && (
      opts.replaceDesktop || opts.replaceStandard || opts.ensureStandard || opts.ensureDesktop
    )) {
      toast.info(provisionedTemplateMessage(opts))
    }
    scheduleTemplatePolling()
    return true
  } catch (e: any) {
    templatesError.value = e?.message || t('settings.sandbox.templateLoadFailed')
    return false
  } finally {
    if (!opts.silent) templatesLoading.value = false
  }
}

function provisionedTemplateMessage(opts: {
  ensureStandard?: boolean
  ensureDesktop?: boolean
  replaceStandard?: boolean
  replaceDesktop?: boolean
}): string {
  if (opts.replaceDesktop) return t('settings.sandbox.desktopTemplateReplaced')
  if (opts.ensureDesktop) return t('settings.sandbox.desktopTemplateProvisioning')
  if (opts.replaceStandard) return t('settings.sandbox.standardTemplateReplaced')
  return t('settings.sandbox.standardTemplateProvisioning')
}

function createStandardTemplate() {
  return loadTemplates({ ensureStandard: true })
}

function createDesktopTemplate() {
  return loadTemplates({ ensureDesktop: true })
}

function replaceFirstPartyTemplate(item: SandboxTemplate) {
  if (retargetFrozen.value) return
  if (item.desktop) return loadTemplates({ replaceDesktop: true })
  return loadTemplates({ replaceStandard: true })
}

// Re-attaches the redaction placeholder to a secret the admin left untouched:
// the server reads it as "preserve the stored value".
function withStoredSecret<T extends { api_key?: string }>(block: T, stored: boolean): T {
  if (stored && !block.api_key?.trim()) block.api_key = secretPlaceholder
  return block
}

function collectedDesktopEnabled(): boolean | undefined {
  if (selectedTemplate.value) {
    // Persist false when the CLI card is selected; omitempty on the
    // server would otherwise keep a stale true from a previous desktop save.
    return Boolean(selectedTemplate.value.desktop)
  }
  // Skill snapshots replace template_id with a UUID that is not in the
  // catalog. Keep the stored bit. If the catalog loaded and this ID is
  // simply unmatched, do not keep a stale true that could disagree with
  // template_id.
  if (templatesLoaded.value && !retargetFrozen.value) {
    return false
  }
  return effectiveRecord.value?.config?.desktop_enabled || undefined
}

function collectPayload(): SandboxConfig {
  const envVars: Record<string, string> = {}
  for (const row of envRows.value) {
    const key = row.key.trim()
    if (!key) continue
    envVars[key] = row.stored && row.value === '' ? secretPlaceholder : row.value
  }
  const payload: SandboxConfig = {
    sandbox_type: backend.value,
    default_timeout_sec: defaultTimeoutSec.value || undefined,
    terminal_idle_disconnect_sec: terminalIdleDisconnectSec.value || undefined,
    allow_private_endpoints: allowPrivateEndpoints.value || undefined,
    desktop_enabled: collectedDesktopEnabled(),
    env_vars: envVars,
    skill_rollout: skillRollout.value,
    allocation_mode: allocationMode.value,
    user_sandbox_empty_retention_days:
      allocationMode.value === 'user' ? (userSandboxRetentionDays.value || 7) : undefined,
    network: collectNetworkPolicy(),
  }
  // Send only the selected backend's block so an unused one cannot fail
  // validation (e.g. a stale private URL left in the other tab).
  if (backend.value === 'cube') payload.cube = withStoredSecret({ ...cube }, storedSecrets.cube)
  if (backend.value === 'e2b') payload.e2b = withStoredSecret({ ...e2b }, storedSecrets.e2b)
  if (backend.value === 'docker') payload.docker = { ...docker }
  return payload
}

// Sends the policy as its own block. Empty lists are dropped so a config the
// admin never touched serializes to the same thing as a fresh default.
function collectNetworkPolicy(): SandboxNetworkPolicy {
  const policy: SandboxNetworkPolicy = {}
  // Docker can only honour network_mode on the docker block.
  if (backend.value === 'docker') {
    return policy
  }
  if (denyEgressByDefault.value) policy.deny_egress_by_default = true
  // Inbound stays the zero value: require the per-sandbox credential.

  if (backend.value !== 'docker') {
    const allowOut = allowOutRows.value.map((row) => row.trim()).filter(Boolean)
    const denyOut = denyOutRows.value.map((row) => row.trim()).filter(Boolean)
    if (allowOut.length) policy.allow_out = allowOut
    if (denyOut.length) policy.deny_out = denyOut
  }

  if (backend.value === 'cube' && cubeRules.value.length) {
    policy.cube_rules = cubeRules.value.map((rule) => ({
      name: rule.name.trim(),
      scheme: rule.scheme || undefined,
      sni: rule.sni?.trim() || undefined,
      host: rule.host?.trim() || undefined,
      methods: rule.methodsText
        .split(',')
        .map((method) => method.trim().toUpperCase())
        .filter(Boolean),
      path: rule.path?.trim() || undefined,
      deny: rule.deny || undefined,
      audit: rule.audit || undefined,
      inject: rule.deny
        ? undefined
        : rule.inject
          .filter((inject) => inject.header.trim())
          .map((inject) => ({
            header: inject.header.trim(),
            // Re-attach the placeholder only while the server-side lookup key
            // remains the identity under which this credential was loaded.
            secret: isStoredNetworkSecretRecoverable(
              inject,
              inject.originalRuleName,
              inject.originalHeader,
              rule.name,
              inject.header,
            )
              && inject.secret === ''
              ? secretPlaceholder
              : inject.secret,
            format: inject.format?.trim() || undefined,
          })),
    }))
  }
  if (backend.value === 'e2b' && e2bHostRules.value.length) {
    policy.e2b_host_rules = e2bHostRules.value.map((rule) => {
      const headers: Record<string, string> = {}
      for (const header of rule.headers) {
        const name = header.name.trim()
        if (!name) continue
        headers[name] = isStoredNetworkSecretRecoverable(
          header,
          header.originalHost,
          header.originalName,
          rule.host,
          header.name,
        )
          && header.value === ''
          ? secretPlaceholder
          : header.value
      }
      return { host: rule.host.trim(), headers }
    })
  }
  return policy
}

function close() {
  stopTemplatePolling()
  emit('update:visible', false)
}

function validateName(): boolean {
  if (!name.value.trim()) {
    nameError.value = t('settings.sandbox.configNameRequired')
    return false
  }
  nameError.value = ''
  return true
}

async function handlePrimaryAction() {
  if (backend.value === 'docker' && !dockerBackendEnabled.value) return
  if (currentStepKey.value === 'connection') {
    if (!validateName() || !validateRequiredFields(false)) return
    if (!(await runCheck(false))) return
    if (isRemoteBackend.value) {
      invalidateCheck()
      wizardStep.value += 1
      await loadTemplates()
      return
    }
    // Docker's template is the image typed on this step. Kick a background
    // pull so the first session does not block on a cold registry fetch.
    if (backend.value === 'docker') {
      void loadTemplates({ ensureStandard: true })
    }
    invalidateCheck()
    wizardStep.value += 1
    return
  }
  if (currentStepKey.value === 'template') {
    if (!selectedTemplate.value || !isTemplateSelectable(selectedTemplate.value)) {
      fieldErrors.value.template_id = t('settings.sandbox.templateNotReady')
      return
    }
    stopTemplatePolling()
    wizardStep.value += 1
    return
  }
  await save()
}

function previousStep() {
  if (wizardStep.value <= 0) return
  wizardStep.value -= 1
  if (currentStepKey.value === 'template') scheduleTemplatePolling()
  else stopTemplatePolling()
}

async function save() {
  const trimmed = name.value.trim()
  if (!validateName()) return
  if (!validateRequiredFields()) return
  if (isRemoteBackend.value && selectedTemplate.value && !isTemplateSelectable(selectedTemplate.value)) {
    fieldErrors.value.template_id = t('settings.sandbox.templateNotReady')
    return
  }
  saving.value = true
  conflict.value = null
  try {
    const payload = { name: trimmed, description: description.value, config: collectPayload() }
    const existing = effectiveRecord.value
    const res = existing
      ? await updateSandboxConfigById(existing.id, payload)
      : await createSandboxConfig(payload)
    toast.success(t('common.saveSuccess'))
    // The list behind the drawer refreshes either way, so closing here is only
    // about whether the wizard has anything left to offer.
    emit('saved')
    const saved = res?.data
    if (saved) savedRecord.value = saved
    close()
  } catch (e: any) {
    const refusal = parseSandboxConflict(e)
    if (refusal) {
      // Keep the drawer open with the form intact: the admin has to act
      // elsewhere first, and retyping everything afterwards would be cruel.
      conflict.value = refusal
      await nextTick()
      conflictAlertRef.value?.scrollIntoView({ behavior: 'smooth', block: 'start' })
      return
    }
    toast.error(e?.message || t('settings.sandbox.saveFailed'))
  } finally {
    saving.value = false
  }
}

async function runCheck(deep: boolean): Promise<boolean> {
  // The probe builds a real client, so an incomplete config would come back as
  // a generic client_build failure instead of naming the empty field.
  if (!validateRequiredFields(deep)) return false
  checking.value = true
  checkResult.value = null
  try {
    // config_id lets the backend resolve masked secrets against the stored row,
    // so an edited form can be probed without retyping the API key.
    const res = await checkSandboxConfig({
      config: collectPayload(),
      config_id: effectiveRecord.value?.id,
      deep,
    })
    checkResult.value = res?.data || null
    lastCheckWasDeep.value = deep
    if (checkResult.value) {
      await nextTick()
      checkResultRef.value?.scrollIntoView({ behavior: 'smooth', block: 'start' })
    }
    return checkResult.value?.ok === true
  } catch (e: any) {
    toast.error(e?.message || t('settings.sandbox.checkFailed'))
    return false
  } finally {
    checking.value = false
  }
}

// A result that no longer matches the form is worse than none.
function invalidateCheck() {
  checkResult.value = null
}

function invalidateConnection() {
  stopTemplatePolling()
  invalidateCheck()
  templates.value = []
  templatesLoaded.value = false
  templatesError.value = ''
  clearTemplateSelection()
}

// The two backends require different fields, so carrying errors across a switch
// would flag inputs the admin can no longer even see.
function onBackendChange() {
  fieldErrors.value = {}
  invalidateConnection()
}

onUnmounted(stopTemplatePolling)
</script>

<style scoped>
/*
  A step rail rather than segmented buttons: the connector line carries the
  "these run in order" meaning that boxed segments only implied, and the flat
  background keeps the drawer's first visual weight on the form itself.
*/
.sandbox-steps {
  display: flex;
  align-items: center;
  gap: 8px;
  margin: 0;
}

.sandbox-step {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
  color: color-mix(in srgb, var(--muted-foreground) 70%, transparent);
  transition: color var(--app-motion-fast) ease;
}

/* Only the steps that draw a connector need to absorb the leftover width. */
.sandbox-step:not(:last-child) {
  flex: 1;
}

.sandbox-step.is-active {
  color: var(--primary);
}

.sandbox-step.is-done {
  color: var(--muted-foreground);
}

/*
  Reachable steps render as <button>, so the browser's own control styling has
  to be undone to keep the rail looking identical either way. Only the cursor
  and hover state give the affordance away.
*/
.sandbox-step.is-clickable {
  padding: 0;
  font: inherit;
  text-align: left;
  background: none;
  border: 0;
  cursor: pointer;
}

.sandbox-step.is-clickable:hover:not(.is-active) {
  color: var(--primary);
}

.sandbox-step.is-clickable:focus-visible {
  outline: 2px solid var(--ring);
  outline-offset: 2px;
  border-radius: calc(var(--radius) - 6px);
}

.sandbox-step__marker {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 22px;
  height: 22px;
  flex-shrink: 0;
  border: 1px solid currentColor;
  border-radius: 50%;
  font-size: var(--app-text-xs);
  font-weight: 600;
  line-height: 1;
}

.sandbox-step__check {
  width: 14px;
  height: 14px;
}

.is-active .sandbox-step__marker {
  background: var(--primary);
  border-color: var(--primary);
  color: var(--primary-foreground);
}

.is-done .sandbox-step__marker {
  background: color-mix(in srgb, var(--primary) 12%, transparent);
  border-color: color-mix(in srgb, var(--primary) 35%, transparent);
  color: var(--primary);
}

.sandbox-step__title {
  overflow: hidden;
  font-size: var(--app-text-md);
  font-weight: 500;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.sandbox-step__line {
  flex: 1;
  min-width: 16px;
  height: 1px;
  margin: 0 4px;
  background: var(--border);
}

.is-done .sandbox-step__line {
  background: color-mix(in srgb, var(--primary) 35%, transparent);
}

.sandbox-editor-form {
  min-width: 0;
  max-width: 100%;
  overflow-x: hidden;
}

.sandbox-editor-form :deep(.setting-drawer__section) {
  min-width: 0;
}

/*
  Fields here stack a control with its own hint text and doc link; the
  library's 12px gap between label and control is too airy for this drawer.
*/
.sandbox-field {
  gap: 6px;
  min-width: 0;
}

.sandbox-field__label {
  font-size: var(--app-text-md);
  font-weight: 500;
  line-height: 1.4;
}

.sandbox-field__help,
.sandbox-field__tip {
  margin: 0;
  font-size: var(--app-text-sm);
  line-height: 1.5;
}

.identity-hint {
  margin: 0;
}

/* Alerts carry a tone (warning / info) on top of the neutral library alert. */
.compact-alert {
  padding: 9px 11px;
  border: 1px solid var(--border);
  border-radius: calc(var(--radius) - 3px);
  background: var(--muted);
}

.compact-alert.is-warning {
  border-color: color-mix(in srgb, var(--warning) 35%, var(--border));
  background: color-mix(in srgb, var(--warning) 8%, var(--card));
}

.compact-alert.is-warning > svg {
  color: var(--warning);
}

.compact-alert.is-info {
  border-color: color-mix(in srgb, var(--primary) 25%, var(--border));
  background: color-mix(in srgb, var(--primary) 6%, var(--card));
}

.compact-alert.is-info > svg {
  color: var(--primary);
}

/* The library title clamps to one line; refusal messages must stay whole. */
.compact-alert__title {
  display: block;
  overflow: visible;
  -webkit-line-clamp: unset;
  color: var(--foreground);
  font-size: var(--app-text-sm);
  line-height: 1.5;
}

.compact-alert__message,
.compact-alert__description {
  color: var(--muted-foreground);
  font-size: var(--app-text-sm);
  line-height: 1.5;
}

.private-endpoint-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  padding: 10px 12px;
  border: 1px solid var(--border);
  border-radius: calc(var(--radius) - 4px);
  background: var(--muted);
}

.private-endpoint-row__title {
  margin: 0 0 3px;
  color: var(--foreground);
  font-size: var(--app-text-md);
  font-weight: 600;
}

.form-grid {
  display: grid;
  gap: 12px;
}

.form-grid--two {
  grid-template-columns: repeat(2, minmax(0, 1fr));
}

.backend-select {
  width: 100%;
  font-size: var(--app-text-md);
}

.backend-current {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
}

.backend-current__placeholder {
  color: var(--muted-foreground);
}

/* Two-line options: the badge, the name and a sentence describing the backend. */
.backend-option {
  min-height: 44px;
  padding-top: 6px;
  padding-bottom: 6px;
}

.backend-choice {
  display: flex;
  align-items: center;
  gap: 10px;
  min-width: 0;
  padding: 2px 0;
}

.backend-choice__text {
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
}

.backend-choice__name {
  color: var(--foreground);
  font-size: var(--app-text-md);
  font-weight: 500;
  line-height: 1.4;
}

.backend-choice__desc {
  max-width: 520px;
  color: var(--muted-foreground);
  font-size: var(--app-text-sm);
  line-height: 1.45;
  white-space: normal;
}

.dns-tags {
  position: relative;
  min-height: 36px;
}

.dns-tags__clear {
  margin-left: auto;
}

.section-title-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  min-width: 0;
}

.section-title-row .setting-drawer__section-title {
  margin-bottom: 0;
}

.weknora-template-card {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 12px;
  border: 1px solid var(--border);
  border-radius: calc(var(--radius) - 2px);
  background: var(--muted);
}

.weknora-template-card.is-active {
  border-color: color-mix(in srgb, var(--primary) 45%, var(--border));
  background: color-mix(in srgb, var(--primary) 5%, var(--card));
}

.weknora-template-card__content {
  flex: 1;
  min-width: 0;
}

.weknora-template-card__content p {
  margin: 4px 0 0;
  color: var(--muted-foreground);
  font-size: var(--app-text-sm);
  line-height: 1.5;
}

.weknora-template-card__title-row {
  display: flex;
  align-items: center;
  gap: 8px;
}

.weknora-template-card__title {
  font-size: var(--app-text-md);
  font-weight: 600;
}

.template-loading {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  width: 100%;
  min-height: 88px;
  border: 1px dashed var(--border);
  border-radius: calc(var(--radius) - 2px);
  color: var(--muted-foreground);
  font-size: var(--app-text-sm);
}

.template-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
  width: 100%;
  min-width: 0;
  max-width: 100%;
  overflow-x: hidden;
}

.template-row {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  box-sizing: border-box;
  width: 100%;
  max-width: 100%;
  min-width: 0;
  padding: 10px 12px;
  overflow: hidden;
  border: 1px solid var(--border);
  border-radius: calc(var(--radius) - 2px);
  background: var(--card);
  color: var(--foreground);
  text-align: left;
  cursor: pointer;
  transition: border-color var(--app-motion-fast) ease, box-shadow var(--app-motion-fast) ease;
}

.template-row:hover:not(.is-disabled):not(.template-row--offer) {
  border-color: var(--ring);
}

.template-row.is-active {
  border-color: var(--primary);
}

.template-row:focus-visible {
  outline: 2px solid var(--ring);
  outline-offset: 2px;
}

.template-row.is-disabled {
  cursor: default;
}

.template-row--offer {
  cursor: default;
  border-style: dashed;
}

.template-row__marker {
  flex-shrink: 0;
  width: 14px;
  height: 14px;
  margin-top: 3px;
  box-sizing: border-box;
  border: 1.5px solid var(--input);
  border-radius: 50%;
  background: var(--card);
}

.is-active .template-row__marker {
  border-color: var(--primary);
  box-shadow: inset 0 0 0 3.5px var(--primary);
}

.is-disabled .template-row__marker {
  opacity: 0.45;
}

.template-row__main {
  display: flex;
  flex: 1;
  flex-direction: column;
  gap: 6px;
  min-width: 0;
  max-width: 100%;
}

.template-row__head {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
  max-width: 100%;
}

.template-row__tag {
  flex-shrink: 0;
}

.template-row__title {
  flex: 0 1 auto;
  min-width: 0;
  overflow: hidden;
  font-size: var(--app-text-md);
  font-weight: 600;
  line-height: 22px;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.template-row__spacer {
  flex: 1 1 8px;
  min-width: 8px;
}

.template-row__rebuild {
  flex-shrink: 0;
}

.template-row__rebuild-btn {
  padding-left: 4px;
  padding-right: 4px;
  color: var(--muted-foreground);
}

.template-row__rebuild-btn:hover {
  color: var(--foreground);
}

.template-row__fields {
  display: grid;
  grid-template-columns: minmax(0, 1fr) minmax(0, 1fr);
  gap: 4px 16px;
  margin: 0;
  min-width: 0;
}

.template-row__field {
  display: grid;
  grid-template-columns: auto minmax(0, 1fr);
  align-items: baseline;
  gap: 8px;
  min-width: 0;
}

.template-row__field dt {
  color: color-mix(in srgb, var(--muted-foreground) 70%, transparent);
  font-size: var(--app-text-xs);
  line-height: 18px;
  white-space: nowrap;
}

.template-row__field dd {
  margin: 0;
  min-width: 0;
  overflow: hidden;
  color: var(--muted-foreground);
  font-size: var(--app-text-sm);
  line-height: 18px;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.template-row__field dd.is-mono {
  font-family: var(--app-font-family-mono);
  font-size: var(--app-text-xs);
}

.template-row__hint {
  margin: 0;
  overflow-wrap: anywhere;
  color: color-mix(in srgb, var(--muted-foreground) 70%, transparent);
  font-size: var(--app-text-sm);
  line-height: 1.5;
}

.template-row__hint--error {
  color: var(--destructive);
}

.field-hints {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 4px;
}

.field-hints .inline-guide-link {
  margin-top: 0;
}

.inline-guide-link {
  display: inline-flex;
  align-items: center;
  align-self: flex-start;
  gap: 5px;
  margin-top: -4px;
  color: var(--primary);
  font-size: var(--app-text-sm);
  text-decoration: none;
}

.inline-guide-link:hover {
  color: color-mix(in srgb, var(--primary) 80%, var(--foreground));
}

.inline-guide-link__icon {
  width: 1em;
  height: 1em;
  flex-shrink: 0;
}

.net-list {
  margin-top: 16px;
}

.net-list__title {
  font-size: var(--app-text-md);
  font-weight: 600;
  color: var(--foreground);
}

.net-row {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 32px;
  align-items: center;
  gap: 8px;
  margin-bottom: 8px;
}

.net-row--double {
  grid-template-columns: minmax(140px, 0.7fr) minmax(160px, 1.3fr) 32px;
}

.net-row--triple {
  grid-template-columns: minmax(120px, 0.6fr) minmax(140px, 1fr) minmax(120px, 0.8fr) 32px;
}

.net-rule {
  border: 1px solid var(--input);
  border-radius: calc(var(--radius) - 4px);
  padding: 12px;
  margin-bottom: 12px;
}

.net-rule--collapsible {
  padding: 0;
  margin-bottom: 2px;
  border: 0;
  border-radius: calc(var(--radius) - 6px);
}

.net-rule--collapsible.is-open {
  margin-bottom: 6px;
  border: 1px solid var(--input);
}

.net-rule__bar {
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto;
  align-items: center;
  min-height: 26px;
  padding: 0 2px;
}

.net-rule__actions {
  display: flex;
  align-items: center;
}

.net-rule__icon {
  width: 14px;
  height: 14px;
  flex-shrink: 0;
}

.net-rule__toggle {
  display: flex;
  align-items: center;
  gap: 4px;
  min-width: 0;
  height: 26px;
  padding: 0 4px;
  border: 0;
  background: transparent;
  color: var(--muted-foreground);
  cursor: pointer;
  border-radius: calc(var(--radius) - 6px);
  text-align: left;
}

.net-rule__toggle:hover {
  background: var(--accent);
  color: var(--foreground);
}

.net-rule__name {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: var(--app-text-sm);
  line-height: 18px;
  color: var(--foreground);
}

.net-rule__name.is-empty {
  color: color-mix(in srgb, var(--muted-foreground) 70%, transparent);
}

.net-rule__move,
.net-rule__remove {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 22px;
  height: 22px;
  padding: 0;
  border: 0;
  background: transparent;
  color: color-mix(in srgb, var(--muted-foreground) 70%, transparent);
  cursor: pointer;
  border-radius: calc(var(--radius) - 6px);
}

.net-rule__move:hover:not(:disabled) {
  color: var(--foreground);
  background: var(--accent);
}

.net-rule__move:disabled {
  opacity: 0.35;
  cursor: default;
}

.net-rule__remove:hover {
  color: var(--destructive);
  background: var(--accent);
}

.net-rule__body {
  padding: 8px 10px 10px;
  border-top: 1px solid var(--input);
}

.net-inject {
  margin-top: 8px;
}

.env-rows {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.env-row {
  display: grid;
  grid-template-columns: minmax(140px, 0.7fr) minmax(200px, 1.3fr) 32px;
  align-items: center;
  gap: 8px;
  width: 100%;
}

.env-empty {
  padding: 18px;
  border: 1px dashed var(--border);
  border-radius: calc(var(--radius) - 2px);
  color: color-mix(in srgb, var(--muted-foreground) 70%, transparent);
  font-size: var(--app-text-sm);
  text-align: center;
}

.radio-row {
  display: flex;
  flex-wrap: wrap;
  gap: 8px 20px;
}

.skill-rollout-group,
.allocation-mode-group {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 8px;
}

.radio-option {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  font-size: var(--app-text-md);
  font-weight: 400;
  line-height: 1.4;
  cursor: pointer;
}

.section-help {
  margin: 0;
  color: color-mix(in srgb, var(--muted-foreground) 70%, transparent);
  font-size: var(--app-text-sm);
  line-height: 1.5;
}

.section-help--under-title {
  margin-top: 5px;
  max-width: 540px;
  white-space: pre-line;
}

/* Sits under an input inside the same field. */
.section-help--field {
  margin-top: 0;
}

.check-result {
  margin-top: 16px;
  padding-top: 14px;
  border-top: 1px solid var(--border);
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.check-result__title {
  display: flex;
  align-items: center;
  gap: 6px;
  margin: 0;
  color: var(--foreground);
  font-size: var(--app-text-md);
  font-weight: 600;
  line-height: 1.45;
}

.check-result__title.is-success {
  color: var(--success);
}

.check-result__title.is-error {
  color: var(--destructive);
}

.check-icon {
  width: 1em;
  height: 1em;
  flex-shrink: 0;
}

.check-result__subtitle,
.check-result__hint {
  margin: 0;
  color: var(--muted-foreground);
  font-size: var(--app-text-sm);
  line-height: 1.55;
}

.check-list {
  margin: 0;
  padding: 0;
  list-style: none;
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.check-item {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
  padding: 2px 0;
  font-size: var(--app-text-sm);
}

.check-item .ok {
  color: var(--success);
}

.check-item .err {
  color: var(--destructive);
}

.check-item .skip {
  color: color-mix(in srgb, var(--muted-foreground) 70%, transparent);
}

.check-name {
  min-width: 140px;
}

.check-latency,
.check-message {
  color: var(--muted-foreground);
}

.blocked {
  margin-top: 16px;
}

.blocked-top {
  margin-top: 0;
  margin-bottom: 16px;
}

.blocked p {
  margin: 4px 0 0;
}

@media (max-width: 720px) {
  .form-grid--two {
    grid-template-columns: minmax(0, 1fr);
  }

  .weknora-template-card {
    align-items: flex-start;
    flex-wrap: wrap;
  }

  .sandbox-step__title {
    font-size: var(--app-text-sm);
  }

  .template-row__fields {
    grid-template-columns: minmax(0, 1fr);
  }

  .net-row--double,
  .env-row {
    grid-template-columns: minmax(0, 0.7fr) minmax(0, 1.3fr) 32px;
  }

  .net-row--triple {
    grid-template-columns: repeat(3, minmax(0, 1fr)) 32px;
  }
}
</style>
