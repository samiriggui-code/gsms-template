<template>
  <div class="org-list-container gs-ui flex h-full min-h-0 min-w-0 flex-1">
    <div class="org-list-content flex h-full min-h-0 min-w-0 flex-1 flex-col px-7 pt-5 max-[720px]:overflow-x-hidden max-[720px]:overflow-y-auto max-[720px]:px-4 max-[720px]:pt-4">
      <header class="mb-4 flex shrink-0 flex-col gap-1" style="--wails-draggable: drag">
        <div class="flex flex-wrap items-center gap-3" style="--wails-draggable: drag">
          <h1 class="m-0 mr-auto flex min-w-0 items-center gap-2.5 text-2xl font-semibold tracking-tight text-foreground md:text-3xl" style="--wails-draggable: drag">
            <span class="inline-flex size-9 shrink-0 items-center justify-center rounded-lg border bg-card text-muted-foreground shadow-xs">
              <ResourceIcon type="organization" :size="18" />
            </span>
            {{ $t('organization.title') }}
          </h1>
          <div class="flex max-w-full min-w-0 flex-wrap items-center gap-2" style="--wails-draggable: no-drag">
            <GsTooltip :content="canManageOrg ? $t('organization.joinOrg') : noPermissionTip" side="bottom">
              <Button variant="outline" size="sm" :disabled="!canManageOrg" style="--wails-draggable: no-drag" @click="handleJoinOrganization">
                <LogIn />{{ $t('organization.joinOrg') }}
              </Button>
            </GsTooltip>
            <GsTooltip :content="canManageOrg ? $t('organization.createOrg') : noPermissionTip" side="bottom">
              <Button size="sm" :disabled="!canManageOrg" style="--wails-draggable: no-drag" @click="handleCreateOrganization">
                <Plus />{{ $t('organization.createOrg') }}
              </Button>
            </GsTooltip>
          </div>
        </div>
        <p class="m-0 text-sm text-muted-foreground" style="--wails-draggable: drag">{{ $t('organization.subtitle') }}</p>
      </header>
      <!-- Barre commune des pages de ressources : onglets, tri, Liste / Grille, recherche. -->
      <GsResourceToolbar v-model:tab="spaceTab" v-model:view="viewMode" v-model:search="keyword"
        style="--wails-draggable: no-drag" :tabs="spaceTabs" :tabs-label="$t('organization.filterLabel')"
        :search-placeholder="$t('menu.search')">
        <template #actions>
          <ResourceSortControl v-model="selectedResourceSort" />
        </template>
      </GsResourceToolbar>
      <div class="org-list-main min-h-0 min-w-0 flex-1 overflow-x-hidden overflow-y-auto pt-3 pb-6 max-[720px]:flex-none max-[720px]:overflow-visible">
        <!-- Usages des espaces partagés (views/espace-ia) -->
        <OrganizationGuide />
        <EmptyState v-if="keyword.trim() && !loading && filteredOrganizations.length === 0" icon="search"
          :title="$t('common.noResult')">
          <Button variant="outline" @click="keyword = ''">{{ $t('common.clear') }}</Button>
        </EmptyState>
        <!-- 骨架屏占位 -->
        <Card v-if="loading && filteredOrganizations.length === 0 && viewMode === 'list'" class="org-list-skeleton gap-0 py-1 shadow-xs">
          <div v-for="n in 4" :key="'skel-row-' + n" class="org-row is-skeleton px-4 py-3">
            <div class="grid gap-2"><Skeleton class="h-4 w-2/3" /><Skeleton class="h-3 w-1/3" /></div>
          </div>
        </Card>
        <div v-else-if="loading && filteredOrganizations.length === 0" class="org-card-wrap grid grid-cols-[repeat(auto-fill,minmax(min(100%,270px),1fr))] gap-3">
          <Card v-for="n in 4" :key="'skel-' + n" class="org-card org-card-skeleton is-skeleton group/card relative min-h-[148px] cursor-default gap-3 p-4 shadow-xs transition-colors hover:bg-accent/50 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring">
            <div class="card-header flex min-w-0 items-center gap-2.5 pr-10">
              <div class="grid gap-2"><Skeleton class="h-4 w-full" /><Skeleton class="h-4 w-full" /></div>
            </div>
            <div style="flex:1;margin-top:12px">
              <div class="grid gap-2"><Skeleton class="h-4 w-full" /><Skeleton class="h-4 w-full" /></div>
            </div>
            <div style="margin-top:auto">
              <div class="grid gap-2"><Skeleton class="h-4 w-full" /><Skeleton class="h-4 w-full" /></div>
            </div>
          </Card>
        </div>

        <!-- Vue Liste : une ligne compacte par espace, mêmes groupes et même menu que la carte. -->
        <div v-if="viewMode === 'list' && filteredOrganizations.length > 0" class="org-list-rows flex flex-col gap-1">
          <template v-for="section in orgListSections" :key="section.key">
            <div v-if="section.header" class="org-section-header mt-2 flex cursor-pointer items-center gap-1.5 rounded-md py-1 text-xs font-medium text-muted-foreground select-none hover:text-foreground focus-visible:outline-2 focus-visible:outline-ring"
              role="button" tabindex="0" :aria-expanded="!isOrgSectionCollapsed(section.key)" @click="toggleOrgSection(section.key)"
              @keydown.enter.prevent="toggleOrgSection(section.key)"
              @keydown.space.prevent="toggleOrgSection(section.key)">
              <AppIcon :name="section.key === 'created' ? 'user' : 'usergroup'" :size="14" />
              <span>{{ section.key === 'created' ? $t('organization.createdByMe') : $t('organization.joinedByMe') }}</span>
              <span class="org-section-count rounded-full bg-muted px-1.5 text-[11px] tabular-nums">{{ orgSectionCounts[section.key] }}</span>
              <AppIcon class="org-section-toggle ml-0.5 opacity-60"
                :name="isOrgSectionCollapsed(section.key) ? 'chevron-right' : 'chevron-down'" :size="14" />
            </div>
            <Card v-show="!(section.header && isOrgSectionCollapsed(section.key))" class="gap-0 overflow-hidden py-0 shadow-xs">
              <ul class="m-0 list-none divide-y p-0">
                <Item v-for="org in section.items" :key="org.id" as="li" size="sm"
                  class="org-row group/row cursor-pointer flex-nowrap gap-3 rounded-none border-0 hover:bg-accent/50"
                  :class="{ 'joined-org': !org.is_owner }" @click="handleCardClick(org)">
                  <button type="button" class="org-row__open flex min-w-0 flex-1 cursor-pointer items-center gap-3 border-0 bg-transparent p-0 text-left text-inherit focus-visible:rounded-sm focus-visible:outline-2 focus-visible:outline-offset-4 focus-visible:outline-ring"
                    :aria-label="org.name">
                    <ResourceCardAvatar kind="space"
                      :emoji="org.avatar?.startsWith('emoji:') ? org.avatar.slice(6) : undefined" />
                    <span class="min-w-0 flex-1">
                      <span class="flex min-w-0 items-center gap-2">
                        <span class="min-w-0 truncate text-sm font-medium leading-snug text-foreground" :title="org.name">{{ org.name }}</span>
                        <span v-if="showOrgRelationTag(org)" class="relation-role-tag inline-flex h-5 shrink-0 items-center rounded-full border px-2 text-xs whitespace-nowrap text-muted-foreground"
                          :class="org.is_owner ? 'owner' : (org.my_role || '')">
                          {{ org.is_owner ? $t('organization.owner') : (org.my_role ?
                            $t(`organization.role.${org.my_role}`) : $t('organization.joinedByMe')) }}
                        </span>
                      </span>
                      <span class="mt-0.5 block truncate text-xs text-muted-foreground" :class="{ 'is-empty': !org.description }" :title="org.description || $t('organization.noDescription')">
                        {{ org.description || $t('organization.noDescription') }}
                      </span>
                    </span>
                  </button>
                  <div class="feature-badges flex shrink-0 items-center gap-1.5 max-[720px]:hidden">
                    <GsTooltip :content="$t('organization.memberCount')" side="top">
                      <div class="feature-badge is-count stat-member inline-flex h-6 min-w-6 items-center justify-center gap-1 rounded-md bg-muted px-1.5 text-xs font-medium text-muted-foreground [&_svg]:size-3.5">
                        <AppIcon name="user" :size="14" />
                        <span class="badge-count tabular-nums">{{ $t('organization.cardStats.members', { count: org.member_count ?? 0 }) }}</span>
                      </div>
                    </GsTooltip>
                    <GsTooltip :content="$t('organization.invite.knowledgeBases')" side="top">
                      <div class="feature-badge is-count stat-kb inline-flex h-6 min-w-6 items-center justify-center gap-1 rounded-md bg-muted px-1.5 text-xs font-medium text-muted-foreground [&_svg]:size-3.5">
                        <AppIcon name="folder" :size="14" />
                        <span class="badge-count tabular-nums">{{ org.share_count ?? 0 }}</span>
                      </div>
                    </GsTooltip>
                    <GsTooltip :content="$t('organization.invite.agents')" side="top">
                      <div class="feature-badge is-count stat-agent inline-flex h-6 min-w-6 items-center justify-center gap-1 rounded-md bg-muted px-1.5 text-xs font-medium text-muted-foreground [&_svg]:size-3.5">
                        <AppIcon name="control-platform" :size="14" />
                        <span class="badge-count tabular-nums">{{ org.agent_share_count ?? 0 }}</span>
                      </div>
                    </GsTooltip>
                  </div>
                  <GsTooltip v-if="(org.pending_join_request_count ?? 0) > 0" :content="$t('organization.settings.pendingJoinRequestsBadge')" side="top">
                    <span class="pending-requests-badge inline-flex shrink-0 items-center rounded-full bg-warning/15 px-2 py-0.5 text-xs font-medium text-warning">{{ org.pending_join_request_count }} {{
                      $t('organization.settings.pendingReview') }}</span>
                  </GsTooltip>
                  <DropdownMenu :open="organizationMenuVisibility[org.id]" @update:open="(visible: boolean) => onVisibleChange(visible, org)">
                    <DropdownMenuTrigger as-child><Button variant="ghost" size="icon-sm" :aria-label="$t('common.expand')" class="more-wrap size-7 shrink-0 text-muted-foreground data-[state=open]:opacity-100 opacity-0 transition-opacity group-hover/row:opacity-100 group-focus-within/row:opacity-100 [@media(hover:none)]:opacity-100" @click.stop :class="{ 'active-more': organizationMenuVisibility[org.id] }" :aria-expanded="!!organizationMenuVisibility[org.id]" aria-haspopup="true">
                      <AppIcon name="ellipsis" :size="16" aria-hidden="true" />
                    </Button></DropdownMenuTrigger>
                    <DropdownMenuContent align="end" class="gs-ui min-w-40">
                      <DropdownMenuItem @select="handleSettings(org)">
                        <AppIcon name="setting" class="size-4" />
                        <span>{{ $t('organization.settings.editTitle') }}</span>
                      </DropdownMenuItem>
                      <DropdownMenuItem v-if="!org.is_owner" variant="destructive" @select="handleLeave(org)">
                        <AppIcon name="logout" class="size-4" />
                        <span>{{ $t('organization.leave') }}</span>
                      </DropdownMenuItem>
                      <DropdownMenuItem v-if="org.is_owner && canManageOrg" variant="destructive" @select="handleDelete(org)">
                        <AppIcon name="delete" class="size-4" />
                        <span>{{ $t('common.delete') }}</span>
                      </DropdownMenuItem>
                    </DropdownMenuContent>
                  </DropdownMenu>
                </Item>
              </ul>
            </Card>
          </template>
        </div>

        <!-- 卡片网格 -->
        <div v-else-if="filteredOrganizations.length > 0" class="org-card-wrap grid grid-cols-[repeat(auto-fill,minmax(min(100%,270px),1fr))] gap-3">
          <template v-for="(org, index) in filteredOrganizations" :key="org.id">
            <!-- 我创建的：仅在 all 视图下出现；created/joined 子视图自身已经
                 隐含了语义，再加标题反而冗余。-->
            <div v-if="spaceSelection === 'all' && org.is_owner && index === 0" class="org-section-header col-span-full mt-2 flex cursor-pointer items-center gap-1.5 rounded-md py-1 text-xs font-medium text-muted-foreground select-none hover:text-foreground focus-visible:outline-2 focus-visible:outline-ring"
              role="button" tabindex="0" :aria-expanded="!isOrgSectionCollapsed('created')" @click="toggleOrgSection('created')"
              @keydown.enter.prevent="toggleOrgSection('created')"
              @keydown.space.prevent="toggleOrgSection('created')">
              <AppIcon name="user" :size="14" />
              <span>{{ $t('organization.createdByMe') }}</span>
              <span class="org-section-count rounded-full bg-muted px-1.5 text-[11px] tabular-nums">{{ orgSectionCounts.created }}</span>
              <AppIcon class="org-section-toggle ml-0.5 opacity-60"
                :name="isOrgSectionCollapsed('created') ? 'chevron-right' : 'chevron-down'" :size="14" />
            </div>
            <!-- 我加入的：第一张非 owner 卡片前打标题（all 视图下） -->
            <div v-if="spaceSelection === 'all' && !org.is_owner
              && (index === 0 || filteredOrganizations[index - 1].is_owner)" class="org-section-header col-span-full mt-2 flex cursor-pointer items-center gap-1.5 rounded-md py-1 text-xs font-medium text-muted-foreground select-none hover:text-foreground focus-visible:outline-2 focus-visible:outline-ring" role="button"
              tabindex="0" :aria-expanded="!isOrgSectionCollapsed('joined')" @click="toggleOrgSection('joined')"
              @keydown.enter.prevent="toggleOrgSection('joined')"
              @keydown.space.prevent="toggleOrgSection('joined')">
              <AppIcon name="usergroup" :size="14" />
              <span>{{ $t('organization.joinedByMe') }}</span>
              <span class="org-section-count rounded-full bg-muted px-1.5 text-[11px] tabular-nums">{{ orgSectionCounts.joined }}</span>
              <AppIcon class="org-section-toggle ml-0.5 opacity-60"
                :name="isOrgSectionCollapsed('joined') ? 'chevron-right' : 'chevron-down'" :size="14" />
            </div>
            <Card v-show="!isOrgRowHidden(org)" class="org-card group/card relative min-h-[148px] cursor-pointer gap-3 p-4 shadow-xs transition-colors hover:bg-accent/50 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring"
            :class="{ 'joined-org': !org.is_owner }" role="link" tabindex="0" @keydown.enter.self.prevent="handleCardClick(org)" @keydown.space.self.prevent="handleCardClick(org)" @click="handleCardClick(org)">

            <!-- 卡片头部 -->
            <div class="card-header flex min-w-0 items-center gap-2.5 pr-10">
              <div class="card-header-left flex min-w-0 flex-1 items-center gap-2.5">
                <ResourceCardAvatar kind="space"
                  :emoji="org.avatar?.startsWith('emoji:') ? org.avatar.slice(6) : undefined" />
                <div class="card-title-block flex min-w-0 flex-1 items-center gap-2.5">
                  <span class="card-title min-w-0 flex-1 truncate font-medium leading-snug text-foreground" :title="org.name">{{ org.name }}</span>
                  <span v-if="showOrgRelationTag(org)" class="relation-role-tag inline-flex h-5 shrink-0 items-center rounded-full border px-2 text-xs whitespace-nowrap text-muted-foreground"
                    :class="org.is_owner ? 'owner' : (org.my_role || '')">
                    {{ org.is_owner ? $t('organization.owner') : (org.my_role ?
                      $t(`organization.role.${org.my_role}`) : $t('organization.joinedByMe')) }}
                  </span>
                </div>
              </div>
              <DropdownMenu :open="organizationMenuVisibility[org.id]" @update:open="(visible: boolean) => onVisibleChange(visible, org)">
                <DropdownMenuTrigger as-child><Button variant="ghost" size="icon-sm" :aria-label="$t('common.expand')" class="more-wrap absolute top-3 right-3 size-7 text-muted-foreground data-[state=open]:opacity-100 opacity-0 transition-opacity group-hover/card:opacity-100 group-focus-within/card:opacity-100 [@media(hover:none)]:opacity-100" @click.stop :class="{ 'active-more': organizationMenuVisibility[org.id] }" :aria-expanded="!!organizationMenuVisibility[org.id]" aria-haspopup="true">
                  <AppIcon name="ellipsis" :size="16" aria-hidden="true" />
                </Button></DropdownMenuTrigger>
                <DropdownMenuContent align="end" class="gs-ui min-w-40">
                  <DropdownMenuItem @select="handleSettings(org)">
                    <AppIcon name="setting" class="size-4" />
                    <span>{{ $t('organization.settings.editTitle') }}</span>
                  </DropdownMenuItem>
                  <DropdownMenuItem v-if="!org.is_owner" variant="destructive" @select="handleLeave(org)">
                    <AppIcon name="logout" class="size-4" />
                    <span>{{ $t('organization.leave') }}</span>
                  </DropdownMenuItem>
                  <DropdownMenuItem v-if="org.is_owner && canManageOrg" variant="destructive" @select="handleDelete(org)">
                    <AppIcon name="delete" class="size-4" />
                    <span>{{ $t('common.delete') }}</span>
                  </DropdownMenuItem>
                </DropdownMenuContent>
              </DropdownMenu>
            </div>

            <!-- 卡片内容 -->
            <div class="card-content min-w-0 flex-1">
              <div class="card-description line-clamp-2 min-h-10 text-sm leading-5 text-muted-foreground" :class="{ 'is-empty': !org.description }" :title="org.description || $t('organization.noDescription')">
                  {{ org.description || $t('organization.noDescription') }}
              </div>
            </div>

            <!-- 数量常显，与知识库和智能体共用底部图标样式。 -->
            <div class="card-bottom mt-auto flex min-w-0 flex-wrap items-center justify-between gap-2">
              <div class="bottom-left flex min-w-0 flex-1 items-center gap-2">
                <div class="feature-badges flex flex-wrap items-center gap-1.5">
                  <GsTooltip :content="$t('organization.memberCount')" side="top">
                    <div class="feature-badge is-count stat-member inline-flex h-6 min-w-6 items-center justify-center gap-1 rounded-md bg-muted px-1.5 text-xs font-medium text-muted-foreground [&_svg]:size-3.5">
                      <AppIcon name="user" :size="14" />
                      <span class="badge-count tabular-nums">{{ $t('organization.cardStats.members', { count: org.member_count ?? 0 }) }}</span>
                    </div>
                  </GsTooltip>
                  <GsTooltip :content="$t('organization.invite.knowledgeBases')" side="top">
                    <div class="feature-badge is-count stat-kb inline-flex h-6 min-w-6 items-center justify-center gap-1 rounded-md bg-muted px-1.5 text-xs font-medium text-muted-foreground [&_svg]:size-3.5">
                      <AppIcon name="folder" :size="14" />
                      <span class="badge-count tabular-nums">{{ $t('organization.cardStats.knowledgeBases', { count: org.share_count ?? 0 }) }}</span>
                    </div>
                  </GsTooltip>
                  <GsTooltip :content="$t('organization.invite.agents')" side="top">
                    <div class="feature-badge is-count stat-agent inline-flex h-6 min-w-6 items-center justify-center gap-1 rounded-md bg-muted px-1.5 text-xs font-medium text-muted-foreground [&_svg]:size-3.5">
                      <AppIcon name="control-platform" :size="14" />
                      <span class="badge-count tabular-nums">{{ $t('organization.cardStats.agents', { count: org.agent_share_count ?? 0 }) }}</span>
                    </div>
                  </GsTooltip>
                </div>
                <GsTooltip v-if="(org.pending_join_request_count ?? 0) > 0" :content="$t('organization.settings.pendingJoinRequestsBadge')" side="top">
                  <span class="pending-requests-badge inline-flex shrink-0 items-center rounded-full bg-warning/15 px-2 py-0.5 text-xs font-medium text-warning">{{ org.pending_join_request_count }} {{
                    $t('organization.settings.pendingReview') }}</span>
                </GsTooltip>
              </div>

            </div>
          </Card>
          </template>
        </div>

        <!-- 空状态（按筛选显示不同文案） -->
        <EmptyState illustration="32" v-if="!keyword.trim() && !loading && filteredOrganizations.length === 0" :title="emptyStateTitle"
          :description="emptyStateDesc">
          <template #icon><ResourceIcon type="organization" :size="32" /></template>
          <GsTooltip :content="noPermissionTip" side="top" :disabled="canManageOrg">
            <Button variant="outline" :disabled="!canManageOrg" @click="handleJoinOrganization" class="org-join-btn"><LogIn />{{ $t('organization.joinOrg') }}
            </Button>
          </GsTooltip>
          <GsTooltip :content="noPermissionTip" side="top" :disabled="canManageOrg">
            <Button :disabled="!canManageOrg" @click="handleCreateOrganization" class="org-create-btn"><Plus />{{ $t('organization.createOrg') }}
            </Button>
          </GsTooltip>
        </EmptyState>
      </div>
    </div>

    <!-- Organization Settings Modal (用于创建和编辑组织) -->
    <OrganizationSettingsModal :visible="showSettingsModal" :org-id="settingsOrgId" :mode="settingsMode"
      @update:visible="showSettingsModal = $event" />

    <!-- 加入组织 / 邀请预览弹框（菜单与邀请链接共用同一弹框） -->
    <Teleport to="body">
      <Transition name="modal">
        <div v-if="showInvitePreview" class="invite-preview-overlay" @click.self="closeInvitePreview">
          <div class="invite-preview-modal" :class="{
            'is-wide': !invitePreviewData && !invitePreviewLoading && joinStep === 'search'
          }">
            <div class="invite-preview-header">
              <!-- 预览详情且来自搜索时显示返回按钮 -->
              <Button v-if="invitePreviewData && !inviteCode" type="button" variant="ghost" size="icon-sm"
                class="text-muted-foreground hover:bg-secondary hover:text-primary" @click="backFromPreview"
                :aria-label="$t('organization.join.backToSearch')">
                <AppIcon name="chevron-left" />
              </Button>
              <h2 class="invite-preview-title">{{ invitePreviewData ? $t('organization.invite.previewTitle') :
                $t('organization.joinOrg') }}</h2>
              <Button type="button" variant="ghost" size="icon-sm"
                class="absolute top-4 right-4 z-10 text-muted-foreground hover:bg-secondary hover:text-foreground"
                @click="closeInvitePreview" :aria-label="$t('common.close')">
                <XIcon class="size-5" />
              </Button>
            </div>

            <!-- 步骤1/2/Loading 共用高度过渡容器 -->
            <div class="invite-preview-body-wrap" :style="inviteBodyWrapStyle">
              <div ref="inviteBodyInnerRef" class="invite-body-inner">
                <!-- 步骤1：输入邀请码 或 搜索空间 -->
                <div v-if="!invitePreviewLoading && !invitePreviewData"
                  class="invite-preview-body invite-preview-input">
                  <div class="join-mode-pills">
                    <Button type="button" size="sm" :variant="joinStep === 'invite' ? 'outline' : 'secondary'"
                      :class="joinStep === 'invite' ? 'border-primary bg-primary/10 text-primary hover:bg-primary/15 hover:text-primary' : 'text-muted-foreground hover:text-primary'"
                      :aria-pressed="joinStep === 'invite'"
                      @click="joinStep = 'invite'">
                      {{ $t('organization.join.byInviteCode') }}
                    </Button>
                    <Button type="button" size="sm" :variant="joinStep === 'search' ? 'outline' : 'secondary'"
                      :class="joinStep === 'search' ? 'border-primary bg-primary/10 text-primary hover:bg-primary/15 hover:text-primary' : 'text-muted-foreground hover:text-primary'"
                      :aria-pressed="joinStep === 'search'"
                      @click="handleSearchTabClick">
                      {{ $t('organization.join.searchSpaces') }}
                    </Button>
                  </div>

                  <!-- Tab 内容容器 - 平滑高度过渡 -->
                  <div ref="tabContentWrapperRef" class="join-tab-content-wrapper">
                    <!-- 输入邀请码 -->
                    <div v-if="joinStep === 'invite'" class="join-tab-content">
                      <template v-if="!invitePreviewError">
                        <div class="join-form-item">
                          <label class="join-form-label">{{ $t('organization.inviteCode') }}</label>
                          <p class="join-form-desc">{{ $t('organization.invite.inputDesc') }}</p>
                          <Input v-model="joinInputCode" :placeholder="$t('organization.inviteCodePlaceholder')"
                            :maxlength="32" @keyup.enter="doPreviewFromInput" />
                          <p class="join-form-tip">{{ $t('organization.editor.inviteCodeTip') }}</p>
                        </div>
                      </template>
                      <template v-else>
                        <div class="invite-preview-error-inline">
                          <AppIcon name="error-circle" :size="20" />
                          <span>{{ invitePreviewError }}</span>
                        </div>
                        <div class="join-form-item">
                          <label class="join-form-label">{{ $t('organization.inviteCode') }}</label>
                          <Input v-model="joinInputCode" :placeholder="$t('organization.inviteCodePlaceholder')"
                            :maxlength="32" @keyup.enter="doPreviewFromInput" />
                        </div>
                      </template>
                      <div class="invite-preview-footer invite-preview-footer-single">
                        <Button variant="outline" @click="closeInvitePreview">
                          {{ $t('common.cancel') }}
                        </Button>
                        <Button :disabled="invitePreviewLoading" @click="doPreviewFromInput"><Spinner v-if="invitePreviewLoading" />
                          {{ $t('organization.invite.previewAction') }}
                        </Button>
                      </div>
                    </div>

                    <!-- 搜索可加入空间 -->
                    <div v-else-if="joinStep === 'search'" class="join-tab-content join-tab-search">
                      <div class="join-form-item join-form-item--compact">
                        <label class="join-form-label">{{ $t('organization.join.searchSpaces') }}</label>
                        <p class="join-form-desc">{{ $t('organization.join.searchSpacesDesc') }}</p>
                        <GsSearchInput v-model="searchQuery" :placeholder="$t('organization.join.searchSpacesPlaceholder')"
                          @update:model-value="doSearchSearchableDebounced()" @enter="doSearchSearchable()" />
                      </div>
                      <div class="searchable-list-wrap">
                        <div class="relative">
                        <div v-if="searchLoading" class="absolute inset-0 z-[1] grid place-items-center"><Spinner /></div>
                          <div v-if="searchableList.length === 0 && !searchLoading" class="searchable-empty">
                            <Empty><EmptyDescription>{{ searchQuery ? $t('organization.join.noSearchResult') :
                              $t('organization.join.noSearchableSpaces') }}</EmptyDescription></Empty>
                          </div>
                          <div v-else class="searchable-list">
                            <div v-for="org in searchableList" :key="org.id" class="searchable-row"
                              :class="{ 'is-full': isOrgFull(org) }"
                              @click="!isOrgFull(org) && previewSearchableOrg(org)">
                              <div class="searchable-row-main">
                                <SpaceAvatar :name="org.name" :avatar="org.avatar" size="small" />
                                <div class="searchable-row-info">
                                  <span class="searchable-row-title" :title="org.name">{{ org.name }}</span>
                                  <span class="searchable-row-desc">{{ org.description || $t('organization.noDescription') }}</span>
                                </div>
                              </div>
                              <div class="searchable-row-meta">
                                <span class="searchable-meta-item">
                                  <AppIcon name="user" :size="12" />
                                  <template v-if="org.member_limit > 0">{{ org.member_count }}/{{ org.member_limit }}</template>
                                  <template v-else>{{ org.member_count }}</template>
                                </span>
                                <Badge variant="warning" v-if="org.require_approval">
                                  {{ $t('organization.invite.needApproval') }}
                                </Badge>
                                <Badge variant="secondary" v-if="isOrgFull(org)">
                                  {{ $t('organization.join.memberLimitReached') }}
                                </Badge>
                                <Button variant="outline" size="sm" v-if="!isOrgFull(org)" @click.stop="previewSearchableOrg(org)" class="border-primary text-primary hover:text-primary">
                                  {{ $t('organization.invite.previewAction') }}
                                </Button>
                              </div>
                            </div>
                          </div>
                        </div>
                      </div>
                      <div class="invite-preview-footer invite-preview-footer-single">
                        <Button variant="outline" @click="closeInvitePreview">
                          {{ $t('common.cancel') }}
                        </Button>
                      </div>
                    </div>
                  </div>
                </div>

                <!-- Loading -->
                <div v-else-if="invitePreviewLoading" class="invite-preview-body invite-preview-loading">
                  <Spinner />
                  <span class="invite-preview-loading-text">{{ $t('organization.invite.loading') }}</span>
                </div>

                <!-- 步骤2：空间详情预览 -->
                <div v-else-if="invitePreviewData" class="invite-preview-body invite-preview-body-preview">
                  <div class="preview-space-hero">
                    <div class="preview-space-avatar-wrap">
                      <SpaceAvatar :name="invitePreviewData.name" :avatar="invitePreviewData.avatar" size="large" />
                    </div>
                    <h3 class="preview-space-name">{{ invitePreviewData.name }}</h3>
                    <p class="preview-space-desc">{{ invitePreviewData.description || $t('organization.noDescription') }}</p>
                    <div class="feature-badges preview-space-badges flex flex-wrap items-center gap-1.5">
                      <GsTooltip :content="$t('organization.memberCount')" side="top">
                        <div class="feature-badge stat-member inline-flex h-6 min-w-6 items-center justify-center gap-1 rounded-md bg-muted px-1.5 text-xs font-medium text-muted-foreground [&_svg]:size-3.5">
                          <AppIcon name="user" :size="14" />
                          <span class="badge-count tabular-nums">{{ invitePreviewData.member_count }}</span>
                        </div>
                      </GsTooltip>
                      <GsTooltip :content="$t('organization.invite.knowledgeBases')" side="top">
                        <div class="feature-badge stat-kb inline-flex h-6 min-w-6 items-center justify-center gap-1 rounded-md bg-muted px-1.5 text-xs font-medium text-muted-foreground [&_svg]:size-3.5">
                          <AppIcon name="folder" :size="14" />
                          <span class="badge-count tabular-nums">{{ invitePreviewData.share_count }}</span>
                        </div>
                      </GsTooltip>
                      <GsTooltip :content="$t('organization.invite.agents')" side="top">
                        <div class="feature-badge stat-agent inline-flex h-6 min-w-6 items-center justify-center gap-1 rounded-md bg-muted px-1.5 text-xs font-medium text-muted-foreground [&_svg]:size-3.5">
                          <img src="@/assets/img/agent-green.svg" class="stat-agent-icon size-3.5" alt="" aria-hidden="true" />
                          <span class="badge-count tabular-nums">{{ invitePreviewData.agent_share_count ?? 0 }}</span>
                        </div>
                      </GsTooltip>
                    </div>
                    <Button type="button" variant="secondary" size="xs"
                      class="group/chip h-auto max-w-full rounded-full px-2.5 py-1 font-normal text-muted-foreground"
                      @click="copyPreviewSpaceId">
                      <span class="preview-space-id-label">{{ $t('organization.join.spaceId') }}</span>
                      <code class="border-0 bg-transparent p-0 font-mono text-xs text-muted-foreground group-hover/chip:text-primary">{{ shortPreviewSpaceId }}</code>
                      <AppIcon name="file-copy" :size="14" class="text-muted-foreground group-hover/chip:text-primary" />
                    </Button>
                  </div>

                  <div v-if="invitePreviewData.is_already_member" class="preview-member-status">
                    <AppIcon name="check-circle" :size="18" />
                    <span>{{ $t('organization.invite.alreadyMember') }}</span>
                  </div>

                  <div v-else class="preview-join-summary">
                    <div class="preview-info-row">
                      <span class="preview-info-label">{{ $t('organization.invite.approvalLabel') }}</span>
                      <Badge :variant="tagVariant(invitePreviewData.require_approval ? 'warning' : 'success')">
                        {{ invitePreviewData.require_approval ? $t('organization.invite.needApproval') :
                          $t('organization.invite.noApproval') }}
                      </Badge>
                    </div>
                    <p v-if="!invitePreviewData.require_approval" class="preview-info-desc">
                      {{ $t('organization.invite.defaultRoleAfterJoin', { role: $t('organization.role.viewer') }) }}
                    </p>
                    <template v-else>
                      <p class="preview-info-desc preview-info-desc--warning">
                        {{ $t('organization.invite.requireApprovalTip') }}
                      </p>
                      <div class="preview-join-fields">
                        <div class="join-form-item join-form-item--compact">
                          <label class="join-form-label">{{ $t('organization.invite.requestRole') }}</label>
                          <GsSelect v-model="inviteRequestRole" :placeholder="$t('organization.invite.selectRole')" :options="orgRoleOptions" />
                        </div>
                        <div class="join-form-item join-form-item--compact">
                          <label class="join-form-label">{{ $t('organization.invite.applicationNote') }}</label>
                          <Textarea v-model="inviteRequestMessage" :placeholder="$t('organization.invite.messagePlaceholder')" :maxlength="500" rows="2" class="max-h-[104px]" />
                        </div>
                      </div>
                    </template>
                  </div>

                  <div class="invite-preview-footer">
                    <Button variant="outline" @click="backFromPreview">
                      {{ !inviteCode ? $t('organization.join.backToSearch') : $t('common.cancel') }}
                    </Button>
                    <Button :disabled="inviteJoining" v-if="!invitePreviewData.is_already_member" @click="confirmJoinOrganization"><Spinner v-if="inviteJoining" />
                      {{ invitePreviewData.require_approval ? $t('organization.invite.submitRequest') :
                        $t('organization.invite.primaryJoin') }}
                    </Button>
                    <Button v-else @click="viewOrganizationFromPreview">
                      {{ $t('organization.invite.viewOrganization') }}
                    </Button>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>
      </Transition>
    </Teleport>
  </div>
