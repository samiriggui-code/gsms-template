<template>
  <div class="agent-list-container gs-ui flex h-full min-h-0 min-w-0 flex-1" :class="{ 'is-lite': authStore.isLiteMode }">
    <div class="agent-list-content flex h-full min-h-0 min-w-0 flex-1 flex-col px-7 pt-5 max-[720px]:overflow-x-hidden max-[720px]:overflow-y-auto max-[720px]:px-4 max-[720px]:pt-4">
      <header class="mb-4 flex shrink-0 flex-col gap-1" style="--wails-draggable: drag">
        <div class="flex flex-wrap items-center gap-3" style="--wails-draggable: drag">
          <h1 class="m-0 mr-auto flex min-w-0 items-center gap-2.5 text-2xl font-semibold tracking-tight text-foreground md:text-3xl" style="--wails-draggable: drag">
            <span class="inline-flex size-9 shrink-0 items-center justify-center rounded-lg border bg-card text-muted-foreground shadow-xs">
              <ResourceIcon type="agent" :size="18" />
            </span>
            {{ $t('agent.title') }}
          </h1>
          <div class="flex max-w-full min-w-0 flex-wrap items-center gap-2" style="--wails-draggable: no-drag">
            <ResourceSortControl v-model="selectedResourceSort" />
            <Button v-if="authStore.hasRole('contributor') && assistantStore.pageAccess" variant="outline" size="sm" :title="$t('assistant.create.agentHint')" style="--wails-draggable: no-drag" @click="assistantCreateVisible = true">
              <Sparkles />{{ $t('assistant.create.agentAction') }}
            </Button>
            <Button v-if="authStore.hasRole('contributor')" size="sm" data-guide="agent-list-create" style="--wails-draggable: no-drag" @click="handleCreateAgent">
              <Plus />{{ $t('agent.createAgent') }}
            </Button>
          </div>
        </div>
        <p class="m-0 text-sm text-muted-foreground" style="--wails-draggable: drag">{{ $t('agent.subtitle') }}</p>
      </header>
      <!-- Barre commune : portée (Tout / Favoris / Récents / Espace de travail) à gauche ;
           à droite, espace partagé, bascule Liste / Grille puis recherche. -->
      <GsResourceToolbar v-model:tab="scopeTab" v-model:view="viewMode" v-model:search="keyword"
        :tabs="scopeTabs" :tabs-label="$t('knowledgeBase.filters')" :search-placeholder="$t('menu.search')">
        <template v-if="!authStore.isLiteMode && spaceOptions.length" #actions>
          <div class="space-filter flex w-44 min-w-0 items-center gap-1 max-[720px]:flex-1">
            <GsSearchSelect :model-value="selectedSpace" :options="spaceOptions" class="h-8 min-w-0 flex-1"
              :placeholder="$t('listSpaceSidebar.spaces')" :aria-label="$t('listSpaceSidebar.spaces')"
              @update:model-value="(value: string) => { spaceSelection = String(value || 'all') }">
              <template #prefix>
                <ResourceIcon type="organization" :size="16" :class="{ 'text-primary': !!selectedSpace }" />
              </template>
            </GsSearchSelect>
            <Button v-if="selectedSpace" variant="ghost" size="icon-sm" :aria-label="$t('common.clear')" @click="spaceSelection = 'all'">
              <X />
            </Button>
          </div>
        </template>
      </GsResourceToolbar>
      <div class="agent-list-main min-h-0 min-w-0 flex-1 overflow-x-hidden overflow-y-auto pt-3 pb-6 max-[720px]:flex-none max-[720px]:overflow-visible">
        <EmptyState v-if="keyword.trim() && !(loading || spaceAgentsLoading) && visibleResultCount === 0" icon="search"
          :title="$t('common.noResult')">
          <Button variant="outline" @click="keyword = ''">{{ $t('common.clear') }}</Button>
        </EmptyState>
        <!-- creator filter removed; see KnowledgeBaseList for rationale.
             Card-level creator display + URL-state field are retained. -->

        <!-- 骨架屏占位 -->
        <Card v-if="loading && agents.length === 0 && viewMode === 'list'" class="agent-row-skeleton gap-0 divide-y overflow-hidden py-0 shadow-xs">
          <div v-for="n in 6" :key="'skel-row-' + n" class="is-skeleton flex items-center gap-3 px-4 py-3">
            <Skeleton class="size-4 shrink-0 rounded-sm" />
            <div class="grid flex-1 gap-2"><Skeleton class="h-4 w-1/3" /><Skeleton class="h-3 w-2/3" /></div>
          </div>
        </Card>
        <div v-else-if="loading && agents.length === 0" class="agent-card-wrap grid grid-cols-[repeat(auto-fill,minmax(min(100%,270px),1fr))] gap-3">
          <Card v-for="n in 6" :key="'skel-' + n" class="agent-card agent-card-skeleton is-skeleton group/card relative min-h-[148px] cursor-default gap-3 p-4 shadow-xs transition-colors hover:bg-accent/50 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring">
            <div class="card-header flex min-w-0 items-center gap-2.5 pr-16">
              <div class="card-header-left flex min-w-0 flex-1 items-center gap-2.5">
                <div class="grid gap-2"><Skeleton class="h-4 w-full" /><Skeleton class="h-4 w-full" /></div>
              </div>
            </div>
            <div class="card-content min-w-0 flex-1">
              <div class="grid gap-2"><Skeleton class="h-4 w-full" /><Skeleton class="h-4 w-full" /></div>
            </div>
            <div class="card-bottom mt-auto flex min-w-0 flex-wrap items-center justify-between gap-2">
              <div class="grid gap-2"><Skeleton class="h-4 w-full" /><Skeleton class="h-4 w-full" /></div>
            </div>
          </Card>
        </div>

        <!-- 全部 / 收藏 / 最近：共用同一份卡片模板 -->
        <div
          v-if="(spaceSelection === 'all' || spaceSelection === 'favorites' || spaceSelection === 'recents') && filteredAgents.length > 0"
          :class="agentWrapClass">
          <template v-for="(agent, index) in filteredAgents"
            :key="agent.isMine ? agent.id : `shared-${agent.share_id}`">
            <!-- 内置：始终置顶。filteredAgents 在 all 视图里已经把
                 builtin 排到最前；这里只在第一张 builtin 之前打一次标题。 -->
            <Button v-if="agent.isMine
              && agent.is_builtin
              && (index === 0
                || !filteredAgents[index - 1].isMine
                || !(filteredAgents[index - 1] as AgentWithUI).is_builtin)" type="button" variant="ghost" class="agent-section-header col-span-full mt-2 h-auto justify-start gap-1.5 rounded-md px-0 py-1 text-xs font-medium text-muted-foreground select-none hover:bg-transparent hover:text-foreground dark:hover:bg-transparent" :class="agentSectionHeaderClass" :aria-expanded="!isAgentSectionCollapsed('builtin')" @click="toggleAgentSection('builtin')">
              <AppIcon class="size-3.5" name="app" :size="14" />
              <span>{{ $t('agent.sections.builtin') }}</span>
              <span class="agent-section-count rounded-full bg-muted px-1.5 text-[11px] tabular-nums">{{ filteredAgentSectionCounts.builtin }}</span>
              <AppIcon class="size-3.5 agent-section-toggle ml-0.5 opacity-60"
                :name="isAgentSectionCollapsed('builtin') ? 'chevron-right' : 'chevron-down'" :size="14" />
            </Button>
            <!-- 我创建的：当前 agent 是本空间 + 非内置 + 我亲手创建，且前一张
                 要么不存在、要么不是本空间、要么是内置（builtin → mine 过渡）、
                 要么是同事创建。与 KB 列表对齐，Lite 隐藏该分组标题。 -->
            <Button v-if="!authStore.isLiteMode && agent.isMine
              && !agent.is_builtin
              && isMyAgent(agent)
              && (index === 0
                || !filteredAgents[index - 1].isMine
                || (filteredAgents[index - 1] as AgentWithUI).is_builtin
                || !isMyAgent(filteredAgents[index - 1] as AgentWithUI))" type="button" variant="ghost" class="agent-section-header col-span-full mt-2 h-auto justify-start gap-1.5 rounded-md px-0 py-1 text-xs font-medium text-muted-foreground select-none hover:bg-transparent hover:text-foreground dark:hover:bg-transparent" :class="agentSectionHeaderClass" :aria-expanded="!isAgentSectionCollapsed('mine')" @click="toggleAgentSection('mine')">
              <AppIcon class="size-3.5" name="user" :size="14" />
              <span>{{ $t('agent.sections.mine') }}</span>
              <span class="agent-section-count rounded-full bg-muted px-1.5 text-[11px] tabular-nums">{{ filteredAgentSectionCounts.mine }}</span>
              <AppIcon class="size-3.5 agent-section-toggle ml-0.5 opacity-60"
                :name="isAgentSectionCollapsed('mine') ? 'chevron-right' : 'chevron-down'" :size="14" />
            </Button>
            <!-- 本空间 · 仅查看 / 其他成员：本空间里非内置且非我创建的同事 agent。 -->
            <Button v-if="agent.isMine
              && !agent.is_builtin
              && !isMyAgent(agent)
              && (index === 0
                || !filteredAgents[index - 1].isMine
                || (filteredAgents[index - 1] as AgentWithUI).is_builtin
                || isMyAgent(filteredAgents[index - 1] as AgentWithUI))" type="button" variant="ghost" class="agent-section-header col-span-full mt-2 h-auto justify-start gap-1.5 rounded-md px-0 py-1 text-xs font-medium text-muted-foreground select-none hover:bg-transparent hover:text-foreground dark:hover:bg-transparent" :class="agentSectionHeaderClass" :aria-expanded="!isAgentSectionCollapsed('tenantOthers')" @click="toggleAgentSection('tenantOthers')">
              <AppIcon class="size-3.5" :name="tenantSectionIconName" :size="14" />
              <span>{{ $t(tenantSectionLabelKey) }}</span>
              <span class="agent-section-count rounded-full bg-muted px-1.5 text-[11px] tabular-nums">{{ filteredAgentSectionCounts.tenantOthers }}</span>
              <AppIcon class="size-3.5 agent-section-toggle ml-0.5 opacity-60"
                :name="isAgentSectionCollapsed('tenantOthers') ? 'chevron-right' : 'chevron-down'" :size="14" />
            </Button>
            <!-- 共享给我 · 可编辑：仅在「全部」视图过渡处显示分组标题 -->
            <Button v-if="!agent.isMine
              && isSharedAgentEditable((agent as any).permission)
              && (index === 0 || filteredAgents[index - 1].isMine)" type="button" variant="ghost" class="agent-section-header col-span-full mt-2 h-auto justify-start gap-1.5 rounded-md px-0 py-1 text-xs font-medium text-muted-foreground select-none hover:bg-transparent hover:text-foreground dark:hover:bg-transparent" :class="agentSectionHeaderClass" :aria-expanded="!isAgentSectionCollapsed('sharedEditable')" @click="toggleAgentSection('sharedEditable')">
              <AppIcon class="size-3.5" name="usergroup-add" :size="14" />
              <AppIcon name="edit-1" :size="12" class="size-3 agent-section-subicon -ml-1" />
              <span>{{ $t('agent.sections.sharedEditable') }}</span>
              <span class="agent-section-count rounded-full bg-muted px-1.5 text-[11px] tabular-nums">{{ filteredAgentSectionCounts.sharedEditable }}</span>
              <AppIcon class="size-3.5 agent-section-toggle ml-0.5 opacity-60"
                :name="isAgentSectionCollapsed('sharedEditable') ? 'chevron-right' : 'chevron-down'" :size="14" />
            </Button>
            <!-- 共享给我 · 仅查看 -->
            <Button v-if="!agent.isMine
              && !isSharedAgentEditable((agent as any).permission)
              && (index === 0
                || filteredAgents[index - 1].isMine
                || isSharedAgentEditable((filteredAgents[index - 1] as any).permission))" type="button" variant="ghost" class="agent-section-header col-span-full mt-2 h-auto justify-start gap-1.5 rounded-md px-0 py-1 text-xs font-medium text-muted-foreground select-none hover:bg-transparent hover:text-foreground dark:hover:bg-transparent" :class="agentSectionHeaderClass" :aria-expanded="!isAgentSectionCollapsed('sharedReadonly')" @click="toggleAgentSection('sharedReadonly')">
              <AppIcon class="size-3.5" name="usergroup-add" :size="14" />
              <AppIcon name="browse" :size="12" class="size-3 agent-section-subicon -ml-1" />
              <span>{{ $t('agent.sections.sharedReadonly') }}</span>
              <span class="agent-section-count rounded-full bg-muted px-1.5 text-[11px] tabular-nums">{{ filteredAgentSectionCounts.sharedReadonly }}</span>
              <AppIcon class="size-3.5 agent-section-toggle ml-0.5 opacity-60"
                :name="isAgentSectionCollapsed('sharedReadonly') ? 'chevron-right' : 'chevron-down'" :size="14" />
            </Button>
            <!-- Vue Liste : une ligne compacte par agent (mêmes infos et actions que la carte). -->
            <Item v-if="viewMode === 'list'" v-show="!isAgentRowHidden(agent)" size="sm"
              class="agent-row group/row cursor-pointer flex-nowrap gap-3 rounded-none border-0 hover:bg-accent/50 focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-ring focus-visible:ring-0"
              :class="{ 'is-builtin': agent.is_builtin, 'shared-agent-row': !agent.isMine }"
              role="link" tabindex="0" @keydown.enter.self.prevent="handleCardClick(agent)" @keydown.space.self.prevent="handleCardClick(agent)" @click="handleCardClick(agent)">
              <ResourceCardAvatar kind="agent" :emoji="agent.is_builtin ? undefined : agent.avatar" />
              <div class="min-w-0 flex-1">
                <div class="truncate text-sm font-medium leading-snug text-foreground" :title="agent.name">{{ agent.name }}</div>
                <div class="mt-0.5 truncate text-xs text-muted-foreground" :title="agent.description || $t('agent.noDescription')">{{ agent.description || $t('agent.noDescription') }}</div>
              </div>
              <Badge variant="secondary" v-if="agent.disabled_by_me" class="disabled-badge shrink-0">{{ $t('agent.disabled') }}</Badge>
              <div class="hidden shrink-0 items-center gap-1.5 sm:flex">
                <GsTooltip :content="agent.config?.agent_mode === 'smart-reasoning' ? $t('agent.mode.agent') : $t('agent.mode.normal')" side="top">
                  <span class="inline-flex h-6 min-w-6 items-center justify-center rounded-md bg-muted px-1.5 text-muted-foreground [&_svg]:size-3.5">
                    <AppIcon :name="agent.config?.agent_mode === 'smart-reasoning' ? 'control-platform' : 'chat'" :size="14" />
                  </span>
                </GsTooltip>
                <GsTooltip v-if="agent.config?.web_search_enabled" :content="$t('agent.features.webSearch')" side="top">
                  <span class="inline-flex h-6 min-w-6 items-center justify-center rounded-md bg-muted px-1.5 text-muted-foreground [&_svg]:size-3.5"><Globe /></span>
                </GsTooltip>
                <GsTooltip v-if="agent.config?.knowledge_bases?.length || agent.config?.kb_selection_mode === 'all'" :content="$t('agent.features.knowledgeBase')" side="top">
                  <span class="inline-flex h-6 min-w-6 items-center justify-center rounded-md bg-muted px-1.5 text-muted-foreground [&_svg]:size-3.5"><AppIcon name="folder" :size="14" /></span>
                </GsTooltip>
                <GsTooltip v-if="agent.config?.mcp_services?.length || agent.config?.mcp_selection_mode === 'all'" :content="$t('agent.features.mcp')" side="top">
                  <span class="inline-flex h-6 min-w-6 items-center justify-center rounded-md bg-muted px-1.5 text-muted-foreground [&_svg]:size-3.5"><AppIcon name="extension" :size="14" /></span>
                </GsTooltip>
                <GsTooltip v-if="agent.config?.multi_turn_enabled" :content="$t('agent.features.multiTurn')" side="top">
                  <span class="inline-flex h-6 min-w-6 items-center justify-center rounded-md bg-muted px-1.5 text-muted-foreground [&_svg]:size-3.5"><AppIcon name="chat-bubble" :size="14" /></span>
                </GsTooltip>
              </div>
              <div v-if="!agent.isMine" class="hidden max-w-[160px] shrink-0 items-center gap-1 rounded-full bg-muted px-2 py-0.5 md:inline-flex">
                <AppIcon name="usergroup" class="size-3.5 shrink-0 text-muted-foreground" :size="14" aria-hidden="true" />
                <span class="truncate text-xs font-medium text-muted-foreground">{{ agent.org_name }}</span>
              </div>
              <div v-else-if="showAgentBuiltinBadge(agent)" class="hidden shrink-0 items-center gap-1 rounded-full border px-2 py-0.5 text-xs font-medium text-muted-foreground md:inline-flex [&_svg]:size-3">
                <AppIcon name="lock-on" :size="12" />
                <span>{{ $t('agent.builtin') }}</span>
              </div>
              <div v-else-if="showAgentOriginBadge(agent)" class="hidden shrink-0 md:block">
                <ResourceOriginBadge :variant="agentOriginVariant(agent)" :creator-name="(agent as any).creator_name" />
              </div>
              <Button type="button" variant="ghost" size="icon-sm" class="agent-favorite-star size-7 shrink-0 text-muted-foreground opacity-0 transition-opacity group-hover/row:opacity-100 group-focus-within/row:opacity-100 [@media(hover:none)]:opacity-100 hover:text-foreground"
                :class="{ 'is-favorited !opacity-100 text-warning': isAgentFavorited(agent.id) }"
                :aria-label="$t('listSpaceSidebar.favorites')" :aria-pressed="isAgentFavorited(agent.id)" @click.stop="toggleFavoriteAgent(agent.id, $event)">
                <AppIcon :name="isAgentFavorited(agent.id) ? 'star-filled' : 'star'" :size="14" class="size-3.5" />
              </Button>
              <Popover v-if="agent.isMine && (canManageAgent(agent) || authStore.hasRole('contributor') || authStore.hasRole('admin'))" :open="openMoreAgentId === agent.id" @update:open="(v: boolean) => { openMoreAgentId = v ? agent.id : null }">
                <PopoverTrigger as-child>
                  <Button variant="ghost" size="icon-sm" :aria-label="$t('common.expand')" class="more-wrap size-7 shrink-0 text-muted-foreground opacity-0 transition-opacity group-hover/row:opacity-100 group-focus-within/row:opacity-100 [@media(hover:none)]:opacity-100 data-[state=open]:opacity-100" :class="{ 'active-more !opacity-100 bg-accent': openMoreAgentId === agent.id }" :aria-expanded="openMoreAgentId === agent.id" aria-haspopup="true" @click.stop>
                    <AppIcon name="ellipsis" :size="16" aria-hidden="true" />
                  </Button>
                </PopoverTrigger>
                <PopoverContent align="end" class="gs-ui w-auto p-1 card-more-popup">
                  <div class="popup-menu flex min-w-40 flex-col">
                    <div v-if="canManageAgent(agent)" class="popup-menu-item flex cursor-pointer items-center gap-2 rounded-sm px-2 py-1.5 text-sm text-popover-foreground outline-none hover:bg-accent hover:text-accent-foreground" @click="handleEdit(agent)">
                      <AppIcon class="menu-icon size-4 text-muted-foreground" name="edit" /><span>{{ $t('common.edit') }}</span>
                    </div>
                    <div v-if="authStore.hasRole('contributor')" class="popup-menu-item flex cursor-pointer items-center gap-2 rounded-sm px-2 py-1.5 text-sm text-popover-foreground outline-none hover:bg-accent hover:text-accent-foreground" @click="handleCopy(agent)">
                      <AppIcon class="menu-icon size-4 text-muted-foreground" name="file-copy" /><span>{{ $t('common.copy') }}</span>
                    </div>
                    <div v-if="authStore.hasRole('admin')" class="popup-menu-item flex cursor-pointer items-center gap-2 rounded-sm px-2 py-1.5 text-sm text-popover-foreground outline-none hover:bg-accent hover:text-accent-foreground" @click="handleToggleDisabled(agent)">
                      <AppIcon class="menu-icon size-4 text-muted-foreground" name="poweroff" />
                      <span>{{ agent.disabled_by_me ? $t('agent.enable') : $t('agent.disable') }}</span>
                    </div>
                    <div v-if="!agent.is_builtin && canManageAgent(agent)" class="popup-menu-item delete flex cursor-pointer items-center gap-2 rounded-sm px-2 py-1.5 text-sm text-popover-foreground outline-none hover:bg-accent hover:text-accent-foreground text-destructive hover:text-destructive" @click="handleDelete(agent)">
                      <AppIcon class="menu-icon size-4 text-muted-foreground" name="delete" /><span>{{ $t('common.delete') }}</span>
                    </div>
                  </div>
                </PopoverContent>
              </Popover>
              <Popover v-else-if="!agent.isMine && authStore.hasRole('admin')" :open="openMoreAgentId === 'shared-' + agent.share_id" @update:open="(v: boolean) => { openMoreAgentId = v ? 'shared-' + agent.share_id : null }">
                <PopoverTrigger as-child>
                  <Button variant="ghost" size="icon-sm" :aria-label="$t('common.expand')" class="more-wrap size-7 shrink-0 text-muted-foreground opacity-0 transition-opacity group-hover/row:opacity-100 group-focus-within/row:opacity-100 [@media(hover:none)]:opacity-100 data-[state=open]:opacity-100" :class="{ 'active-more !opacity-100 bg-accent': openMoreAgentId === 'shared-' + agent.share_id }" :aria-expanded="openMoreAgentId === 'shared-' + agent.share_id" aria-haspopup="true" @click.stop>
                    <AppIcon name="ellipsis" :size="16" aria-hidden="true" />
                  </Button>
                </PopoverTrigger>
                <PopoverContent align="end" class="gs-ui w-auto p-1 card-more-popup">
                  <div class="popup-menu flex min-w-40 flex-col">
                    <div class="popup-menu-item flex cursor-pointer items-center gap-2 rounded-sm px-2 py-1.5 text-sm text-popover-foreground outline-none hover:bg-accent hover:text-accent-foreground" @click="handleToggleSharedDisabled(agent)">
                      <AppIcon class="menu-icon size-4 text-muted-foreground" name="poweroff" />
                      <span>{{ agent.disabled_by_me ? $t('agent.enable') : $t('agent.disable') }}</span>
                    </div>
                  </div>
                </PopoverContent>
              </Popover>
            </Item>
            <Card v-else v-show="!isAgentRowHidden(agent)" class="agent-card group/card relative min-h-[148px] cursor-pointer gap-3 p-4 shadow-xs transition-colors hover:bg-accent/50 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring" :class="{
              'is-builtin': agent.is_builtin,
              'agent-mode-normal': agent.config?.agent_mode === 'quick-answer',
              'agent-mode-agent': agent.config?.agent_mode === 'smart-reasoning',
              'shared-agent-card': !agent.isMine
            }" role="link" tabindex="0" @keydown.enter.self.prevent="handleCardClick(agent)" @keydown.space.self.prevent="handleCardClick(agent)" @click="handleCardClick(agent)">
              <!-- 行尾收藏操作，与更多菜单分开。 -->
              <Button type="button" variant="ghost" size="icon-sm" class="agent-favorite-star absolute top-3 right-3 size-7 text-muted-foreground hover:text-foreground opacity-0 transition-opacity group-hover/card:opacity-100 group-focus-within/card:opacity-100 [@media(hover:none)]:opacity-100"
                :class="{ 'is-favorited !opacity-100 text-warning': isAgentFavorited(agent.id) }"
                :aria-label="$t('listSpaceSidebar.favorites')" :aria-pressed="isAgentFavorited(agent.id)" @click.stop="toggleFavoriteAgent(agent.id, $event)">
                <AppIcon :name="isAgentFavorited(agent.id) ? 'star-filled' : 'star'" :size="14" class="size-3.5" />
              </Button>
              <div class="card-header flex min-w-0 items-center gap-2.5 pr-16">
                <div class="card-header-left flex min-w-0 flex-1 items-center gap-2.5">
                  <ResourceCardAvatar kind="agent" :emoji="agent.is_builtin ? undefined : agent.avatar" />
                  <span class="card-title min-w-0 flex-1 truncate font-medium leading-snug text-foreground" :title="agent.name">{{ agent.name }}</span>
                </div>
                <Popover v-if="agent.isMine && (canManageAgent(agent) || authStore.hasRole('contributor') || authStore.hasRole('admin'))" :open="openMoreAgentId === agent.id" @update:open="(v: boolean) => { openMoreAgentId = v ? agent.id : null }">
