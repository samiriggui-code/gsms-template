import { existsSync } from "node:fs";
import { join } from "node:path";
import Image from "next/image";
import { BrandLogo } from "./brand-logo";
import { CompanyHero, CompanyPoles, CompanyEngineIntro, CompanyTrust, CompanyBooking, CompanyContact, CompanyFooterExtras } from "./company/sections";
import { Icon } from "./ui";
import { homeAssets, proAppUrl } from "../../shared/header";
import { ProductGallery, type GalleryShot, type GallerySlide } from "./product-gallery";
import { Header } from "./interactive";
import { clients, dataSources, modelProviders, IntegrationMark } from "./brands";
import s from "./home.module.css";

const docs = "/docs/";
const guide = (path: string) => `${docs}${path}.html`;
const modes = [
  { number: "01", icon: "search", label: "RAG", title: "Des réponses étayées par vos documents", description: "Recherche sémantique et par mots-clés dans vos bases de connaissances. Chaque réponse cite ses sources : un clic sur une citation ouvre le passage d’origine.", tags: ["Recherche hybride", "Citation à la source", "Bases par équipe"], link: guide("03-features/05-retrieval-engines"), related: [
    { label: "Citations et sources", href: guide("03-features/18-chat-experience") },
  ] },
  { number: "02", icon: "agent", label: "Agent", title: "Accomplir des tâches avec vos connaissances", description: "Des agents spécialisés par métier lisent les pièces jointes, cherchent dans la base, appellent des outils MCP et mènent une tâche en plusieurs étapes, avec mémoire et automatisations planifiées.", tags: ["Agents par métier", "Outils MCP", "Automatisations", "Mémoire longue durée"], link: guide("03-features/07-agent"), related: [
    { label: "Automatisations", href: guide("03-features/27-automations") },
  ] },
  { number: "03", icon: "shield", label: "Pilotage", title: "Garder la main sur la qualité et les coûts", description: "Garde-fous sur chaque question et chaque réponse, campagnes d’évaluation pour mesurer la qualité des agents, tableau de bord des coûts et de l’usage par modèle, agent et canal.", tags: ["Garde-fous", "Évaluations", "Coûts et usage"], link: guide("03-features/31-guardrails"), related: [
    { label: "Évaluations", href: guide("03-features/32-test-sets") },
    { label: "Coûts et usage", href: guide("03-features/33-costs") },
  ] },
];

