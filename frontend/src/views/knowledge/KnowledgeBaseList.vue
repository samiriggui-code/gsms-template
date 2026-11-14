<template>
  <div class="kb-list-container gs-ui flex h-full min-h-0 min-w-0 flex-1">
    <div class="kb-list-content flex h-full min-h-0 min-w-0 flex-1 flex-col px-7 pt-5 max-[720px]:overflow-x-hidden max-[720px]:overflow-y-auto max-[720px]:px-4 max-[720px]:pt-4">
      <header class="mb-4 flex shrink-0 flex-col gap-1" style="--wails-draggable: drag">
        <div class="flex flex-wrap items-center gap-3" style="--wails-draggable: drag">
          <h1 class="m-0 mr-auto flex min-w-0 items-center gap-2.5 text-2xl font-semibold tracking-tight text-foreground md:text-3xl" style="--wails-draggable: drag">
            <span class="inline-flex size-9 shrink-0 items-center justify-center rounded-lg border bg-card text-muted-foreground shadow-xs">
              <ResourceIcon type="knowledge" :size="18" />
            </span>
            {{ $t('knowledgeBase.title') }}
          </h1>
          <div class="flex max-w-full min-w-0 flex-wrap items-center gap-2" style="--wails-draggable: no-drag">
            <ResourceSortControl v-model="selectedResourceSort" />
            <Button v-if="authStore.hasRole('contributor')" size="sm" data-guide="kb-list-create" style="--wails-draggable: no-drag" @click="handleCreateKnowledgeBase">
              <Plus />{{ $t('knowledgeList.create') }}
            </Button>
          </div>
        </div>
        <p class="m-0 text-sm text-muted-foreground" style="--wails-draggable: drag">{{ $t('knowledgeList.subtitle') }}</p>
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
      <div class="kb-list-main min-h-0 min-w-0 flex-1 overflow-x-hidden overflow-y-auto pt-3 pb-6 max-[720px]:flex-none max-[720px]:overflow-visible">
        <EmptyState v-if="keyword.trim() && !(loading || spaceKbsLoading) && visibleResultCount === 0" icon="search"
          :title="$t('common.noResult')">
          <Button variant="outline" @click="keyword = ''">{{ $t('common.clear') }}</Button>
        </EmptyState>
        <!-- Creator identity is shown by the section header or card badge, so
             a dedicated horizontal switch added more noise than signal.
             The backend `?creator=mine|others` param and the URL-state
             field are kept so a future "filter by member" entry point
             (e.g. clicking an avatar) can deep-link without re-plumbing. -->

        <!-- 未初始化知识库提示 -->
        <Alert v-if="hasUninitializedKbs" class="mb-3">
          <Info />
          <AlertDescription>{{ $t('knowledgeList.uninitializedBanner') }}</AlertDescription>
        </Alert>

        <!-- 骨架屏占位 -->
        <Card v-if="loading && kbs.length === 0 && viewMode === 'list'" class="kb-row-skeleton gap-0 divide-y overflow-hidden py-0 shadow-xs">
          <div v-for="n in 6" :key="'skel-row-' + n" class="is-skeleton flex items-center gap-3 px-4 py-3">
            <Skeleton class="size-4 shrink-0 rounded-sm" />
            <div class="grid flex-1 gap-2"><Skeleton class="h-4 w-1/3" /><Skeleton class="h-3 w-2/3" /></div>
          </div>
        </Card>
        <div v-else-if="loading && kbs.length === 0" class="kb-card-wrap grid grid-cols-[repeat(auto-fill,minmax(min(100%,270px),1fr))] gap-3">
          <Card v-for="n in 6" :key="'skel-' + n" class="kb-card kb-card-skeleton is-skeleton group/card relative min-h-[148px] cursor-pointer gap-3 p-4 shadow-xs transition-colors hover:bg-accent/50 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring cursor-default">
            <div class="card-header flex min-w-0 items-center gap-2.5 pr-16">
              <Skeleton class="h-4 w-full" />
            </div>
            <div class="card-content min-w-0">
              <div class="grid gap-2"><Skeleton class="h-4 w-full" /><Skeleton class="h-4 w-full" /></div>
            </div>
            <div class="card-bottom mt-auto flex min-w-0 items-center justify-between gap-2">
              <div class="grid gap-2"><Skeleton class="h-4 w-full" /><Skeleton class="h-4 w-full" /></div>
            </div>
          </Card>
        </div>

        <!-- 卡片网格：全部 / 收藏 / 最近 — 共用同一份卡片模板，
             仅依赖 filteredKnowledgeBases 切片即可切换视图 -->
        <div
          v-if="(spaceSelection === 'all' || spaceSelection === 'favorites' || spaceSelection === 'recents') && filteredKnowledgeBases.length > 0"
          :class="kbWrapClass">
          <!-- 置顶分组标题 -->
          <Button type="button" variant="ghost"
            v-if="filteredKnowledgeBases[0] && filteredKnowledgeBases[0].isMine && filteredKnowledgeBases[0].is_pinned"
            class="kb-section-header kb-section-header-pinned col-span-full mt-2 h-auto w-full justify-start gap-1.5 rounded-md px-0 py-1 has-[>svg]:px-0 text-xs font-medium text-muted-foreground select-none hover:bg-transparent hover:text-foreground [&_svg:not([class*='size-'])]:size-3.5" :class="kbSectionHeaderClass"
            :aria-expanded="!isKbSectionCollapsed('pinned')" @click="toggleKbSection('pinned')">
            <AppIcon name="pin-filled" :size="14" />
            <span>{{ $t('knowledgeList.sections.pinned') }}</span>
            <span class="kb-section-count rounded-full bg-muted px-1.5 text-[11px] tabular-nums">{{ filteredKbSectionCounts.pinned }}</span>
            <AppIcon class="kb-section-toggle ml-0.5 opacity-60" :name="isKbSectionCollapsed('pinned') ? 'chevron-right' : 'chevron-down'"
              :size="14" />
          </Button>
          <!-- 全部：我的知识库 + 共享给我的知识库。
               「已置顶」分组由顶部 header 接管。其余分段（我创建 / 本空间 ·
               仅查看 / 共享给我）各自打自己的标题；原本的「其他」过渡标题
               在 per-user 置顶模型下已无意义，删除以免和具体子段标题叠加。 -->
          <template v-for="(kb, index) in filteredKnowledgeBases" :key="kb.id">
            <!-- Lite 无需区分创建者；其他版本在第一张非置顶的我创建卡片前显示分组。 -->
            <Button type="button" variant="ghost" v-if="!authStore.isLiteMode && kb.isMine
              && isMyKb(kb as KB)
              && !kb.is_pinned
              && (index === 0
                || (filteredKnowledgeBases[index - 1] as any).is_pinned)" class="kb-section-header col-span-full mt-2 h-auto w-full justify-start gap-1.5 rounded-md px-0 py-1 has-[>svg]:px-0 text-xs font-medium text-muted-foreground select-none hover:bg-transparent hover:text-foreground [&_svg:not([class*='size-'])]:size-3.5" :class="kbSectionHeaderClass" :aria-expanded="!isKbSectionCollapsed('mine')" @click="toggleKbSection('mine')">
              <AppIcon name="user" :size="14" />
              <span>{{ $t('knowledgeList.sections.mine') }}</span>
              <span class="kb-section-count rounded-full bg-muted px-1.5 text-[11px] tabular-nums">{{ filteredKbSectionCounts.mine }}</span>
              <AppIcon class="kb-section-toggle ml-0.5 opacity-60" :name="isKbSectionCollapsed('mine') ? 'chevron-right' : 'chevron-down'"
                :size="14" />
            </Button>
            <!-- 本空间 · 仅查看：本空间里同事创建、对当前 contributor 不可编辑。
                 当前卡片必须是非置顶（否则归在「已置顶」），且前一张要么
                 不存在、要么是「共享给我」、要么是我创建、要么是置顶卡片
                 （置顶→非置顶的过渡同样要打这个标题）。 -->
            <Button type="button" variant="ghost" v-if="kb.isMine
              && !isMyKb(kb as KB)
              && !kb.is_pinned
              && (index === 0
                || !filteredKnowledgeBases[index - 1].isMine
                || isMyKb(filteredKnowledgeBases[index - 1] as KB)
                || (filteredKnowledgeBases[index - 1] as any).is_pinned)" class="kb-section-header col-span-full mt-2 h-auto w-full justify-start gap-1.5 rounded-md px-0 py-1 has-[>svg]:px-0 text-xs font-medium text-muted-foreground select-none hover:bg-transparent hover:text-foreground [&_svg:not([class*='size-'])]:size-3.5" :class="kbSectionHeaderClass" :aria-expanded="!isKbSectionCollapsed('tenantOthers')" @click="toggleKbSection('tenantOthers')">
              <AppIcon :name="tenantSectionIconName" :size="14" />
              <span>{{ $t(tenantSectionLabelKey) }}</span>
              <span class="kb-section-count rounded-full bg-muted px-1.5 text-[11px] tabular-nums">{{ filteredKbSectionCounts.tenantOthers }}</span>
              <AppIcon class="kb-section-toggle ml-0.5 opacity-60"
                :name="isKbSectionCollapsed('tenantOthers') ? 'chevron-right' : 'chevron-down'" :size="14" />
            </Button>
            <!-- 共享给我 · 可编辑：从「我的（含同事）」首次过渡到共享 + 可编辑 -->
            <Button type="button" variant="ghost" v-if="!kb.isMine
              && isSharedKbEditable((kb as any).permission)
              && (index === 0 || filteredKnowledgeBases[index - 1].isMine)" class="kb-section-header col-span-full mt-2 h-auto w-full justify-start gap-1.5 rounded-md px-0 py-1 has-[>svg]:px-0 text-xs font-medium text-muted-foreground select-none hover:bg-transparent hover:text-foreground [&_svg:not([class*='size-'])]:size-3.5" :class="kbSectionHeaderClass" :aria-expanded="!isKbSectionCollapsed('sharedEditable')" @click="toggleKbSection('sharedEditable')">
              <AppIcon name="usergroup-add" :size="14" />
              <AppIcon name="edit-1" :size="12" class="kb-section-subicon -ml-1 opacity-70" />
              <span>{{ $t('knowledgeList.sections.sharedEditable') }}</span>
              <span class="kb-section-count rounded-full bg-muted px-1.5 text-[11px] tabular-nums">{{ filteredKbSectionCounts.sharedEditable }}</span>
              <AppIcon class="kb-section-toggle ml-0.5 opacity-60"
                :name="isKbSectionCollapsed('sharedEditable') ? 'chevron-right' : 'chevron-down'" :size="14" />
            </Button>
            <!-- 共享给我 · 仅查看：从「可编辑共享 / 我的」过渡到 viewer 共享 -->
            <Button type="button" variant="ghost" v-if="!kb.isMine
              && !isSharedKbEditable((kb as any).permission)
              && (index === 0
                || filteredKnowledgeBases[index - 1].isMine
                || isSharedKbEditable((filteredKnowledgeBases[index - 1] as any).permission))"
              class="kb-section-header col-span-full mt-2 h-auto w-full justify-start gap-1.5 rounded-md px-0 py-1 has-[>svg]:px-0 text-xs font-medium text-muted-foreground select-none hover:bg-transparent hover:text-foreground [&_svg:not([class*='size-'])]:size-3.5" :class="kbSectionHeaderClass" :aria-expanded="!isKbSectionCollapsed('sharedReadonly')" @click="toggleKbSection('sharedReadonly')">
              <AppIcon name="usergroup-add" :size="14" />
              <AppIcon name="browse" :size="12" class="kb-section-subicon -ml-1 opacity-70" />
              <span>{{ $t('knowledgeList.sections.sharedReadonly') }}</span>
              <span class="kb-section-count rounded-full bg-muted px-1.5 text-[11px] tabular-nums">{{ filteredKbSectionCounts.sharedReadonly }}</span>
              <AppIcon class="kb-section-toggle ml-0.5 opacity-60"
                :name="isKbSectionCollapsed('sharedReadonly') ? 'chevron-right' : 'chevron-down'" :size="14" />
            </Button>
            <!-- Vue Liste : une ligne compacte par base (mêmes infos et actions que la carte). -->
            <Item v-if="viewMode === 'list' && kb.isMine" v-show="!isKbSectionCollapsed(kbSectionOf(kb))" size="sm"
              class="kb-row group/row cursor-pointer flex-nowrap gap-3 rounded-none border-0 hover:bg-accent/50 focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-ring focus-visible:ring-0"
              :class="{ 'uninitialized': !isInitialized(kb), 'highlight-flash': highlightedKbId !== null && highlightedKbId === kb.id }"
              :ref="el => setHighlightedRow(kb.id, el)"
              role="link" tabindex="0" @keydown.enter.self.prevent="handleCardClick(kb)" @keydown.space.self.prevent="handleCardClick(kb)" @click="handleCardClick(kb)">
              <KbTypeAvatar :type="kb.type" />
              <div class="min-w-0 flex-1">
                <div class="truncate text-sm font-medium leading-snug text-foreground" :title="kb.name">{{ kb.name }}</div>
                <div class="mt-0.5 truncate text-xs text-muted-foreground" :title="kb.description || $t('knowledgeBase.noDescription')">{{ kb.description || $t('knowledgeBase.noDescription') }}</div>
              </div>
              <div class="hidden shrink-0 items-center gap-1.5 sm:flex">
                <GsTooltip :content="kb.type === 'faq' ? $t('knowledgeEditor.basic.typeFAQ') : $t('knowledgeEditor.basic.typeDocument')" side="top">
                  <span class="inline-flex h-6 items-center gap-1 rounded-md bg-muted px-1.5 text-xs font-medium text-muted-foreground">
                    <AppIcon :name="kb.type === 'faq' ? 'chat-bubble-help' : 'file'" :size="14" />
                    <span class="tabular-nums">{{ kbCountLabel(kb) }}</span>
                    <AppIcon v-if="kb.isProcessing" name="loading" :size="12" class="animate-spin" />
                  </span>
                </GsTooltip>
                <span v-if="isWikiKb(kb)" class="inline-flex h-6 items-center gap-1 rounded-md bg-muted px-1.5 text-xs font-medium text-muted-foreground"><KbWikiBadge /></span>
                <GsTooltip v-if="kb.extract_config?.enabled" :content="$t('knowledgeList.features.knowledgeGraph')" side="top">
                  <span class="inline-flex h-6 items-center rounded-md bg-muted px-1.5 text-muted-foreground"><AppIcon name="relation" :size="14" /></span>
                </GsTooltip>
                <GsTooltip v-if="kb.vlm_config?.enabled" :content="$t('knowledgeList.features.multimodal')" side="top">
                  <span class="inline-flex h-6 items-center rounded-md bg-muted px-1.5 text-muted-foreground"><AppIcon name="image" :size="14" /></span>
                </GsTooltip>
                <GsTooltip v-if="kb.question_generation_config?.enabled" :content="$t('knowledgeList.features.questionGeneration')" side="top">
                  <span class="inline-flex h-6 items-center rounded-md bg-muted px-1.5 text-muted-foreground"><AppIcon name="help-circle" :size="14" /></span>
                </GsTooltip>
                <GsTooltip v-if="(kb.share_count ?? 0) > 0" :content="$t('knowledgeList.sharedToOrgs', { count: kb.share_count ?? 0 })" side="top">
                  <span class="inline-flex h-6 items-center rounded-md bg-muted px-1.5 text-muted-foreground"><AppIcon name="share" :size="14" /></span>
                </GsTooltip>
              </div>
              <div v-if="!authStore.isLiteMode && showKbOriginBadge(kb)" class="hidden shrink-0 text-xs text-muted-foreground md:block">
                <ResourceOriginBadge :variant="kbOriginVariant(kb)" :creator-name="kb.creator_name" />
              </div>
              <Button type="button" variant="ghost" size="icon-sm" class="kb-favorite-star size-7 shrink-0 text-muted-foreground opacity-0 transition-opacity group-hover/row:opacity-100 group-focus-within/row:opacity-100 [@media(hover:none)]:opacity-100" :class="{ 'is-favorited !opacity-100 text-warning': isKbFavorited(kb.id) }"
                :aria-label="$t('listSpaceSidebar.favorites')" :aria-pressed="isKbFavorited(kb.id)" @click.stop="toggleFavoriteKb(kb.id, $event)">
                <AppIcon :name="isKbFavorited(kb.id) ? 'star-filled' : 'star'" :size="14" />
              </Button>
              <Popover :open="openKbMenuId === kb.id" @update:open="(visible: boolean) => setOpenKbMenu(kb.id, visible)">
                <PopoverTrigger as-child>
                  <Button type="button" variant="ghost" size="icon-sm" :aria-label="$t('common.expand')" class="more-wrap size-7 shrink-0 text-muted-foreground opacity-0 transition-opacity group-hover/row:opacity-100 group-focus-within/row:opacity-100 [@media(hover:none)]:opacity-100" @click.stop
                    :class="{ 'active-more !opacity-100 bg-accent': openKbMenuId === kb.id }" :aria-expanded="openKbMenuId === kb.id" aria-haspopup="true">
                    <AppIcon name="ellipsis" :size="16" aria-hidden="true" />
                  </Button>
                </PopoverTrigger>
                <PopoverContent align="end" class="gs-ui w-auto p-1 card-more-popup">
                  <div class="popup-menu flex min-w-40 flex-col" @click.stop>
                    <div class="popup-menu-item flex cursor-pointer items-center gap-2 rounded-sm px-2 py-1.5 text-sm text-popover-foreground outline-none hover:bg-accent hover:text-accent-foreground" @click.stop="handleTogglePinById(kb.id)">
                      <AppIcon class="menu-icon size-4 text-muted-foreground" :name="kb.is_pinned ? 'pin-filled' : 'pin'" />
                      <span>{{ kb.is_pinned ? $t('knowledgeList.pin.unpin') : $t('knowledgeList.pin.pin') }}</span>
                    </div>
                    <div v-if="canDuplicateKBCard(kb)" class="popup-menu-item flex cursor-pointer items-center gap-2 rounded-sm px-2 py-1.5 text-sm text-popover-foreground outline-none hover:bg-accent hover:text-accent-foreground"
                      @click.stop="handleDuplicateById(kb.id)">
                      <AppIcon class="menu-icon size-4 text-muted-foreground" name="file-copy" />
                      <span>{{ $t('knowledgeList.menu.duplicate') }}</span>
                    </div>
                    <template v-if="canManageKBCard(kb)">
                      <div class="popup-menu-item flex cursor-pointer items-center gap-2 rounded-sm px-2 py-1.5 text-sm text-popover-foreground outline-none hover:bg-accent hover:text-accent-foreground" @click.stop="handleSettingsById(kb.id)">
                        <AppIcon class="menu-icon size-4 text-muted-foreground" name="setting" />
                        <span>{{ $t('knowledgeBase.settings') }}</span>
                      </div>
                      <div class="popup-menu-item delete flex cursor-pointer items-center gap-2 rounded-sm px-2 py-1.5 text-sm text-popover-foreground outline-none hover:bg-accent hover:text-accent-foreground text-destructive hover:text-destructive" @click.stop="handleDeleteById(kb.id)">
                        <AppIcon class="menu-icon size-4 text-muted-foreground" name="delete" />
                        <span>{{ $t('common.delete') }}</span>
                      </div>
                    </template>
                  </div>
                </PopoverContent>
              </Popover>
            </Item>
            <Item v-else-if="viewMode === 'list'" v-show="!isKbSectionCollapsed(kbSectionOf(kb))" size="sm"
              class="kb-row shared-kb-row group/row cursor-pointer flex-nowrap gap-3 rounded-none border-0 hover:bg-accent/50 focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-ring focus-visible:ring-0"
              role="link" tabindex="0" @keydown.enter.self.prevent="handleSharedKbClickFromAll(kb)" @keydown.space.self.prevent="handleSharedKbClickFromAll(kb)" @click="handleSharedKbClickFromAll(kb)">
              <KbTypeAvatar :type="kb.type" />
              <div class="min-w-0 flex-1">
                <div class="truncate text-sm font-medium leading-snug text-foreground" :title="kb.name">{{ kb.name }}</div>
                <div class="mt-0.5 truncate text-xs text-muted-foreground" :title="kb.description || $t('knowledgeBase.noDescription')">{{ kb.description || $t('knowledgeBase.noDescription') }}</div>
              </div>
              <div class="hidden shrink-0 items-center gap-1.5 sm:flex">
                <GsTooltip :content="kb.type === 'faq' ? $t('knowledgeEditor.basic.typeFAQ') : $t('knowledgeEditor.basic.typeDocument')" side="top">
                  <span class="inline-flex h-6 items-center gap-1 rounded-md bg-muted px-1.5 text-xs font-medium text-muted-foreground">
                    <AppIcon :name="kb.type === 'faq' ? 'chat-bubble-help' : 'file'" :size="14" />
                    <span class="tabular-nums">{{ kbCountLabel(kb) }}</span>
                  </span>
                </GsTooltip>
                <span v-if="isWikiKb(kb)" class="inline-flex h-6 items-center gap-1 rounded-md bg-muted px-1.5 text-xs font-medium text-muted-foreground"><KbWikiBadge /></span>
                <GsTooltip v-if="kb.extract_config?.enabled" :content="$t('knowledgeList.features.knowledgeGraph')" side="top">
                  <span class="inline-flex h-6 items-center rounded-md bg-muted px-1.5 text-muted-foreground"><AppIcon name="relation" :size="14" /></span>
                </GsTooltip>
                <GsTooltip v-if="kb.vlm_config?.enabled || (kb.storage_provider_config?.provider && kb.storage_provider_config.provider !== 'local')" :content="$t('knowledgeList.features.multimodal')" side="top">
                  <span class="inline-flex h-6 items-center rounded-md bg-muted px-1.5 text-muted-foreground"><AppIcon name="image" :size="14" /></span>
                </GsTooltip>
                <GsTooltip v-if="kb.question_generation_config?.enabled" :content="$t('knowledgeList.features.questionGeneration')" side="top">
                  <span class="inline-flex h-6 items-center rounded-md bg-muted px-1.5 text-muted-foreground"><AppIcon name="help-circle" :size="14" /></span>
                </GsTooltip>
              </div>
              <GsTooltip :content="kb.org_name" side="top">
                <span class="hidden max-w-[160px] shrink-0 items-center gap-1 truncate text-xs text-muted-foreground md:inline-flex">
                  <AppIcon name="usergroup" class="shrink-0" :size="14" aria-hidden="true" />
                  <span class="truncate">{{ kb.org_name }}</span>
                </span>
              </GsTooltip>
              <Button type="button" variant="ghost" size="icon-sm" class="kb-favorite-star size-7 shrink-0 text-muted-foreground opacity-0 transition-opacity group-hover/row:opacity-100 group-focus-within/row:opacity-100 [@media(hover:none)]:opacity-100" :class="{ 'is-favorited !opacity-100 text-warning': isKbFavorited(kb.id) }"
                :aria-label="$t('listSpaceSidebar.favorites')" :aria-pressed="isKbFavorited(kb.id)" @click.stop="toggleFavoriteKb(kb.id, $event)">
                <AppIcon :name="isKbFavorited(kb.id) ? 'star-filled' : 'star'" :size="14" />
              </Button>
              <GsTooltip :content="$t('knowledgeList.menu.viewDetails')" side="top">
                <Button type="button" variant="ghost" size="icon-sm" class="shared-detail-trigger size-7 shrink-0 text-muted-foreground opacity-0 transition-opacity group-hover/row:opacity-100 group-focus-within/row:opacity-100 [@media(hover:none)]:opacity-100" @click.stop="openSharedDetailFromAll(kb)"
                  :aria-label="$t('knowledgeList.menu.viewDetails')">
                  <AppIcon name="info-circle" :size="16" />
                </Button>
              </GsTooltip>
            </Item>
            <!-- 我的知识库卡片 -->
            <Card v-else-if="kb.isMine" v-show="!isKbSectionCollapsed(kbSectionOf(kb))" class="kb-card group/card relative min-h-[148px] cursor-pointer gap-3 p-4 shadow-xs transition-colors hover:bg-accent/50 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring" :class="{
              'uninitialized': !isInitialized(kb),
              'kb-type-document': (kb.type || 'document') === 'document',
              'kb-type-faq': kb.type === 'faq',
              'highlight-flash': highlightedKbId !== null && highlightedKbId === kb.id
            }"
              :ref="el => { if (highlightedKbId !== null && highlightedKbId === kb.id && el) highlightedCardRef = el as HTMLElement }"
              role="link" tabindex="0" @keydown.enter.self.prevent="handleCardClick(kb)" @keydown.space.self.prevent="handleCardClick(kb)" @click="handleCardClick(kb)">
              <!-- 行尾收藏操作，与更多菜单分开。 -->
              <Button type="button" variant="ghost" size="icon-sm" class="kb-favorite-star absolute top-3 right-3 size-7 text-muted-foreground opacity-0 transition-opacity group-hover/card:opacity-100 group-focus-within/card:opacity-100 [@media(hover:none)]:opacity-100" :class="{ 'is-favorited !opacity-100 text-warning': isKbFavorited(kb.id) }"
                :aria-label="$t('listSpaceSidebar.favorites')" :aria-pressed="isKbFavorited(kb.id)" @click.stop="toggleFavoriteKb(kb.id, $event)">
                <AppIcon :name="isKbFavorited(kb.id) ? 'star-filled' : 'star'" :size="14" />
              </Button>
              <!-- 卡片头部 -->
              <div class="card-header flex min-w-0 items-center gap-2.5 pr-16">
                <KbTypeAvatar :type="kb.type" />
                <span class="card-title min-w-0 flex-1 truncate font-medium leading-snug text-foreground" :title="kb.name">
                  <span class="card-title-text truncate">{{ kb.name }}</span>
                </span>
                <!-- The card menu always exists when the card is visible: pin
                     is now per-user and available to anyone who can see the KB
                     (backend route only requires KB read access). Settings /
                     Delete are mutations, so they stay behind canManageKBCard. -->
                <Popover :open="openKbMenuId === kb.id" @update:open="(visible: boolean) => setOpenKbMenu(kb.id, visible)">