<PopoverTrigger as-child><Button variant="ghost" size="icon-sm" :aria-label="$t('common.expand')" class="more-wrap absolute top-3 right-10 size-7 text-muted-foreground data-[state=open]:opacity-100 opacity-0 transition-opacity group-hover/card:opacity-100 group-focus-within/card:opacity-100 [@media(hover:none)]:opacity-100" :class="{ 'active-more': openMoreAgentId === agent.id }" :aria-expanded="openMoreAgentId === agent.id" aria-haspopup="true"
                    @click.stop>
                    <AppIcon name="ellipsis" :size="16" aria-hidden="true" />
                  </Button></PopoverTrigger>
<PopoverContent align="end" class="gs-ui w-auto p-1 card-more-popup">
                    <div class="popup-menu flex min-w-40 flex-col">
                      <div v-if="canManageAgent(agent)" class="popup-menu-item flex cursor-pointer items-center gap-2 rounded-sm px-2 py-1.5 text-sm text-popover-foreground outline-none hover:bg-accent hover:text-accent-foreground" @click="handleEdit(agent)"><AppIcon
                          class="menu-icon size-4 text-muted-foreground" name="edit" /><span>{{ $t('common.edit') }}</span></div>
                      <div v-if="authStore.hasRole('contributor')" class="popup-menu-item flex cursor-pointer items-center gap-2 rounded-sm px-2 py-1.5 text-sm text-popover-foreground outline-none hover:bg-accent hover:text-accent-foreground" @click="handleCopy(agent)">
                        <AppIcon class="menu-icon size-4 text-muted-foreground" name="file-copy" /><span>{{ $t('common.copy') }}</span>
                      </div>
                      <div v-if="authStore.hasRole('admin')" class="popup-menu-item flex cursor-pointer items-center gap-2 rounded-sm px-2 py-1.5 text-sm text-popover-foreground outline-none hover:bg-accent hover:text-accent-foreground"
                        @click="handleToggleDisabled(agent)">
                        <AppIcon class="menu-icon size-4 text-muted-foreground" name="poweroff" />
                        <span>{{ agent.disabled_by_me ? $t('agent.enable') : $t('agent.disable') }}</span>
                      </div>
                      <div v-if="!agent.is_builtin && canManageAgent(agent)" class="popup-menu-item delete flex cursor-pointer items-center gap-2 rounded-sm px-2 py-1.5 text-sm text-popover-foreground outline-none hover:bg-accent hover:text-accent-foreground text-destructive hover:text-destructive"
                        @click="handleDelete(agent)"><AppIcon class="menu-icon size-4 text-muted-foreground" name="delete" /><span>{{
                          $t('common.delete') }}</span></div>
                    </div>
                  </PopoverContent>
</Popover>
                <Popover v-else-if="!agent.isMine && authStore.hasRole('admin')" :open="openMoreAgentId === 'shared-' + agent.share_id" @update:open="(v: boolean) => { openMoreAgentId = v ? 'shared-' + agent.share_id : null }">
<PopoverTrigger as-child><Button variant="ghost" size="icon-sm" :aria-label="$t('common.expand')" class="more-wrap absolute top-3 right-10 size-7 text-muted-foreground data-[state=open]:opacity-100 opacity-0 transition-opacity group-hover/card:opacity-100 group-focus-within/card:opacity-100 [@media(hover:none)]:opacity-100" :class="{ 'active-more': openMoreAgentId === 'shared-' + agent.share_id }" :aria-expanded="openMoreAgentId === 'shared-' + agent.share_id" aria-haspopup="true"
                    @click.stop>
                    <AppIcon name="ellipsis" :size="16" aria-hidden="true" />
                  </Button></PopoverTrigger>
<PopoverContent align="end" class="gs-ui w-auto p-1 card-more-popup">
                    <div class="popup-menu flex min-w-40 flex-col">
                      <div class="popup-menu-item flex cursor-pointer items-center gap-2 rounded-sm px-2 py-1.5 text-sm text-popover-foreground outline-none hover:bg-accent hover:text-accent-foreground" @click="handleToggleSharedDisabled(agent)">
                        <AppIcon class="menu-icon size-4 text-muted-foreground" name="poweroff" />
                        <span>{{ agent.disabled_by_me ? $t('agent.enable') : $t('agent.disable') }}</span>
                      </div>
                    </div>
                  </PopoverContent>