</template>

<script setup lang="ts">
import { Card } from '@/components/ui/card'
import { Item } from '@/components/ui/item'
import GsResourceToolbar from '@/components/gs/GsResourceToolbar.vue'
import { useResourceViewMode } from '@/composables/useResourceViewMode'
import { LogIn, Plus, XIcon } from '@lucide/vue'
import { Input } from '@/components/ui/input'
import GsSearchInput from '@/components/gs/GsSearchInput.vue'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Empty, EmptyDescription } from '@/components/ui/empty'
import GsSelect from '@/components/gs/GsSelect.vue'
import GsTooltip from '@/components/gs/GsTooltip.vue'
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuTrigger } from '@/components/ui/dropdown-menu'
import { Skeleton } from '@/components/ui/skeleton'
import { Spinner } from '@/components/ui/spinner'
import { Textarea } from '@/components/ui/textarea'
import { tagVariant } from '@/lib/tagVariant'
import { toast } from 'vue-sonner'
import AppIcon from '@/components/gs/AppIcon.vue'
import { ref, reactive, onMounted, onUnmounted, computed, watch, nextTick } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import EmptyState from '@/components/EmptyState.vue'
import OrganizationGuide from '@/views/espace-ia/OrganizationGuide.vue'
import ResourceIcon from '@/components/icons/ResourceIcon.vue'
import { useConfirmDelete } from '@/components/settings/useConfirmDelete'
import { useOrganizationStore } from '@/stores/organization'
import { useAuthStore } from '@/stores/auth'
import type { Organization, OrganizationPreview, SearchableOrganizationItem } from '@/api/organization'
import { previewOrganization, submitJoinRequest } from '@/api/organization'
import { useI18n } from 'vue-i18n'
import { copyWithToast } from '@/utils/clipboard'
import OrganizationSettingsModal from './OrganizationSettingsModal.vue'
import SpaceAvatar from '@/components/SpaceAvatar.vue'
import ResourceCardAvatar from '@/components/ResourceCardAvatar.vue'
import { matchesResourceQuery } from '@/utils/resourceListSearch'
import ResourceSortControl from '@/components/ResourceSortControl.vue'
import { shouldShowOrgRelationTag } from '@/utils/card-list-badge'
import {
  DEFAULT_RESOURCE_SORT,
  sortResourcesWithinGroups,
  type ResourceSortAccessors,
  type ResourceSortValue,
} from '@/utils/resourceSorting'