<PopoverTrigger as-child><Button type="button" variant="ghost" size="icon-sm" :aria-label="$t('common.expand')" class="more-wrap absolute top-3 right-10 size-7 text-muted-foreground opacity-0 transition-opacity group-hover/card:opacity-100 group-focus-within/card:opacity-100 [@media(hover:none)]:opacity-100" @click.stop
                    :class="{ 'active-more !opacity-100 bg-accent': openKbMenuId === kb.id }" :aria-expanded="openKbMenuId === kb.id" aria-haspopup="true">
                    <AppIcon name="ellipsis" :size="16" aria-hidden="true" />
                  </Button></PopoverTrigger>
<PopoverContent align="end" class="gs-ui w-auto p-1 card-more-popup">
                    <div class="popup-menu flex min-w-40 flex-col" @click.stop>
                      <div class="popup-menu-item flex cursor-pointer items-center gap-2 rounded-sm px-2 py-1.5 text-sm text-popover-foreground outline-none hover:bg-accent hover:text-accent-foreground" @click.stop="handleTogglePinById(kb.id)">
                        <AppIcon class="menu-icon size-4 text-muted-foreground" :name="kb.is_pinned ? 'pin-filled' : 'pin'" />
                        <span>{{ kb.is_pinned ? $t('knowledgeList.pin.unpin') : $t('knowledgeList.pin.pin') }}</span>
                      </div>
                      <div v-if="canDuplicateKBCard(kb)" class="popup-menu-item flex cursor-pointer items-center gap-2 rounded-sm px-2 py-1.5 text-sm text-popover-foreground outline-none hover:bg-accent hover:text-accent-foreground"
                        @click.stop="handleDuplicateById(kb.id)">
                        <AppIcon class="menu-icon size-4 text-muted-foreground" name="file-copy" />
                        <span>{{ $t('knowledgeList.menu.duplicate') }}</span>
                      </div>
                      <template v-if="canManageKBCard(kb)">
                        <div class="popup-menu-item flex cursor-pointer items-center gap-2 rounded-sm px-2 py-1.5 text-sm text-popover-foreground outline-none hover:bg-accent hover:text-accent-foreground" @click.stop="handleSettingsById(kb.id)">
                          <AppIcon class="menu-icon size-4 text-muted-foreground" name="setting" />
                          <span>{{ $t('knowledgeBase.settings') }}</span>
                        </div>
                        <div class="popup-menu-item delete flex cursor-pointer items-center gap-2 rounded-sm px-2 py-1.5 text-sm text-popover-foreground outline-none hover:bg-accent hover:text-accent-foreground text-destructive hover:text-destructive" @click.stop="handleDeleteById(kb.id)">
                          <AppIcon class="menu-icon size-4 text-muted-foreground" name="delete" />
                          <span>{{ $t('common.delete') }}</span>
                        </div>
                      </template>
                    </div>
                  </PopoverContent>