</Popover>
              </div>
              <div class="card-content min-w-0 flex-1">
                <div class="card-description line-clamp-2 min-h-10 text-sm leading-5 text-muted-foreground" :class="{ 'is-empty': !agent.description }" :title="agent.description || $t('agent.noDescription')">
                  {{ agent.description || $t('agent.noDescription') }}</div>
              </div>
              <div class="card-bottom mt-auto flex min-w-0 flex-wrap items-center justify-between gap-2">
                <div class="bottom-left flex min-w-0 flex-1 items-center gap-2">
                  <div class="feature-badges flex flex-wrap items-center gap-1.5">
                    <Badge variant="secondary" v-if="agent.isMine && agent.disabled_by_me" class="disabled-badge">{{
                        $t('agent.disabled') }}</Badge>
                    <Badge variant="secondary" v-if="!agent.isMine && agent.disabled_by_me" class="disabled-badge">{{
                        $t('agent.disabled') }}</Badge>
                    <GsTooltip :content="agent.config?.agent_mode === 'smart-reasoning' ? $t('agent.mode.agent') : $t('agent.mode.normal')" side="top">
                      <div class="feature-badge inline-flex h-6 min-w-6 items-center justify-center gap-1 rounded-md bg-muted px-1.5 text-xs font-medium text-muted-foreground [&_svg]:size-3.5"
                        :class="{ 'mode-normal': agent.config?.agent_mode === 'quick-answer', 'mode-agent': agent.config?.agent_mode === 'smart-reasoning' }">
                        <AppIcon :name="agent.config?.agent_mode === 'smart-reasoning' ? 'control-platform' : 'chat'"
                          :size="14" />
                      </div>
                    </GsTooltip>
                    <GsTooltip v-if="agent.config?.web_search_enabled" :content="$t('agent.features.webSearch')" side="top">
                      <div class="feature-badge web-search inline-flex h-6 min-w-6 items-center justify-center gap-1 rounded-md bg-muted px-1.5 text-xs font-medium text-muted-foreground [&_svg]:size-3.5">
                        <Globe />
                      </div>
                    </GsTooltip>
                    <GsTooltip v-if="agent.config?.knowledge_bases?.length || agent.config?.kb_selection_mode === 'all'" :content="$t('agent.features.knowledgeBase')" side="top">
                      <div class="feature-badge knowledge inline-flex h-6 min-w-6 items-center justify-center gap-1 rounded-md bg-muted px-1.5 text-xs font-medium text-muted-foreground [&_svg]:size-3.5">
                        <AppIcon name="folder" :size="14" />
                      </div>
                    </GsTooltip>
                    <GsTooltip v-if="agent.config?.mcp_services?.length || agent.config?.mcp_selection_mode === 'all'" :content="$t('agent.features.mcp')" side="top">
                      <div class="feature-badge mcp inline-flex h-6 min-w-6 items-center justify-center gap-1 rounded-md bg-muted px-1.5 text-xs font-medium text-muted-foreground [&_svg]:size-3.5">
                        <AppIcon name="extension" :size="14" />
                      </div>
                    </GsTooltip>
                    <GsTooltip v-if="agent.config?.multi_turn_enabled" :content="$t('agent.features.multiTurn')" side="top">
                      <div class="feature-badge multi-turn inline-flex h-6 min-w-6 items-center justify-center gap-1 rounded-md bg-muted px-1.5 text-xs font-medium text-muted-foreground [&_svg]:size-3.5">
                        <AppIcon name="chat-bubble" :size="14" />
                      </div>
                    </GsTooltip>
                  </div>
                </div>
                <!-- 右下角：内置 / 来源徽章 / 空间图标+名称 -->
                <div v-if="!agent.isMine" class="card-bottom-source inline-flex shrink-0 items-center gap-1 rounded-full bg-muted px-2 py-0.5">
                  <AppIcon name="usergroup" class="org-icon size-3.5 shrink-0 text-muted-foreground" :size="14" aria-hidden="true" />
                  <span class="org-source-text text-xs font-medium text-muted-foreground">{{ agent.org_name }}</span>
                </div>
                <div v-else-if="showAgentBuiltinBadge(agent)" class="builtin-badge inline-flex shrink-0 items-center gap-1 rounded-full border px-2 py-0.5 text-xs font-medium text-muted-foreground [&_svg]:size-3">
                  <AppIcon name="lock-on" :size="12" />
                  <span>{{ $t('agent.builtin') }}</span>
                </div>
                <ResourceOriginBadge v-else-if="showAgentOriginBadge(agent)" :variant="agentOriginVariant(agent)"
                  :creator-name="(agent as any).creator_name" />
              </div>
            </Card>
          </template>
        </div>

        <!-- 我的智能体 -->
        <div v-if="spaceSelection === 'mine' && sortedMineAgents.length > 0" :class="agentWrapClass">
          <template v-for="(agent, index) in sortedMineAgents" :key="agent.id">
            <!-- 内置：始终置顶。sortedMineAgents 已按 内置→我→同事 排序。 -->
            <Button v-if="agent.is_builtin
              && (index === 0 || !sortedMineAgents[index - 1].is_builtin)" type="button" variant="ghost" class="agent-section-header col-span-full mt-2 h-auto justify-start gap-1.5 rounded-md px-0 py-1 text-xs font-medium text-muted-foreground select-none hover:bg-transparent hover:text-foreground dark:hover:bg-transparent" :class="agentSectionHeaderClass" :aria-expanded="!isAgentSectionCollapsed('builtin')" @click="toggleAgentSection('builtin')">
              <AppIcon class="size-3.5" name="app" :size="14" />
              <span>{{ $t('agent.sections.builtin') }}</span>
              <span class="agent-section-count rounded-full bg-muted px-1.5 text-[11px] tabular-nums">{{ mineAgentSectionCounts.builtin }}</span>
              <AppIcon class="size-3.5 agent-section-toggle ml-0.5 opacity-60"
                :name="isAgentSectionCollapsed('builtin') ? 'chevron-right' : 'chevron-down'" :size="14" />
            </Button>
            <!-- 我创建的：非 Lite 在第一张非内置且我亲手创建的卡片前打标题 -->
            <Button v-if="!authStore.isLiteMode && !agent.is_builtin
              && isMyAgent(agent)
              && (index === 0
                || sortedMineAgents[index - 1].is_builtin
                || !isMyAgent(sortedMineAgents[index - 1]))" type="button" variant="ghost" class="agent-section-header col-span-full mt-2 h-auto justify-start gap-1.5 rounded-md px-0 py-1 text-xs font-medium text-muted-foreground select-none hover:bg-transparent hover:text-foreground dark:hover:bg-transparent" :class="agentSectionHeaderClass" :aria-expanded="!isAgentSectionCollapsed('mine')" @click="toggleAgentSection('mine')">
              <AppIcon class="size-3.5" name="user" :size="14" />
              <span>{{ $t('agent.sections.mine') }}</span>
              <span class="agent-section-count rounded-full bg-muted px-1.5 text-[11px] tabular-nums">{{ mineAgentSectionCounts.mine }}</span>
              <AppIcon class="size-3.5 agent-section-toggle ml-0.5 opacity-60"
                :name="isAgentSectionCollapsed('mine') ? 'chevron-right' : 'chevron-down'" :size="14" />
            </Button>
            <!-- 本空间 · 仅查看 / 其他成员：非内置且非我创建的同事 agent -->
            <Button v-if="!agent.is_builtin
              && !isMyAgent(agent)
              && (index === 0
                || sortedMineAgents[index - 1].is_builtin
                || isMyAgent(sortedMineAgents[index - 1]))" type="button" variant="ghost" class="agent-section-header col-span-full mt-2 h-auto justify-start gap-1.5 rounded-md px-0 py-1 text-xs font-medium text-muted-foreground select-none hover:bg-transparent hover:text-foreground dark:hover:bg-transparent" :class="agentSectionHeaderClass" :aria-expanded="!isAgentSectionCollapsed('tenantOthers')" @click="toggleAgentSection('tenantOthers')">
              <AppIcon class="size-3.5" :name="tenantSectionIconName" :size="14" />
              <span>{{ $t(tenantSectionLabelKey) }}</span>
              <span class="agent-section-count rounded-full bg-muted px-1.5 text-[11px] tabular-nums">{{ mineAgentSectionCounts.tenantOthers }}</span>
              <AppIcon class="size-3.5 agent-section-toggle ml-0.5 opacity-60"
                :name="isAgentSectionCollapsed('tenantOthers') ? 'chevron-right' : 'chevron-down'" :size="14" />
            </Button>
            <Item v-if="viewMode === 'list'" v-show="!isAgentRowHidden(agent)" size="sm"
              class="agent-row group/row cursor-pointer flex-nowrap gap-3 rounded-none border-0 hover:bg-accent/50 focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-ring focus-visible:ring-0"
              :class="{ 'is-builtin': agent.is_builtin }"
              role="link" tabindex="0" @keydown.enter.self.prevent="handleCardClick(agent)" @keydown.space.self.prevent="handleCardClick(agent)" @click="handleCardClick(agent)">
              <ResourceCardAvatar kind="agent" :emoji="agent.is_builtin ? undefined : agent.avatar" />
              <div class="min-w-0 flex-1">
                <div class="truncate text-sm font-medium leading-snug text-foreground" :title="agent.name">{{ agent.name }}</div>
                <div class="mt-0.5 truncate text-xs text-muted-foreground" :title="agent.description || $t('agent.noDescription')">{{ agent.description || $t('agent.noDescription') }}</div>
              </div>
              <Badge variant="secondary" v-if="agent.disabled_by_me" class="disabled-badge shrink-0">{{ $t('agent.disabled') }}</Badge>
              <div class="hidden shrink-0 items-center gap-1.5 sm:flex">
                <GsTooltip :content="agent.config?.agent_mode === 'smart-reasoning' ? $t('agent.mode.agent') : $t('agent.mode.normal')" side="top">
                  <span class="inline-flex h-6 min-w-6 items-center justify-center rounded-md bg-muted px-1.5 text-muted-foreground [&_svg]:size-3.5">
                    <AppIcon :name="agent.config?.agent_mode === 'smart-reasoning' ? 'control-platform' : 'chat'" :size="14" />
                  </span>
                </GsTooltip>
                <GsTooltip v-if="agent.config?.web_search_enabled" :content="$t('agent.features.webSearch')" side="top">
                  <span class="inline-flex h-6 min-w-6 items-center justify-center rounded-md bg-muted px-1.5 text-muted-foreground [&_svg]:size-3.5"><Globe /></span>
                </GsTooltip>
                <GsTooltip v-if="agent.config?.knowledge_bases?.length || agent.config?.kb_selection_mode === 'all'" :content="$t('agent.features.knowledgeBase')" side="top">
                  <span class="inline-flex h-6 min-w-6 items-center justify-center rounded-md bg-muted px-1.5 text-muted-foreground [&_svg]:size-3.5"><AppIcon name="folder" :size="14" /></span>
                </GsTooltip>
                <GsTooltip v-if="agent.config?.mcp_services?.length || agent.config?.mcp_selection_mode === 'all'" :content="$t('agent.features.mcp')" side="top">
                  <span class="inline-flex h-6 min-w-6 items-center justify-center rounded-md bg-muted px-1.5 text-muted-foreground [&_svg]:size-3.5"><AppIcon name="extension" :size="14" /></span>
                </GsTooltip>
                <GsTooltip v-if="agent.config?.multi_turn_enabled" :content="$t('agent.features.multiTurn')" side="top">
                  <span class="inline-flex h-6 min-w-6 items-center justify-center rounded-md bg-muted px-1.5 text-muted-foreground [&_svg]:size-3.5"><AppIcon name="chat-bubble" :size="14" /></span>
                </GsTooltip>
              </div>
              <div v-if="showAgentBuiltinBadge(agent)" class="hidden shrink-0 items-center gap-1 rounded-full border px-2 py-0.5 text-xs font-medium text-muted-foreground md:inline-flex [&_svg]:size-3">
                <AppIcon name="lock-on" :size="12" />
                <span>{{ $t('agent.builtin') }}</span>
              </div>
              <div v-else-if="showAgentOriginBadge(agent)" class="hidden shrink-0 md:block">
                <ResourceOriginBadge :variant="agentOriginVariant(agent)" :creator-name="(agent as any).creator_name" />
              </div>
              <Button type="button" variant="ghost" size="icon-sm" class="agent-favorite-star size-7 shrink-0 text-muted-foreground opacity-0 transition-opacity group-hover/row:opacity-100 group-focus-within/row:opacity-100 [@media(hover:none)]:opacity-100 hover:text-foreground"
                :class="{ 'is-favorited !opacity-100 text-warning': isAgentFavorited(agent.id) }"
                :aria-label="$t('listSpaceSidebar.favorites')" :aria-pressed="isAgentFavorited(agent.id)" @click.stop="toggleFavoriteAgent(agent.id, $event)">
                <AppIcon :name="isAgentFavorited(agent.id) ? 'star-filled' : 'star'" :size="14" class="size-3.5" />
              </Button>
              <Popover v-if="canManageAgent(agent) || authStore.hasRole('contributor') || authStore.hasRole('admin')" :open="openMoreAgentId === agent.id" @update:open="(v: boolean) => { openMoreAgentId = v ? agent.id : null }">
                <PopoverTrigger as-child>
                  <Button variant="ghost" size="icon-sm" :aria-label="$t('common.expand')" class="more-wrap size-7 shrink-0 text-muted-foreground opacity-0 transition-opacity group-hover/row:opacity-100 group-focus-within/row:opacity-100 [@media(hover:none)]:opacity-100 data-[state=open]:opacity-100" :class="{ 'active-more !opacity-100 bg-accent': openMoreAgentId === agent.id }" :aria-expanded="openMoreAgentId === agent.id" aria-haspopup="true" @click.stop>
                    <AppIcon name="ellipsis" :size="16" aria-hidden="true" />
                  </Button>
                </PopoverTrigger>
                <PopoverContent align="end" class="gs-ui w-auto p-1 card-more-popup">
                  <div class="popup-menu flex min-w-40 flex-col">
                    <div v-if="canManageAgent(agent)" class="popup-menu-item flex cursor-pointer items-center gap-2 rounded-sm px-2 py-1.5 text-sm text-popover-foreground outline-none hover:bg-accent hover:text-accent-foreground" @click="handleEdit(agent)">
                      <AppIcon class="menu-icon size-4 text-muted-foreground" name="edit" /><span>{{ $t('common.edit') }}</span>
                    </div>
                    <div v-if="authStore.hasRole('contributor')" class="popup-menu-item flex cursor-pointer items-center gap-2 rounded-sm px-2 py-1.5 text-sm text-popover-foreground outline-none hover:bg-accent hover:text-accent-foreground" @click="handleCopy(agent)">
                      <AppIcon class="menu-icon size-4 text-muted-foreground" name="file-copy" /><span>{{ $t('common.copy') }}</span>
                    </div>
                    <div v-if="authStore.hasRole('admin')" class="popup-menu-item flex cursor-pointer items-center gap-2 rounded-sm px-2 py-1.5 text-sm text-popover-foreground outline-none hover:bg-accent hover:text-accent-foreground" @click="handleToggleDisabled(agent)">
                      <AppIcon class="menu-icon size-4 text-muted-foreground" name="poweroff" />
                      <span>{{ agent.disabled_by_me ? $t('agent.enable') : $t('agent.disable') }}</span>
                    </div>
                    <div v-if="!agent.is_builtin && canManageAgent(agent)" class="popup-menu-item delete flex cursor-pointer items-center gap-2 rounded-sm px-2 py-1.5 text-sm text-popover-foreground outline-none hover:bg-accent hover:text-accent-foreground text-destructive hover:text-destructive" @click="handleDelete(agent)">
                      <AppIcon class="menu-icon size-4 text-muted-foreground" name="delete" /><span>{{ $t('common.delete') }}</span>
                    </div>
                  </div>
                </PopoverContent>
              </Popover>
            </Item>
            <Card v-else v-show="!isAgentRowHidden(agent)" class="agent-card group/card relative min-h-[148px] cursor-pointer gap-3 p-4 shadow-xs transition-colors hover:bg-accent/50 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring" :class="{
              'is-builtin': agent.is_builtin,
              'agent-mode-normal': agent.config?.agent_mode === 'quick-answer',
              'agent-mode-agent': agent.config?.agent_mode === 'smart-reasoning'
            }" role="link" tabindex="0" @keydown.enter.self.prevent="handleCardClick(agent)" @keydown.space.self.prevent="handleCardClick(agent)" @click="handleCardClick(agent)">

              <Button type="button" variant="ghost" size="icon-sm" class="agent-favorite-star absolute top-3 right-3 size-7 text-muted-foreground hover:text-foreground opacity-0 transition-opacity group-hover/card:opacity-100 group-focus-within/card:opacity-100 [@media(hover:none)]:opacity-100"
                :class="{ 'is-favorited !opacity-100 text-warning': isAgentFavorited(agent.id) }"
                :aria-label="$t('listSpaceSidebar.favorites')" :aria-pressed="isAgentFavorited(agent.id)" @click.stop="toggleFavoriteAgent(agent.id, $event)">
                <AppIcon :name="isAgentFavorited(agent.id) ? 'star-filled' : 'star'" :size="14" class="size-3.5" />
              </Button>
              <!-- 卡片头部 -->
              <div class="card-header flex min-w-0 items-center gap-2.5 pr-16">
                <div class="card-header-left flex min-w-0 flex-1 items-center gap-2.5">
                  <!-- 内置智能体使用简洁图标 -->
                  <ResourceCardAvatar kind="agent" :emoji="agent.is_builtin ? undefined : agent.avatar" />
                  <span class="card-title min-w-0 flex-1 truncate font-medium leading-snug text-foreground" :title="agent.name">{{ agent.name }}</span>
                </div>
                <Popover v-if="canManageAgent(agent) || authStore.hasRole('contributor') || authStore.hasRole('admin')" :open="openMoreAgentId === agent.id" @update:open="(v: boolean) => { openMoreAgentId = v ? agent.id : null }">
