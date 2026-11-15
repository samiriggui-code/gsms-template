// Espace IA texts (Productions, Automations, Toolbox, Shared spaces). Stored under espaceIa.
export default {
  guide: {
    show: 'Show help',
    hide: 'Hide help',
  },
  states: {
    ready: 'Available',
    setup: 'To set up',
    unknown: 'Unknown status',
  },
  setupLinks: {
    knowledgeBases: 'Open knowledge bases',
    websearch: 'Configure web search',
    sandbox: 'Configure the execution environment',
  },
  needs: {
    knowledge: 'knowledge bases',
    webSearch: 'web search',
  },
  missingNeeds: {
    knowledge: 'at least one knowledge base',
    webSearch: 'a web search provider',
  },
  automations: {
    title: 'Ready-made templates',
    intro: 'Read-only tasks: the assistant reads your data and writes a note to review, without changing ' +
      'anything. Pick a template, check the instruction and the schedule, then save.',
    use: 'Use this template',
    readOnly: 'Read only',
    uses: 'Relies on: {needs}',
    missing: 'Not available yet: this template needs something that is not set up in this workspace.',
    missingNeeds: 'Not available yet: first add {needs} to this workspace.',
    limited: 'Works, but without {needs}: the note will be shorter.',
    result: 'The result appears in the automation history. It is also stored in Productions when an execution ' +
      'environment is configured.',
    templates: {
      briefMatin: { tag: 'Listen every morning' },
      veilleHebdo: { tag: 'Watch' },
    },
  },
  briefs: {
    announceLabel: 'Offer reading aloud',
    announceHint: 'After each successful run, a "brief ready" notification opens the result and offers to have the ' +
      'assistant read it. Nothing is read without your click.',
    kindLabel: 'Brief ready',
    readBy: 'Read by {name}',
    readAloud: 'Read aloud',
    defaultName: 'The assistant',
    barLabel: 'Brief reader',
    preparing: '{name} is getting ready to read…',
    reading: '{name} is reading the brief',
    paused: 'Paused',
    blocked: 'The browser is waiting for your permission to play sound',
    listenNow: 'Listen to the brief',
    empty: 'This brief has no text to read',
    failed: 'Unable to read it right now',
    pause: 'Pause',
    resume: 'Resume',
    stop: 'Stop reading',
  },
  productions: {
    reviewBanner: 'The files on this page are prepared by AI: a person must review them before they are shared or ' +
      'signed.',
    reviewTag: 'To review',
    reviewTagTitle: 'Prepared by AI: to be reviewed by a person',
    noSandbox: 'No execution environment is configured in this workspace: agents answer in the conversation but ' +
      'cannot create files yet. An administrator can configure one.',
    examplesTitle: 'Production ideas',
    examplesIntro: 'Copy a request, open a new conversation and paste it. The resulting file will appear here.',
    copy: 'Copy the request',
    copied: 'Request copied: paste it into a new conversation',
    copyFailed: 'Could not copy automatically. Select the text of the request.',
    newChat: 'New conversation',
    examples: {
      noteVeille: {
        title: 'Watch note',
        desc: 'What is new in your knowledge bases, with sources and actions to approve.',
      },
      synthese: {
        title: 'Topic summary',
        desc: 'Key points, missing items and questions to settle, from your documents.',
      },
      compteRendu: {
        title: 'Meeting minutes',
        desc: 'From your notes: decisions, actions, owners and due dates.',
      },
      premiereVersion: {
        title: 'First draft of a document',
        desc: 'A draft to check, based on your knowledge bases.',
      },
    },
  },
  toolbox: {
    title: 'What your agents can do',
    intro: 'The essentials are searching your documents and keeping watch. The tabs above are advanced settings, ' +
      'best left to an administrator or your IT provider.',
    capabilities: {
      knowledge: {
        title: 'Search your knowledge bases',
        desc: 'Procedures, reference texts, materials: the agent finds the useful passage and cites its source.',
      },
      documents: {
        title: 'Read a whole document',
        desc: 'To summarise a text, compare two versions or review a document.',
      },
      webSearch: {
        title: 'Web search',
        desc: 'Useful for keeping watch and following news in your field.',
      },
      files: {
        title: 'Produce files',
        desc: 'Notes, minutes, tables: stored in Productions, to review before sharing.',
      },
    },
    advanced: 'Advanced settings (tabs above)',
    sections: {
      skills: 'Skills: know-how added to agents (scripts). They require an execution environment.',
      mcp: 'External services (MCP): connect a compatible online tool. Best left to your IT provider.',
      browserconnection: 'Browser connection: let the agent read web pages in your browser, with an extension.',
    },
  },
  organizations: {
    title: 'What is a shared space for?',
    intro: 'Your organisation has its own workspace. A shared space opens some knowledge bases or agents to people ' +
      'from other workspaces, without giving them access to the rest.',
    cases: {
      multiSite: {
        title: 'Several sites',
        desc: 'Each site has its own workspace; a shared space gives them the same procedures base.',
      },
      consultant: {
        title: 'External consultant',
        desc: 'Share a knowledge base or an agent with your consultant for the assignment, then remove it.',
      },
      partner: {
        title: 'Partner or subcontractor',
        desc: 'Pool documents or a watch with a partner organisation.',
      },
    },
    steps: {
      title: 'How to do it',
      create: 'Create a shared space (administrator role in your workspace).',
      invite: 'Send its invitation code to the person or organisation you invite.',
      share: 'In the settings of a knowledge base or an agent, "Sharing" section, choose the shared space and the ' +
        'permission (read only or edit).',
    },
    note: 'Only what you share is visible. The rest of your data stays in your workspace.',
  },
}