</Popover>
              </div>

              <!-- 卡片内容 -->
              <div class="card-content min-w-0">
                <div class="card-description line-clamp-2 min-h-10 text-sm leading-5 text-muted-foreground" :class="{ 'is-empty': !kb.description }" :title="kb.description || $t('knowledgeBase.noDescription')">
                  {{ kb.description || $t('knowledgeBase.noDescription') }}
                </div>
              </div>

              <!-- 卡片底部 -->
              <div class="card-bottom mt-auto flex min-w-0 items-center justify-between gap-2">
                <div class="bottom-left flex min-w-0 flex-1 items-center gap-2">
                  <div class="feature-badges flex flex-wrap items-center gap-1.5">
                    <GsTooltip :content="kb.type === 'faq' ? $t('knowledgeEditor.basic.typeFAQ') : $t('knowledgeEditor.basic.typeDocument')" side="top">
                      <div class="feature-badge is-count inline-flex h-6 items-center gap-1 rounded-md bg-muted px-1.5 text-xs font-medium text-muted-foreground"
                        :class="{ 'type-document': (kb.type || 'document') === 'document', 'type-faq': kb.type === 'faq' }">
                        <AppIcon :name="kb.type === 'faq' ? 'chat-bubble-help' : 'file'" :size="14" />
                        <span class="badge-count tabular-nums">{{ kbCountLabel(kb) }}</span>
                        <AppIcon v-if="kb.isProcessing" name="loading" :size="12" class="processing-icon animate-spin" />
                      </div>
                    </GsTooltip>
                    <div v-if="isWikiKb(kb)" class="feature-badge wiki inline-flex h-6 items-center gap-1 rounded-md bg-muted px-1.5 text-xs font-medium text-muted-foreground">
                      <KbWikiBadge />
                    </div>
                    <GsTooltip v-if="kb.extract_config?.enabled" :content="$t('knowledgeList.features.knowledgeGraph')" side="top">
                      <div class="feature-badge kg inline-flex h-6 items-center gap-1 rounded-md bg-muted px-1.5 text-xs font-medium text-muted-foreground">
                        <AppIcon name="relation" :size="14" />
                      </div>
                    </GsTooltip>
                    <GsTooltip v-if="kb.vlm_config?.enabled" :content="$t('knowledgeList.features.multimodal')" side="top">
                      <div class="feature-badge multimodal inline-flex h-6 items-center gap-1 rounded-md bg-muted px-1.5 text-xs font-medium text-muted-foreground">
                        <AppIcon name="image" :size="14" />
                      </div>
                    </GsTooltip>
                    <GsTooltip v-if="kb.question_generation_config?.enabled" :content="$t('knowledgeList.features.questionGeneration')" side="top">
                      <div class="feature-badge question inline-flex h-6 items-center gap-1 rounded-md bg-muted px-1.5 text-xs font-medium text-muted-foreground">
                        <AppIcon name="help-circle" :size="14" />
                      </div>
                    </GsTooltip>
                    <GsTooltip v-if="kb.share_count && kb.share_count > 0" :content="$t('knowledgeList.sharedToOrgs', { count: kb.share_count })" side="top">
                      <div class="feature-badge shared inline-flex h-6 items-center gap-1 rounded-md bg-muted px-1.5 text-xs font-medium text-muted-foreground">
                        <AppIcon name="share" :size="14" />
                      </div>
                    </GsTooltip>
                  </div>
                </div>
                <div v-if="!authStore.isLiteMode && showKbOriginBadge(kb)" class="bottom-right flex shrink-0 items-center gap-2 text-xs text-muted-foreground">
                  <ResourceOriginBadge :variant="kbOriginVariant(kb)" :creator-name="kb.creator_name" />
                </div>
              </div>
            </Card>

            <!-- 共享知识库卡片 -->
            <Card v-else v-show="!isKbSectionCollapsed(kbSectionOf(kb))" class="kb-card shared-kb-card group/card relative min-h-[148px] cursor-pointer gap-3 p-4 shadow-xs transition-colors hover:bg-accent/50 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring" :class="{
              'kb-type-document': (kb.type || 'document') === 'document',
              'kb-type-faq': kb.type === 'faq'
            }" role="link" tabindex="0" @keydown.enter.self.prevent="handleSharedKbClickFromAll(kb)" @keydown.space.self.prevent="handleSharedKbClickFromAll(kb)" @click="handleSharedKbClickFromAll(kb)">
              <Button type="button" variant="ghost" size="icon-sm" class="kb-favorite-star absolute top-3 right-3 size-7 text-muted-foreground opacity-0 transition-opacity group-hover/card:opacity-100 group-focus-within/card:opacity-100 [@media(hover:none)]:opacity-100" :class="{ 'is-favorited !opacity-100 text-warning': isKbFavorited(kb.id) }"
                :aria-label="$t('listSpaceSidebar.favorites')" :aria-pressed="isKbFavorited(kb.id)" @click.stop="toggleFavoriteKb(kb.id, $event)">
                <AppIcon :name="isKbFavorited(kb.id) ? 'star-filled' : 'star'" :size="14" />
              </Button>
              <!-- 卡片头部 -->
              <div class="card-header flex min-w-0 items-center gap-2.5 pr-16">
                <KbTypeAvatar :type="kb.type" />
                <span class="card-title min-w-0 flex-1 truncate font-medium leading-snug text-foreground" :title="kb.name">
                  <span class="card-title-text truncate">{{ kb.name }}</span>
                </span>
                <GsTooltip :content="$t('knowledgeList.menu.viewDetails')" side="top">
                  <Button type="button" variant="ghost" size="icon-sm" class="shared-detail-trigger absolute top-3 right-10 size-7 text-muted-foreground opacity-0 transition-opacity group-hover/card:opacity-100 group-focus-within/card:opacity-100 [@media(hover:none)]:opacity-100" @click.stop="openSharedDetailFromAll(kb)"
                    :aria-label="$t('knowledgeList.menu.viewDetails')">
                    <AppIcon name="info-circle" :size="16" />
                  </Button>
                </GsTooltip>
              </div>

              <!-- 卡片内容 -->
              <div class="card-content min-w-0">
                <div class="card-description line-clamp-2 min-h-10 text-sm leading-5 text-muted-foreground" :class="{ 'is-empty': !kb.description }" :title="kb.description || $t('knowledgeBase.noDescription')">
                  {{ kb.description || $t('knowledgeBase.noDescription') }}
                </div>
              </div>

              <!-- 卡片底部 -->
              <div class="card-bottom mt-auto flex min-w-0 items-center justify-between gap-2">
                <div class="bottom-left flex min-w-0 flex-1 items-center gap-2">
                  <div class="feature-badges flex flex-wrap items-center gap-1.5">
                    <GsTooltip :content="kb.type === 'faq' ? $t('knowledgeEditor.basic.typeFAQ') : $t('knowledgeEditor.basic.typeDocument')" side="top">
                      <div class="feature-badge is-count inline-flex h-6 items-center gap-1 rounded-md bg-muted px-1.5 text-xs font-medium text-muted-foreground"
                        :class="{ 'type-document': (kb.type || 'document') === 'document', 'type-faq': kb.type === 'faq' }">
                        <AppIcon :name="kb.type === 'faq' ? 'chat-bubble-help' : 'file'" :size="14" />
                        <span class="badge-count tabular-nums">{{ kbCountLabel(kb) }}</span>
                      </div>
                    </GsTooltip>
                    <div v-if="isWikiKb(kb)" class="feature-badge wiki inline-flex h-6 items-center gap-1 rounded-md bg-muted px-1.5 text-xs font-medium text-muted-foreground">
                      <KbWikiBadge />
                    </div>
                    <GsTooltip v-if="kb.extract_config?.enabled" :content="$t('knowledgeList.features.knowledgeGraph')" side="top">
                      <div class="feature-badge kg inline-flex h-6 items-center gap-1 rounded-md bg-muted px-1.5 text-xs font-medium text-muted-foreground">
                        <AppIcon name="relation" :size="14" />
                      </div>
                    </GsTooltip>
                    <GsTooltip v-if="kb.vlm_config?.enabled || (kb.storage_provider_config?.provider && kb.storage_provider_config.provider !== 'local')" :content="$t('knowledgeList.features.multimodal')" side="top">
                      <div class="feature-badge multimodal inline-flex h-6 items-center gap-1 rounded-md bg-muted px-1.5 text-xs font-medium text-muted-foreground">
                        <AppIcon name="image" :size="14" />
                      </div>
                    </GsTooltip>
                    <GsTooltip v-if="kb.question_generation_config?.enabled" :content="$t('knowledgeList.features.questionGeneration')" side="top">
                      <div class="feature-badge question inline-flex h-6 items-center gap-1 rounded-md bg-muted px-1.5 text-xs font-medium text-muted-foreground">
                        <AppIcon name="help-circle" :size="14" />
                      </div>
                    </GsTooltip>
                  </div>
                </div>
                <div class="bottom-right flex shrink-0 items-center gap-2 text-xs text-muted-foreground">
                  <GsTooltip :content="kb.org_name" side="top">
                    <div class="org-source inline-flex max-w-[140px] items-center gap-1 truncate">
                      <AppIcon name="usergroup" class="org-source-icon shrink-0" :size="14" aria-hidden="true" />
                      <span>{{ kb.org_name }}</span>
                    </div>
                  </GsTooltip>
                </div>
              </div>
            </Card>
          </template>
        </div>

        <div v-if="spaceSelection === 'mine' && sortedMineKbs.length > 0" :class="kbWrapClass">
          <!-- 置顶分组标题 -->
          <Button type="button" variant="ghost" v-if="sortedMineKbs[0] && sortedMineKbs[0].is_pinned" class="kb-section-header kb-section-header-pinned col-span-full mt-2 h-auto w-full justify-start gap-1.5 rounded-md px-0 py-1 has-[>svg]:px-0 text-xs font-medium text-muted-foreground select-none hover:bg-transparent hover:text-foreground [&_svg:not([class*='size-'])]:size-3.5" :class="kbSectionHeaderClass" :aria-expanded="!isKbSectionCollapsed('pinned')" @click="toggleKbSection('pinned')">
            <AppIcon name="pin-filled" :size="14" />
            <span>{{ $t('knowledgeList.sections.pinned') }}</span>
            <span class="kb-section-count rounded-full bg-muted px-1.5 text-[11px] tabular-nums">{{ mineKbSectionCounts.pinned }}</span>
            <AppIcon class="kb-section-toggle ml-0.5 opacity-60" :name="isKbSectionCollapsed('pinned') ? 'chevron-right' : 'chevron-down'"
              :size="14" />
          </Button>
          <!-- 我的知识库。「已置顶」由顶部 header 接管；其余各分段各打各的
               标题——见「全部」tab 同处注释。 -->
          <template v-for="(kb, index) in sortedMineKbs" :key="kb.id">
            <!-- Lite 无需区分创建者；其他版本与「全部」视图保持一致。 -->
            <Button type="button" variant="ghost" v-if="!authStore.isLiteMode && isMyKb(kb)
              && !kb.is_pinned
              && (index === 0 || sortedMineKbs[index - 1].is_pinned)" class="kb-section-header col-span-full mt-2 h-auto w-full justify-start gap-1.5 rounded-md px-0 py-1 has-[>svg]:px-0 text-xs font-medium text-muted-foreground select-none hover:bg-transparent hover:text-foreground [&_svg:not([class*='size-'])]:size-3.5" :class="kbSectionHeaderClass" :aria-expanded="!isKbSectionCollapsed('mine')" @click="toggleKbSection('mine')">
              <AppIcon name="user" :size="14" />
              <span>{{ $t('knowledgeList.sections.mine') }}</span>
              <span class="kb-section-count rounded-full bg-muted px-1.5 text-[11px] tabular-nums">{{ mineKbSectionCounts.mine }}</span>
              <AppIcon class="kb-section-toggle ml-0.5 opacity-60" :name="isKbSectionCollapsed('mine') ? 'chevron-right' : 'chevron-down'"
                :size="14" />
            </Button>
            <!-- 本空间 · 仅查看：当前非置顶的同事 KB，且前一张要么不存在、
                 要么是我创建、要么是置顶卡片（置顶→非置顶过渡）。 -->
            <Button type="button" variant="ghost" v-if="!isMyKb(kb)
              && !kb.is_pinned
              && (index === 0
                || isMyKb(sortedMineKbs[index - 1])
                || sortedMineKbs[index - 1].is_pinned)" class="kb-section-header col-span-full mt-2 h-auto w-full justify-start gap-1.5 rounded-md px-0 py-1 has-[>svg]:px-0 text-xs font-medium text-muted-foreground select-none hover:bg-transparent hover:text-foreground [&_svg:not([class*='size-'])]:size-3.5" :class="kbSectionHeaderClass"
              :aria-expanded="!isKbSectionCollapsed('tenantOthers')" @click="toggleKbSection('tenantOthers')">
              <AppIcon :name="tenantSectionIconName" :size="14" />
              <span>{{ $t(tenantSectionLabelKey) }}</span>
              <span class="kb-section-count rounded-full bg-muted px-1.5 text-[11px] tabular-nums">{{ mineKbSectionCounts.tenantOthers }}</span>
              <AppIcon class="kb-section-toggle ml-0.5 opacity-60"
                :name="isKbSectionCollapsed('tenantOthers') ? 'chevron-right' : 'chevron-down'" :size="14" />
            </Button>
            <Item v-if="viewMode === 'list'" v-show="!isKbSectionCollapsed(kbSectionOf(kb))" size="sm"
              class="kb-row group/row cursor-pointer flex-nowrap gap-3 rounded-none border-0 hover:bg-accent/50 focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-ring focus-visible:ring-0"
              :class="{ 'uninitialized': !isInitialized(kb), 'highlight-flash': highlightedKbId !== null && highlightedKbId === kb.id }"
              :ref="el => setHighlightedRow(kb.id, el)"
              role="link" tabindex="0" @keydown.enter.self.prevent="handleCardClick(kb)" @keydown.space.self.prevent="handleCardClick(kb)" @click="handleCardClick(kb)">
              <KbTypeAvatar :type="kb.type" />
              <div class="min-w-0 flex-1">
                <div class="truncate text-sm font-medium leading-snug text-foreground" :title="kb.name">{{ kb.name }}</div>
                <div class="mt-0.5 truncate text-xs text-muted-foreground" :title="kb.description || $t('knowledgeBase.noDescription')">{{ kb.description || $t('knowledgeBase.noDescription') }}</div>
              </div>
              <div class="hidden shrink-0 items-center gap-1.5 sm:flex">
                <GsTooltip :content="kb.type === 'faq' ? $t('knowledgeEditor.basic.typeFAQ') : $t('knowledgeEditor.basic.typeDocument')" side="top">
                  <span class="inline-flex h-6 items-center gap-1 rounded-md bg-muted px-1.5 text-xs font-medium text-muted-foreground">
                    <AppIcon :name="kb.type === 'faq' ? 'chat-bubble-help' : 'file'" :size="14" />
                    <span class="tabular-nums">{{ kbCountLabel(kb) }}</span>
                    <AppIcon v-if="kb.isProcessing" name="loading" :size="12" class="animate-spin" />
                  </span>
                </GsTooltip>
                <span v-if="isWikiKb(kb)" class="inline-flex h-6 items-center gap-1 rounded-md bg-muted px-1.5 text-xs font-medium text-muted-foreground"><KbWikiBadge /></span>
                <GsTooltip v-if="kb.extract_config?.enabled" :content="$t('knowledgeList.features.knowledgeGraph')" side="top">
                  <span class="inline-flex h-6 items-center rounded-md bg-muted px-1.5 text-muted-foreground"><AppIcon name="relation" :size="14" /></span>
                </GsTooltip>
                <GsTooltip v-if="kb.vlm_config?.enabled || (kb.storage_provider_config?.provider && kb.storage_provider_config.provider !== 'local')" :content="$t('knowledgeList.features.multimodal')" side="top">
                  <span class="inline-flex h-6 items-center rounded-md bg-muted px-1.5 text-muted-foreground"><AppIcon name="image" :size="14" /></span>
                </GsTooltip>
                <GsTooltip v-if="kb.question_generation_config?.enabled" :content="$t('knowledgeList.features.questionGeneration')" side="top">
                  <span class="inline-flex h-6 items-center rounded-md bg-muted px-1.5 text-muted-foreground"><AppIcon name="help-circle" :size="14" /></span>
                </GsTooltip>
                <GsTooltip v-if="(kb.share_count ?? 0) > 0" :content="$t('knowledgeList.sharedToOrgs', { count: kb.share_count ?? 0 })" side="top">
                  <span class="inline-flex h-6 items-center rounded-md bg-muted px-1.5 text-muted-foreground"><AppIcon name="share" :size="14" /></span>
                </GsTooltip>
              </div>
              <div v-if="!authStore.isLiteMode && showKbOriginBadge(kb)" class="hidden shrink-0 text-xs text-muted-foreground md:block">
                <ResourceOriginBadge :variant="kbOriginVariant(kb)" :creator-name="kb.creator_name" />
              </div>
              <Button type="button" variant="ghost" size="icon-sm" class="kb-favorite-star size-7 shrink-0 text-muted-foreground opacity-0 transition-opacity group-hover/row:opacity-100 group-focus-within/row:opacity-100 [@media(hover:none)]:opacity-100" :class="{ 'is-favorited !opacity-100 text-warning': isKbFavorited(kb.id) }"
                :aria-label="$t('listSpaceSidebar.favorites')" :aria-pressed="isKbFavorited(kb.id)" @click.stop="toggleFavoriteKb(kb.id, $event)">
                <AppIcon :name="isKbFavorited(kb.id) ? 'star-filled' : 'star'" :size="14" />
              </Button>
              <Popover :open="openKbMenuId === kb.id" @update:open="(visible: boolean) => setOpenKbMenu(kb.id, visible)">
                <PopoverTrigger as-child>
                  <Button type="button" variant="ghost" size="icon-sm" :aria-label="$t('common.expand')" class="more-wrap size-7 shrink-0 text-muted-foreground opacity-0 transition-opacity group-hover/row:opacity-100 group-focus-within/row:opacity-100 [@media(hover:none)]:opacity-100" @click.stop
                    :class="{ 'active-more !opacity-100 bg-accent': openKbMenuId === kb.id }" :aria-expanded="openKbMenuId === kb.id" aria-haspopup="true">
                    <AppIcon name="ellipsis" :size="16" aria-hidden="true" />
                  </Button>
                </PopoverTrigger>
                <PopoverContent align="end" class="gs-ui w-auto p-1 card-more-popup">
                  <div class="popup-menu flex min-w-40 flex-col" @click.stop>
                    <div class="popup-menu-item flex cursor-pointer items-center gap-2 rounded-sm px-2 py-1.5 text-sm text-popover-foreground outline-none hover:bg-accent hover:text-accent-foreground" @click.stop="handleTogglePin(kb)">
                      <AppIcon class="menu-icon size-4 text-muted-foreground" :name="kb.is_pinned ? 'pin-filled' : 'pin'" />
                      <span>{{ kb.is_pinned ? $t('knowledgeList.pin.unpin') : $t('knowledgeList.pin.pin') }}</span>
                    </div>
                    <div v-if="canDuplicateKBCard(kb)" class="popup-menu-item flex cursor-pointer items-center gap-2 rounded-sm px-2 py-1.5 text-sm text-popover-foreground outline-none hover:bg-accent hover:text-accent-foreground" @click.stop="handleDuplicate(kb)">
                      <AppIcon class="menu-icon size-4 text-muted-foreground" name="file-copy" />
                      <span>{{ $t('knowledgeList.menu.duplicate') }}</span>
                    </div>
                    <template v-if="canManageKBCard(kb)">
                      <div class="popup-menu-item flex cursor-pointer items-center gap-2 rounded-sm px-2 py-1.5 text-sm text-popover-foreground outline-none hover:bg-accent hover:text-accent-foreground" @click.stop="handleSettings(kb)">
                        <AppIcon class="menu-icon size-4 text-muted-foreground" name="setting" />
                        <span>{{ $t('knowledgeBase.settings') }}</span>
                      </div>
                      <div class="popup-menu-item delete flex cursor-pointer items-center gap-2 rounded-sm px-2 py-1.5 text-sm text-popover-foreground outline-none hover:bg-accent hover:text-accent-foreground text-destructive hover:text-destructive" @click.stop="handleDelete(kb)">
                        <AppIcon class="menu-icon size-4 text-muted-foreground" name="delete" />
                        <span>{{ $t('common.delete') }}</span>
                      </div>
                    </template>
                  </div>
                </PopoverContent>
              </Popover>
            </Item>
            <Card v-else v-show="!isKbSectionCollapsed(kbSectionOf(kb))" class="kb-card group/card relative min-h-[148px] cursor-pointer gap-3 p-4 shadow-xs transition-colors hover:bg-accent/50 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring" :class="{
              'uninitialized': !isInitialized(kb),
              'kb-type-document': (kb.type || 'document') === 'document',
              'kb-type-faq': kb.type === 'faq',
              'highlight-flash': highlightedKbId !== null && highlightedKbId === kb.id
            }"
              :ref="el => { if (highlightedKbId !== null && highlightedKbId === kb.id && el) highlightedCardRef = el as HTMLElement }"
              role="link" tabindex="0" @keydown.enter.self.prevent="handleCardClick(kb)" @keydown.space.self.prevent="handleCardClick(kb)" @click="handleCardClick(kb)">
              <Button type="button" variant="ghost" size="icon-sm" class="kb-favorite-star absolute top-3 right-3 size-7 text-muted-foreground opacity-0 transition-opacity group-hover/card:opacity-100 group-focus-within/card:opacity-100 [@media(hover:none)]:opacity-100" :class="{ 'is-favorited !opacity-100 text-warning': isKbFavorited(kb.id) }"
                :aria-label="$t('listSpaceSidebar.favorites')" :aria-pressed="isKbFavorited(kb.id)" @click.stop="toggleFavoriteKb(kb.id, $event)">
                <AppIcon :name="isKbFavorited(kb.id) ? 'star-filled' : 'star'" :size="14" />
              </Button>
              <!-- 卡片头部 -->
              <div class="card-header flex min-w-0 items-center gap-2.5 pr-16">
                <KbTypeAvatar :type="kb.type" />
                <span class="card-title min-w-0 flex-1 truncate font-medium leading-snug text-foreground" :title="kb.name">
                  <span class="card-title-text truncate">{{ kb.name }}</span>
                </span>
                <!-- See the matching block in the "all" tab template for why
                     this is no longer gated by canManageKBCard. -->
                <Popover :open="openKbMenuId === kb.id" @update:open="(visible: boolean) => setOpenKbMenu(kb.id, visible)">