<PopoverTrigger as-child><Button variant="ghost" size="icon-sm" :aria-label="$t('common.expand')" class="more-wrap absolute top-3 right-10 size-7 text-muted-foreground data-[state=open]:opacity-100 opacity-0 transition-opacity group-hover/card:opacity-100 group-focus-within/card:opacity-100 [@media(hover:none)]:opacity-100" :class="{ 'active-more': openMoreAgentId === agent.id }" :aria-expanded="openMoreAgentId === agent.id" aria-haspopup="true"
                    @click.stop>
                    <AppIcon name="ellipsis" :size="16" aria-hidden="true" />
                  </Button></PopoverTrigger>
<PopoverContent align="end" class="gs-ui w-auto p-1 card-more-popup">
                    <div class="popup-menu flex min-w-40 flex-col">
                      <div v-if="canManageAgent(agent)" class="popup-menu-item flex cursor-pointer items-center gap-2 rounded-sm px-2 py-1.5 text-sm text-popover-foreground outline-none hover:bg-accent hover:text-accent-foreground" @click="handleEdit(agent)">
                        <AppIcon class="menu-icon size-4 text-muted-foreground" name="edit" />
                        <span>{{ $t('common.edit') }}</span>
                      </div>
                      <div v-if="authStore.hasRole('contributor')" class="popup-menu-item flex cursor-pointer items-center gap-2 rounded-sm px-2 py-1.5 text-sm text-popover-foreground outline-none hover:bg-accent hover:text-accent-foreground" @click="handleCopy(agent)">
                        <AppIcon class="menu-icon size-4 text-muted-foreground" name="file-copy" />
                        <span>{{ $t('common.copy') }}</span>
                      </div>
                      <div v-if="authStore.hasRole('admin')" class="popup-menu-item flex cursor-pointer items-center gap-2 rounded-sm px-2 py-1.5 text-sm text-popover-foreground outline-none hover:bg-accent hover:text-accent-foreground"
                        @click="handleToggleDisabled(agent)">
                        <AppIcon class="menu-icon size-4 text-muted-foreground" name="poweroff" />
                        <span>{{ agent.disabled_by_me ? $t('agent.enable') : $t('agent.disable') }}</span>
                      </div>
                      <div v-if="!agent.is_builtin && canManageAgent(agent)" class="popup-menu-item delete flex cursor-pointer items-center gap-2 rounded-sm px-2 py-1.5 text-sm text-popover-foreground outline-none hover:bg-accent hover:text-accent-foreground text-destructive hover:text-destructive"
                        @click="handleDelete(agent)">
                        <AppIcon class="menu-icon size-4 text-muted-foreground" name="delete" />
                        <span>{{ $t('common.delete') }}</span>
                      </div>
                    </div>
                  </PopoverContent>
</Popover>
              </div>

              <!-- 卡片内容 -->
              <div class="card-content min-w-0 flex-1">
                <div class="card-description line-clamp-2 min-h-10 text-sm leading-5 text-muted-foreground" :class="{ 'is-empty': !agent.description }" :title="agent.description || $t('agent.noDescription')">
                  {{ agent.description || $t('agent.noDescription') }}
                </div>
              </div>

              <!-- 卡片底部 -->
              <div class="card-bottom mt-auto flex min-w-0 flex-wrap items-center justify-between gap-2">
                <div class="bottom-left flex min-w-0 flex-1 items-center gap-2">
                  <div class="feature-badges flex flex-wrap items-center gap-1.5">
                    <Badge variant="secondary" v-if="agent.disabled_by_me" class="disabled-badge">{{
                      $t('agent.disabled') }}</Badge>
                    <GsTooltip :content="agent.config?.agent_mode === 'smart-reasoning' ? $t('agent.mode.agent') : $t('agent.mode.normal')" side="top">
                      <div class="feature-badge inline-flex h-6 min-w-6 items-center justify-center gap-1 rounded-md bg-muted px-1.5 text-xs font-medium text-muted-foreground [&_svg]:size-3.5"
                        :class="{ 'mode-normal': agent.config?.agent_mode === 'quick-answer', 'mode-agent': agent.config?.agent_mode === 'smart-reasoning' }">
                        <AppIcon :name="agent.config?.agent_mode === 'smart-reasoning' ? 'control-platform' : 'chat'"
                          :size="14" />
                      </div>
                    </GsTooltip>
                    <GsTooltip v-if="agent.config?.web_search_enabled" :content="$t('agent.features.webSearch')" side="top">
                      <div class="feature-badge web-search inline-flex h-6 min-w-6 items-center justify-center gap-1 rounded-md bg-muted px-1.5 text-xs font-medium text-muted-foreground [&_svg]:size-3.5">
                        <Globe />
                      </div>
                    </GsTooltip>
                    <GsTooltip v-if="agent.config?.knowledge_bases?.length || agent.config?.kb_selection_mode === 'all'" :content="$t('agent.features.knowledgeBase')" side="top">
                      <div class="feature-badge knowledge inline-flex h-6 min-w-6 items-center justify-center gap-1 rounded-md bg-muted px-1.5 text-xs font-medium text-muted-foreground [&_svg]:size-3.5">
                        <AppIcon name="folder" :size="14" />
                      </div>
                    </GsTooltip>
                    <GsTooltip v-if="agent.config?.mcp_services?.length || agent.config?.mcp_selection_mode === 'all'" :content="$t('agent.features.mcp')" side="top">
                      <div class="feature-badge mcp inline-flex h-6 min-w-6 items-center justify-center gap-1 rounded-md bg-muted px-1.5 text-xs font-medium text-muted-foreground [&_svg]:size-3.5">
                        <AppIcon name="extension" :size="14" />
                      </div>
                    </GsTooltip>
                    <GsTooltip v-if="agent.config?.multi_turn_enabled" :content="$t('agent.features.multiTurn')" side="top">
                      <div class="feature-badge multi-turn inline-flex h-6 min-w-6 items-center justify-center gap-1 rounded-md bg-muted px-1.5 text-xs font-medium text-muted-foreground [&_svg]:size-3.5">
                        <AppIcon name="chat-bubble" :size="14" />
                      </div>
                    </GsTooltip>
                  </div>
                </div>
                <!-- 右下角：内置 / 来源徽章（我创建 / 同空间其他成员） -->
                <div v-if="showAgentBuiltinBadge(agent)" class="builtin-badge inline-flex shrink-0 items-center gap-1 rounded-full border px-2 py-0.5 text-xs font-medium text-muted-foreground [&_svg]:size-3">
                  <AppIcon name="lock-on" :size="12" />
                  <span>{{ $t('agent.builtin') }}</span>
                </div>
                <ResourceOriginBadge v-else-if="showAgentOriginBadge(agent)" :variant="agentOriginVariant(agent)"
                  :creator-name="(agent as any).creator_name" />
              </div>
            </Card>
          </template>
        </div>

        <!-- 按空间筛选：该空间内全部智能体（含我共享的） -->
        <div v-if="spaceSelectionOrgId && spaceAgentsLoading" class="agent-list-main-loading flex min-h-[200px] items-center justify-center p-3">
          <Spinner />
        </div>
        <div v-else-if="spaceSelectionOrgId && sortedSpaceAgentsList.length > 0" :class="agentWrapClass">
          <template v-for="(shared, index) in sortedSpaceAgentsList" :key="'shared-' + shared.share_id">
            <!-- 我共享的：当前用户共享进本空间的智能体，只在首条 is_mine 上挂标题 -->
            <Button v-if="shared.is_mine && index === 0" type="button" variant="ghost" class="agent-section-header col-span-full mt-2 h-auto justify-start gap-1.5 rounded-md px-0 py-1 text-xs font-medium text-muted-foreground select-none hover:bg-transparent hover:text-foreground dark:hover:bg-transparent" :class="agentSectionHeaderClass" :aria-expanded="!isAgentSectionCollapsed('sharedByMe')" @click="toggleAgentSection('sharedByMe')">
              <AppIcon class="size-3.5" name="share" :size="14" />
              <span>{{ $t('agent.sections.sharedByMe') }}</span>
              <span class="agent-section-count rounded-full bg-muted px-1.5 text-[11px] tabular-nums">{{ spaceAgentSectionCounts.sharedByMe }}</span>
              <AppIcon class="size-3.5 agent-section-toggle ml-0.5 opacity-60"
                :name="isAgentSectionCollapsed('sharedByMe') ? 'chevron-right' : 'chevron-down'" :size="14" />
            </Button>
            <!-- 共享给我 · 可编辑：首次从 is_mine 进入共享 + editable -->
            <Button v-if="!shared.is_mine
              && isSharedAgentEditable(shared.permission)
              && (index === 0 || sortedSpaceAgentsList[index - 1].is_mine)" type="button" variant="ghost" class="agent-section-header col-span-full mt-2 h-auto justify-start gap-1.5 rounded-md px-0 py-1 text-xs font-medium text-muted-foreground select-none hover:bg-transparent hover:text-foreground dark:hover:bg-transparent" :class="agentSectionHeaderClass" :aria-expanded="!isAgentSectionCollapsed('sharedEditable')" @click="toggleAgentSection('sharedEditable')">
              <AppIcon class="size-3.5" name="usergroup-add" :size="14" />
              <AppIcon name="edit-1" :size="12" class="size-3 agent-section-subicon -ml-1" />
              <span>{{ $t('agent.sections.sharedEditable') }}</span>
              <span class="agent-section-count rounded-full bg-muted px-1.5 text-[11px] tabular-nums">{{ spaceAgentSectionCounts.sharedEditable }}</span>
              <AppIcon class="size-3.5 agent-section-toggle ml-0.5 opacity-60"
                :name="isAgentSectionCollapsed('sharedEditable') ? 'chevron-right' : 'chevron-down'" :size="14" />
            </Button>
            <!-- 共享给我 · 仅查看：首次从可编辑 / is_mine 进入 viewer -->
            <Button v-if="!shared.is_mine
              && !isSharedAgentEditable(shared.permission)
              && (index === 0
                || sortedSpaceAgentsList[index - 1].is_mine
                || isSharedAgentEditable(sortedSpaceAgentsList[index - 1].permission))" type="button" variant="ghost" class="agent-section-header col-span-full mt-2 h-auto justify-start gap-1.5 rounded-md px-0 py-1 text-xs font-medium text-muted-foreground select-none hover:bg-transparent hover:text-foreground dark:hover:bg-transparent" :class="agentSectionHeaderClass" :aria-expanded="!isAgentSectionCollapsed('sharedReadonly')" @click="toggleAgentSection('sharedReadonly')">
              <AppIcon class="size-3.5" name="usergroup-add" :size="14" />
              <AppIcon name="browse" :size="12" class="size-3 agent-section-subicon -ml-1" />
              <span>{{ $t('agent.sections.sharedReadonly') }}</span>
              <span class="agent-section-count rounded-full bg-muted px-1.5 text-[11px] tabular-nums">{{ spaceAgentSectionCounts.sharedReadonly }}</span>
              <AppIcon class="size-3.5 agent-section-toggle ml-0.5 opacity-60"
                :name="isAgentSectionCollapsed('sharedReadonly') ? 'chevron-right' : 'chevron-down'" :size="14" />
            </Button>
            <Item v-if="viewMode === 'list'" v-show="!isSpaceAgentCollapsed(shared)" size="sm"
              class="agent-row shared-agent-row group/row cursor-pointer flex-nowrap gap-3 rounded-none border-0 hover:bg-accent/50 focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-ring focus-visible:ring-0"
              role="link" tabindex="0" @keydown.enter.self.prevent="handleSpaceAgentCardClick(shared)" @keydown.space.self.prevent="handleSpaceAgentCardClick(shared)" @click="handleSpaceAgentCardClick(shared)">
              <ResourceCardAvatar kind="agent" :emoji="shared.agent?.avatar" />
              <div class="min-w-0 flex-1">
                <div class="truncate text-sm font-medium leading-snug text-foreground" :title="shared.agent?.name">{{ shared.agent?.name }}</div>
                <div class="mt-0.5 truncate text-xs text-muted-foreground" :title="shared.agent?.description || $t('agent.noDescription')">{{ shared.agent?.description || $t('agent.noDescription') }}</div>
              </div>
              <Badge variant="secondary" v-if="shared.disabled_by_me" class="disabled-badge shrink-0">{{ $t('agent.disabled') }}</Badge>
              <div class="hidden shrink-0 items-center gap-1.5 sm:flex">
                <GsTooltip :content="shared.agent?.config?.agent_mode === 'smart-reasoning' ? $t('agent.mode.agent') : $t('agent.mode.normal')" side="top">
                  <span class="inline-flex h-6 min-w-6 items-center justify-center rounded-md bg-muted px-1.5 text-muted-foreground [&_svg]:size-3.5">
                    <AppIcon :name="shared.agent?.config?.agent_mode === 'smart-reasoning' ? 'control-platform' : 'chat'" :size="14" />
                  </span>
                </GsTooltip>
                <GsTooltip v-if="shared.agent?.config?.web_search_enabled" :content="$t('agent.features.webSearch')" side="top">
                  <span class="inline-flex h-6 min-w-6 items-center justify-center rounded-md bg-muted px-1.5 text-muted-foreground [&_svg]:size-3.5"><Globe /></span>
                </GsTooltip>
                <GsTooltip v-if="shared.agent?.config?.knowledge_bases?.length || shared.agent?.config?.kb_selection_mode === 'all'" :content="$t('agent.features.knowledgeBase')" side="top">
                  <span class="inline-flex h-6 min-w-6 items-center justify-center rounded-md bg-muted px-1.5 text-muted-foreground [&_svg]:size-3.5"><AppIcon name="folder" :size="14" /></span>
                </GsTooltip>
                <GsTooltip v-if="shared.agent?.config?.mcp_services?.length || shared.agent?.config?.mcp_selection_mode === 'all'" :content="$t('agent.features.mcp')" side="top">
                  <span class="inline-flex h-6 min-w-6 items-center justify-center rounded-md bg-muted px-1.5 text-muted-foreground [&_svg]:size-3.5"><AppIcon name="extension" :size="14" /></span>
                </GsTooltip>
                <GsTooltip v-if="shared.agent?.config?.multi_turn_enabled" :content="$t('agent.features.multiTurn')" side="top">
                  <span class="inline-flex h-6 min-w-6 items-center justify-center rounded-md bg-muted px-1.5 text-muted-foreground [&_svg]:size-3.5"><AppIcon name="chat-bubble" :size="14" /></span>
                </GsTooltip>
              </div>
              <Popover v-if="!shared.is_mine && authStore.hasRole('admin')" :open="openMoreAgentId === 'shared-tab-' + shared.share_id" @update:open="(v: boolean) => { openMoreAgentId = v ? 'shared-tab-' + shared.share_id : null }">
                <PopoverTrigger as-child>
                  <Button variant="ghost" size="icon-sm" :aria-label="$t('common.expand')" class="more-wrap size-7 shrink-0 text-muted-foreground opacity-0 transition-opacity group-hover/row:opacity-100 group-focus-within/row:opacity-100 [@media(hover:none)]:opacity-100 data-[state=open]:opacity-100" :class="{ 'active-more !opacity-100 bg-accent': openMoreAgentId === 'shared-tab-' + shared.share_id }" :aria-expanded="openMoreAgentId === 'shared-tab-' + shared.share_id" aria-haspopup="true" @click.stop>
                    <AppIcon name="ellipsis" :size="16" aria-hidden="true" />
                  </Button>
                </PopoverTrigger>
                <PopoverContent align="end" class="gs-ui w-auto p-1 card-more-popup">
                  <div class="popup-menu flex min-w-40 flex-col">
                    <div class="popup-menu-item flex cursor-pointer items-center gap-2 rounded-sm px-2 py-1.5 text-sm text-popover-foreground outline-none hover:bg-accent hover:text-accent-foreground" @click="handleToggleSharedDisabledFromShared(shared)">
                      <AppIcon class="menu-icon size-4 text-muted-foreground" name="poweroff" />
                      <span>{{ shared.disabled_by_me ? $t('agent.enable') : $t('agent.disable') }}</span>
                    </div>
                  </div>
                </PopoverContent>
              </Popover>
            </Item>
            <Card v-else v-show="!isSpaceAgentCollapsed(shared)" class="agent-card shared-agent-card group/card relative min-h-[148px] cursor-pointer gap-3 p-4 shadow-xs transition-colors hover:bg-accent/50 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring" :class="{
              'agent-mode-normal': shared.agent?.config?.agent_mode === 'quick-answer',
              'agent-mode-agent': shared.agent?.config?.agent_mode === 'smart-reasoning'
            }" role="link" tabindex="0" @keydown.enter.self.prevent="handleSpaceAgentCardClick(shared)" @keydown.space.self.prevent="handleSpaceAgentCardClick(shared)" @click="handleSpaceAgentCardClick(shared)">
              <div class="card-header flex min-w-0 items-center gap-2.5 pr-16">
                <div class="card-header-left flex min-w-0 flex-1 items-center gap-2.5">
                  <ResourceCardAvatar kind="agent" :emoji="shared.agent?.avatar" />
                  <span class="card-title min-w-0 flex-1 truncate font-medium leading-snug text-foreground" :title="shared.agent?.name">{{ shared.agent?.name }}</span>
                </div>
                <Popover v-if="!shared.is_mine && authStore.hasRole('admin')" :open="openMoreAgentId === 'shared-tab-' + shared.share_id" @update:open="(v: boolean) => { openMoreAgentId = v ? 'shared-tab-' + shared.share_id : null }">