type OrgWithUI = Organization

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const orgStore = useOrganizationStore()
const authStore = useAuthStore()
const selectedResourceSort = ref<ResourceSortValue>(DEFAULT_RESOURCE_SORT)

const organizationSortAccessors: ResourceSortAccessors<OrgWithUI> = {
  getName: organization => organization.name,
  getUpdatedAt: organization => organization.updated_at,
  getCreatedAt: organization => organization.created_at,
}

// 后端 /api/v1/organizations 下的写操作（创建、加入、申请加入、邀请、审批、改设置等）
// 在路由层都要求当前空间角色 ≥ admin。前端只用于 UI 渲染，安全边界仍在服务端。
const canManageOrg = computed(
  () => authStore.hasRole('admin') || authStore.canAccessAllTenants
)
const noPermissionTip = computed(() => t('organization.rbac.needTenantAdminTip'))

// 申请加入时可选角色（仅需审核时使用）
const orgRoleOptions = [
  { label: t('organization.role.viewer'), value: 'viewer' },
  { label: t('organization.role.editor'), value: 'editor' },
  { label: t('organization.role.admin'), value: 'admin' },
]
const inviteRequestRole = ref<'viewer' | 'editor' | 'admin'>('viewer')
const inviteRequestMessage = ref('')

// State
const showSettingsModal = ref(false)
const settingsOrgId = ref('')
const settingsMode = ref<'create' | 'edit'>('edit')
const confirmDelete = useConfirmDelete()