<PopoverTrigger as-child><Button type="button" variant="ghost" size="icon-sm" :aria-label="$t('common.expand')" class="more-wrap absolute top-3 right-10 size-7 text-muted-foreground opacity-0 transition-opacity group-hover/card:opacity-100 group-focus-within/card:opacity-100 [@media(hover:none)]:opacity-100" @click.stop
                    :class="{ 'active-more !opacity-100 bg-accent': openKbMenuId === kb.id }" :aria-expanded="openKbMenuId === kb.id" aria-haspopup="true">
                    <AppIcon name="ellipsis" :size="16" aria-hidden="true" />
                  </Button></PopoverTrigger>
<PopoverContent align="end" class="gs-ui w-auto p-1 card-more-popup">
                    <div class="popup-menu flex min-w-40 flex-col" @click.stop>
                      <div class="popup-menu-item flex cursor-pointer items-center gap-2 rounded-sm px-2 py-1.5 text-sm text-popover-foreground outline-none hover:bg-accent hover:text-accent-foreground" @click.stop="handleTogglePin(kb)">
                        <AppIcon class="menu-icon size-4 text-muted-foreground" :name="kb.is_pinned ? 'pin-filled' : 'pin'" />
                        <span>{{ kb.is_pinned ? $t('knowledgeList.pin.unpin') : $t('knowledgeList.pin.pin') }}</span>
                      </div>
                      <div v-if="canDuplicateKBCard(kb)" class="popup-menu-item flex cursor-pointer items-center gap-2 rounded-sm px-2 py-1.5 text-sm text-popover-foreground outline-none hover:bg-accent hover:text-accent-foreground" @click.stop="handleDuplicate(kb)">
                        <AppIcon class="menu-icon size-4 text-muted-foreground" name="file-copy" />
                        <span>{{ $t('knowledgeList.menu.duplicate') }}</span>
                      </div>
                      <template v-if="canManageKBCard(kb)">
                        <div class="popup-menu-item flex cursor-pointer items-center gap-2 rounded-sm px-2 py-1.5 text-sm text-popover-foreground outline-none hover:bg-accent hover:text-accent-foreground" @click.stop="handleSettings(kb)">
                          <AppIcon class="menu-icon size-4 text-muted-foreground" name="setting" />
                          <span>{{ $t('knowledgeBase.settings') }}</span>
                        </div>
                        <div class="popup-menu-item delete flex cursor-pointer items-center gap-2 rounded-sm px-2 py-1.5 text-sm text-popover-foreground outline-none hover:bg-accent hover:text-accent-foreground text-destructive hover:text-destructive" @click.stop="handleDelete(kb)">
                          <AppIcon class="menu-icon size-4 text-muted-foreground" name="delete" />
                          <span>{{ $t('common.delete') }}</span>
                        </div>
                      </template>
                    </div>
                  </PopoverContent>