<PopoverTrigger as-child><Button variant="ghost" size="icon-sm" :aria-label="$t('common.expand')" class="more-wrap absolute top-3 right-10 size-7 text-muted-foreground data-[state=open]:opacity-100 opacity-0 transition-opacity group-hover/card:opacity-100 group-focus-within/card:opacity-100 [@media(hover:none)]:opacity-100" :class="{ 'active-more': openMoreAgentId === 'shared-tab-' + shared.share_id }" :aria-expanded="openMoreAgentId === 'shared-tab-' + shared.share_id" aria-haspopup="true"
                    @click.stop>
                    <AppIcon name="ellipsis" :size="16" aria-hidden="true" />
                  </Button></PopoverTrigger>
<PopoverContent align="end" class="gs-ui w-auto p-1 card-more-popup">
                    <div class="popup-menu flex min-w-40 flex-col">
                      <div class="popup-menu-item flex cursor-pointer items-center gap-2 rounded-sm px-2 py-1.5 text-sm text-popover-foreground outline-none hover:bg-accent hover:text-accent-foreground" @click="handleToggleSharedDisabledFromShared(shared)">
                        <AppIcon class="menu-icon size-4 text-muted-foreground" name="poweroff" />
                        <span>{{ shared.disabled_by_me ? $t('agent.enable') : $t('agent.disable') }}</span>
                      </div>
                    </div>
                  </PopoverContent>
</Popover>
              </div>
              <div class="card-content min-w-0 flex-1">
                <div class="card-description line-clamp-2 min-h-10 text-sm leading-5 text-muted-foreground" :class="{ 'is-empty': !shared.agent?.description }" :title="shared.agent?.description || $t('agent.noDescription')">
                  {{ shared.agent?.description || $t('agent.noDescription') }}</div>
              </div>
              <div class="card-bottom mt-auto flex min-w-0 flex-wrap items-center justify-between gap-2">
                <div class="bottom-left flex min-w-0 flex-1 items-center gap-2">
                  <div class="feature-badges flex flex-wrap items-center gap-1.5">
                    <Badge variant="secondary" v-if="shared.disabled_by_me" class="disabled-badge">{{
                      $t('agent.disabled') }}</Badge>
                    <GsTooltip :content="shared.agent?.config?.agent_mode === 'smart-reasoning' ? $t('agent.mode.agent') : $t('agent.mode.normal')" side="top">
                      <div class="feature-badge inline-flex h-6 min-w-6 items-center justify-center gap-1 rounded-md bg-muted px-1.5 text-xs font-medium text-muted-foreground [&_svg]:size-3.5"
                        :class="{ 'mode-normal': shared.agent?.config?.agent_mode === 'quick-answer', 'mode-agent': shared.agent?.config?.agent_mode === 'smart-reasoning' }">
                        <AppIcon
                          :name="shared.agent?.config?.agent_mode === 'smart-reasoning' ? 'control-platform' : 'chat'"
                          :size="14" />
                      </div>
                    </GsTooltip>
                    <GsTooltip v-if="shared.agent?.config?.web_search_enabled" :content="$t('agent.features.webSearch')" side="top">
                      <div class="feature-badge web-search inline-flex h-6 min-w-6 items-center justify-center gap-1 rounded-md bg-muted px-1.5 text-xs font-medium text-muted-foreground [&_svg]:size-3.5"><Globe /></div>
                    </GsTooltip>
                    <GsTooltip v-if="shared.agent?.config?.knowledge_bases?.length || shared.agent?.config?.kb_selection_mode === 'all'" :content="$t('agent.features.knowledgeBase')" side="top">
                      <div class="feature-badge knowledge inline-flex h-6 min-w-6 items-center justify-center gap-1 rounded-md bg-muted px-1.5 text-xs font-medium text-muted-foreground [&_svg]:size-3.5"><AppIcon name="folder" :size="14" /></div>
                    </GsTooltip>
                    <GsTooltip v-if="shared.agent?.config?.mcp_services?.length || shared.agent?.config?.mcp_selection_mode === 'all'" :content="$t('agent.features.mcp')" side="top">
                      <div class="feature-badge mcp inline-flex h-6 min-w-6 items-center justify-center gap-1 rounded-md bg-muted px-1.5 text-xs font-medium text-muted-foreground [&_svg]:size-3.5"><AppIcon name="extension" :size="14" /></div>
                    </GsTooltip>
                    <GsTooltip v-if="shared.agent?.config?.multi_turn_enabled" :content="$t('agent.features.multiTurn')" side="top">
                      <div class="feature-badge multi-turn inline-flex h-6 min-w-6 items-center justify-center gap-1 rounded-md bg-muted px-1.5 text-xs font-medium text-muted-foreground [&_svg]:size-3.5"><AppIcon name="chat-bubble" :size="14" /></div>
                    </GsTooltip>
                  </div>
                </div>
              </div>
            </Card>
          </template>
        </div>

        <!-- 空状态：全部（保留创建 CTA） -->
        <EmptyState illustration="1" v-if="!keyword.trim() && spaceSelection === 'all' && filteredAgents.length === 0 && !loading" :title="$t('agent.empty.title')"
          :description="$t('agent.empty.description')">
          <template #icon><ResourceIcon type="agent" :size="32" /></template>
          <Button v-if="authStore.hasRole('contributor')" data-guide="agent-list-create" @click="handleCreateAgent" class="agent-create-btn"><Plus />{{ $t('agent.createAgent') }}
          </Button>
          <Button variant="outline" v-if="authStore.hasRole('contributor') && assistantStore.pageAccess" @click="assistantCreateVisible = true" class="agent-create-btn"><Sparkles />
            
            {{ $t('assistant.create.agentAction') }}
          </Button>
        </EmptyState>

        <!-- 空状态：收藏 / 最近 — 不放创建按钮，参见 KnowledgeBaseList 的同处理由 -->
        <EmptyState v-if="!keyword.trim() && spaceSelection === 'favorites' && filteredAgents.length === 0 && !loading" icon="star" :title="$t('agent.empty.favoritesTitle')"
          :description="$t('agent.empty.favoritesDescription')" />
        <EmptyState v-if="!keyword.trim() && spaceSelection === 'recents' && filteredAgents.length === 0 && !loading" icon="history" :title="$t('agent.empty.recentsTitle')"
          :description="$t('agent.empty.recentsDescription')" />
        <!-- 空状态：我的 -->
        <EmptyState illustration="1" v-if="!keyword.trim() && spaceSelection === 'mine' && agents.length === 0 && !loading" :title="$t('agent.empty.title')"
          :description="$t('agent.empty.description')">
          <template #icon><ResourceIcon type="agent" :size="32" /></template>
          <Button v-if="authStore.hasRole('contributor')" @click="handleCreateAgent" class="agent-create-btn"><Plus />{{ $t('agent.createAgent') }}
          </Button>
          <Button variant="outline" v-if="authStore.hasRole('contributor') && assistantStore.pageAccess" @click="assistantCreateVisible = true" class="agent-create-btn"><Sparkles />
            
            {{ $t('assistant.create.agentAction') }}
          </Button>
        </EmptyState>
        <!-- 空状态：空间下 -->
        <EmptyState illustration="31" v-if="!keyword.trim() && spaceSelectionOrgId && !spaceAgentsLoading && spaceAgentsList.length === 0" :title="$t('agent.empty.sharedTitle')"
          :description="$t('agent.empty.sharedDescription')">
          <template #icon><ResourceIcon type="agent" :size="32" /></template>
        </EmptyState>
      </div>
    </div>

    <!-- 共享智能体 : fiche latérale (Sheet shadcn) -->
    <Sheet :open="sharedDetailVisible && !!currentSharedAgent" @update:open="(v: boolean) => { if (!v) closeSharedAgentDetail() }">
      <SheetContent side="right" class="gs-ui w-[360px] max-w-[90vw] gap-0 p-0">
        <SheetHeader class="border-b px-6 py-5">
          <SheetTitle>{{ $t('agent.detail.title') }}</SheetTitle>
        </SheetHeader>
        <dl v-if="currentSharedAgent" class="m-0 flex flex-1 flex-col gap-5 overflow-y-auto p-6">
          <div class="flex flex-col gap-1">
            <dt class="text-xs text-muted-foreground">{{ $t('agent.editor.name') }}</dt>
            <dd class="m-0 text-sm text-foreground">{{ currentSharedAgent.agent?.name }}</dd>
          </div>
          <div class="flex flex-col gap-1">
            <dt class="text-xs text-muted-foreground">{{ $t('knowledgeList.detail.sourceOrg') }}</dt>
            <dd class="m-0 inline-flex items-center gap-1.5 text-sm text-foreground"><Users class="size-4 text-muted-foreground" aria-hidden="true" />{{ currentSharedAgent.org_name }}</dd>
          </div>
          <div class="flex flex-col gap-1">
            <dt class="text-xs text-muted-foreground">{{ $t('knowledgeList.detail.myPermission') }}</dt>
            <dd class="m-0 text-sm text-foreground">{{ $t('organization.share.permissionReadonly') }}</dd>
          </div>
          <template v-if="currentSharedAgent.agent?.config">
            <p class="m-0 border-t pt-4 text-sm font-semibold text-foreground">{{ $t('agent.shareScope.title') }}</p>
          <div class="flex flex-col gap-1">
            <dt class="text-xs text-muted-foreground">{{ $t('agent.shareScope.knowledgeBase') }}</dt>
            <dd class="m-0 text-sm text-foreground">{{ sharedAgentKbScopeText }}</dd>
          </div>
          <div class="flex flex-col gap-1">
            <dt class="text-xs text-muted-foreground">{{ $t('agent.shareScope.chatModel') }}</dt>
            <dd class="m-0 text-sm text-foreground">{{ currentSharedAgent.agent.config.model_id ? $t('agent.shareScope.modelConfigured') : $t('agent.shareScope.modelNotSet') }}</dd>
          </div>
          <div v-if="sharedAgentUsesKb" class="flex flex-col gap-1">
            <dt class="text-xs text-muted-foreground">{{ $t('agent.shareScope.rerankModel') }}</dt>
            <dd class="m-0 text-sm text-foreground">{{ currentSharedAgent.agent.config.rerank_model_id ? $t('agent.shareScope.modelConfigured') : $t('agent.shareScope.modelNotSet') }}</dd>
          </div>
          <div class="flex flex-col gap-1">
            <dt class="text-xs text-muted-foreground">{{ $t('agent.shareScope.webSearch') }}</dt>
            <dd class="m-0 text-sm text-foreground">{{ currentSharedAgent.agent.config.web_search_enabled ? $t('agent.shareScope.enabled') : $t('agent.shareScope.disabled') }}</dd>
          </div>
          <div class="flex flex-col gap-1">
            <dt class="text-xs text-muted-foreground">{{ $t('agent.shareScope.mcp') }}</dt>
            <dd class="m-0 text-sm text-foreground">{{ sharedAgentMcpScopeText }}</dd>
          </div>
          </template>
        </dl>
        <SheetFooter class="border-t px-6 py-4">
          <Button v-if="currentSharedAgent" class="w-full" @click="handleUseSharedAgentInChat(currentSharedAgent)">
            <MessageSquare />{{ $t('agent.detail.useInChat') }}
          </Button>
        </SheetFooter>
      </SheetContent>
    </Sheet>

    <AssistantCreateDialog v-model:visible="assistantCreateVisible" kind="agent" @manual="handleCreateAgent" />

    <!-- 智能体编辑器弹窗 -->
    <AgentEditorModal :visible="editorVisible" :mode="editorMode" :agent="editingAgent"
      :initialSection="editorInitialSection"
      :initialHighlightField="editorInitialHighlightField"
      :readOnly="editorMode === 'edit' && editingAgent != null && !canManageAgent(editingAgent as AgentWithUI)"
      @update:visible="editorVisible = $event" @success="handleEditorSuccess" />

    <TenantModelsGuide :when="showAgentTenantModelsGuide" variant="agent" />
    <ContextualGuide tour="agentList" :when="showAgentListContextualGuide" />
  </div>