// 邀请预览相关状态（与邀请链接共用同一弹框）
const showInvitePreview = ref(false)
const invitePreviewLoading = ref(false)
const inviteJoining = ref(false)
const inviteCode = ref('')
const joinInputCode = ref('') // 从菜单打开时输入的邀请码
const invitePreviewData = ref<OrganizationPreview | null>(null)
const invitePreviewError = ref('')

// 加入方式：邀请码 / 搜索空间
const joinStep = ref<'invite' | 'search'>('invite')
const searchQuery = ref('')
const searchableList = computed(() => orgStore.searchableOrganizations)
const searchLoading = ref(false)
let searchDebounceTimer: ReturnType<typeof setTimeout> | null = null
// 搜索结果缓存：避免重复点击时重复请求导致高度跳动
const organizationMenuVisibility = reactive<Record<string, boolean>>({})

// Tab 内容容器 ref，用于高度过渡
const tabContentWrapperRef = ref<HTMLElement | null>(null)

// 加入弹框整体 body 高度过渡（输入邀请码 / 搜索空间 / 查看详情）
const inviteBodyInnerRef = ref<HTMLElement | null>(null)
const inviteBodyHeightPx = ref<number>(0)
let inviteBodyResizeObserver: ResizeObserver | null = null

const inviteBodyWrapStyle = computed(() => {
  const px = inviteBodyHeightPx.value
  if (px <= 0) return {}
  return { maxHeight: `${px}px`, minHeight: `${px}px` }
})