const productShotExists = (src: string) => existsSync(join(process.cwd(), "public", src));
type SlideSource = Omit<GallerySlide, "shots"> & ({ image: string; alt: string } | { shots: Omit<GalleryShot, "available">[] });
const withAvailability = (slide: SlideSource): GallerySlide => {
  const shots = "shots" in slide ? slide.shots : [{ image: slide.image, alt: slide.alt }];
  return { name: slide.name, icon: slide.icon, title: slide.title, description: slide.description, link: slide.link, external: slide.external, shots: shots.map(shot => ({ ...shot, available: productShotExists(`${homeAssets}/product/${shot.image}.png`) })) };
};
const workSlides = [
  { name: "Bases de connaissances", icon: "sources", image: "gs-knowledge-bases", title: "Une base par sujet, partagée avec l’équipe", description: "Qualité, catalogue, RH, support : importez vos documents, GsKnora les découpe et les indexe. Chaque espace de travail garde ses propres bases et ses droits.", alt: "Liste des bases de connaissances de l’espace Global IT : Qualiopi, catalogue de formations, RH, support clients, infogérance, commercial", link: guide("03-features/02-knowledge-base") },
  { name: "Agents", icon: "agent", image: "gs-agents", title: "Un agent par métier", description: "Un assistant Qualiopi, un agent support : chacun a ses bases, ses consignes et ses outils. Créez-les à la main ou en le demandant à l’assistant.", alt: "Liste des agents : Réponse rapide, Assistant Qualiopi et Support clients avec leur description", link: guide("03-features/07-agent") },
  { name: "Automatisations", icon: "history", image: "gs-automations", title: "Des tâches planifiées, en lecture seule par défaut", description: "Veille réglementaire du lundi, rapport du support le vendredi, relances chaque matin : l’assistant rédige une note à relire et vous prévient du résultat.", alt: "Page Automatisations : modèles prêts à l’emploi et trois automatisations actives avec leur horaire", link: guide("03-features/27-automations") },
].map(withAvailability);
const pilotageSlides = [
  { name: "Garde-fous", icon: "shield", image: "gs-guardrails", title: "Des contrôles locaux sur chaque échange", description: "Tentatives de détournement, données personnelles masquées, fuite du prompt système et termes refusés. Commencez en « Journaliser seulement », puis bloquez quand vous êtes prêt.", alt: "Paramètres des garde-fous : mode Journaliser seulement, détection des détournements, masquage des données personnelles et termes refusés", link: guide("03-features/31-guardrails") },
  { name: "Évaluations", icon: "search", image: "gs-pilotage-evaluations", title: "Mesurer la qualité avant de changer de modèle", description: "Un jeu de questions avec les réponses attendues, rejoué sur un agent. Sources retrouvées, couverture, note d’un modèle juge : comparez deux campagnes côte à côte.", alt: "Page Pilotage, onglet Évaluations : jeux de questions et résultat de la dernière campagne", link: guide("03-features/32-test-sets") },
  { name: "Coûts et usage", icon: "trace", image: "gs-pilotage-costs", title: "Savoir ce que coûte chaque réponse", description: "Jetons, coût estimé et délai de réponse sur 7, 30 ou 90 jours, par modèle, par agent et par canal. Les prix des modèles se règlent dans les paramètres.", alt: "Page Pilotage, onglet Coûts et usage : coût estimé, jetons, réponses, délai et histogramme par jour", link: guide("03-features/33-costs") },
].map(withAvailability);