</Popover>
              </div>

              <!-- 卡片内容 -->
              <div class="card-content min-w-0">
                <div class="card-description line-clamp-2 min-h-10 text-sm leading-5 text-muted-foreground" :class="{ 'is-empty': !kb.description }" :title="kb.description || $t('knowledgeBase.noDescription')">
                  {{ kb.description || $t('knowledgeBase.noDescription') }}
                </div>
              </div>

              <!-- 卡片底部 -->
              <div class="card-bottom mt-auto flex min-w-0 items-center justify-between gap-2">
                <div class="bottom-left flex min-w-0 flex-1 items-center gap-2">
                  <div class="feature-badges flex flex-wrap items-center gap-1.5">
                    <GsTooltip :content="kb.type === 'faq' ? $t('knowledgeEditor.basic.typeFAQ') : $t('knowledgeEditor.basic.typeDocument')" side="top">
                      <div class="feature-badge is-count inline-flex h-6 items-center gap-1 rounded-md bg-muted px-1.5 text-xs font-medium text-muted-foreground"
                        :class="{ 'type-document': (kb.type || 'document') === 'document', 'type-faq': kb.type === 'faq' }">
                        <AppIcon :name="kb.type === 'faq' ? 'chat-bubble-help' : 'file'" :size="14" />
                        <span class="badge-count tabular-nums">{{ kbCountLabel(kb) }}</span>
                        <AppIcon v-if="kb.isProcessing" name="loading" :size="12" class="processing-icon animate-spin" />
                      </div>
                    </GsTooltip>
                    <div v-if="isWikiKb(kb)" class="feature-badge wiki inline-flex h-6 items-center gap-1 rounded-md bg-muted px-1.5 text-xs font-medium text-muted-foreground">
                      <KbWikiBadge />
                    </div>
                    <GsTooltip v-if="kb.extract_config?.enabled" :content="$t('knowledgeList.features.knowledgeGraph')" side="top">
                      <div class="feature-badge kg inline-flex h-6 items-center gap-1 rounded-md bg-muted px-1.5 text-xs font-medium text-muted-foreground">
                        <AppIcon name="relation" :size="14" />
                      </div>
                    </GsTooltip>
                    <GsTooltip v-if="kb.vlm_config?.enabled || (kb.storage_provider_config?.provider && kb.storage_provider_config.provider !== 'local')" :content="$t('knowledgeList.features.multimodal')" side="top">
                      <div class="feature-badge multimodal inline-flex h-6 items-center gap-1 rounded-md bg-muted px-1.5 text-xs font-medium text-muted-foreground">
                        <AppIcon name="image" :size="14" />
                      </div>
                    </GsTooltip>
                    <GsTooltip v-if="kb.question_generation_config?.enabled" :content="$t('knowledgeList.features.questionGeneration')" side="top">
                      <div class="feature-badge question inline-flex h-6 items-center gap-1 rounded-md bg-muted px-1.5 text-xs font-medium text-muted-foreground">
                        <AppIcon name="help-circle" :size="14" />
                      </div>
                    </GsTooltip>
                    <!-- 共享状态图标 -->
                    <GsTooltip v-if="(kb.share_count ?? 0) > 0" :content="$t('knowledgeList.sharedToOrgs', { count: kb.share_count ?? 0 })" side="top">
                      <div class="feature-badge shared inline-flex h-6 items-center gap-1 rounded-md bg-muted px-1.5 text-xs font-medium text-muted-foreground">
                        <AppIcon name="share" :size="14" />
                      </div>
                    </GsTooltip>
                  </div>
                </div>
                <div v-if="!authStore.isLiteMode && showKbOriginBadge(kb)" class="bottom-right flex shrink-0 items-center gap-2 text-xs text-muted-foreground">
                  <ResourceOriginBadge :variant="kbOriginVariant(kb)" :creator-name="kb.creator_name" />
                </div>
              </div>
            </Card>
          </template>
        </div>

        <!-- 协作 / 共享给我 聚合视图已移除：共享 KB 走「全部」或具体空间下展示 -->

        <!-- 按空间筛选：该空间内全部知识库（含我共享的） -->
        <div v-if="spaceSelectionOrgId && spaceKbsLoading" class="kb-list-main-loading flex justify-center py-10">
          <Spinner />
        </div>
        <div v-else-if="spaceSelectionOrgId && sortedSpaceKbsList.length > 0" :class="kbWrapClass">
          <template v-for="(shared, index) in sortedSpaceKbsList"
            :key="'shared-' + (shared.share_id || `agent-${shared.knowledge_base?.id}-${shared.source_from_agent?.agent_id || ''}`)">
            <!-- 我共享的：本空间下我自己创建并共享进来的条目，只在第一条 is_mine 上挂标题 -->
            <Button type="button" variant="ghost" v-if="shared.is_mine && index === 0" class="kb-section-header col-span-full mt-2 h-auto w-full justify-start gap-1.5 rounded-md px-0 py-1 has-[>svg]:px-0 text-xs font-medium text-muted-foreground select-none hover:bg-transparent hover:text-foreground [&_svg:not([class*='size-'])]:size-3.5" :class="kbSectionHeaderClass" :aria-expanded="!isKbSectionCollapsed('sharedByMe')" @click="toggleKbSection('sharedByMe')">
              <AppIcon name="share" :size="14" />
              <span>{{ $t('knowledgeList.sections.sharedByMe') }}</span>
              <span class="kb-section-count rounded-full bg-muted px-1.5 text-[11px] tabular-nums">{{ spaceKbSectionCounts.sharedByMe }}</span>
              <AppIcon class="kb-section-toggle ml-0.5 opacity-60"
                :name="isKbSectionCollapsed('sharedByMe') ? 'chevron-right' : 'chevron-down'" :size="14" />
            </Button>
            <!-- 共享给我 · 可编辑：从「我的」首次进入「共享 + 可编辑」 -->
            <Button type="button" variant="ghost" v-if="!shared.is_mine
              && isSharedKbEditable(shared.permission)
              && (index === 0 || sortedSpaceKbsList[index - 1].is_mine)" class="kb-section-header col-span-full mt-2 h-auto w-full justify-start gap-1.5 rounded-md px-0 py-1 has-[>svg]:px-0 text-xs font-medium text-muted-foreground select-none hover:bg-transparent hover:text-foreground [&_svg:not([class*='size-'])]:size-3.5" :class="kbSectionHeaderClass" :aria-expanded="!isKbSectionCollapsed('sharedEditable')" @click="toggleKbSection('sharedEditable')">
              <AppIcon name="usergroup-add" :size="14" />
              <AppIcon name="edit-1" :size="12" class="kb-section-subicon -ml-1 opacity-70" />
              <span>{{ $t('knowledgeList.sections.sharedEditable') }}</span>
              <span class="kb-section-count rounded-full bg-muted px-1.5 text-[11px] tabular-nums">{{ spaceKbSectionCounts.sharedEditable }}</span>
              <AppIcon class="kb-section-toggle ml-0.5 opacity-60"
                :name="isKbSectionCollapsed('sharedEditable') ? 'chevron-right' : 'chevron-down'" :size="14" />
            </Button>
            <!-- 共享给我 · 仅查看：从「可编辑共享 / 我的」首次进入「viewer」 -->
            <Button type="button" variant="ghost" v-if="!shared.is_mine
              && !isSharedKbEditable(shared.permission)
              && (index === 0
                || sortedSpaceKbsList[index - 1].is_mine
                || isSharedKbEditable(sortedSpaceKbsList[index - 1].permission))" class="kb-section-header col-span-full mt-2 h-auto w-full justify-start gap-1.5 rounded-md px-0 py-1 has-[>svg]:px-0 text-xs font-medium text-muted-foreground select-none hover:bg-transparent hover:text-foreground [&_svg:not([class*='size-'])]:size-3.5" :class="kbSectionHeaderClass" :aria-expanded="!isKbSectionCollapsed('sharedReadonly')" @click="toggleKbSection('sharedReadonly')">
              <AppIcon name="usergroup-add" :size="14" />
              <AppIcon name="browse" :size="12" class="kb-section-subicon -ml-1 opacity-70" />
              <span>{{ $t('knowledgeList.sections.sharedReadonly') }}</span>
              <span class="kb-section-count rounded-full bg-muted px-1.5 text-[11px] tabular-nums">{{ spaceKbSectionCounts.sharedReadonly }}</span>
              <AppIcon class="kb-section-toggle ml-0.5 opacity-60"
                :name="isKbSectionCollapsed('sharedReadonly') ? 'chevron-right' : 'chevron-down'" :size="14" />
            </Button>
            <Item v-if="viewMode === 'list'" v-show="!isSpaceKbCollapsed(shared)" size="sm"
              class="kb-row shared-kb-row group/row cursor-pointer flex-nowrap gap-3 rounded-none border-0 hover:bg-accent/50 focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-ring focus-visible:ring-0"
              role="link" tabindex="0" @keydown.enter.self.prevent="handleSharedKbClick(shared)" @keydown.space.self.prevent="handleSharedKbClick(shared)" @click="handleSharedKbClick(shared)">
              <KbTypeAvatar :type="shared.knowledge_base.type" />
              <div class="min-w-0 flex-1">
                <div class="truncate text-sm font-medium leading-snug text-foreground" :title="shared.knowledge_base.name">{{ shared.knowledge_base.name }}</div>
                <div class="mt-0.5 truncate text-xs text-muted-foreground" :title="shared.knowledge_base.description || $t('knowledgeBase.noDescription')">{{ shared.knowledge_base.description || $t('knowledgeBase.noDescription') }}</div>
              </div>
              <div class="hidden shrink-0 items-center gap-1.5 sm:flex">
                <GsTooltip :content="shared.knowledge_base.type === 'faq' ? $t('knowledgeEditor.basic.typeFAQ') : $t('knowledgeEditor.basic.typeDocument')" side="top">
                  <span class="inline-flex h-6 items-center gap-1 rounded-md bg-muted px-1.5 text-xs font-medium text-muted-foreground">
                    <AppIcon :name="shared.knowledge_base.type === 'faq' ? 'chat-bubble-help' : 'file'" :size="14" />
                    <span class="tabular-nums">{{ kbCountLabel(shared.knowledge_base) }}</span>
                  </span>
                </GsTooltip>
                <span v-if="isWikiKb(shared.knowledge_base)" class="inline-flex h-6 items-center gap-1 rounded-md bg-muted px-1.5 text-xs font-medium text-muted-foreground"><KbWikiBadge /></span>
              </div>
              <GsTooltip v-if="!shared.is_mine" :content="$t('knowledgeList.menu.viewDetails')" side="top">
                <Button type="button" variant="ghost" size="icon-sm" class="shared-detail-trigger size-7 shrink-0 text-muted-foreground opacity-0 transition-opacity group-hover/row:opacity-100 group-focus-within/row:opacity-100 [@media(hover:none)]:opacity-100" @click.stop="openSharedDetail(shared)"
                  :aria-label="$t('knowledgeList.menu.viewDetails')">
                  <AppIcon name="info-circle" :size="16" />
                </Button>
              </GsTooltip>
            </Item>
            <Card v-else v-show="!isSpaceKbCollapsed(shared)" class="kb-card shared-kb-card group/card relative min-h-[148px] cursor-pointer gap-3 p-4 shadow-xs transition-colors hover:bg-accent/50 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring" :class="{
              'kb-type-document': (shared.knowledge_base.type || 'document') === 'document',
              'kb-type-faq': shared.knowledge_base.type === 'faq'
            }" role="link" tabindex="0" @keydown.enter.self.prevent="handleSharedKbClick(shared)" @keydown.space.self.prevent="handleSharedKbClick(shared)" @click="handleSharedKbClick(shared)">
              <!-- 卡片头部 -->
              <div class="card-header flex min-w-0 items-center gap-2.5 pr-16">
                <KbTypeAvatar :type="shared.knowledge_base.type" />
                <span class="card-title min-w-0 flex-1 truncate font-medium leading-snug text-foreground" :title="shared.knowledge_base.name">
                  <span class="card-title-text truncate">{{ shared.knowledge_base.name }}</span>
                </span>
                <GsTooltip v-if="!shared.is_mine" :content="$t('knowledgeList.menu.viewDetails')" side="top">
                  <Button type="button" variant="ghost" size="icon-sm" class="shared-detail-trigger absolute top-3 right-10 size-7 text-muted-foreground opacity-0 transition-opacity group-hover/card:opacity-100 group-focus-within/card:opacity-100 [@media(hover:none)]:opacity-100" @click.stop="openSharedDetail(shared)"
                    :aria-label="$t('knowledgeList.menu.viewDetails')">
                    <AppIcon name="info-circle" :size="16" />
                  </Button>
                </GsTooltip>
              </div>

              <!-- 卡片内容 -->
              <div class="card-content min-w-0">
                <div class="card-description line-clamp-2 min-h-10 text-sm leading-5 text-muted-foreground" :class="{ 'is-empty': !shared.knowledge_base.description }" :title="shared.knowledge_base.description || $t('knowledgeBase.noDescription')">
                  {{ shared.knowledge_base.description || $t('knowledgeBase.noDescription') }}
                </div>
              </div>

              <!-- 卡片底部 -->
              <div class="card-bottom mt-auto flex min-w-0 items-center justify-between gap-2">
                <div class="bottom-left flex min-w-0 flex-1 items-center gap-2">
                  <div class="feature-badges flex flex-wrap items-center gap-1.5">
                    <GsTooltip :content="shared.knowledge_base.type === 'faq' ? $t('knowledgeEditor.basic.typeFAQ') : $t('knowledgeEditor.basic.typeDocument')" side="top">
                      <div class="feature-badge is-count inline-flex h-6 items-center gap-1 rounded-md bg-muted px-1.5 text-xs font-medium text-muted-foreground"
                        :class="{ 'type-document': (shared.knowledge_base.type || 'document') === 'document', 'type-faq': shared.knowledge_base.type === 'faq' }">
                        <AppIcon :name="shared.knowledge_base.type === 'faq' ? 'chat-bubble-help' : 'file'"
                          :size="14" />
                        <span class="badge-count tabular-nums">{{ kbCountLabel(shared.knowledge_base) }}</span>
                      </div>
                    </GsTooltip>
                    <div v-if="isWikiKb(shared.knowledge_base)" class="feature-badge wiki inline-flex h-6 items-center gap-1 rounded-md bg-muted px-1.5 text-xs font-medium text-muted-foreground">
                      <KbWikiBadge />
                    </div>
                  </div>
                </div>
              </div>
            </Card>
          </template>
        </div>

        <!-- 全部空状态：保留「新建知识库」CTA，因为是空间没有任何 KB 的真空场景 -->
        <EmptyState illustration="4" v-if="!keyword.trim() && spaceSelection === 'all' && filteredKnowledgeBases.length === 0 && !loading" :title="$t('knowledgeList.empty.title')"
          :description="$t('knowledgeList.empty.description')">
          <template #icon><ResourceIcon type="knowledge" :size="32" /></template>
          <Button v-if="authStore.hasRole('contributor')" data-guide="kb-list-create" @click="handleCreateKnowledgeBase" class="kb-create-btn"><AppIcon name="folder-add" />
            
            {{ $t('knowledgeList.create') }}
          </Button>
        </EmptyState>

        <!-- 收藏空状态：不放创建按钮——「没有收藏」 ≠ 「没有知识库」，
             正确引导是「去星标一下」，不是「再建一个」。 -->
        <EmptyState v-if="!keyword.trim() && spaceSelection === 'favorites' && filteredKnowledgeBases.length === 0 && !loading" icon="star" :title="$t('knowledgeList.empty.favoritesTitle')"
          :description="$t('knowledgeList.empty.favoritesDescription')" />

        <!-- 最近空状态：同理，引导是「去打开一个」。 -->
        <EmptyState v-if="!keyword.trim() && spaceSelection === 'recents' && filteredKnowledgeBases.length === 0 && !loading" icon="history" :title="$t('knowledgeList.empty.recentsTitle')"
          :description="$t('knowledgeList.empty.recentsDescription')" />

        <!-- 我的知识库空状态 -->
        <EmptyState illustration="4" v-if="!keyword.trim() && spaceSelection === 'mine' && kbs.length === 0 && !loading" :title="$t('knowledgeList.empty.title')"
          :description="$t('knowledgeList.empty.description')">
          <template #icon><ResourceIcon type="knowledge" :size="32" /></template>
          <Button v-if="authStore.hasRole('contributor')" data-guide="kb-list-create" @click="handleCreateKnowledgeBase" class="kb-create-btn"><AppIcon name="folder-add" />
            
            {{ $t('knowledgeList.create') }}
          </Button>
        </EmptyState>

        <!-- 空间下知识库空状态 -->
        <EmptyState illustration="31" v-if="!keyword.trim() && spaceSelectionOrgId && !spaceKbsLoading && spaceKbsList.length === 0" :title="$t('knowledgeList.empty.sharedTitle')"
          :description="$t('knowledgeList.empty.sharedDescription')">
          <template #icon><ResourceIcon type="knowledge" :size="32" /></template>
        </EmptyState>
      </div>
    </div>

    <!-- 知识库编辑器（创建/编辑统一组件） -->
    <KnowledgeBaseEditorModal :visible="uiStore.showKBEditorModal" :mode="uiStore.kbEditorMode"
      :kb-id="uiStore.currentKBId || undefined" :initial-type="uiStore.kbEditorType"
      @update:visible="(val) => val ? null : uiStore.closeKBEditor()" @success="handleKBEditorSuccess" />

    <!-- 右侧：共享知识库详情面板 -->
    <Sheet :open="sharedDetailPanelVisible && !!currentSharedKbForDetail" @update:open="(v: boolean) => { if (!v) closeSharedDetailPanel() }">
      <SheetContent side="right" class="gs-ui w-[360px] max-w-[90vw] gap-0 p-0">
        <SheetHeader class="border-b px-6 py-5">
          <SheetTitle>{{ $t('knowledgeList.detail.title') }}</SheetTitle>
        </SheetHeader>
        <dl v-if="currentSharedKbForDetail" class="m-0 flex flex-1 flex-col gap-5 overflow-y-auto p-6">
          <div class="flex flex-col gap-1">
            <dt class="text-xs text-muted-foreground">{{ $t('knowledgeBase.name') }}</dt>
            <dd class="m-0 text-sm text-foreground">{{ currentSharedKbForDetail.knowledge_base.name }}</dd>
          </div>
          <div class="flex flex-col gap-1">
            <dt class="text-xs text-muted-foreground">{{ $t('knowledgeList.detail.sourceType') }}</dt>
            <dd class="m-0 text-sm text-foreground">
              {{ currentSharedKbForDetail.source_from_agent ? $t('knowledgeList.detail.sourceTypeAgent') :
                $t('knowledgeList.detail.sourceTypeKbShare') }}
            </dd>
          </div>
          <div class="flex flex-col gap-1">
            <dt class="text-xs text-muted-foreground">{{ currentSharedKbForDetail.source_from_agent ?
              $t('knowledgeList.detail.sourceFromAgent') : $t('knowledgeList.detail.sourceOrg') }}</dt>
            <dd class="m-0 inline-flex items-center gap-1.5 text-sm text-foreground">
              <Users class="size-4 text-muted-foreground" aria-hidden="true" />
              {{ currentSharedKbForDetail.source_from_agent ? currentSharedKbForDetail.source_from_agent.agent_name
                : currentSharedKbForDetail.org_name }}
            </dd>
          </div>
          <div v-if="currentSharedKbForDetail.source_from_agent" class="flex flex-col gap-1">
            <dt class="text-xs text-muted-foreground">{{ $t('knowledgeList.detail.agentKbStrategy') }}</dt>
            <dd class="m-0 text-sm text-foreground">
              {{ agentKbStrategyText(currentSharedKbForDetail.source_from_agent?.kb_selection_mode ?? '') }}
            </dd>
          </div>
          <div class="flex flex-col gap-1">
            <dt class="text-xs text-muted-foreground">{{ $t('knowledgeList.detail.sharedAt') }}</dt>
            <dd class="m-0 text-sm text-foreground">{{ formatStringDate(new Date(currentSharedKbForDetail.shared_at)) }}</dd>
          </div>
          <div class="flex flex-col items-start gap-1">
            <dt class="text-xs text-muted-foreground">{{ $t('knowledgeList.detail.myPermission') }}</dt>
            <dd class="m-0">
              <Badge :variant="tagVariant(currentSharedKbForDetail.permission === 'admin' ? 'primary' : currentSharedKbForDetail.permission === 'editor' ? 'warning' : 'default')">
                {{ $t(`organization.role.${currentSharedKbForDetail.permission}`) }}
              </Badge>
            </dd>
          </div>
        </dl>
        <SheetFooter class="flex-row justify-end gap-2 border-t px-6 py-4">
          <Button variant="outline" @click="closeSharedDetailPanel">{{ $t('common.close') }}</Button>
          <Button @click="goToSharedKbFromPanel"><ExternalLink />{{ $t('knowledgeList.detail.goToKb') }}</Button>
        </SheetFooter>
      </SheetContent>
    </Sheet>

    <ContextualGuide tour="kbList" :when="showKbListContextualGuide" />
  </div>