// 预览中空间 ID 的简短显示（前 8 位 + …）
const shortPreviewSpaceId = computed(() => {
  const id = invitePreviewData.value?.id
  if (!id) return ''
  return id.length > 8 ? `${id.slice(0, 8)}…` : id
})

// 根据当前 body 内容更新高度（用于过渡动画）
function updateInviteBodyHeight() {
  const el = inviteBodyInnerRef.value
  if (!el || !showInvitePreview.value) return
  const h = el.scrollHeight
  // 避免把高度写成 0 导致闪缩，仅在得到有效高度时更新
  if (h > 0) inviteBodyHeightPx.value = h
}

// 观察加入弹框 body 内容高度，用于步骤切换时的高度过渡动画
function setupInviteBodyResizeObserver() {
  if (inviteBodyResizeObserver) return
  const el = inviteBodyInnerRef.value
  if (!el || !showInvitePreview.value) return
  inviteBodyResizeObserver = new ResizeObserver((entries) => {
    const entry = entries[0]
    if (!entry) return
    const h = entry.contentRect.height
    // 避免切换瞬间读到 0 导致闪缩
    if (h > 0 || inviteBodyHeightPx.value <= 0) inviteBodyHeightPx.value = h
  })
  inviteBodyResizeObserver.observe(el)
  inviteBodyHeightPx.value = el.scrollHeight
}

function teardownInviteBodyResizeObserver() {
  if (inviteBodyResizeObserver) {
    inviteBodyResizeObserver.disconnect()
    inviteBodyResizeObserver = null
  }
  inviteBodyHeightPx.value = 0
}

watch(
  [showInvitePreview, inviteBodyInnerRef],
  ([show, inner]) => {
    if (!show) {
      teardownInviteBodyResizeObserver()
      return
    }
    if (inner) {
      nextTick(() => {
        setupInviteBodyResizeObserver()
      })
    }
  },
  { flush: 'post' }
)

// 步骤切换时在布局完成后读取新内容高度，保证高度过渡动画可见
watch(
  [() => invitePreviewLoading.value, () => invitePreviewData.value],
  () => {
    if (!showInvitePreview.value || !inviteBodyInnerRef.value) return
    nextTick(() => {
      requestAnimationFrame(() => {
        requestAnimationFrame(() => {
          updateInviteBodyHeight()
        })
      })
    })
  },
  { flush: 'post' }
)

// 更新容器高度的辅助函数
const updateTabContentHeight = () => {
  if (!tabContentWrapperRef.value) return

  // 先移除固定高度，获取自然高度
  tabContentWrapperRef.value.style.height = 'auto'
  const naturalHeight = tabContentWrapperRef.value.scrollHeight

  // 设置固定高度以触发过渡
  tabContentWrapperRef.value.style.height = `${naturalHeight}px`
}

