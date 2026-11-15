// Textes de l'Espace IA (Productions, Automatisations, Boîte à outils, Espaces partagés). Rangés sous espaceIa.
export default {
  guide: {
    show: 'Afficher l\'aide',
    hide: 'Masquer l\'aide',
  },
  states: {
    ready: 'Disponible',
    setup: 'À mettre en place',
    unknown: 'État inconnu',
  },
  setupLinks: {
    knowledgeBases: 'Ouvrir les bases de connaissances',
    websearch: 'Configurer la recherche web',
    sandbox: 'Configurer l\'environnement d\'exécution',
  },
  needs: {
    knowledge: 'bases de connaissances',
    webSearch: 'recherche web',
  },
  missingNeeds: {
    knowledge: 'au moins une base de connaissances',
    webSearch: 'un fournisseur de recherche web',
  },
  automations: {
    title: 'Modèles prêts à l\'emploi',
    intro: 'Des tâches en lecture seule : l\'assistant lit vos données et rédige une note à relire, sans rien ' +
      'modifier. Choisissez un modèle, relisez la consigne et l\'horaire, puis enregistrez.',
    use: 'Utiliser ce modèle',
    readOnly: 'Lecture seule',
    uses: 'S\'appuie sur : {needs}',
    missing: 'Indisponible pour l\'instant : ce modèle demande un élément qui n\'est pas encore en place dans cet espace.',
    missingNeeds: 'Indisponible pour l\'instant : ajoutez d\'abord {needs} à cet espace.',
    limited: 'Fonctionne, mais sans {needs} : la note sera plus courte.',
    result: 'Le résultat s\'affiche dans l\'historique de l\'automatisation. Il est aussi rangé dans Productions ' +
      'quand un environnement d\'exécution est configuré.',
    templates: {
      briefMatin: { tag: 'À écouter chaque matin' },
      veilleHebdo: { tag: 'Veille' },
    },
  },
  briefs: {
    announceLabel: 'Proposer la lecture à voix haute',
    announceHint: 'À chaque exécution réussie, une notification « brief prêt » ouvre le résultat et propose de ' +
      'le faire lire par l\'assistant. Rien n\'est lu sans votre clic.',
    kindLabel: 'Brief prêt',
    readBy: 'Lire par {name}',
    readAloud: 'Lire à voix haute',
    defaultName: 'L\'assistant',
    barLabel: 'Lecture du brief',
    preparing: '{name} prépare la lecture…',
    reading: '{name} lit le brief',
    paused: 'En pause',
    blocked: 'Le navigateur attend votre accord pour le son',
    listenNow: 'Écouter le brief',
    empty: 'Ce brief n\'a pas de texte à lire',
    failed: 'Lecture impossible pour le moment',
    pause: 'Pause',
    resume: 'Reprendre',
    stop: 'Arrêter la lecture',
  },
  productions: {
    reviewBanner: 'Les fichiers de cette page sont préparés par l\'IA : ils sont à relire par une personne avant ' +
      'toute diffusion ou signature.',
    reviewTag: 'À relire',
    reviewTagTitle: 'Préparé par l\'IA : à relire par une personne',
    noSandbox: 'Aucun environnement d\'exécution n\'est configuré dans cet espace : les agents répondent dans la ' +
      'conversation, mais ne peuvent pas encore créer de fichiers. Un administrateur peut en configurer un.',
    examplesTitle: 'Idées de productions',
    examplesIntro: 'Copiez une demande, ouvrez une nouvelle conversation et collez-la. Le fichier produit ' +
      'apparaîtra ici.',
    copy: 'Copier la demande',
    copied: 'Demande copiée : collez-la dans une nouvelle conversation',
    copyFailed: 'Impossible de copier automatiquement. Sélectionnez le texte de la demande.',
    newChat: 'Nouvelle conversation',
    examples: {
      noteVeille: {
        title: 'Note de veille',
        desc: 'Les nouveautés de vos bases de connaissances, avec leurs sources et des actions à valider.',
      },
      synthese: {
        title: 'Synthèse d\'un sujet',
        desc: 'Points clés, éléments manquants et questions à trancher à partir de vos documents.',
      },
      compteRendu: {
        title: 'Compte rendu de réunion',
        desc: 'À partir de vos notes : décisions, actions, responsables et échéances.',
      },
      premiereVersion: {
        title: 'Première version d\'un document',
        desc: 'Un brouillon à vérifier, appuyé sur vos bases de connaissances.',
      },
    },
  },
  toolbox: {
    title: 'Ce que vos agents savent faire',
    intro: 'L\'essentiel est de chercher dans vos documents et de faire de la veille. Les onglets ci-dessus sont ' +
      'des réglages avancés, plutôt pour un administrateur ou votre prestataire informatique.',
    capabilities: {
      knowledge: {
        title: 'Chercher dans vos bases de connaissances',
        desc: 'Procédures, textes de référence, supports : l\'agent retrouve le passage utile et cite sa source.',
      },
      documents: {
        title: 'Lire un document en entier',
        desc: 'Pour résumer un texte, comparer deux versions ou relire un document.',
      },
      webSearch: {
        title: 'Recherche web',
        desc: 'Utile pour la veille et les actualités de votre domaine.',
      },
      files: {
        title: 'Produire des fichiers',
        desc: 'Notes, comptes rendus, tableaux : rangés dans Productions, à relire avant diffusion.',
      },
    },
    advanced: 'Réglages avancés (onglets ci-dessus)',
    sections: {
      skills: 'Compétences : savoir-faire ajoutés aux agents (scripts). Elles demandent un environnement ' +
        'd\'exécution.',
      mcp: 'Services externes (MCP) : relier un outil en ligne compatible. À confier à votre prestataire ' +
        'informatique.',
      browserconnection: 'Connexion du navigateur : laisser l\'agent consulter des pages web dans votre ' +
        'navigateur, avec une extension.',
    },
  },
  organizations: {
    title: 'À quoi sert un espace partagé ?',
    intro: 'Votre organisation a son propre espace de travail. Un espace partagé permet d\'ouvrir certaines bases ' +
      'de connaissances ou certains agents à des personnes d\'autres espaces, sans leur donner accès au reste.',
    cases: {
      multiSite: {
        title: 'Plusieurs sites',
        desc: 'Chaque établissement a son espace ; un espace partagé leur donne la même base de procédures.',
      },
      consultant: {
        title: 'Consultant extérieur',
        desc: 'Partagez avec votre consultant une base ou un agent, le temps de la mission, puis retirez-le.',
      },
      partner: {
        title: 'Partenaire ou sous-traitant',
        desc: 'Mettez en commun des documents ou une veille avec une organisation partenaire.',
      },
    },
    steps: {
      title: 'Comment faire',
      create: 'Créez un espace partagé (rôle administrateur dans votre espace).',
      invite: 'Transmettez son code d\'invitation à la personne ou à l\'organisation invitée.',
      share: 'Dans les réglages d\'une base de connaissances ou d\'un agent, section « Partage », choisissez ' +
        'l\'espace partagé et le droit (lecture seule ou modification).',
    },
    note: 'Seuls les éléments que vous partagez sont visibles. Le reste de vos données demeure dans votre espace.',
  },
}
