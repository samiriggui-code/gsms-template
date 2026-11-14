# Interface, themes and personalization

The GsKnora interface is built with shadcn-vue components (Tailwind CSS, Lucide icons). It is plain and fast: menu on the left, conversation in the middle, answers in a serif font on a readable column, windows that open smoothly. It works the same on a computer, a tablet and an iPhone.

Every color goes through theme tokens. That is what lets each workspace pick its theme in one click, with nothing hard-coded.

<Screenshot
  src="/screenshots/chat-home.png"
  caption="Chat home: menu and recent conversations on the left, input box in the middle"
  hint="Claude theme, light mode." />

## Workspace color theme {#workspace-theme}

A workspace administrator picks the theme in **Settings → General settings → Workspace color theme**. The theme sets the colors, corner radius, shadows and font of the whole interface. It applies to every member of the workspace and to the chat bubble embedded on the website. Other members see the picker but cannot change it.

<Screenshot
  src="/screenshots/settings-general.png"
  caption="General settings: language, light or dark mode, and the workspace color theme"
  hint="Eight presets and an “Import a theme” button." />

Eight presets ship with GsKnora: **Claude** (cream and terracotta, the default), **GsKnora**, **Modern Minimal**, **Vercel**, **Ocean Breeze**, **Nature**, **Amethyst Haze** and **Caffeine**. One click on a card applies the theme to the whole workspace.

<Screenshot
  src="/screenshots/theme-nature.png"
  caption="The same screen with the Nature theme: menu, buttons and logo follow the theme color"
  hint="Knowledge base list." />

<Screenshot
  src="/screenshots/theme-ocean-dark.png"
  caption="Ocean Breeze theme in dark mode"
  hint="Chat home." />

### Import a theme

**Import a theme** accepts a theme made on [tweakcn.com](https://tweakcn.com): open “Code”, copy the CSS (or the registry JSON) and paste it. It needs at least `--background` and `--primary` in `:root`. A preview shows before the theme is applied.

### Ask the Assistant

The [GsKnora Assistant](26-weknora-assistant.md) can read and change the workspace theme: “switch to the Nature theme”. It acts with your rights: only an administrator can change the theme.

### Light or dark: a personal choice

**Light**, **dark** or **follow the system** stays a personal choice, in General settings or with the sun/moon button at the bottom of the sidebar.

<Screenshot
  src="/screenshots/chat-dark.png"
  caption="A conversation in dark mode"
  hint="Claude theme." />

## Bottom of the sidebar {#sidebar}

| Item | What it does |
| --- | --- |
| **Your name** | Opens the account menu: switch workspace, personal settings, workspace settings, members, model management, all settings, system administration (platform admins), help, sign out |
| **Sun / moon** | Switches between light and dark mode |
| **Flag** | Changes the interface language (French or English) |
| **Bell** | Opens notifications: automation results and the approvals they wait for |

<Screenshot
  src="/screenshots/user-menu.png"
  caption="Account menu opened from the bottom of the sidebar"
  hint="Workspace, settings, help and sign out." />

<Screenshot
  src="/screenshots/notifications.png"
  caption="Notification panel, opened from the bell"
  hint="On a phone it opens above the bell." />

## User profile {#profile}

**Settings → User profile** shows your name, e-mail, role and sign-in method. You set:

- your **profile photo**: an uploaded image (PNG, JPG or WebP, cropped square in the browser) or an avatar from the gallery;
- your **personal details**, visible to members of your workspaces: full name, job title, department, phone and a short “About”.

<Screenshot
  src="/screenshots/user-profile.png"
  caption="User profile: photo, personal details and account security"
  hint="Settings → User profile." />

## On iPhone and Android {#mobile}

On a phone, the menu folds behind the top-left button, the input box stays at the bottom of the screen and windows open as sheets that slide up. Lists become stacked cards.

<Screenshot
  src="/screenshots/chat-iphone.png"
  caption="A conversation on iPhone"
  hint="390 px wide." />

## After an update {#after-update}

When a new version is deployed, the application files are renamed. A tab left open on the old version then reloads by itself, once, on the requested page, instead of showing an unstyled page. A 30-second guard prevents reload loops. If the browser is too old, or a corporate network blocks style sheets, the page shows a clear message instead of a blank page.

## API

| Method | Path | Purpose |
| --- | --- | --- |
| `GET` | `/api/v1/tenants/current/ui-theme` | Current workspace theme (`preset_id`, and `custom` for an imported theme); `claude` when none was chosen |
| `PUT` | `/api/v1/tenants/current/ui-theme` | Changes the workspace theme (administrators). Body: `{"preset_id": "nature"}` |

Preset ids: `claude`, `gsknora`, `modern-minimal`, `vercel`, `ocean-breeze`, `nature`, `amethyst-haze`, `caffeine`.