// 监听 joinStep 变化，动态调整容器高度以实现平滑过渡
watch(joinStep, () => {
  if (!tabContentWrapperRef.value) return

  // 先设置当前高度
  const currentHeight = tabContentWrapperRef.value.scrollHeight
  tabContentWrapperRef.value.style.height = `${currentHeight}px`

  // 等待下一帧，让新内容渲染
  requestAnimationFrame(() => {
    updateTabContentHeight()

    // 过渡完成后，移除固定高度，让容器自适应
    setTimeout(() => {
      if (tabContentWrapperRef.value) {
        tabContentWrapperRef.value.style.height = 'auto'
      }
    }, 300) // 与 CSS transition 时长一致
  })
}, { flush: 'post' })

// 监听搜索列表变化，更新高度
watch([searchableList, searchLoading], () => {
  if (joinStep.value === 'search') {
    nextTick(() => {
      updateTabContentHeight()
    })
  }
})

// 监听菜单快捷操作事件
const handleOrganizationDialogEvent = ((event: CustomEvent<{ type: 'create' | 'join' }>) => {
  if (!canManageOrg.value) {
    toast.warning(
      event.detail?.type === 'create'
        ? t('organization.rbac.cannotCreate')
        : t('organization.rbac.cannotJoin')
    )
    return
  }
  if (event.detail?.type === 'create') {
    // 创建组织使用 SettingsModal
    settingsOrgId.value = ''
    settingsMode.value = 'create'
    showSettingsModal.value = true
  } else if (event.detail?.type === 'join') {
    // 加入组织使用与邀请链接相同的预览弹框，先显示输入邀请码步骤
    joinInputCode.value = ''
    inviteCode.value = ''
    invitePreviewData.value = null
    invitePreviewError.value = ''
    invitePreviewLoading.value = false
    joinStep.value = 'invite'
    searchQuery.value = ''
    orgStore.clearSearchableOrganizations()
    // 注意：不清空缓存，保留搜索结果以便下次快速显示
    showInvitePreview.value = true
  }
}) as EventListener

// 分类筛选：'all' | 'created' | 'joined'
const spaceSelection = ref<'all' | 'created' | 'joined'>('all')
const keyword = ref('')
// Affichage en liste ou en grille, mémorisé dans ce navigateur.
const viewMode = useResourceViewMode('organizations', 'grid')
const spaceTab = computed({
  get: () => spaceSelection.value as string,
  set: (value: string) => { spaceSelection.value = value === 'created' || value === 'joined' ? value : 'all' },
})

// Computed
const loading = computed(() => orgStore.loading)
const organizations = computed<OrgWithUI[]>(() => orgStore.organizations)

const createdCount = computed(() => organizations.value.filter(o => o.is_owner).length)
const joinedCount = computed(() => organizations.value.filter(o => !o.is_owner).length)
const spaceTabs = computed(() => [
  { value: 'all', label: t('organization.allSpaces'), count: organizations.value.length },
  { value: 'created', label: t('organization.createdByMe'), count: createdCount.value },
  { value: 'joined', label: t('organization.joinedByMe'), count: joinedCount.value },
])

const unsearchedFilteredOrganizations = computed(() => {
  const visibleOrganizations = spaceSelection.value === 'created'
    ? organizations.value.filter(organization => organization.is_owner)
    : spaceSelection.value === 'joined'
      ? organizations.value.filter(organization => !organization.is_owner)
      : organizations.value

  // 「全部」仍保持“我创建的 → 我加入的”两段，只在各段内部应用用户选择的顺序。
  return sortResourcesWithinGroups(
    visibleOrganizations,
    selectedResourceSort.value,
    organization => organization.is_owner ? 'created' : 'joined',
    ['created', 'joined'],
    organizationSortAccessors,
  )
})
const filteredOrganizations = computed(() => unsearchedFilteredOrganizations.value.filter(item => matchesResourceQuery(item, keyword.value)))

type OrgSectionKey = 'created' | 'joined'
const collapsedOrgSections = ref<Set<OrgSectionKey>>(new Set())
const isOrgSectionCollapsed = (key: OrgSectionKey) => collapsedOrgSections.value.has(key)
const toggleOrgSection = (key: OrgSectionKey) => {
  const next = new Set(collapsedOrgSections.value)
  if (next.has(key)) next.delete(key)
  else next.add(key)
  collapsedOrgSections.value = next
}
const orgSectionOf = (org: { is_owner?: boolean }): OrgSectionKey => (org.is_owner ? 'created' : 'joined')
const isOrgRowHidden = (org: { is_owner?: boolean }) =>
  spaceSelection.value === 'all' && isOrgSectionCollapsed(orgSectionOf(org))
const orgSectionCounts = computed<Record<OrgSectionKey, number>>(() => {
  const c: Record<OrgSectionKey, number> = { created: 0, joined: 0 }
  filteredOrganizations.value.forEach(o => { c[orgSectionOf(o)]++ })
  return c
})

// Vue Liste : sous « Tous », deux groupes repliables (créés / rejoints) comme dans la grille.
const orgListSections = computed(() => {
  if (spaceSelection.value !== 'all') {
    return [{ key: spaceSelection.value as OrgSectionKey, header: false, items: filteredOrganizations.value }]
  }
  return (['created', 'joined'] as OrgSectionKey[])
    .map(key => ({ key, header: true, items: filteredOrganizations.value.filter(o => orgSectionOf(o) === key) }))
    .filter(section => section.items.length > 0)
})

function showOrgRelationTag(org: { is_owner?: boolean; my_role?: string }): boolean {
  return shouldShowOrgRelationTag({
    spaceSelection: spaceSelection.value,
    isOwner: !!org.is_owner,
    myRole: org.my_role,
  })
}

const emptyStateTitle = computed(() => {
  if (spaceSelection.value === 'created') return t('organization.emptyCreated')
  if (spaceSelection.value === 'joined') return t('organization.emptyJoined')
  return t('organization.empty')
})

const emptyStateDesc = computed(() => {
  if (spaceSelection.value === 'created') return t('organization.emptyCreatedDesc')
  if (spaceSelection.value === 'joined') return t('organization.emptyJoinedDesc')
  return t('organization.emptyDesc')
})

// Methods
const onVisibleChange = (visible: boolean, org: OrgWithUI) => {
  organizationMenuVisibility[org.id] = visible
}

// 创建组织
function handleCreateOrganization() {
  if (!canManageOrg.value) {
    toast.warning(t('organization.rbac.cannotCreate'))
    return
  }
  settingsOrgId.value = ''
  settingsMode.value = 'create'
  showSettingsModal.value = true
}

// 加入组织
function handleJoinOrganization() {
  if (!canManageOrg.value) {
    toast.warning(t('organization.rbac.cannotJoin'))
    return
  }
  joinInputCode.value = ''
  inviteCode.value = ''
  invitePreviewData.value = null
  invitePreviewError.value = ''
  invitePreviewLoading.value = false
  joinStep.value = 'invite'
  searchQuery.value = ''
  orgStore.clearSearchableOrganizations()
  showInvitePreview.value = true
}

function handleCardClick(org: OrgWithUI) {
  // 如果弹窗正在显示，不触发设置
  if (organizationMenuVisibility[org.id]) {
    return
  }
  settingsOrgId.value = org.id
  settingsMode.value = 'edit'
  showSettingsModal.value = true
}

function handleSettings(org: OrgWithUI) {
  organizationMenuVisibility[org.id] = false
  settingsOrgId.value = org.id
  settingsMode.value = 'edit'
  showSettingsModal.value = true
}

function handleLeave(org: OrgWithUI) {
  organizationMenuVisibility[org.id] = false
  confirmDelete({
    title: t('organization.leaveConfirmTitle'),
    body: t('organization.leaveConfirmMessage', { name: org.name }),
    confirmText: t('organization.leave'),
    onConfirm: async () => {
      const success = await orgStore.leave(org.id)
      if (success) {
        toast.success(t('organization.leaveSuccess'))
      } else {
        toast.error(orgStore.error || t('organization.leaveFailed'))
      }
    },
  })
}

function handleDelete(org: OrgWithUI) {
  organizationMenuVisibility[org.id] = false
  if (!canManageOrg.value) {
    toast.warning(t('organization.rbac.cannotManage'))
    return
  }
  confirmDelete({
    title: t('organization.deleteConfirmTitle'),
    body: t('organization.deleteConfirmMessage', { name: org.name }),
    onConfirm: async () => {
      const success = await orgStore.remove(org.id)
      if (success) {
        toast.success(t('organization.deleteSuccess'))
      } else {
        toast.error(orgStore.error || t('organization.deleteFailed'))
      }
    },
  })
}