</template>

<script setup lang="ts">
import { Card } from '@/components/ui/card'
import { Sheet, SheetContent, SheetFooter, SheetHeader, SheetTitle } from '@/components/ui/sheet'
import { Globe, MessageSquare, Plus, Sparkles, Users, X } from '@lucide/vue'
import { Item } from '@/components/ui/item'
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import GsTooltip from '@/components/gs/GsTooltip.vue'
import { Skeleton } from '@/components/ui/skeleton'
import { Spinner } from '@/components/ui/spinner'
import { toast } from 'vue-sonner'
import AppIcon from '@/components/gs/AppIcon.vue'
import { useAssistantDataChange } from '@/utils/assistantDataChange'
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import EmptyState from '@/components/EmptyState.vue'
import ResourceIcon from '@/components/icons/ResourceIcon.vue'
import { useConfirmDelete } from '@/components/settings/useConfirmDelete'
import { deleteAgent, copyAgent, type CustomAgent } from '@/api/agent'
import { useChatResourcesStore } from '@/stores/chatResources'
import { useI18n } from 'vue-i18n'
import { createSessions } from '@/api/chat/index'
import { useOrganizationStore } from '@/stores/organization'
import { setSharedAgentDisabledByMe, listOrganizationSharedAgents } from '@/api/organization'
import { useSettingsStore } from '@/stores/settings'
import { useMenuStore } from '@/stores/menu'
import type { SharedAgentInfo, OrganizationSharedAgentItem } from '@/api/organization'
import AgentEditorModal from './AgentEditorModal.vue'
import AssistantCreateDialog from '@/components/assistant/AssistantCreateDialog.vue'
import { useAssistantStore } from '@/stores/assistant'
import { useAssistantPageContext } from '@/composables/useAssistantPageContext'
import ContextualGuide from '@/components/ContextualGuide.vue'
import TenantModelsGuide from '@/components/TenantModelsGuide.vue'
import { focusAgentEditorSection, markContextualGuideDone } from '@/config/contextualGuides'
import { useTenantModelReadiness } from '@/composables/useTenantModelReadiness'
import { useUIStore } from '@/stores/ui'
import ResourceCardAvatar from '@/components/ResourceCardAvatar.vue'
import GsResourceToolbar from '@/components/gs/GsResourceToolbar.vue'
import GsSearchSelect from '@/components/gs/GsSearchSelect.vue'
import { useResourceViewMode } from '@/composables/useResourceViewMode'
import { matchesResourceQuery } from '@/utils/resourceListSearch'
import ResourceSortControl from '@/components/ResourceSortControl.vue'
import ResourceOriginBadge from '@/components/ResourceOriginBadge.vue'
import { shouldShowResourceOriginBadge } from '@/utils/card-list-badge'
import { useAuthStore } from '@/stores/auth'
import { useListUrlState } from '@/composables/useListUrlState'
import { useResourcePins } from '@/composables/useResourcePins'
import { integrationSectionKey } from '@/config/settingsRoute'
import {
  DEFAULT_RESOURCE_SORT,
  sortResourcesWithinGroups,
  type ResourceSortAccessors,
  type ResourceSortValue,
} from '@/utils/resourceSorting'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()
const assistantStore = useAssistantStore()
const assistantCreateVisible = ref(false)
const uiStore = useUIStore()
const orgStore = useOrganizationStore()
const chatResources = useChatResourcesStore()
const { loaded: modelsReadyLoaded, isReadyForAgent } = useTenantModelReadiness()
const selectedResourceSort = ref<ResourceSortValue>(DEFAULT_RESOURCE_SORT)

interface AgentWithUI extends CustomAgent {
  showMore?: boolean
  /** 当前空间在对话下拉中停用（仅影响本空间） */
  disabled_by_me?: boolean
}

/** Merged agent for "all" tab: my agents (isMine: true) or shared
 *  (isMine: false, org_name, source_tenant_id, share_id, permission, disabled_by_me?).
 *  `permission` drives the「可编辑 / 仅查看」分组，仅在 shared 分支携带。 */
type DisplayAgent = (AgentWithUI & { isMine: true }) | (CustomAgent & { isMine: false; org_name: string; source_tenant_id: number; share_id: string; permission?: string; showMore?: boolean; disabled_by_me?: boolean })

const flatAgentSortAccessors: ResourceSortAccessors<any> = {
  getName: item => item?.name,
  getUpdatedAt: item => item?.updated_at ?? item?.shared_at,
  getCreatedAt: item => item?.created_at ?? item?.shared_at,
}

const sharedAgentSortAccessors: ResourceSortAccessors<OrganizationSharedAgentItem> = {
  getName: item => item.agent?.name,
  getUpdatedAt: item => item.agent?.updated_at ?? item.shared_at,
  getCreatedAt: item => item.agent?.created_at ?? item.shared_at,
}

const displayAgentSortGroup = (item: DisplayAgent) => {
  if (item.is_builtin) return 'builtin'
  if (item.isMine) return isMyAgent(item) ? 'mine' : 'tenantOthers'
  return isSharedAgentEditable(item.permission) ? 'sharedEditable' : 'sharedReadonly'
}

const sortDisplayAgents = (items: readonly DisplayAgent[]) => sortResourcesWithinGroups(
  items,
  selectedResourceSort.value,
  displayAgentSortGroup,
  ['builtin', 'mine', 'tenantOthers', 'sharedEditable', 'sharedReadonly'],
  flatAgentSortAccessors,
)

// 左侧空间选择：默认根据当前角色决定。
// 与 KnowledgeBaseList 同款逻辑：Viewer 在当前空间里通常没有自建智能体，
// 默认落到 "all" 才能看到内置 + 共享给我的；Contributor 以上仍默认 "mine"。
// State synced to `?scope=` so links are shareable. The "mine" value is
// retained for back-compat with existing links; its display label is
// shown as the current workspace in the scope tabs.
const defaultScope: 'all' | 'mine' = authStore.hasRole('contributor') ? 'mine' : 'all'
const { scope: spaceSelection, creator: creatorFilter, query: keyword } = useListUrlState({
  defaultScope,
  defaultCreator: 'all',
})

// Per-user favorites + recents (localStorage-backed). See useResourcePins.
const pins = useResourcePins()
const agentFavoritesCount = computed(
  () => pins.favorites.value.filter((e) => e.type === 'agent').length
)
const agentRecentsCount = computed(
  () => pins.recents.value.filter((e) => e.type === 'agent').length
)
const agents = ref<AgentWithUI[]>([])
const sharedAgents = computed<SharedAgentInfo[]>(() => orgStore.sharedAgents || [])
const allAgentsCount = computed(() => agents.value.length + sharedAgents.value.length)

// Same gotcha as KnowledgeBaseList: keep the reserved-scope set in sync
// with the scope tabs' pseudo-scopes (favorites / recents / shared /
// mine / all). Anything not in here is treated as an org/space id, which
// is what triggers the per-space fetch + "no shared agents" empty state.
const RESERVED_SCOPES = new Set(['all', 'mine', 'shared', 'favorites', 'recents'])
const spaceSelectionOrgId = computed(() => {
  const s = spaceSelection.value
  return !!s && !RESERVED_SCOPES.has(s)
})

// 空间视角：该空间内全部智能体（含我共享的），选中空间时请求新接口
const spaceAgentsList = ref<OrganizationSharedAgentItem[]>([])
const spaceAgentsLoading = ref(false)
const spaceAgentCountByOrg = ref<Record<string, number>>({})

// 各空间下的共享智能体数量（用于侧栏展示）：优先用接口返回的该空间总数
const sharedCountByOrg = computed<Record<string, number>>(() => {
  const map: Record<string, number> = {}
  sharedAgents.value.forEach(s => {
    const id = s.organization_id
    if (!id) return
    map[id] = (map[id] || 0) + 1
  })
    ; (orgStore.organizations || []).forEach(org => {
      if (map[org.id] === undefined) map[org.id] = 0
    })
  return map
})
const effectiveSharedCountByOrg = computed<Record<string, number>>(() => {
  const base = sharedCountByOrg.value
  const merged = { ...base }
  Object.keys(spaceAgentCountByOrg.value).forEach(orgId => {
    merged[orgId] = spaceAgentCountByOrg.value[orgId]
  })
  return merged
})

// Barre commune (GsResourceToolbar) : portées en onglets, espace partagé en
// liste déroulante à droite, et choix Liste / Grille mémorisé pour cette page.
const viewMode = useResourceViewMode('agents', 'grid')
const scopeTabs = computed(() => authStore.isLiteMode ? [] : [
  { value: 'all', label: t('listSpaceSidebar.all'), count: allAgentsCount.value },
  { value: 'favorites', label: t('listSpaceSidebar.favorites'), count: agentFavoritesCount.value },
  { value: 'recents', label: t('listSpaceSidebar.recents'), count: agentRecentsCount.value },
  { value: 'mine', label: t('listSpaceSidebar.workspace'), count: agents.value.length },
])
const scopeTab = computed({
  get: () => spaceSelection.value,
  set: (value: string) => { if (value) spaceSelection.value = value },
})
const selectedSpace = computed(() => spaceSelectionOrgId.value ? spaceSelection.value : '')
const spaceOptions = computed(() => (orgStore.organizations || [])
  .filter(org => (effectiveSharedCountByOrg.value[org.id] ?? 0) > 0 || org.id === selectedSpace.value)
  .map(org => ({ label: org.name, value: org.id })))
// Grille : les cartes d'origine. Liste : un seul cadre, une ligne par agent,
// les titres de groupe deviennent des bandeaux pleine largeur.
const agentWrapClass = computed(() => viewMode.value === 'list'
  ? 'agent-row-wrap flex flex-col divide-y overflow-hidden rounded-xl border bg-card shadow-xs'
  : 'agent-card-wrap grid grid-cols-[repeat(auto-fill,minmax(min(100%,270px),1fr))] gap-3')