</template>

<script setup lang="ts">
import { Skeleton } from '@/components/ui/skeleton'
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Sheet, SheetContent, SheetFooter, SheetHeader, SheetTitle } from '@/components/ui/sheet'
import { ExternalLink, Info, Plus, Users, X } from '@lucide/vue'
import { Item } from '@/components/ui/item'
import GsTooltip from '@/components/gs/GsTooltip.vue'
import { Spinner } from '@/components/ui/spinner'
import { tagVariant } from '@/lib/tagVariant'
import { toast } from 'vue-sonner'
import AppIcon from '@/components/gs/AppIcon.vue'
import { useAssistantDataChange } from '@/utils/assistantDataChange'
import { onMounted, onUnmounted, ref, computed, watch, nextTick } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import EmptyState from '@/components/EmptyState.vue'
import ResourceIcon from '@/components/icons/ResourceIcon.vue'
import { useConfirmDelete } from '@/components/settings/useConfirmDelete'
import { deleteKnowledgeBase, duplicateKnowledgeBase, togglePinKnowledgeBase } from '@/api/knowledge-base'
import { useChatResourcesStore } from '@/stores/chatResources'
import { formatStringDate } from '@/utils/index'
import { useUIStore } from '@/stores/ui'
import { useAuthStore } from '@/stores/auth'
import { useOrganizationStore } from '@/stores/organization'
import { listOrganizationSharedKnowledgeBases, type SharedKnowledgeBase, type OrganizationSharedKnowledgeBaseItem, type SourceFromAgentInfo } from '@/api/organization'
import { mergeAllScopeKnowledgeBases, type OwnedKnowledgeBase, type SharedKnowledgeBaseLike } from './kbListMerge'
import KnowledgeBaseEditorModal from './KnowledgeBaseEditorModal.vue'
import KbWikiBadge from './components/KbWikiBadge.vue'
import KbTypeAvatar from './components/KbTypeAvatar.vue'
import GsResourceToolbar from '@/components/gs/GsResourceToolbar.vue'
import GsSearchSelect from '@/components/gs/GsSearchSelect.vue'
import { useResourceViewMode } from '@/composables/useResourceViewMode'
import { matchesResourceQuery } from '@/utils/resourceListSearch'
import ResourceOriginBadge from '@/components/ResourceOriginBadge.vue'
import { shouldShowResourceOriginBadge } from '@/utils/card-list-badge'
import { permissionCanManageKB } from '@/utils/kbPermission'
import ContextualGuide from '@/components/ContextualGuide.vue'
import ResourceSortControl from '@/components/ResourceSortControl.vue'
import { isContextualGuideDone, markContextualGuideDone } from '@/config/contextualGuides'
import { useTenantModelReadiness } from '@/composables/useTenantModelReadiness'
import { useI18n } from 'vue-i18n'
import { useListUrlState } from '@/composables/useListUrlState'
import { useResourcePins } from '@/composables/useResourcePins'
import {
  DEFAULT_RESOURCE_SORT,
  sortResourcesWithinGroups,
  type ResourceSortAccessors,
  type ResourceSortValue,
} from '@/utils/resourceSorting'

const router = useRouter()
const route = useRoute()
const uiStore = useUIStore()
const authStore = useAuthStore()
const { loaded: modelsReadyLoaded, isReadyForDocumentKb } = useTenantModelReadiness()
const orgStore = useOrganizationStore()
const chatResources = useChatResourcesStore()
const { t } = useI18n()
const selectedResourceSort = ref<ResourceSortValue>(DEFAULT_RESOURCE_SORT)

// 左侧空间选择：默认根据当前角色决定。
// Viewer 在该空间里通常 0 KB owned，"我的"会显示空状态、又把共享 KB 藏起来，
// 体验非常误导；所以 Viewer 默认落到 "all"（我的 + 共享给我都显示）。
// Contributor 及以上一进来主要管理自己创建的 KB，仍默认 "mine"。
//
// State lives in `?scope=` so links are shareable/bookmarkable; the
// composable handles two-way sync with the URL. We keep "mine" as the
// stored value (not "workspace") for back-compat with any external link
// that might point at the old query; the scope tabs label it as the current workspace.
const defaultScope: 'all' | 'mine' = authStore.hasRole('contributor') ? 'mine' : 'all'
const { scope: spaceSelection, creator: creatorFilter, query: keyword } = useListUrlState({
  defaultScope,
  defaultCreator: 'all',
})

// Per-user favorites + recents (localStorage-backed). isFavorite & touchRecent
// are wired into card render and click handlers below.
const pins = useResourcePins()
const kbFavoritesCount = computed(
  () => pins.favorites.value.filter((e) => e.type === 'kb').length
)
const kbRecentsCount = computed(
  () => pins.recents.value.filter((e) => e.type === 'kb').length
)

interface KB {
  id: string;
  name: string;
  description?: string;
  updated_at?: string;
  created_at?: string;
  pinned_at?: string;
  embedding_model_id?: string;
  summary_model_id?: string;
  type?: 'document' | 'faq';
  vlm_config?: { enabled?: boolean; model_id?: string };
  extract_config?: { enabled?: boolean };
  storage_provider_config?: { provider?: string };
  storage_config?: { provider?: string; bucket_name?: string }; // legacy
  question_generation_config?: { enabled?: boolean; question_count?: number };
  knowledge_count?: number;
  chunk_count?: number;
  isProcessing?: boolean;
  processing_count?: number;
  share_count?: number;
  is_pinned?: boolean;
  // creator_id is the owner-id matched against authStore.user.id when
  // gating the per-card more-menu (Settings / Delete). Empty for legacy
  // KBs created before PR 5; those fall back to the role gate.
  creator_id?: string;
  // creator_name 由后端 list 接口回填，仅用于卡片右下角来源徽章的 tooltip。
  creator_name?: string;
}

const flatKnowledgeBaseSortAccessors: ResourceSortAccessors<any> = {
  getName: item => item?.name,
  getUpdatedAt: item => item?.updated_at ?? item?.shared_at,
  getCreatedAt: item => item?.created_at ?? item?.shared_at,
}

const sharedKnowledgeBaseSortAccessors: ResourceSortAccessors<OrganizationSharedKnowledgeBaseItem> = {
  getName: item => item.knowledge_base?.name,
  getUpdatedAt: item => item.knowledge_base?.updated_at ?? item.shared_at,
  getCreatedAt: item => item.knowledge_base?.created_at ?? item.shared_at,
}

const kbs = ref<KB[]>([])
const loading = ref(false)
const confirmDelete = useConfirmDelete()
const openKbMenuId = ref<string | null>(null)
const highlightedKbId = ref<string | null>(null)
const highlightedCardRef = ref<HTMLElement | null>(null)
let uploadRefreshTimer: ReturnType<typeof setTimeout> | null = null

// Shared knowledge bases (everything cross-tenant shared to me, including
// viewer-only). Used by the per-space views and the "all" aggregate so
// readers still see read-only shares — those are valid resources, just
// not editable.
const sharedKbs = computed<SharedKnowledgeBase[]>(() => orgStore.sharedKnowledgeBases || [])

const allKnowledgeBases = computed(() => kbs.value.length + sharedKbs.value.length)

// 当前选中的是空间 ID（非全部、非我的、非收藏/最近这类伪 scope）
// NB: keep the reserved-scope list in sync with the scope tabs (scopeTabs)
// non-org buckets — otherwise a new pseudo-scope (e.g. "favorites")
// falls through here and triggers the per-space code paths, which
// renders an extra "no shared KB" empty state on top of the real view.
const RESERVED_SCOPES = new Set(['all', 'mine', 'favorites', 'recents'])
const spaceSelectionOrgId = computed(() => {
  const s = spaceSelection.value
  return !!s && !RESERVED_SCOPES.has(s)
})

// 空间视角：该空间内全部知识库（含我共享的），选中空间时请求新接口
const spaceKbsList = ref<OrganizationSharedKnowledgeBaseItem[]>([])
const spaceKbsLoading = ref(false)

// 「工作空间」固定保持“置顶 → 我创建 → 同事创建”，用户选择只影响组内顺序。
const unsearchedSortedMineKbs = computed<KB[]>(() => {
  return sortResourcesWithinGroups(
    kbs.value,
    selectedResourceSort.value,
    kb => kb.is_pinned ? 'pinned' : isMyKb(kb) ? 'mine' : 'tenantOthers',
    ['pinned', 'mine', 'tenantOthers'],
    flatKnowledgeBaseSortAccessors,
  )
})
const sortedMineKbs = computed(() => unsearchedSortedMineKbs.value.filter(item => matchesResourceQuery(item, keyword.value)))

// 空间视角固定保持“我共享的 → 可编辑 → 仅查看”，用户选择只影响组内顺序。
const unsearchedSortedSpaceKbsList = computed(() => {
  return sortResourcesWithinGroups(
    spaceKbsList.value,
    selectedResourceSort.value,
    item => item.is_mine
      ? 'sharedByMe'
      : isSharedKbEditable(item.permission) ? 'sharedEditable' : 'sharedReadonly',
    ['sharedByMe', 'sharedEditable', 'sharedReadonly'],
    sharedKnowledgeBaseSortAccessors,
  )
})
const sortedSpaceKbsList = computed(() => unsearchedSortedSpaceKbsList.value.filter(item => matchesResourceQuery(item.knowledge_base, keyword.value)))
const spaceCountByOrg = ref<Record<string, number>>({})