// 处理邀请链接预览
async function handleInvitePreview(code: string) {
  inviteCode.value = code
  invitePreviewLoading.value = true
  invitePreviewError.value = ''
  invitePreviewData.value = null
  showInvitePreview.value = true

  try {
    const result = await previewOrganization(code)
    if (result.success && result.data) {
      invitePreviewData.value = result.data
      // 如果已经是成员，显示提示
      if (result.data.is_already_member) {
        invitePreviewError.value = t('organization.invite.alreadyMember')
      }
    } else {
      invitePreviewError.value = result.message || t('organization.invite.invalidCode')
    }
  } catch (e: any) {
    invitePreviewError.value = e?.message || t('organization.invite.previewFailed')
  } finally {
    invitePreviewLoading.value = false
  }
}

// 确认加入组织（区分直接加入 vs 需要审核，支持邀请码和搜索两种方式）
async function confirmJoinOrganization() {
  if (!invitePreviewData.value || invitePreviewData.value.is_already_member) return
  if (!canManageOrg.value) {
    toast.warning(t('organization.rbac.cannotJoin'))
    return
  }

  // 如果是通过搜索加入的（没有邀请码），使用搜索加入逻辑
  if (!inviteCode.value && invitePreviewData.value.id) {
    await joinBySearchOrg()
    return
  }

  // 原有逻辑：通过邀请码加入
  if (!inviteCode.value) return

  inviteJoining.value = true
  try {
    // 需要审核的情况：提交申请（带申请角色与可选说明）
    if (invitePreviewData.value.require_approval) {
      const result = await submitJoinRequest({
        invite_code: inviteCode.value,
        message: inviteRequestMessage.value?.trim() || undefined,
        role: inviteRequestRole.value,
      })
      if (result.success) {
        toast.success(t('organization.invite.requestSubmitted'))
        showInvitePreview.value = false
        inviteCode.value = ''
        invitePreviewData.value = null
        // 清除 URL 中的 invite_code 参数
        router.replace({ path: route.path, query: {} })
      } else {
        toast.error(result.message || t('organization.invite.requestFailed'))
      }
    } else {
      // 直接加入
      const result = await orgStore.join(inviteCode.value)
      if (result) {
        toast.success(t('organization.invite.joinSuccess'))
        showInvitePreview.value = false
        inviteCode.value = ''
        invitePreviewData.value = null
        // 清除 URL 中的 invite_code 参数
        router.replace({ path: route.path, query: {} })
      } else {
        toast.error(orgStore.error || t('organization.invite.joinFailed'))
      }
    }
  } catch (e: any) {
    toast.error(e?.message || t('organization.invite.joinFailed'))
  } finally {
    inviteJoining.value = false
  }
}

// 从输入步骤点击「预览」：用输入的邀请码拉取预览
async function doPreviewFromInput() {
  const code = joinInputCode.value?.trim()
  if (!code) {
    toast.warning(t('organization.inviteCodeRequired'))
    return
  }
  invitePreviewError.value = ''
  await handleInvitePreview(code)
}

// 关闭邀请预览弹框
function closeInvitePreview() {
  showInvitePreview.value = false
  inviteCode.value = ''
  joinInputCode.value = ''
  invitePreviewData.value = null
  invitePreviewError.value = ''
  joinStep.value = 'invite'
  searchQuery.value = ''
  orgStore.clearSearchableOrganizations()
  inviteRequestRole.value = 'viewer'
  inviteRequestMessage.value = ''
  router.replace({ path: route.path, query: {} })
}

// 从预览详情返回：若来自搜索则回到搜索 Tab，否则回到步骤 1
function backFromPreview() {
  const fromSearch = !inviteCode.value
  invitePreviewData.value = null
  inviteRequestRole.value = 'viewer'
  inviteRequestMessage.value = ''
  if (fromSearch) {
    joinStep.value = 'search'
  }
}

// 搜索缓存由 Store 统一管理，切换标签时直接读取缓存或请求最新结果
function handleSearchTabClick() {
  joinStep.value = 'search'
  void doSearchSearchable()
}

// 搜索可加入空间
async function doSearchSearchable() {
  const currentQuery = searchQuery.value.trim()

  searchLoading.value = true
  try {
    await orgStore.fetchSearchableOrganizations(currentQuery, { limit: 20 })
  } catch (e) {
    orgStore.clearSearchableOrganizations()
  } finally {
    searchLoading.value = false
  }
}

function doSearchSearchableDebounced() {
  if (searchDebounceTimer) clearTimeout(searchDebounceTimer)
  searchDebounceTimer = setTimeout(() => doSearchSearchable(), 300)
}

// 空间是否已满（超过成员上限无法加入）
function isOrgFull(org: SearchableOrganizationItem): boolean {
  return org.member_limit > 0 && org.member_count >= org.member_limit
}

// 预览搜索到的空间（转换为预览格式）
function previewSearchableOrg(org: SearchableOrganizationItem) {
  // 将 SearchableOrganizationItem 转换为 OrganizationPreview 格式
  invitePreviewData.value = {
    id: org.id,
    name: org.name,
    description: org.description,
    avatar: org.avatar,
    member_count: org.member_count,
    share_count: org.share_count,
    agent_share_count: org.agent_share_count ?? 0,
    is_already_member: org.is_already_member,
    require_approval: org.require_approval,
    created_at: '', // 搜索列表中没有创建时间，使用空字符串
  }
  // 清空邀请码，因为这是通过搜索加入的
  inviteCode.value = ''
}

// 从预览弹框中查看空间（已是成员时；不关闭加入弹窗，关闭设置后仍回到搜索）
function viewOrganizationFromPreview() {
  if (!invitePreviewData.value) return
  settingsOrgId.value = invitePreviewData.value.id
  settingsMode.value = 'edit'
  showSettingsModal.value = true
}

// 复制预览中的空间 ID
async function copyPreviewSpaceId() {
  await copyWithToast(invitePreviewData.value?.id, 'common.copied')
}

// 从搜索列表加入空间（通过空间 ID，无需邀请码）- 在预览确认后调用
async function joinBySearchOrg() {
  if (!invitePreviewData.value || invitePreviewData.value.is_already_member) return
  if (!canManageOrg.value) {
    toast.warning(t('organization.rbac.cannotJoin'))
    return
  }

  inviteJoining.value = true
  try {
    // 如果需要审核，传递角色和消息；否则直接加入
    const message = invitePreviewData.value.require_approval ? inviteRequestMessage.value?.trim() || undefined : undefined
    const role = invitePreviewData.value.require_approval ? inviteRequestRole.value : undefined
    const result = await orgStore.joinById(
      invitePreviewData.value.id,
      message,
      role,
      { requiresApproval: invitePreviewData.value.require_approval }
    )
    if (result.success) {
      if (invitePreviewData.value.require_approval) {
        toast.success(t('organization.invite.requestSubmitted'))
      } else {
        toast.success(t('organization.invite.joinSuccess'))
      }
      showInvitePreview.value = false
      invitePreviewData.value = null
      orgStore.clearSearchableOrganizations()
      searchQuery.value = ''
      joinStep.value = 'invite'
      inviteRequestRole.value = 'viewer'
      inviteRequestMessage.value = ''
    } else {
      toast.error(result.message || t('organization.invite.joinFailed'))
    }
  } catch (e: any) {
    toast.error(e?.message || t('organization.invite.joinFailed'))
  } finally {
    inviteJoining.value = false
  }
}

// Lifecycle
onMounted(async () => {
  void orgStore.fetchOrganizations()
  window.addEventListener('openOrganizationDialog', handleOrganizationDialogEvent)

  // 检查 URL 中是否有邀请码
  const code = route.query.invite_code as string
  if (code) {
    await handleInvitePreview(code)
  }

  // 检查 URL 中是否有 orgId，如果有则打开空间设置
  const orgId = route.query.orgId as string
  if (orgId) {
    settingsOrgId.value = orgId
    settingsMode.value = 'edit'
    showSettingsModal.value = true
    // 清除 URL 中的 orgId 参数，避免刷新时重复打开
    const newQuery = { ...route.query }
    delete newQuery.orgId
    router.replace({ path: route.path, query: newQuery })
  }
})

onUnmounted(() => {
  window.removeEventListener('openOrganizationDialog', handleOrganizationDialogEvent)
  teardownInviteBodyResizeObserver()
})
// A new search reveals matching rows even if their group was previously collapsed.
watch(keyword, () => { collapsedOrgSections.value = new Set() })
</script>


<style lang="less">
/* 下拉菜单样式已统一至 @/assets/dropdown-menu.less */

// 邀请预览弹框 - 参考 FAQ 导入弹窗风格，更紧凑
.invite-preview-overlay {
  position: fixed;
  inset: 0;
  z-index: 2000;
  background: rgba(0, 0, 0, 0.5);
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 20px;
  backdrop-filter: blur(4px);
}