const agentSectionHeaderClass = computed(() => viewMode.value === 'list'
  ? 'mt-0 rounded-none bg-muted/40 px-4 has-[>svg]:px-4 py-1.5 hover:bg-muted/60 dark:hover:bg-muted/60'
  : '')

// Favorites / Recents view: hydrate pinned ids against own + shared agents.
const agentResourceIndex = computed(() => {
  const map = new Map<string, { agent: any; isMine: boolean; shared?: SharedAgentInfo }>()
  for (const a of agents.value) map.set(a.id, { agent: a, isMine: true })
  for (const s of sharedAgents.value) {
    if (s.agent && !map.has(s.agent.id)) map.set(s.agent.id, { agent: s.agent, isMine: false, shared: s })
  }
  return map
})

const favoritesAgentList = computed<DisplayAgent[]>(() => {
  return pins.favorites.value
    .filter((e) => e.type === 'agent')
    .map((e) => {
      const entry = agentResourceIndex.value.get(e.id)
      if (!entry) return null
      if (entry.isMine) return { ...entry.agent, isMine: true as const, showMore: false }
      const s = entry.shared!
      return {
        ...entry.agent,
        isMine: false as const,
        org_name: s.org_name,
        source_tenant_id: s.source_tenant_id,
        share_id: s.share_id,
        disabled_by_me: s.disabled_by_me,
        showMore: false,
      } as DisplayAgent
    })
    .filter((x): x is DisplayAgent => x !== null)
})

const recentsAgentList = computed<DisplayAgent[]>(() => {
  return pins.recents.value
    .filter((e) => e.type === 'agent')
    .map((e) => {
      const entry = agentResourceIndex.value.get(e.id)
      if (!entry) return null
      if (entry.isMine) return { ...entry.agent, isMine: true as const, showMore: false }
      const s = entry.shared!
      return {
        ...entry.agent,
        isMine: false as const,
        org_name: s.org_name,
        source_tenant_id: s.source_tenant_id,
        share_id: s.share_id,
        disabled_by_me: s.disabled_by_me,
        showMore: false,
      } as DisplayAgent
    })
    .filter((x): x is DisplayAgent => x !== null)
})

const unsearchedFilteredAgents = computed<DisplayAgent[]>(() => {
  if (spaceSelection.value === 'favorites') return sortDisplayAgents(favoritesAgentList.value)
  if (spaceSelection.value === 'recents') return sortDisplayAgents(recentsAgentList.value)
  if (spaceSelection.value === 'mine') {
    return sortDisplayAgents(agents.value.map(a => ({ ...a, isMine: true as const })))
  }
  if (spaceSelection.value !== 'all') return []
  const list: DisplayAgent[] = []
  // 本空间内的 agent 拆成 内置 → 我创建 → 同事创建 三段。
  // 内置（is_builtin=true）和"个人所有权"是两个维度的概念，置顶为单独
  // 一段；它们的 created_by 始终为空，跟在「同事/无创建者」桶里反而让
  // tenantOthers 段同时混入"系统内置 + 历史无 owner 的自定义"两类，
  // 语义不清。
  const builtin: AgentWithUI[] = []
  const ownMine: AgentWithUI[] = []
  const teammateMine: AgentWithUI[] = []
  agents.value.forEach(a => {
    if (a.is_builtin) builtin.push(a)
    else if (isMyAgent(a)) ownMine.push(a)
    else teammateMine.push(a)
  })
  builtin.forEach(a => list.push({ ...a, isMine: true as const }))
  ownMine.forEach(a => list.push({ ...a, isMine: true as const }))
  teammateMine.forEach(a => list.push({ ...a, isMine: true as const }))
  // 共享区按 share permission 排序：editor/admin 在前，viewer 在后，
  // 让「共享给我 · 可编辑 / 仅查看」分组标题正好落在过渡处。即便当前角色
  // 不显示分组标题，排序也保留——展示更可预测。
  const sortedShared = [...sharedAgents.value].sort((a, b) => {
    const aE = isSharedAgentEditable(a.permission) ? 0 : 1
    const bE = isSharedAgentEditable(b.permission) ? 0 : 1
    return aE - bE
  })
  sortedShared.forEach(shared => {
    if (!shared.agent) return
    list.push({
      ...shared.agent,
      isMine: false as const,
      org_name: shared.org_name,
      source_tenant_id: shared.source_tenant_id,
      share_id: shared.share_id,
      permission: shared.permission,
      disabled_by_me: shared.disabled_by_me,
      showMore: false
    } as DisplayAgent)
  })
  return sortDisplayAgents(list)
})
const filteredAgents = computed(() => unsearchedFilteredAgents.value.filter(item => matchesResourceQuery(item, keyword.value)))

// 「工作空间」固定保持“内置 → 我创建 → 同事创建”，用户选择只影响组内顺序。
const unsearchedSortedMineAgents = computed(() => {
  return sortResourcesWithinGroups(
    agents.value,
    selectedResourceSort.value,
    item => item.is_builtin ? 'builtin' : isMyAgent(item) ? 'mine' : 'tenantOthers',
    ['builtin', 'mine', 'tenantOthers'],
    flatAgentSortAccessors,
  )
})
const sortedMineAgents = computed(() => unsearchedSortedMineAgents.value.filter(item => matchesResourceQuery(item, keyword.value)))

// 空间视角固定保持“我共享的 → 可编辑 → 仅查看”，用户选择只影响组内顺序。
const unsearchedSortedSpaceAgentsList = computed(() => {
  return sortResourcesWithinGroups(
    spaceAgentsList.value,
    selectedResourceSort.value,
    item => item.is_mine
      ? 'sharedByMe'
      : isSharedAgentEditable(item.permission) ? 'sharedEditable' : 'sharedReadonly',
    ['sharedByMe', 'sharedEditable', 'sharedReadonly'],
    sharedAgentSortAccessors,
  )
})
const sortedSpaceAgentsList = computed(() => unsearchedSortedSpaceAgentsList.value.filter(item => matchesResourceQuery(item.agent, keyword.value)))
const loading = ref(false)
const confirmDelete = useConfirmDelete()
const sharedDetailVisible = ref(false)
const currentSharedAgent = ref<SharedAgentInfo | null>(null)
const sharedAgentUsesKb = computed(() => {
  const c = currentSharedAgent.value?.agent?.config
  if (!c) return false
  return c.kb_selection_mode !== 'none' && c.kb_selection_mode !== undefined
})
const sharedAgentKbScopeText = computed(() => {
  const c = currentSharedAgent.value?.agent?.config
  if (!c) return t('agent.shareScope.kbNone')
  if (c.kb_selection_mode === 'all') return t('agent.shareScope.kbAll')
  if (c.kb_selection_mode === 'selected' && c.knowledge_bases?.length) return t('agent.shareScope.kbSelected', { count: c.knowledge_bases.length })
  return t('agent.shareScope.kbNone')
})
const sharedAgentMcpScopeText = computed(() => {
  const c = currentSharedAgent.value?.agent?.config
  if (!c) return t('agent.shareScope.mcpNone')
  if (c.mcp_selection_mode === 'all') return t('agent.shareScope.mcpAll')
  if (c.mcp_selection_mode === 'selected' && c.mcp_services?.length) return t('agent.shareScope.mcpSelected', { count: c.mcp_services.length })
  return t('agent.shareScope.mcpNone')
})
const editorVisible = ref(false)
const editorMode = ref<'create' | 'edit'>('create')
const editingAgent = ref<CustomAgent | null>(null)
useAssistantPageContext(() => {
  const agent = editingAgent.value
  if (!editorVisible.value || editorMode.value !== 'edit' || !agent) return null
  if (!agents.value.some(own => own.id === agent.id && own.tenant_id === agent.tenant_id)) return null
  return { page: 'agent_editor', agentId: agent.id, agentName: agent.name }
})
const editorInitialSection = ref<string>('basic')
const editorInitialHighlightField = ref<string>('')
/** 当前打开三点菜单的卡片 agent.id（用于受控弹出层，避免 computed 项无持久引用导致菜单不响应） */
const openMoreAgentId = ref<string | null>(null)

const showAgentListEmpty = computed(() => {
  if (loading.value || keyword.value.trim()) return false
  if (!authStore.hasRole('contributor')) return false
  if (spaceSelection.value === 'all' && filteredAgents.value.length === 0) return true
  if (spaceSelection.value === 'mine' && agents.value.length === 0) return true
  return false
})

const showAgentTenantModelsGuide = computed(
  () => modelsReadyLoaded.value && showAgentListEmpty.value && !isReadyForAgent.value,
)

const showAgentListContextualGuide = computed(
  () => showAgentListEmpty.value && isReadyForAgent.value && !editorVisible.value,
)

const applyAgentListData = (res: { data: CustomAgent[]; disabled_own_agent_ids: string[] }) => {
  const disabledOwnIds = res.disabled_own_agent_ids || []
  agents.value = (res.data || []).map((agent: CustomAgent) => ({
    ...agent,
    showMore: false,
    disabled_by_me: disabledOwnIds.includes(agent.id)
  }))
  void checkAndOpenEditModal()
}

const fetchList = (force = false) => {
  loading.value = true
  return Promise.all([
    chatResources.fetchAgentsForList({ creator: creatorFilter.value }, force).then(applyAgentListData),
    orgStore.fetchOrganizations({ force }),
    orgStore.fetchSharedAgents({ force }),
  ]).finally(() => { loading.value = false }).then(() => {
    void checkAndOpenEditModal()
    // 各空间智能体数量已由 GET /organizations 的 resource_counts 带回，存于 orgStore.resourceCounts
    const counts = orgStore.resourceCounts?.agents?.by_organization
    if (counts) spaceAgentCountByOrg.value = { ...counts }
  })
}

// 检查 URL 参数并打开编辑模态框
const resolveAgentForEdit = (editId: string, sourceTenantId?: string): CustomAgent | null => {
  const own = agents.value.find(a => a.id === editId)
  if (own) return own
  if (sourceTenantId) {
    const shared = sharedAgents.value.find(
      s => s.agent?.id === editId && String(s.source_tenant_id) === sourceTenantId,
    )
    if (shared?.agent) return shared.agent as CustomAgent
  }
  return null
}

let editOpenGeneration = 0

const checkAndOpenEditModal = async () => {
  const generation = ++editOpenGeneration
  const editId = route.query.edit as string
  const section = route.query.section as string
  const sourceTenantId = route.query.sourceTenantId as string | undefined
  if (editId && (section === 'im' || section === 'embed' || section === 'integrations' || section === 'integration-im' || section === 'integration-embed')) {
    const tab = section === 'embed' || section === 'integration-embed' ? 'embed' : 'im'
    router.replace({
      path: '/platform/settings',
      query: { section: integrationSectionKey(tab), agentId: editId },
    })
    return
  }
  if (editId) {
    const agent = resolveAgentForEdit(editId, sourceTenantId)
    // A route change can remove a creator filter before the corresponding
    // all-agent fetch completes. Keep the deep-link query intact so the list
    // refresh callback can resolve and open the target instead of losing it.
    if (!agent) return

    const requestedSection = section || 'basic'
    const requestedHighlight = (route.query.highlight as string) || ''
    if (
      editorVisible.value
      && editingAgent.value?.id === agent.id
      && !requestedHighlight
    ) {
      // Global Settings may be covering this exact editor. Preserve any
      // unsaved draft and focus the requested configuration section in place.
      editorInitialSection.value = requestedSection
      focusAgentEditorSection(requestedSection)
    } else {
      // A global Settings dialog can be opened on top of an existing agent
      // editor. Flush visible=false before loading the deep-linked target so
      // AgentEditorModal's visibility watcher rebuilds its form data.
      editorVisible.value = false
      await nextTick()
      if (generation !== editOpenGeneration) return
      editingAgent.value = agent
      editorMode.value = 'edit'
      editorInitialSection.value = requestedSection
      editorInitialHighlightField.value = requestedHighlight
      editorVisible.value = true
    }
    if (generation !== editOpenGeneration) return
    // Drop the transient edit/section params but preserve other filter
    // state (scope / creator / q) so refreshing doesn't reset the view.
    const { edit: _e, section: _s, highlight: _h, sourceTenantId: _st, ...rest } = route.query
    router.replace({ path: route.path, query: rest })
  }
}

// Also re-run when the query mutates while this view is already mounted —
// e.g. the IM overview dialog navigating here via router.push lands on the
// same route, so onMounted alone never fires and the editor would only open
// after a manual refresh.
watch(
  () => route.query.edit,
  (v) => {
    if (v && (agents.value.length > 0 || sharedAgents.value.length > 0)) {
      void checkAndOpenEditModal()
    }
  },
)

// 监听菜单创建智能体事件
const handleOpenAgentEditor = (event: CustomEvent) => {
  if (event.detail?.mode === 'create') {
    openCreateModal()
  }
}

// 选中空间时请求该空间内全部智能体（含我共享的）
watch(spaceSelection, (val) => {
  if (val === 'all' || val === 'mine' || !val) {
    spaceAgentsList.value = []
    return
  }
  spaceAgentsLoading.value = true
  listOrganizationSharedAgents(val).then((res) => {
    if (res.success && res.data) {
      spaceAgentsList.value = res.data
      spaceAgentCountByOrg.value = { ...spaceAgentCountByOrg.value, [val]: res.data.length }
    } else {
      spaceAgentsList.value = []
    }
  }).finally(() => {
    spaceAgentsLoading.value = false
  })
}, { immediate: true })

// Refetch when the creator filter flips so the server applies the
// predicate uniformly (also keeps built-in agents always present, see
// the matching block in custom_agent.go).
watch(creatorFilter, () => {
  fetchList(true)
})

useAssistantDataChange(() => { void fetchList(true) }, { areas: ['agent'] })

onMounted(() => {
  fetchList()
  window.addEventListener('openAgentEditor', handleOpenAgentEditor as EventListener)
})

onUnmounted(() => {
  window.removeEventListener('openAgentEditor', handleOpenAgentEditor as EventListener)
})

const handleCardClick = (agent: DisplayAgent | AgentWithUI) => {
  if (openMoreAgentId.value === agent.id) return
  // Track recency before any branch — Recents should reflect what the
  // user *looked at*, not only what they edited.
  pins.touchRecent('agent', agent.id)
  if ('isMine' in agent && !agent.isMine) {
    const shared = sharedAgents.value.find(s => s.agent?.id === agent.id && s.source_tenant_id === agent.source_tenant_id)
    if (shared) openSharedAgentDetail(shared)
    return
  }
  handleEdit(agent as AgentWithUI)
}