// 各空间下的共享知识库数量（用于侧栏展示）：优先用接口返回的该空间总数，否则用「共享给我」数量
const sharedCountByOrg = computed<Record<string, number>>(() => {
  const map: Record<string, number> = {}
  sharedKbs.value.forEach(s => {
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
  Object.keys(spaceCountByOrg.value).forEach(orgId => {
    merged[orgId] = spaceCountByOrg.value[orgId]
  })
  return merged
})

// Barre commune (GsResourceToolbar) : portées en onglets, espace partagé en
// liste déroulante à droite, et choix Liste / Grille mémorisé pour cette page.
const viewMode = useResourceViewMode('knowledge-bases', 'grid')
const scopeTabs = computed(() => authStore.isLiteMode ? [] : [
  { value: 'all', label: t('listSpaceSidebar.all'), count: allKnowledgeBases.value },
  { value: 'favorites', label: t('listSpaceSidebar.favorites'), count: kbFavoritesCount.value },
  { value: 'recents', label: t('listSpaceSidebar.recents'), count: kbRecentsCount.value },
  { value: 'mine', label: t('listSpaceSidebar.workspace'), count: kbs.value.length },
])
const scopeTab = computed({
  get: () => spaceSelection.value,
  set: (value: string) => { if (value) spaceSelection.value = value },
})
const selectedSpace = computed(() => spaceSelectionOrgId.value ? spaceSelection.value : '')
const spaceOptions = computed(() => (orgStore.organizations || [])
  .filter(org => (effectiveSharedCountByOrg.value[org.id] ?? 0) > 0 || org.id === selectedSpace.value)
  .map(org => ({ label: org.name, value: org.id })))
// Grille : les cartes d'origine. Liste : un seul cadre, une ligne par base,
// les titres de groupe deviennent des bandeaux pleine largeur.
const kbWrapClass = computed(() => viewMode.value === 'list'
  ? 'kb-row-wrap flex flex-col divide-y overflow-hidden rounded-xl border bg-card shadow-xs'
  : 'kb-card-wrap grid grid-cols-[repeat(auto-fill,minmax(min(100%,270px),1fr))] gap-3')
const kbSectionHeaderClass = computed(() => viewMode.value === 'list'
  ? 'mt-0 rounded-none bg-muted/40 px-4 has-[>svg]:px-4 py-1.5 hover:bg-muted/60'
  : '')
// La ligne est un composant (Item) : on remonte à son élément DOM pour le défilement.
function setHighlightedRow(id: string, el: unknown) {
  if (highlightedKbId.value === null || highlightedKbId.value !== id || !el) return
  const node = (el as { $el?: unknown }).$el ?? el
  if (node instanceof HTMLElement) highlightedCardRef.value = node
}

// Favorites / Recents views: hydrate pin entries by id against every KB
// the user can already see in this page (own + cross-tenant shared). KBs
// the user no longer has access to (deleted / share revoked) are dropped
// silently — the pin survives until the next mutation, which keeps the
// composable simple at the cost of harmless ghost entries.
//
// Order:
//   - favorites: most recently starred first (PinEntry.ts desc)
//   - recents: most recently opened first (also ts desc, already sorted)
const kbResourceIndex = computed(() => {
  const map = new Map<string, { kb: any; isMine: boolean; shared?: SharedKnowledgeBase }>()
  for (const kb of kbs.value) {
    map.set(kb.id, { kb, isMine: true })
  }
  for (const shared of sharedKbs.value) {
    if (!shared.knowledge_base) continue
    if (!map.has(shared.knowledge_base.id)) {
      map.set(shared.knowledge_base.id, { kb: shared.knowledge_base, isMine: false, shared })
    }
  }
  return map
})

const favoritesList = computed(() => {
  return pins.favorites.value
    .filter((e) => e.type === 'kb')
    .map((e) => {
      const entry = kbResourceIndex.value.get(e.id)
      if (!entry) return null
      if (entry.isMine) {
        return { ...entry.kb, isMine: true as const, _pinTs: e.ts }
      }
      const s = entry.shared!
      return {
        ...entry.kb,
        isMine: false as const,
        permission: s.permission,
        shared_at: s.shared_at,
        share_id: s.share_id,
        org_name: s.org_name,
        _pinTs: e.ts,
      } as any
    })
    .filter((x): x is NonNullable<typeof x> => x !== null)
})

const recentsList = computed(() => {
  return pins.recents.value
    .filter((e) => e.type === 'kb')
    .map((e) => {
      const entry = kbResourceIndex.value.get(e.id)
      if (!entry) return null
      if (entry.isMine) {
        return { ...entry.kb, isMine: true as const, _pinTs: e.ts }
      }
      const s = entry.shared!
      return {
        ...entry.kb,
        isMine: false as const,
        permission: s.permission,
        shared_at: s.shared_at,
        share_id: s.share_id,
        org_name: s.org_name,
        _pinTs: e.ts,
      } as any
    })
    .filter((x): x is NonNullable<typeof x> => x !== null)
})

// 可编辑权限：editor / admin。viewer 进入「仅查看」组。
// 用 share-level permission（不是空间角色）做判断——跨空间拿到 viewer 的，
// 即便我在本空间是 owner 也确实改不动那个 KB；反过来跨空间拿到 editor 的，
// 哪怕我在本空间是 contributor 也确实能改。
const EDITABLE_PERMS = new Set(['admin', 'editor'])
function isSharedKbEditable(perm: string | undefined): boolean {
  return !!perm && EDITABLE_PERMS.has(perm)
}

// 同空间、非当前用户创建的 KB 分组标题。
// contributor / viewer 在本空间里对这些 KB 没有写权限，所以打"仅查看"；
// admin / owner 反而对整个空间都有编辑权限，"仅查看"会反复误导他们以为
// 自己改不了——这一段实际上是"工作空间里其他成员创建的 KB"，按所有权
// 而非权限来标注更准确。
const tenantSectionLabelKey = computed(() =>
  authStore.hasRole('admin')
    ? 'knowledgeList.sections.tenantOthers'
    : 'knowledgeList.sections.tenantReadonly'
)

// 图标和上面的文案对齐：admin/owner 看到的是"本空间 · 其他成员"，按所有权
// 划分，配 usergroup（多人）更贴；contributor/viewer 看到的是"仅查看"，
// 维持 browse（眼睛）传达"只能看不能改"的语义。
const tenantSectionIconName = computed(() =>
  authStore.hasRole('admin') ? 'usergroup' : 'browse'
)

// 分组折叠：ephemeral，只在当前会话里生效，不落 localStorage/服务器。
// 之所以走"折叠集合"而不是"展开集合"，是因为默认全展开——空 Set
// 即表示初始的全展开状态，避免每次新加分段还得回头维护默认值。
type KbSectionKey = 'pinned' | 'mine' | 'tenantOthers' | 'sharedByMe' | 'sharedEditable' | 'sharedReadonly'
const collapsedKbSections = ref<Set<KbSectionKey>>(new Set())
const isKbSectionCollapsed = (key: KbSectionKey) => {
  // Lite 隐藏了「我创建的」折叠入口，对应卡片始终展开。
  if (authStore.isLiteMode && key === 'mine') return false
  return collapsedKbSections.value.has(key)
}
const toggleKbSection = (key: KbSectionKey) => {
  // 重新赋一个新的 Set 是为了让 ref 的 .value 身份变化触发模板重渲染；
  // 直接 .add/.delete 在 Vue 3 的 reactive Set 里也能 work，但 ref(Set) 的
  // 内层代理行为在不同版本上略有差异，整体替换最稳。
  const next = new Set(collapsedKbSections.value)
  if (next.has(key)) next.delete(key)
  else next.add(key)
  collapsedKbSections.value = next
}
// 判断一条 KB 应该归在哪个分组——和模板里几处 v-if 用的是同一套判定，
// 抽出来是为了 v-show 卡片时复用，避免把 5 个分组的 v-if 重新拼一遍。
//
// 输入有两种形态：
//   1. filteredKnowledgeBases 的元素，会显式带 `isMine` 标志（见
//      filteredKnowledgeBases 里的 spread；跨空间 shared 拆给 isMine=false）。
//   2. sortedMineKbs 的元素就是原始 KB，无 isMine、也无 permission 字段。
// 跨空间共享条目一定带 `permission`，本空间条目永远没有，所以"无 permission"
// 是本空间的安全标识。综合：先看 isMine，再回退到 permission 是否存在。
const kbSectionOf = (kb: any): KbSectionKey => {
  if (kb?.is_pinned) return 'pinned'
  const isOwnTenant = kb?.isMine === true || (kb?.isMine !== false && kb?.permission == null)
  if (isOwnTenant) return isMyKb(kb) ? 'mine' : 'tenantOthers'
  return isSharedKbEditable(kb?.permission) ? 'sharedEditable' : 'sharedReadonly'
}

// 空间筛选视图（sortedSpaceKbsList）的条目结构与上面不同：is_mine 直接标识
// 「我共享出来的」，其余按 permission 走 sharedEditable / sharedReadonly。
const spaceKbSectionOf = (shared: any): KbSectionKey => {
  if (shared?.is_mine) return 'sharedByMe'
  return isSharedKbEditable(shared?.permission) ? 'sharedEditable' : 'sharedReadonly'
}
const isSpaceKbCollapsed = (shared: any): boolean => isKbSectionCollapsed(spaceKbSectionOf(shared))

// 每个分组里实际有多少张卡片——直接把分组判定函数复用一遍。组标题上展示
// "(N)" 让用户一眼知道折叠后会藏掉多少，也方便核对筛选结果。
const emptyKbCounts = (): Record<KbSectionKey, number> => ({
  pinned: 0, mine: 0, tenantOthers: 0, sharedByMe: 0, sharedEditable: 0, sharedReadonly: 0,
})
const filteredKbSectionCounts = computed<Record<KbSectionKey, number>>(() => {
  const c = emptyKbCounts()
  filteredKnowledgeBases.value.forEach(kb => { c[kbSectionOf(kb)]++ })
  return c
})
const mineKbSectionCounts = computed<Record<KbSectionKey, number>>(() => {
  const c = emptyKbCounts()
  sortedMineKbs.value.forEach(kb => { c[kbSectionOf(kb)]++ })
  return c
})
const spaceKbSectionCounts = computed<Record<KbSectionKey, number>>(() => {
  const c = emptyKbCounts()
  sortedSpaceKbsList.value.forEach(shared => { c[spaceKbSectionOf(shared)]++ })
  return c
})

// 收藏、最近、全部和工作空间都使用同一排序选项，同时保持原有分组顺序。
const unsearchedFilteredKnowledgeBases = computed(() => {
  if (spaceSelection.value === 'favorites') {
    return sortResourcesWithinGroups(
      favoritesList.value,
      selectedResourceSort.value,
      kbSectionOf,
      ['pinned', 'mine', 'tenantOthers', 'sharedEditable', 'sharedReadonly'],
      flatKnowledgeBaseSortAccessors,
    )
  }
  if (spaceSelection.value === 'recents') {
    return sortResourcesWithinGroups(
      recentsList.value,
      selectedResourceSort.value,
      kbSectionOf,
      ['pinned', 'mine', 'tenantOthers', 'sharedEditable', 'sharedReadonly'],
      flatKnowledgeBaseSortAccessors,
    )
  }
  if (spaceSelection.value === 'mine') {
    return sortedMineKbs.value.map(kb => ({ ...kb, isMine: true as const }))
  }
  if (spaceSelection.value !== 'all') {
    return []
  }
  // The "All" scope merges own + shared KBs. The card template keys each
  // row by `kb.id`, so the same KB surfacing twice — owned *and* shared
  // back, or shared into the caller's view through two different orgs —
  // produced duplicate `v-for` keys and blanked the list once there were
  // ≥2 entries (#795). mergeAllScopeKnowledgeBases de-duplicates by KB id
  // (owned wins; most-privileged share kept) while preserving the existing
  // pinned → mine → teammate → shared(editable-first) ordering.
  const merged = mergeAllScopeKnowledgeBases(
    kbs.value as unknown as OwnedKnowledgeBase[],
    sharedKbs.value as unknown as SharedKnowledgeBaseLike[],
    authStore.user?.id,
  ) as unknown as Array<(KB & { isMine: true }) | (SharedKnowledgeBase['knowledge_base'] & { isMine: false; permission: string; shared_at: string; share_id: string } & any)>
  return sortResourcesWithinGroups(
    merged,
    selectedResourceSort.value,
    kbSectionOf,
    ['pinned', 'mine', 'tenantOthers', 'sharedEditable', 'sharedReadonly'],
    flatKnowledgeBaseSortAccessors,
  )
})
const filteredKnowledgeBases = computed(() => unsearchedFilteredKnowledgeBases.value.filter(item => matchesResourceQuery(item, keyword.value)))

const showKbListEmpty = computed(() => {
  if (loading.value || keyword.value.trim()) return false
  if (!authStore.hasRole('contributor')) return false
  if (spaceSelection.value === 'all' && filteredKnowledgeBases.value.length === 0) return true
  if (spaceSelection.value === 'mine' && kbs.value.length === 0) return true
  return false
})

const showKbListContextualGuide = computed(
  () => showKbListEmpty.value && !uiStore.showKBEditorModal,
)

const applyKbListData = (data: any[]) => {
  kbs.value = data.map((kb: any) => ({
    ...kb,
    updated_at: kb.updated_at ? formatStringDate(new Date(kb.updated_at)) : '',
    isProcessing: kb.is_processing || false,
    processing_count: kb.processing_count || 0
  }))
}

const fetchList = (force = false) => {
  loading.value = true
  // The creator filter only applies to the caller's own tenant KBs (the
  // first call). Shared KBs are inherently "not mine" so we don't filter
  // them server-side; the segmented control is also hidden whenever the
  // user is browsing the shared / per-space scopes.
  return Promise.all([
    chatResources.fetchKnowledgeBasesForList({ creator: creatorFilter.value }, force).then(applyKbListData),
    orgStore.fetchSharedKnowledgeBases({ force }),
    orgStore.fetchOrganizations({ force }),
  ]).finally(() => { loading.value = false }).then(() => {
    // 各空间知识库数量已由 GET /organizations 的 resource_counts 带回，存于 orgStore.resourceCounts
    const counts = orgStore.resourceCounts?.knowledge_bases?.by_organization
    if (counts) spaceCountByOrg.value = { ...counts }
  })
}

// 选中空间时请求该空间内全部知识库（含我共享的）
watch(spaceSelection, (val) => {
  // Stale URL guard: an older "协作" view used scope=shared; that view
  // was removed, so normalize back to "all" instead of letting the
  // value fall through to the per-space fetch branch (which would 404
  // on the string "shared").
  if (val === 'shared') {
    spaceSelection.value = 'all'
    return
  }
  if (val === 'all' || val === 'mine' || val === 'favorites' || val === 'recents' || !val) {
    spaceKbsList.value = []
    return
  }
  spaceKbsLoading.value = true
  listOrganizationSharedKnowledgeBases(val).then((res) => {
    if (res.success && res.data) {
      spaceKbsList.value = res.data
      spaceCountByOrg.value = { ...spaceCountByOrg.value, [val]: res.data.length }
    } else {
      spaceKbsList.value = []
    }
  }).finally(() => {
    spaceKbsLoading.value = false
  })
}, { immediate: true })

// Refetch when the creator filter flips. We re-pull the whole list rather
// than filtering in-memory so the server stays the single source of truth
// (and we don't need to worry about stale share_count or pagination later).
watch(creatorFilter, () => {
  fetchList(true)
})

// Document and FAQ changes move the counts on the cards. Deletes and moves
// finish in the background, so look again once they likely have.
let settleTimer: ReturnType<typeof setTimeout> | undefined
useAssistantDataChange((changes) => {
  void fetchList(true)
  if (changes.some(change => ['knowledge.delete', 'knowledge.batch_delete', 'knowledge.move'].includes(change.operation))) {
    clearTimeout(settleTimer)
    settleTimer = setTimeout(() => { void fetchList(true) }, 5000)
  }
}, { areas: ['knowledge_base', 'knowledge', 'faq'] })
onUnmounted(() => clearTimeout(settleTimer))

onMounted(() => {
  fetchList().then(() => {
    // 检查路由参数中是否有需要高亮的知识库ID
    const highlightKbId = route.query.highlightKbId as string
    if (highlightKbId) {
      triggerHighlightFlash(highlightKbId)
      // Drop the transient highlight param but preserve other state
      // (scope / creator / q) so refreshing doesn't reset the user's view.
      const { highlightKbId: _drop, ...rest } = route.query
      router.replace({ query: rest })
    }
  })

  window.addEventListener('knowledgeFileUploaded', handleUploadFinishedEvent as EventListener)
})

onUnmounted(() => {
  window.removeEventListener('knowledgeFileUploaded', handleUploadFinishedEvent as EventListener)

  if (uploadRefreshTimer) {
    clearTimeout(uploadRefreshTimer)
    uploadRefreshTimer = null
  }
})

// 监听路由变化，处理从其他页面跳转过来的高亮需求
watch(() => route.query.highlightKbId, (newKbId) => {
  if (newKbId && typeof newKbId === 'string' && kbs.value.length > 0) {
    triggerHighlightFlash(newKbId)
    const { highlightKbId: _drop, ...rest } = route.query
    router.replace({ query: rest })
  }
})

function setOpenKbMenu(id: string, visible: boolean) {
  if (visible) openKbMenuId.value = id
  else if (openKbMenuId.value === id) openKbMenuId.value = null
}

function kbCountLabel(kb: { type?: string; chunk_count?: number; knowledge_count?: number }): string {
  const isFaq = kb.type === 'faq'
  const raw = isFaq ? kb.chunk_count : kb.knowledge_count
  const key = isFaq ? 'mentionDetail.faqCount' : 'knowledgeBase.documentCount'
  // The plural form follows the number; an unknown count reads « — documents ».
  return typeof raw === 'number' ? t(key, { count: raw }) : t(key, { count: '—' }, 2)
}

const handleSettings = (kb: KB) => {
  // 手动关闭弹窗
  openKbMenuId.value = null
  goSettings(kb.id)
}

// canManageKBCard mirrors KnowledgeBase.vue's `canManage`, gating the
// destructive items of the per-card menu — Settings, Delete — so a
// Viewer cannot click into them for a KB they don't own. The server
// still rejects the call (PR 5 guards every such mutation with
// OwnedKBOrAdmin) but the UI shouldn't surface buttons the user has
// no authority to use.
//
// The pin item is intentionally NOT gated by this predicate any more:
// pin state is per (user, kb) as of migration 000050 and the backend
// route only requires KB read access, so anyone who can see the card
// should be able to pin it for themselves.
//
// Legacy KBs created before PR 5 have an empty creator_id; treat
// those as tenant-owned (Admin+ may manage) so existing KBs aren't
// suddenly unmanageable for everyone.
function canManageKBCard(kb: KB): boolean {
  // Shared-space cards carry the org-share permission; when it exists it is
  // the only signal that counts. A read-only (viewer) or editor share must
  // not surface Settings/Delete even when the browsing user is an admin of
  // their own personal workspace — the backend 3-D permission cap would 403
  // the call anyway (#3098).
  const sharePermission = (kb as any).permission as string | undefined
  if (sharePermission) return permissionCanManageKB(sharePermission)
  // Shared-card shapes that lost their permission field (pin/recents merges)
  // are marked isMine === false; they must not fall through to the local
  // admin/creator fallbacks either.
  if ((kb as any).isMine === false) return false
  const userId = authStore.user?.id || ''
  // A creator demoted to Viewer no longer manages it (access.CreatorRoleFloor).
  if (kb.creator_id && userId && kb.creator_id === userId && authStore.hasRole('contributor')) return true
  return authStore.hasRole('admin')
}

function canDuplicateKBCard(kb: any): boolean {
  return authStore.hasRole('contributor') && kb.isMine !== false
}

// isMyKb 仅用于卡片右下角徽章在「我创建」与「同空间其他成员创建」之间切换。
// 与 canManageKBCard 不同：管理权限有 admin 兜底，徽章纯粹按创建者匹配。
// creator_id 为空（PR 5 RBAC 迁移之前的老 KB）一律按 tenant 处理——避免把
// 全空间共有的旧 KB 错误地都标成「我创建」。
function isMyKb(kb: { creator_id?: string }): boolean {
  const userId = authStore.user?.id || ''
  return !!(kb.creator_id && userId && kb.creator_id === userId)
}

// kbOriginVariant 决定卡片右下角徽章的展示形态：
//   - 我自己创建的：mine（绿色 "我创建"）
//   - 同空间他人创建的：creator 变体——只显示创建者名字。用户始终在
//     某个工作空间内浏览（顶部 TenantSelector 已经标了空间身份），右下
//     角再贴一遍空间名属于重复信息；contributor / admin / owner / viewer
//     看到的徽章一致。创建者无法解析时，creator 变体自动回退到
//     resourceOrigin.tenant 文案（"本空间"），不会出现空标签。
function kbOriginVariant(kb: { creator_id?: string }): 'mine' | 'creator' {
  return isMyKb(kb) ? 'mine' : 'creator'
}

function showKbOriginBadge(kb: { creator_id?: string; creator_name?: string }): boolean {
  return shouldShowResourceOriginBadge({
    section: kbSectionOf(kb),
    variant: kbOriginVariant(kb),
    creatorName: kb.creator_name,
    showSectionHeaders: true,
  })
}

// 通过 ID 处理设置（用于全部 Tab 下的知识库）
const handleSettingsById = (id: string) => {
  openKbMenuId.value = null
  goSettings(id)
}

// 通过 ID 处理删除（用于全部 Tab 下的知识库）
const handleDeleteById = (id: string) => {
  openKbMenuId.value = null
  const kb = kbs.value.find(k => k.id === id)
  if (kb) requestDelete(kb)
}

const handleTogglePin = async (kb: KB) => {
  openKbMenuId.value = null
  try {
    const res: any = await togglePinKnowledgeBase(kb.id)
    if (res.success) {
      toast.success(
        res.data.is_pinned ? t('knowledgeList.pin.pinSuccess') : t('knowledgeList.pin.unpinSuccess')
      )
      fetchList(true)
    }
  } catch {
    toast.error(t('knowledgeList.pin.failed'))
  }
}

const handleTogglePinById = async (id: string) => {
  openKbMenuId.value = null
  try {
    const res: any = await togglePinKnowledgeBase(id)
    if (res.success) {
      toast.success(
        res.data.is_pinned ? t('knowledgeList.pin.pinSuccess') : t('knowledgeList.pin.unpinSuccess')
      )
      fetchList(true)
    }
  } catch {
    toast.error(t('knowledgeList.pin.failed'))
  }
}

const handleDuplicate = async (kb: KB) => {
  openKbMenuId.value = null
  await duplicateKB(kb.id)
}

const handleDuplicateById = async (id: string) => {
  openKbMenuId.value = null
  await duplicateKB(id)
}

const duplicateKB = async (id: string) => {
  try {
    const res: any = await duplicateKnowledgeBase(id)
    if (res?.success) {
      const newKbId = res.data?.target_id || res.data?.knowledge_base?.id
      toast.success(t('knowledgeList.messages.duplicateSuccess'))
      await fetchList(true)
      if (newKbId) {
        triggerHighlightFlash(newKbId)
      }
    } else {
      toast.error(res?.message || t('knowledgeList.messages.duplicateFailed'))
    }
  } catch (e: any) {
    toast.error(e?.message || t('knowledgeList.messages.duplicateFailed'))
  }
}

const handleSharedKbClick = (sharedKb: SharedKnowledgeBase) => {
  pins.touchRecent('kb', sharedKb.knowledge_base.id)
  // 跳转到共享知识库详情页
  router.push(`/platform/knowledge-bases/${sharedKb.knowledge_base.id}`)
}

// 处理"全部"Tab 中的共享知识库卡片点击（直接进入知识库）
const handleSharedKbClickFromAll = (kb: any) => {
  pins.touchRecent('kb', kb.id)
  router.push(`/platform/knowledge-bases/${kb.id}`)
}

// 右侧详情面板：共享知识库详情（含直接共享与来自智能体的）
type SharedKbDetailItem = SharedKnowledgeBase & { is_mine?: boolean; source_from_agent?: SourceFromAgentInfo }
const sharedDetailPanelVisible = ref(false)
const currentSharedKbForDetail = ref<SharedKbDetailItem | null>(null)

const closeSharedDetailPanel = () => {
  sharedDetailPanelVisible.value = false
  currentSharedKbForDetail.value = null
}

// 打开右侧详情面板（全部 Tab 共享卡片）
const openSharedDetailFromAll = (kb: any) => {
  const sharedKb = sharedKbs.value.find(s => s.knowledge_base.id === kb.id)
  if (sharedKb) {
    currentSharedKbForDetail.value = sharedKb
    sharedDetailPanelVisible.value = true
  }
}

// 打开右侧详情面板（空间 Tab：直接共享或来自智能体）
const openSharedDetail = (sharedKb: SharedKbDetailItem) => {
  currentSharedKbForDetail.value = sharedKb
  sharedDetailPanelVisible.value = true
}

// 智能体对知识库的策略文案（用于抽屉「来源方式」为智能体时）
const agentKbStrategyText = (mode: string) => {
  if (mode === 'all') return t('knowledgeList.detail.agentKbStrategyAll')
  if (mode === 'selected') return t('knowledgeList.detail.agentKbStrategySelected')
  return t('knowledgeList.detail.agentKbStrategyNone')
}

// 从右侧面板进入知识库
const goToSharedKbFromPanel = () => {
  if (currentSharedKbForDetail.value) {
    router.push(`/platform/knowledge-bases/${currentSharedKbForDetail.value.knowledge_base.id}`)
    closeSharedDetailPanel()
  }
}

const handleDelete = (kb: KB) => {
  // 手动关闭弹窗
  openKbMenuId.value = null
  requestDelete(kb)
}

const requestDelete = (kb: KB) => {
  confirmDelete({
    title: t('knowledgeList.delete.confirmTitle'),
    body: t('knowledgeList.delete.confirmMessage', { name: kb.name }),
    onConfirm: async () => {
      try {
        const res: any = await deleteKnowledgeBase(kb.id)
        if (res.success) {
          toast.success(t('knowledgeList.messages.deleted'))
          fetchList(true)
        } else {
          toast.error(res.message || t('knowledgeList.messages.deleteFailed'))
        }
      } catch (e: any) {
        toast.error(e?.message || t('knowledgeList.messages.deleteFailed'))
      }
    },
  })
}

const isInitialized = (kb: KB) => {
  // LLM (summary) model is always required
  if (!kb.summary_model_id || kb.summary_model_id === '') return false
  // Embedding model only required when RAG indexing is enabled (vector or keyword)
  const strategy = (kb as any).indexing_strategy
  const needsEmbedding = !strategy || strategy.vector_enabled || strategy.keyword_enabled
  if (needsEmbedding && (!kb.embedding_model_id || kb.embedding_model_id === '')) return false
  return true
}

const isWikiKb = (kb: unknown) =>
  !!(kb as { indexing_strategy?: { wiki_enabled?: boolean } } | null | undefined)?.indexing_strategy?.wiki_enabled

// 计算是否有未初始化的知识库
const hasUninitializedKbs = computed(() => {
  return kbs.value.some(kb => !isInitialized(kb))
})

const handleCardClick = (kb: KB) => {
  // Track this open in the per-user "recent" list before navigating —
  // matches the user mental model "this is what I last worked on".
  pins.touchRecent('kb', kb.id)
  if (isInitialized(kb)) {
    goDetail(kb.id)
  } else {
    goSettings(kb.id)
  }
}

// toggleFavoriteKb is the click handler for the star icon rendered on
// each card. Stops propagation so it doesn't bubble into the card's
// own @click which would open the KB.
const toggleFavoriteKb = (kbId: string, evt?: Event) => {
  evt?.stopPropagation()
  pins.toggleFavorite('kb', kbId)
}
const isKbFavorited = (kbId: string) => pins.isFavorite('kb', kbId)

const goDetail = (id: string) => {
  router.push(`/platform/knowledge-bases/${id}`)
}

const goSettings = (id: string) => {
  // 使用模态框打开设置
  uiStore.openKBSettings(id)
}

// 创建知识库
const handleCreateKnowledgeBase = () => {
  markContextualGuideDone('kbList')
  // 无模型时仍打开创建向导，并定位到模型配置页；用户可在向导内添加模型，无需先跳转系统设置
  const initialSection =
    modelsReadyLoaded.value && !isReadyForDocumentKb.value ? 'models' : undefined
  uiStore.openCreateKB('document', initialSection)
}

// 知识库编辑器成功回调（创建或编辑成功）
const handleKBEditorSuccess = (kbId: string) => {
  console.log('[KnowledgeBaseList] knowledge operation success:', kbId)
  const shouldOpenDetailForUploadGuide = !isContextualGuideDone('kbDetail')
  // 列表页编辑同样要让单 KB 详情缓存失效，否则侧栏 / 详情页 60s 内仍显示旧信息
  chatResources.invalidateKnowledgeBaseDetail(kbId)
  fetchList(true).then(() => {
    if (shouldOpenDetailForUploadGuide && kbId && !uiStore.showKBEditorModal) {
      goDetail(kbId)
    }
    // 如果是从路由参数中获取的高亮ID，触发闪烁效果
    if (route.query.highlightKbId === kbId) {
      triggerHighlightFlash(kbId)
      const { highlightKbId: _drop, ...rest } = route.query
      router.replace({ query: rest })
    }
  })
}

// 触发高亮闪烁效果
const triggerHighlightFlash = (kbId: string) => {
  highlightedKbId.value = kbId
  nextTick(() => {
    if (highlightedCardRef.value) {
      // 滚动到高亮的卡片
      highlightedCardRef.value.scrollIntoView({
        behavior: 'smooth',
        block: 'center'
      })
    }
    // 3秒后清除高亮
    setTimeout(() => {
      highlightedKbId.value = null
    }, 3000)
  })
}

const handleUploadFinishedEvent = (event: Event) => {
  const detail = (event as CustomEvent<{ kbId?: string | number; settled?: boolean }>).detail
  if (!detail?.kbId) return
  // Counts only need the batch's final refresh; a forced reload every couple
  // of seconds mid-batch would also close any open card menu.
  if (detail.settled === false) return
  if (uploadRefreshTimer) {
    clearTimeout(uploadRefreshTimer)
  }
  uploadRefreshTimer = setTimeout(() => {
    fetchList(true)
    uploadRefreshTimer = null
  }, 800)
}
const visibleResultCount = computed(() => spaceSelection.value === 'mine' ? sortedMineKbs.value.length : spaceSelectionOrgId.value ? sortedSpaceKbsList.value.length : filteredKnowledgeBases.value.length)
// A new search reveals matching rows even if their group was previously collapsed.
watch(keyword, () => { collapsedKbSections.value = new Set() })
</script>

<style scoped>
/*
 * Liste des bases en composants shadcn-vue (Card, Button, Sheet, Alert) et classes Tailwind.
 * Reste ici l'animation de l'icône de type au survol et le clignotement de la carte retrouvée.
 */
.kb-card :deep(.kb-type-avatar),
.kb-row :deep(.kb-type-avatar) {
  width: 16px;
  height: 16px;
  background: transparent;
  color: var(--muted-foreground);
  transition: color 150ms;
}
.kb-card:hover :deep(.kb-type-avatar),
.kb-card:focus-visible :deep(.kb-type-avatar),
.kb-row:hover :deep(.kb-type-avatar),
.kb-row:focus-visible :deep(.kb-type-avatar) {
  color: var(--foreground);
}
@media (hover: hover) and (pointer: fine) {
  .kb-card:hover :deep(.kb-type-avatar) { --kb-icon-transform: translateY(-1px) scale(1.12); }
  .kb-card:hover :deep(.kb-type-avatar.is-document) {
    --kb-folder-open-angle: -65deg;
    --kb-folder-paper-offset: -4px;
    --kb-folder-paper-opacity: 1;
  }
  .kb-card:hover :deep(.kb-type-avatar.is-faq) { --kb-faq-question-transform: translateY(-1px) rotate(10deg) scale(1.12); }
}
.kb-card :deep(.resource-origin-badge),
.kb-row :deep(.resource-origin-badge) {
  background: transparent;
  color: var(--muted-foreground);
  font-weight: 400;
}
.kb-card.uninitialized,
.kb-row.uninitialized { opacity: 0.9; }
@keyframes kb-highlight {
  0%, 100% { box-shadow: 0 0 0 0 transparent; }
  50% { box-shadow: 0 0 0 3px color-mix(in oklab, var(--ring) 45%, transparent); }
}
.kb-card.highlight-flash,
.kb-row.highlight-flash { animation: kb-highlight 0.6s ease-in-out 3; }
@media (prefers-reduced-motion: reduce) {
  .kb-card.highlight-flash,
  .kb-row.highlight-flash { animation: none; }
  .kb-card :deep(.kb-type-avatar),
  .kb-row :deep(.kb-type-avatar) { transition: none; }
}
</style>