.invite-preview-modal {
  position: relative;
  width: 100%;
  max-width: 480px;
  max-height: 90vh;
  background: var(--td-bg-color-container);
  border-radius: var(--app-radius-xl);
  box-shadow: 0 8px 32px rgba(0, 0, 0, 0.12);
  overflow: hidden;
  display: flex;
  flex-direction: column;

  &.is-wide {
    max-width: 560px;
  }
}

.invite-preview-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 16px 48px 16px 20px;
  background: var(--td-bg-color-container);
  border-bottom: 1px solid var(--td-component-stroke);
  flex-shrink: 0;
  gap: 12px;
}

.invite-preview-title {
  margin: 0;
  font-size: var(--app-text-xl);
  font-weight: 600;
  color: var(--td-text-color-primary);
  flex: 1;
  min-width: 0;
}

// 加入弹框 body 外层：高度过渡动画（输入邀请码 ↔ 搜索空间 ↔ 查看详情）
.invite-preview-body-wrap {
  flex: 0 0 auto;
  overflow: hidden;
  height: auto;
  transition:
    min-height 0.35s cubic-bezier(0.4, 0, 0.2, 1),
    max-height 0.35s cubic-bezier(0.4, 0, 0.2, 1);
}

.invite-body-inner {
  display: block;
}

.invite-preview-body {
  flex: 1;
  overflow-y: auto;
  overflow-x: hidden;
  padding: 20px 24px 0;
  min-height: 0;
  max-height: calc(90vh - 120px);

  &::-webkit-scrollbar {
    width: 6px;
  }

  &::-webkit-scrollbar-track {
    background: var(--td-bg-color-secondarycontainer);
    border-radius: 3px;
  }

  &::-webkit-scrollbar-thumb {
    background: var(--td-bg-color-component-disabled);
    border-radius: 3px;
    transition: background var(--app-motion-base);

    &:hover {
      background: var(--td-brand-color);
    }
  }
}

.join-mode-pills {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-bottom: 20px;
}

.join-form-item {
  margin-bottom: 20px;

  &--compact {
    margin-bottom: 12px;
  }

  .join-form-label {
    display: block;
    margin-bottom: 4px;
    font-size: var(--app-text-base);
    font-weight: 500;
    color: var(--td-text-color-primary);
  }

  .join-form-desc {
    margin: 0 0 10px;
    font-size: var(--app-text-md);
    color: var(--td-text-color-secondary);
    line-height: 1.5;
  }

  .join-form-tip {
    margin: 8px 0 0;
    font-size: var(--app-text-sm);
    color: var(--td-text-color-placeholder);
    line-height: 1.45;
  }
}

// Tab 内容容器 - 平滑高度过渡
.join-tab-content-wrapper {
  transition: height var(--app-motion-slow) cubic-bezier(0.4, 0, 0.2, 1);
  overflow: hidden;
}

.join-tab-content {
  width: 100%;
}

// 搜索空间列表容器（与主列表一致：无外框，卡片间距）
.searchable-list-wrap {
  max-height: 320px;
  min-height: 120px;
  overflow-y: auto;
  margin-bottom: 16px;
  border: 1px solid var(--td-component-stroke);
  border-radius: var(--app-radius-lg);
  background: var(--td-bg-color-container);

  &::-webkit-scrollbar {
    width: 6px;
  }

  &::-webkit-scrollbar-track {
    background: var(--td-bg-color-secondarycontainer);
    border-radius: 3px;
  }

  &::-webkit-scrollbar-thumb {
    background: var(--td-bg-color-component-disabled);
    border-radius: 3px;
    transition: background var(--app-motion-base);

    &:hover {
      background: var(--td-brand-color);
    }
  }
}

.searchable-empty {
  padding: 24px 16px;
}

.searchable-list {
  display: flex;
  flex-direction: column;
}

.searchable-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 12px 14px;
  border-bottom: 1px solid var(--td-component-stroke);
  cursor: pointer;
  transition: background var(--app-motion-fast) ease;

  &:last-child {
    border-bottom: none;
  }

  &:hover:not(.is-full) {
    background: var(--td-bg-color-container-hover);
  }

  &.is-full {
    cursor: default;
    opacity: 0.72;
  }
}

.searchable-row-main {
  display: flex;
  align-items: center;
  gap: 10px;
  min-width: 0;
  flex: 1;
}

.searchable-row-info {
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
}

.searchable-row-title {
  font-size: var(--app-text-base);
  font-weight: 500;
  color: var(--td-text-color-primary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.searchable-row-desc {
  font-size: var(--app-text-sm);
  color: var(--td-text-color-secondary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.searchable-row-meta {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-shrink: 0;
}

.searchable-meta-item {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  font-size: var(--app-text-sm);
  color: var(--td-text-color-secondary);
}

.invite-preview-input {
  .invite-preview-error-inline {
    display: flex;
    align-items: center;
    gap: 8px;
    margin-bottom: 12px;
    padding: 10px 12px;
    border-radius: var(--app-radius-md);
    background: var(--td-error-color-light);
    color: var(--td-error-color);
    font-size: var(--app-text-md);
  }

  .invite-preview-footer-single {
    margin-top: 4px;
    padding: 16px 0 20px;
    border-top: 1px solid var(--td-component-stroke);
  }
}

.invite-preview-loading {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 64px 28px;
  gap: 20px;

  .invite-preview-loading-text {
    font-size: var(--app-text-base);
    color: var(--td-text-color-secondary);
    font-family: var(--app-font-family);
  }
}

.invite-preview-error {
  display: flex;
  flex-direction: column;
  align-items: center;
  text-align: center;
  padding: 40px 28px;

  .invite-preview-error-icon {
    color: var(--td-error-color);
    margin-bottom: 20px;
  }

  .invite-preview-error-title {
    font-size: var(--app-text-2xl);
    font-weight: 600;
    color: var(--td-text-color-primary);
    margin: 0 0 8px;
    font-family: var(--app-font-family);
  }

  .invite-preview-error-desc {
    font-size: var(--app-text-base);
    color: var(--td-text-color-secondary);
    margin: 0 0 24px;
    line-height: 1.5;
    font-family: var(--app-font-family);
  }
}

.invite-preview-body-preview {
  padding: 8px 24px 0;

  > .invite-preview-footer {
    margin: 16px -24px 0;
  }
}

.preview-space-hero {
  display: flex;
  flex-direction: column;
  align-items: center;
  text-align: center;
  padding: 8px 0 20px;
}

.preview-space-avatar-wrap {
  margin-bottom: 12px;
}

.preview-space-name {
  margin: 0 0 6px;
  font-size: var(--app-text-2xl);
  font-weight: 600;
  line-height: 1.35;
  color: var(--td-text-color-primary);
  max-width: 100%;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.preview-space-desc {
  margin: 0 0 14px;
  max-width: 360px;
  font-size: var(--app-text-md);
  line-height: 1.5;
  color: var(--td-text-color-secondary);
  display: -webkit-box;
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 2;
  line-clamp: 2;
  overflow: hidden;
}

.preview-space-badges {
  justify-content: center;
  margin-bottom: 12px;
}

.preview-member-status {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  padding: 12px 0 4px;
  font-size: var(--app-text-base);
  font-weight: 500;
  color: var(--td-brand-color);
}

.preview-join-summary {
  padding-top: 16px;
  border-top: 1px solid var(--td-component-stroke);
}

.preview-info-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  min-height: 28px;
}

.preview-info-label {
  font-size: var(--app-text-base);
  font-weight: 500;
  color: var(--td-text-color-primary);
}

.preview-info-desc {
  margin: 8px 0 0;
  font-size: var(--app-text-md);
  line-height: 1.5;
  color: var(--td-text-color-secondary);

  &--warning {
    color: var(--td-warning-color-active);
  }
}

.preview-join-fields {
  display: flex;
  flex-direction: column;
  gap: 12px;
  margin-top: 14px;
  padding-top: 14px;
  border-top: 1px dashed var(--td-component-stroke);

  .join-form-item--compact:last-child {
    margin-bottom: 0;
  }
}

.invite-preview-footer {
  padding: 12px 24px 20px;
  border-top: 1px solid var(--td-component-stroke);
  display: flex;
  justify-content: flex-end;
  gap: 12px;
  flex-shrink: 0;
  background: var(--td-bg-color-container);
}

.modal-enter-active,
.modal-leave-active {
  transition: all var(--app-motion-slow) ease;
}

.modal-enter-from,
.modal-leave-to {
  opacity: 0;

  .invite-preview-modal {
    transform: scale(0.95);
  }
}
</style>