const toggleFavoriteAgent = (agentId: string, evt?: Event) => {
  evt?.stopPropagation()
  pins.toggleFavorite('agent', agentId)
}
const isAgentFavorited = (agentId: string) => pins.isFavorite('agent', agentId)

function openSharedAgentDetail(shared: SharedAgentInfo) {
  currentSharedAgent.value = shared
  sharedDetailVisible.value = true
}

/** 空间视角下点击卡片：我共享的进编辑，他人共享的打开详情抽屉 */
function handleSpaceAgentCardClick(shared: OrganizationSharedAgentItem) {
  if (shared.is_mine && shared.agent) {
    handleEdit({ ...shared.agent, showMore: false, disabled_by_me: shared.disabled_by_me } as AgentWithUI)
  } else {
    openSharedAgentDetail(shared)
  }
}

function closeSharedAgentDetail() {
  sharedDetailVisible.value = false
  currentSharedAgent.value = null
}

/** 在对话中使用共享智能体：创建新会话并跳转 */
async function handleUseSharedAgentInChat(shared: SharedAgentInfo) {
  if (!shared.agent?.id) return
  closeSharedAgentDetail()
  const settingsStore = useSettingsStore()
  const menuStore = useMenuStore()
  settingsStore.selectAgent(shared.agent.id, String(shared.source_tenant_id))
  try {
    const res = await createSessions({})
    if (res?.data?.id) {
      const sessionId = res.data.id
      const now = new Date().toISOString()
      menuStore.updataMenuChildren({
        title: t('createChat.newSessionTitle'),
        path: `chat/${sessionId}`,
        id: sessionId,
        isMore: false,
        isNoTitle: true,
        created_at: now,
        updated_at: now
      })
      menuStore.changeIsFirstSession(false)
      router.push({
        path: `/platform/chat/${sessionId}`,
        query: { agent_id: shared.agent.id, source_tenant_id: String(shared.source_tenant_id) }
      })
    } else {
      toast.error(t('createChat.messages.createFailed'))
    }
  } catch (e) {
    console.error('Create session for shared agent failed', e)
    toast.error(t('createChat.messages.createError'))
  }
}

const handleEdit = (agent: AgentWithUI) => {
  openMoreAgentId.value = null
  editingAgent.value = agent
  editorMode.value = 'edit'
  editorInitialSection.value = 'basic'
  editorInitialHighlightField.value = ''
  editorVisible.value = true
}

// canManageAgent mirrors the server-side OwnedAgentOrAdmin guard
// (PR 5 #1303): the agent's creator may always edit / delete; otherwise
// Admin+ is required. Built-in agents have created_by="" → only Admin+
// matches, which lines up with the "Admin can mutate tenant-owned
// agents" rule. The server still enforces the same matrix on every
// mutation; this gate just hides buttons the user has no authority
// to use.
function canManageAgent(agent: AgentWithUI): boolean {
  const userId = authStore.user?.id || ''
  const creatorId = (agent as any).created_by || ''
  // A creator demoted to Viewer no longer manages it (access.CreatorRoleFloor).
  if (creatorId && userId && creatorId === userId && authStore.hasRole('contributor')) return true
  return authStore.hasRole('admin')
}

// isMyAgent 仅用于卡片来源徽章在「我创建」与「同空间其他成员创建」之间切换。
// 跟 canManageAgent 区别：管理权限有 admin 兜底；徽章纯粹按 created_by 匹配。
// 内建 agent（created_by=""）也归到非 mine 一档，由模板上的 builtin 分支
// 提前拦截，不会落到 ResourceOriginBadge。
function isMyAgent(agent: { created_by?: string }): boolean {
  const userId = authStore.user?.id || ''
  return !!(agent.created_by && userId && agent.created_by === userId)
}

// agentOriginVariant 跟 kbOriginVariant 对齐：右下角徽章不再重复空间名
// （顶部 TenantSelector 已经标了空间身份），所有角色都用 creator 变体。
// 内建 agent 走 v-else 前的 builtin 分支，到不了这里。
function agentOriginVariant(agent: { created_by?: string }): 'mine' | 'creator' {
  return isMyAgent(agent) ? 'mine' : 'creator'
}

function showAgentOriginBadge(agent: { created_by?: string; creator_name?: string }): boolean {
  return shouldShowResourceOriginBadge({
    section: agentSectionOf(agent),
    variant: agentOriginVariant(agent),
    creatorName: (agent as any).creator_name,
    showSectionHeaders: true,
  })
}

function showAgentBuiltinBadge(agent: { is_builtin?: boolean }): boolean {
  if (!agent.is_builtin) return false
  return shouldShowResourceOriginBadge({
    section: agentSectionOf(agent),
    variant: 'mine',
    showSectionHeaders: true,
  })
}

// 按共享资源的实际权限划分可编辑和只读分组。
const AGENT_EDITABLE_PERMS = new Set(['admin', 'editor'])
function isSharedAgentEditable(perm: string | undefined): boolean {
  return !!perm && AGENT_EDITABLE_PERMS.has(perm)
}
// 同空间、非当前用户创建的 Agent 分组标题。
// contributor / viewer 在本空间里对这些 Agent 没有写权限，所以打"仅查看"；
// admin / owner 对整个空间都有编辑权限，"仅查看"反而误导，统一改成
// "本空间 · 其他成员"——按所有权而非权限来标注。
const tenantSectionLabelKey = computed(() =>
  authStore.hasRole('admin')
    ? 'agent.sections.tenantOthers'
    : 'agent.sections.tenantReadonly'
)

// 与 KB 列表 .tenantSectionIconName 同理：admin/owner 看到"其他成员"配
// usergroup（多人）；contributor/viewer 看到"仅查看"配 browse（眼睛）。
const tenantSectionIconName = computed(() =>
  authStore.hasRole('admin') ? 'usergroup' : 'browse'
)

// 分组折叠：ephemeral，只在当前会话生效。和 KnowledgeBaseList 共用同一套
// 思路——空 Set = 全展开，避免新增分段还得维护默认值。
type AgentSectionKey = 'builtin' | 'mine' | 'tenantOthers' | 'sharedByMe' | 'sharedEditable' | 'sharedReadonly'
const collapsedAgentSections = ref<Set<AgentSectionKey>>(new Set())
const isAgentSectionCollapsed = (key: AgentSectionKey) => {
  // Lite 隐藏了「我创建的」折叠入口，对应卡片始终展开。
  if (authStore.isLiteMode && key === 'mine') return false
  return collapsedAgentSections.value.has(key)
}
const toggleAgentSection = (key: AgentSectionKey) => {
  const next = new Set(collapsedAgentSections.value)
  if (next.has(key)) next.delete(key)
  else next.add(key)
  collapsedAgentSections.value = next
}
// 根据 agent 数据形态判分组：filteredAgents 元素带 isMine；sortedMineAgents
// 是原始 agent（永远当作本空间）；sortedSpaceAgentsList 用 is_mine。
//
// 当前用户自己创建的 agent 在模板里**没有**独立分组标题（不像 KB 那边有
// "我创建的"段），所以这里返回 null——折叠任何分组都不会影响到它们。
const agentSectionOf = (item: any): AgentSectionKey | null => {
  // 内置 agent（is_builtin=true）单独成段，置顶展示——它们是空间共有的
  // 系统资源，跟"我 / 同事 / 共享"几个所有权分类不在同一维度。判定要早于
  // shared 那一档，因为 filteredAgents 里的 shared 条目也可能携带 is_builtin
  // （理论上不会，但保守一些）。
  if (item?.is_builtin === true) return 'builtin'
  // 跨空间 shared 条目（filteredAgents 拆出来的 isMine=false / 空间视图的
  // sortedSpaceAgentsList 用 is_mine=false）一律按 permission 分到
  // sharedEditable / sharedReadonly。
  if (item?.isMine === false || item?.is_mine === false) {
    return isSharedAgentEditable(item?.permission) ? 'sharedEditable' : 'sharedReadonly'
  }
  // 本空间内：我亲手创建 → 'mine'；同事 / 非内置但无 created_by → 'tenantOthers'。
  return isMyAgent(item as AgentWithUI) ? 'mine' : 'tenantOthers'
}
const isAgentRowHidden = (item: any): boolean => {
  const key = agentSectionOf(item)
  return key !== null && isAgentSectionCollapsed(key)
}

// 空间筛选视图（sortedSpaceAgentsList）的条目结构和 filteredAgents 不同：
// is_mine=true 表示「我共享给这个空间」，需要独立成段（避免和首页的"我创建的"
// 共用一个折叠状态）。is_mine=false 仍按 permission 走 sharedEditable / Readonly。
const spaceAgentSectionOf = (shared: any): AgentSectionKey => {
  if (shared?.is_mine) return 'sharedByMe'
  return isSharedAgentEditable(shared?.permission) ? 'sharedEditable' : 'sharedReadonly'
}
const isSpaceAgentCollapsed = (shared: any): boolean => isAgentSectionCollapsed(spaceAgentSectionOf(shared))

// 各分组卡片数量——和 KB 列表同思路，组标题上展示"(N)"，方便折叠后核对。
const emptyAgentCounts = (): Record<AgentSectionKey, number> => ({
  builtin: 0, mine: 0, tenantOthers: 0, sharedByMe: 0, sharedEditable: 0, sharedReadonly: 0,
})
const filteredAgentSectionCounts = computed<Record<AgentSectionKey, number>>(() => {
  const c = emptyAgentCounts()
  filteredAgents.value.forEach(a => {
    const key = agentSectionOf(a)
    if (key) c[key]++
  })
  return c
})
const mineAgentSectionCounts = computed<Record<AgentSectionKey, number>>(() => {
  const c = emptyAgentCounts()
  sortedMineAgents.value.forEach(a => {
    const key = agentSectionOf(a)
    if (key) c[key]++
  })
  return c
})
const spaceAgentSectionCounts = computed<Record<AgentSectionKey, number>>(() => {
  const c = emptyAgentCounts()
  sortedSpaceAgentsList.value.forEach(shared => { c[spaceAgentSectionOf(shared)]++ })
  return c
})

const handleDelete = (agent: AgentWithUI) => {
  openMoreAgentId.value = null
  confirmDelete({
    title: t('agent.delete.confirmTitle'),
    body: t('agent.delete.confirmMessage', { name: agent.name }),
    onConfirm: async () => {
      try {
        const res: any = await deleteAgent(agent.id)
        if (res.success) {
          toast.success(t('agent.messages.deleted'))
          fetchList(true)
        } else {
          toast.error(res.message || t('agent.messages.deleteFailed'))
        }
      } catch (e: any) {
        toast.error(e?.message || t('agent.messages.deleteFailed'))
      }
    },
  })
}

const handleCopy = (agent: AgentWithUI) => {
  openMoreAgentId.value = null
  copyAgent(agent.id).then((res: any) => {
    if (res.data) {
      toast.success(t('agent.messages.copied'))
      fetchList(true)
    } else {
      toast.error(res.message || t('agent.messages.copyFailed'))
    }
  }).catch((e: any) => {
    toast.error(e?.message || t('agent.messages.copyFailed'))
  })
}

/** 切换「我的」智能体停用状态（仅影响当前空间对话下拉显示） */
const handleToggleDisabled = (agent: AgentWithUI) => {
  openMoreAgentId.value = null
  const nextDisabled = !agent.disabled_by_me
  setSharedAgentDisabledByMe(agent.id, nextDisabled).then((res: any) => {
    if (res.success) {
      toast.success(nextDisabled ? t('agent.messages.disabled') : t('agent.messages.enabled'))
      fetchList(true)
    } else {
      toast.error(res.message || t('agent.messages.saveFailed'))
    }
  }).catch((e: any) => {
    toast.error(e?.message || t('agent.messages.saveFailed'))
  })
}

/** 切换共享智能体“停用”状态（仅影响当前用户对话下拉显示） */
const handleToggleSharedDisabled = (agent: DisplayAgent) => {
  if (agent.isMine) return
  openMoreAgentId.value = null
  const nextDisabled = !agent.disabled_by_me
  setSharedAgentDisabledByMe(agent.id, nextDisabled).then((res: any) => {
    if (res.success) {
      toast.success(nextDisabled ? t('agent.messages.disabled') : t('agent.messages.enabled'))
      orgStore.fetchSharedAgents({ force: true })
    } else {
      toast.error(res.message || t('agent.messages.saveFailed'))
    }
  }).catch((e: any) => {
    toast.error(e?.message || t('agent.messages.saveFailed'))
  })
}

const handleToggleSharedDisabledFromShared = (shared: SharedAgentInfo) => {
  if (!shared.agent) return
  openMoreAgentId.value = null
  const nextDisabled = !shared.disabled_by_me
  setSharedAgentDisabledByMe(shared.agent.id, nextDisabled).then((res: any) => {
    if (res.success) {
      toast.success(nextDisabled ? t('agent.messages.disabled') : t('agent.messages.enabled'))
      orgStore.fetchSharedAgents({ force: true })
    } else {
      toast.error(res.message || t('agent.messages.saveFailed'))
    }
  }).catch((e: any) => {
    toast.error(e?.message || t('agent.messages.saveFailed'))
  })
}

const handleEditorSuccess = (agent?: CustomAgent) => {
  if (agent) {
    editingAgent.value = agent
    editorMode.value = 'edit'
  }
  fetchList(true)
}

// 暴露创建方法供外部调用
const openCreateModal = () => {
  editingAgent.value = null
  editorMode.value = 'create'
  editorInitialSection.value = 'basic'
  editorInitialHighlightField.value = ''
  editorVisible.value = true
}

// 创建智能体
const handleCreateAgent = () => {
  if (!isReadyForAgent.value) {
    toast.warning(t('contextualGuide.tenantModels.needChatModelFirst'))
    uiStore.openSettings('models')
    return
  }
  markContextualGuideDone('agentList')
  openCreateModal()
}

defineExpose({
  openCreateModal
})
const visibleResultCount = computed(() => spaceSelection.value === 'mine' ? sortedMineAgents.value.length : spaceSelectionOrgId.value ? sortedSpaceAgentsList.value.length : filteredAgents.value.length)
// A new search reveals matching rows even if their group was previously collapsed.
watch(keyword, () => { collapsedAgentSections.value = new Set() })
</script>

<style scoped>
/* Lite : les agents perso repartent en début de ligne après les intégrés. */
.is-lite .agent-card.is-builtin + .agent-card:not(.is-builtin) { grid-column-start: 1; }
</style>