export default function Home() {
  return <div className={s.site}>
    <a className={s.skipLink} href="#main">Aller au contenu</a>
    <Header />
    <main id="main">
      <CompanyHero />
      <CompanyPoles />
      <CompanyEngineIntro />
      <section id="product" className={`${s.shell} ${s.hero} ${s.productBand}`} aria-labelledby="hero-title">
        <div className={s.heroGrid}>
          <h1 id="hero-title">Trouvez la bonne réponse,<br /><em>et mettez la connaissance en action.</em></h1>
          <div className={s.heroAside}>
            <p className={s.eyebrow}>MOTEUR IA · GSKNORA</p>
            <p className={s.heroDescription}>Le moteur de connaissances de Global-IT-SS.<br />Centralisez les documents de l’équipe pour le question-réponse, les agents et les tâches planifiées.</p>
            <div className={s.actions}><a className={s.primary} href="#get-started">Commencer <Icon name="arrow" /></a><a className={s.secondary} href={proAppUrl} target="_blank" rel="noreferrer"><Icon name="external" /> Espace pro</a></div>
            <p className={s.heroNote}>RAG / Agents / Pilotage</p>
          </div>
        </div>
        <figure className={`${s.videoFigure} ${s.heroShot}`}>
          <Image src={`${homeAssets}/product/gs-knowledge-bases.png`} alt="GsKnora : bases de connaissances de l’espace de travail, menu Agents, Automatisations et Pilotage" width={1920} height={1013} priority />
        </figure>
        <div className={s.trustBar}><span><Icon name="server" /> Hébergé en France ou chez vous</span><span><Icon name="shield" /> Vos données restent sous votre contrôle</span><span><Icon name="model" /> Modèles au choix</span></div>
      </section>
      <section id="capabilities" className={`${s.chapter}`} data-tone="base" aria-labelledby="capabilities-title"><div className={s.shell}>
        <div className={s.sectionHeading}><div><p className={s.eyebrow}>01 / LA CONNAISSANCE AU TRAVAIL</p><h2 id="capabilities-title">Question-réponse, agents et pilotage</h2></div><p>Le RAG pour interroger vos sources, les agents pour les tâches en plusieurs étapes,<br />le pilotage pour garder la main sur la qualité et les coûts.</p></div>
        <div className={s.modeGrid}>{modes.map(mode => <article className={s.mode} key={mode.label}>
          <div className={s.modeTop}><Icon name={mode.icon} /><span>{mode.number} / {mode.label.toUpperCase()}</span></div>
          <h3>{mode.title}</h3><p>{mode.description}</p><ul className={s.tags}>{mode.tags.map(tag => <li key={tag}>{tag}</li>)}</ul>
          <div className={s.slideLinks}>
            <a className={s.textLink} href={mode.link}>Découvrir {mode.label} <Icon name="arrow" /></a>
            {mode.related.map(item => <a className={s.textLink} href={item.href} key={item.href}>{item.label} <Icon name="arrow" /></a>)}
          </div>
        </article>)}</div>
      </div></section>
      <section id="work" className={`${s.chapter} ${s.chapterTint}`} data-tone="subtle" aria-labelledby="work-title"><div className={s.shell}>
        <div className={s.sectionHeading}><div><p className={s.eyebrow}>02 / AU QUOTIDIEN</p><h2 id="work-title">Bases, agents et automatisations</h2></div><a className={s.textLink} href={guide("01-getting-started/03-quickstart")}>Prise en main <Icon name="arrow" /></a></div>
        <ProductGallery id="work-gallery" label="Au quotidien" slides={workSlides} layout="compact" />
      </div></section>
      <section id="pilotage" className={s.chapter} data-tone="base" aria-labelledby="pilotage-title"><div className={s.shell}>
        <div className={s.sectionHeading}><div><p className={s.eyebrow}>03 / PILOTAGE</p><h2 id="pilotage-title">Garde-fous, évaluations et coûts</h2></div><p>Des contrôles sur chaque échange, des campagnes de test<br />et le coût réel de chaque réponse.</p></div>
        <ProductGallery id="pilotage-gallery" label="Pilotage" slides={pilotageSlides} layout="compact" />
      </div></section>
      <section id="ecosystem" className={`${s.chapter} ${s.chapterTint}`} data-tone="subtle" aria-labelledby="ecosystem-title"><div className={s.shell}>
        <div className={s.sectionHeading}><div><p className={s.eyebrow}>04 / INTÉGRATIONS</p><h2 id="ecosystem-title">Sources de données et intégrations</h2></div><p>Synchronisez Confluence, GitLab, Notion et d’autres sources,<br />puis interrogez via le site, la messagerie, le serveur MCP ou l’API.</p></div>
        <div className={s.ecosystem}>
          <div className={s.ecosystemColumn}><Icon name="sources" /><h3>Importer et synchroniser</h3><p>Fichiers, pages web ou connecteurs externes, avec mises à jour incrémentales.</p><div className={s.integrations}>{dataSources.map(item => <span key={item.name}><IntegrationMark item={item} /></span>)}</div><div className={s.slideLinks}><a className={s.textLink} href={guide("03-features/10-datasource")}>Connecteurs de données <Icon name="arrow" /></a></div></div>
          <div className={s.ecosystemCore}><BrandLogo /><span>Moteur GsKnora · base d’équipe et agents</span><div>Comprendre · Rechercher · Raisonner · Agir</div></div>
          <div className={s.ecosystemColumn}><Icon name="channels" /><h3>Dans vos outils habituels</h3><p>Bulle de discussion sur votre site, messageries, clients MCP et API.</p><div className={s.integrations}>{clients.map(item => <span key={item.name}><IntegrationMark item={item} /></span>)}</div><a className={s.textLink} href={guide("03-features/13-embed-channel")}>Bulle sur votre site <Icon name="arrow" /></a><div className={s.mcpEntry}><h4>Partager les connaissances via le serveur MCP</h4><p>Connectez Claude, Cursor et autres outils IA à la base de l’équipe pour interroger et citer vos sources.</p><a className={s.textLink} href={guide("03-features/08-mcp")}>Configurer le serveur MCP <Icon name="arrow" /></a></div></div>
        </div>
        <div className={s.models}><span>Modèles à votre choix, via OpenRouter ou en local <a className={s.textLink} href={guide("03-features/06-models")}>Voir la liste <Icon name="arrow" /></a></span>{modelProviders.map(item => <p key={item.name}><IntegrationMark item={item} /></p>)}</div>
      </div></section>
      <section id="enterprise" className={s.chapter} data-tone="base" aria-labelledby="enterprise-title"><div className={s.shell}>
        <div className={s.sectionHeading}><div><p className={s.eyebrow}>05 / POUR VOTRE ÉQUIPE</p><h2 id="enterprise-title">Déploiement privé,<br />droits adaptés à l’équipe.</h2></div><p>Espaces de travail, membres et permissions,<br />journaux d’activité et suivi des tâches.</p></div>
        <div className={s.enterpriseGrid}><article><Icon name="server" /><h3>Déploiement et stockage</h3><p>Sur notre serveur en France ou sur votre infrastructure avec Docker. Modèles et stockage interchangeables, inférence locale possible.</p><a className={s.textLink} href={guide("01-getting-started/02-installation")}>Guide d’installation <Icon name="arrow" /></a></article><article><Icon name="shield" /><h3>Utilisateurs et ressources</h3><p>Comptes, administrateurs, rôles par espace, partage, clés API et permissions d’exécution des agents.</p><a className={s.textLink} href={guide("03-features/20-platform-admin")}>Gestion des utilisateurs <Icon name="arrow" /></a></article><article><Icon name="trace" /><h3>Audit et supervision</h3><p>Journal des garde-fous, journaux d’espace, file de tâches et tableau de bord des coûts.</p><a className={s.textLink} href={guide("03-features/16-observability")}>Observabilité <Icon name="arrow" /></a></article></div>
      </div></section>
      <section id="get-started" className={`${s.chapter} ${s.chapterTint} ${s.closing}`} data-tone="subtle" aria-labelledby="closing-title"><div className={s.shell}>
        <div className={s.sectionHeading}><div><p className={s.eyebrow}>COMMENCER</p><h2 id="closing-title">Choisissez votre mode d’utilisation.</h2></div></div>
        <div className={s.startGrid}>
          <article className={s.startCard}>
            <div className={s.startLabel}><BrandLogo /><span>En ligne</span></div>
            <h3>Espace pro GsKnora</h3>
            <p>Connectez-vous à votre espace hébergé par Global-IT-SS et interrogez vos bases dès aujourd’hui.</p>
            <a className={s.textLink} href={proAppUrl} target="_blank" rel="noreferrer">Ouvrir l’espace pro <Icon name="external" /></a>
          </article>
          <article className={s.startCard}>
            <div className={s.startLabel}><Icon name="agent" /><span>Accompagnement</span></div>
            <h3>Un projet avec nous</h3>
            <p>Nous préparons vos bases, vos agents et vos garde-fous avec vous, puis formons l’équipe.</p>
            <a className={s.textLink} href="#booking">Prendre rendez-vous <Icon name="arrow" /></a>
          </article>
          <article className={s.startCard}>
            <div className={s.startLabel}><Icon name="server" /><span>Auto-hébergement</span></div>
            <h3>Sur votre infrastructure</h3>
            <p>Docker, avec vos modèles, votre stockage et votre réseau.</p>
            <a className={s.textLink} href={guide("01-getting-started/02-installation")}>Guide d’installation <Icon name="arrow" /></a>
          </article>
        </div>
      </div></section>
      <CompanyTrust />
      <CompanyBooking />
      <CompanyContact />
    </main>
    <footer className={`${s.shell} ${s.footer}`}><a className={s.brand} href="/" aria-label="Accueil Global-IT-SS"><BrandLogo /></a><p>Global-IT-SS · Moteur IA GsKnora</p><CompanyFooterExtras /><nav aria-label="Navigation pied de page"><a href={docs}>Documentation</a><a href="#booking">Rendez-vous</a><a href={guide("01-getting-started/07-licences-credits")}>Licences et crédits</a></nav></footer>
  </div>;
}
