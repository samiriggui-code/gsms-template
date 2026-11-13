import { existsSync } from "node:fs";
import { join } from "node:path";
import Image from "next/image";
import { ArrowRight, Cpu, ExternalLink, ServerCog, ShieldCheck } from "lucide-react";
import { BrandLockup } from "./brand-logo";
import { CompanyHero, CompanyPoles, CompanyEngineIntro, CompanyTrust, CompanyBooking, CompanyContact, CompanyFooterExtras } from "./company/sections";
import { homeAssets, proAppUrl } from "../../shared/header";
import { ProductGallery, type GalleryShot, type GallerySlide } from "./product-gallery";
import { Header } from "./interactive";
import { clients, dataSources, modelProviders, IntegrationMark } from "./brands";
import { buttonVariants } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import { Card, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from "@/components/ui/card";
import { Container, Section } from "@/components/site/section";
import { iconFor } from "@/components/site/icons";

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

const trustBar = [
  { icon: ServerCog, label: "Hébergé en France ou chez vous" },
  { icon: ShieldCheck, label: "Vos données restent sous votre contrôle" },
  { icon: Cpu, label: "Modèles au choix" },
];

const linkClass = "inline-flex items-center gap-1.5 text-sm font-medium text-primary hover:underline underline-offset-4";

export default function Home() {
  return <div className="flex min-h-full flex-col bg-background text-foreground">
    <a className="fixed top-[-100px] left-4 z-50 rounded-md bg-foreground px-4 py-2 text-background focus:top-3" href="#main">Aller au contenu</a>
    <Header />
    <main id="main" className="flex-1">
      <CompanyHero />
      <CompanyPoles />
      <CompanyEngineIntro />

      {/* GsKnora : présentation produit */}
      <section id="product" aria-labelledby="hero-title" className="relative overflow-hidden border-t py-16 sm:py-24">
        <div aria-hidden className="pointer-events-none absolute inset-x-0 top-0 -z-10 h-[480px] bg-gradient-to-b from-primary/8 to-transparent" />
        <Container>
          <div className="mx-auto max-w-3xl text-center">
            <Badge variant="info" className="mb-5 rounded-full px-3 py-1 tracking-wide uppercase">Moteur IA · GsKnora</Badge>
            <h2 id="hero-title" className="text-4xl leading-tight font-bold text-balance sm:text-5xl">
              Trouvez la bonne réponse, <span className="text-primary">et mettez la connaissance en action.</span>
            </h2>
            <p className="mt-5 text-lg leading-relaxed text-pretty text-muted-foreground">Le moteur de connaissances de Global-IT-SS. Centralisez les documents de l’équipe pour le question-réponse, les agents et les tâches planifiées.</p>
            <div className="mt-8 flex flex-col justify-center gap-3 sm:flex-row">
              <a className={buttonVariants({ size: "lg" })} href="#get-started">Commencer <ArrowRight /></a>
              <a className={buttonVariants({ size: "lg", variant: "outline" })} href={proAppUrl} target="_blank" rel="noreferrer"><ExternalLink /> Espace pro</a>
            </div>
          </div>
          <figure className="relative mx-auto mt-12 max-w-6xl sm:mt-16">
            <div aria-hidden className="absolute -inset-4 -z-10 rounded-3xl bg-gradient-to-tr from-primary/20 via-brand-cyan/10 to-transparent blur-2xl" />
            <div className="overflow-hidden rounded-xl border bg-card shadow-2xl ring-1 ring-foreground/5">
              <div className="flex items-center gap-1.5 border-b bg-muted/60 px-4 py-2.5" aria-hidden>
                <span className="size-2.5 rounded-full bg-foreground/15" /><span className="size-2.5 rounded-full bg-foreground/15" /><span className="size-2.5 rounded-full bg-foreground/15" />
                <span className="ml-3 truncate rounded-md bg-background px-3 py-0.5 font-mono text-xs text-muted-foreground">app.global-it-ss.com</span>
              </div>
              <Image src={`${homeAssets}/product/gs-knowledge-bases.png`} alt="GsKnora : bases de connaissances de l’espace de travail, menu Agents, Automatisations et Pilotage" width={1920} height={1013} priority className="h-auto w-full" />
            </div>
          </figure>
          <ul className="mx-auto mt-10 flex max-w-4xl flex-col items-center justify-center gap-4 text-sm text-muted-foreground sm:flex-row sm:gap-10">
            {trustBar.map(item => <li key={item.label} className="flex items-center gap-2"><item.icon className="size-4 text-primary" />{item.label}</li>)}
          </ul>
        </Container>
      </section>

      <Section id="capabilities" eyebrow="01 · La connaissance au travail" title="Question-réponse, agents et pilotage" subtitle="Le RAG pour interroger vos sources, les agents pour les tâches en plusieurs étapes, le pilotage pour garder la main sur la qualité et les coûts." tinted>
        <div className="grid gap-4 lg:grid-cols-3">
          {modes.map(mode => {
            const ModeIcon = iconFor(mode.icon);
            return <Card key={mode.label} className="h-full">
              <CardHeader className="flex flex-row items-center justify-between">
                <span className="flex size-11 items-center justify-center rounded-lg bg-primary/10 text-primary"><ModeIcon className="size-5" /></span>
                <span className="font-mono text-xs tracking-wider text-muted-foreground">{mode.number} / {mode.label.toUpperCase()}</span>
              </CardHeader>
              <CardContent className="flex flex-1 flex-col gap-3">
                <CardTitle className="text-xl">{mode.title}</CardTitle>
                <CardDescription className="text-[15px] leading-relaxed">{mode.description}</CardDescription>
                <ul className="mt-auto flex flex-wrap gap-2 pt-3">{mode.tags.map(tag => <li key={tag}><Badge variant="secondary">{tag}</Badge></li>)}</ul>
              </CardContent>
              <CardFooter className="flex-wrap gap-x-5 gap-y-2 border-t pt-5">
                <a className={linkClass} href={mode.link}>Découvrir {mode.label} <ArrowRight className="size-4" /></a>
                {mode.related.map(item => <a className={linkClass} href={item.href} key={item.href}>{item.label} <ArrowRight className="size-4" /></a>)}
              </CardFooter>
            </Card>;
          })}
        </div>
      </Section>

      <Section id="work" eyebrow="02 · Au quotidien" title="Bases, agents et automatisations"
        action={<a className={buttonVariants({ variant: "outline" })} href={guide("01-getting-started/03-quickstart")}>Prise en main <ArrowRight /></a>}>
        <ProductGallery id="work-gallery" label="Au quotidien" slides={workSlides} />
      </Section>

      <Section id="pilotage" eyebrow="03 · Pilotage" title="Garde-fous, évaluations et coûts" subtitle="Des contrôles sur chaque échange, des campagnes de test et le coût réel de chaque réponse." tinted>
        <ProductGallery id="pilotage-gallery" label="Pilotage" slides={pilotageSlides} />
      </Section>

      <Section id="ecosystem" eyebrow="04 · Intégrations" title="Sources de données et intégrations" subtitle="Synchronisez Confluence, GitLab, Notion et d’autres sources, puis interrogez via le site, la messagerie, le serveur MCP ou l’API.">
        <div className="grid items-stretch gap-4 lg:grid-cols-[1fr_auto_1fr]">
          <Card>
            <CardHeader><CardTitle className="text-lg">Importer et synchroniser</CardTitle><CardDescription className="text-[15px]">Fichiers, pages web ou connecteurs externes, avec mises à jour incrémentales.</CardDescription></CardHeader>
            <CardContent><ul className="flex flex-wrap gap-2">{dataSources.map(item => <li key={item.name}><Badge variant="outline" className="gap-1.5 px-2.5 py-1 text-sm font-normal [&>img]:size-4 [&>svg]:size-4"><IntegrationMark item={item} /></Badge></li>)}</ul></CardContent>
            <CardFooter className="mt-auto"><a className={linkClass} href={guide("03-features/10-datasource")}>Connecteurs de données <ArrowRight className="size-4" /></a></CardFooter>
          </Card>
          <div className="flex flex-col items-center justify-center gap-3 rounded-xl border border-primary/30 bg-gradient-to-b from-primary/10 to-brand-cyan/5 px-8 py-8 text-center lg:w-64">
            <Image src={`${homeAssets}/brand-gis/symbol.png`} alt="" width={72} height={72} className="size-16 drop-shadow-lg" />
            <p className="font-display text-base font-semibold">Moteur GsKnora</p>
            <p className="text-xs leading-relaxed text-muted-foreground">Comprendre · Rechercher · Raisonner · Agir</p>
          </div>
          <Card>
            <CardHeader><CardTitle className="text-lg">Dans vos outils habituels</CardTitle><CardDescription className="text-[15px]">Bulle de discussion sur votre site, messageries, clients MCP et API.</CardDescription></CardHeader>
            <CardContent className="flex flex-col gap-4">
              <ul className="flex flex-wrap gap-2">{clients.map(item => <li key={item.name}><Badge variant="outline" className="gap-1.5 px-2.5 py-1 text-sm font-normal [&>img]:size-4 [&>svg]:size-4"><IntegrationMark item={item} /></Badge></li>)}</ul>
              <div className="rounded-lg bg-muted p-4">
                <p className="text-sm font-semibold">Partager les connaissances via le serveur MCP</p>
                <p className="mt-1 text-sm text-muted-foreground">Connectez Claude, Cursor et autres outils IA à la base de l’équipe pour interroger et citer vos sources.</p>
                <a className={`${linkClass} mt-2`} href={guide("03-features/08-mcp")}>Configurer le serveur MCP <ArrowRight className="size-4" /></a>
              </div>
            </CardContent>
            <CardFooter className="mt-auto"><a className={linkClass} href={guide("03-features/13-embed-channel")}>Bulle sur votre site <ArrowRight className="size-4" /></a></CardFooter>
          </Card>
        </div>
        <div className="mt-6 flex flex-col gap-4 rounded-xl border bg-muted/60 p-5 lg:flex-row lg:items-center">
          <p className="shrink-0 text-sm font-medium">Modèles à votre choix, via OpenRouter ou en local <a className={`${linkClass} ml-2`} href={guide("03-features/06-models")}>Voir la liste <ArrowRight className="size-4" /></a></p>
          <ul className="flex flex-wrap gap-2 lg:ml-auto">{modelProviders.map(item => <li key={item.name}><Badge variant="outline" className="gap-1.5 bg-background px-2.5 py-1 text-sm font-normal [&>img]:size-4 [&>svg]:size-4"><IntegrationMark item={item} /></Badge></li>)}</ul>
        </div>
      </Section>

      <Section id="enterprise" eyebrow="05 · Pour votre équipe" title="Déploiement privé, droits adaptés à l’équipe." subtitle="Espaces de travail, membres et permissions, journaux d’activité et suivi des tâches." tinted>
        <div className="grid gap-4 md:grid-cols-3">
          {[
            { icon: "server", title: "Déploiement et stockage", text: "Sur notre serveur en France ou sur votre infrastructure avec Docker. Modèles et stockage interchangeables, inférence locale possible.", link: guide("01-getting-started/02-installation"), cta: "Guide d’installation" },
            { icon: "shield", title: "Utilisateurs et ressources", text: "Comptes, administrateurs, rôles par espace, partage, clés API et permissions d’exécution des agents.", link: guide("03-features/20-platform-admin"), cta: "Gestion des utilisateurs" },
            { icon: "trace", title: "Audit et supervision", text: "Journal des garde-fous, journaux d’espace, file de tâches et tableau de bord des coûts.", link: guide("03-features/16-observability"), cta: "Observabilité" },
          ].map(item => {
            const ItemIcon = iconFor(item.icon);
            return <Card key={item.title}>
              <CardHeader><span className="flex size-10 items-center justify-center rounded-lg bg-primary/10 text-primary"><ItemIcon className="size-5" /></span></CardHeader>
              <CardContent className="flex flex-1 flex-col gap-2"><CardTitle className="text-lg">{item.title}</CardTitle><CardDescription className="text-[15px] leading-relaxed">{item.text}</CardDescription></CardContent>
              <CardFooter><a className={linkClass} href={item.link}>{item.cta} <ArrowRight className="size-4" /></a></CardFooter>
            </Card>;
          })}
        </div>
      </Section>

      <Section id="get-started" eyebrow="Commencer" title="Choisissez votre mode d’utilisation.">
        <div className="grid gap-4 md:grid-cols-3">
          <Card className="border-primary/40 bg-gradient-to-b from-primary/8 to-card ring-1 ring-primary/20">
            <CardHeader><Badge className="rounded-full">En ligne</Badge><CardTitle className="mt-2 text-xl">Espace pro GsKnora</CardTitle></CardHeader>
            <CardContent className="flex-1"><p className="text-[15px] leading-relaxed text-muted-foreground">Connectez-vous à votre espace hébergé par Global-IT-SS et interrogez vos bases dès aujourd’hui.</p></CardContent>
            <CardFooter><a className={buttonVariants({ className: "w-full" })} href={proAppUrl} target="_blank" rel="noreferrer">Ouvrir l’espace pro <ExternalLink /></a></CardFooter>
          </Card>
          <Card>
            <CardHeader><Badge variant="secondary" className="rounded-full">Accompagnement</Badge><CardTitle className="mt-2 text-xl">Un projet avec nous</CardTitle></CardHeader>
            <CardContent className="flex-1"><p className="text-[15px] leading-relaxed text-muted-foreground">Nous préparons vos bases, vos agents et vos garde-fous avec vous, puis formons l’équipe.</p></CardContent>
            <CardFooter><a className={buttonVariants({ variant: "outline", className: "w-full" })} href="#booking">Prendre rendez-vous <ArrowRight /></a></CardFooter>
          </Card>
          <Card>
            <CardHeader><Badge variant="secondary" className="rounded-full">Auto-hébergement</Badge><CardTitle className="mt-2 text-xl">Sur votre infrastructure</CardTitle></CardHeader>
            <CardContent className="flex-1"><p className="text-[15px] leading-relaxed text-muted-foreground">Docker, avec vos modèles, votre stockage et votre réseau.</p></CardContent>
            <CardFooter><a className={buttonVariants({ variant: "outline", className: "w-full" })} href={guide("01-getting-started/02-installation")}>Guide d’installation <ArrowRight /></a></CardFooter>
          </Card>
        </div>
      </Section>

      <CompanyTrust />
      <CompanyBooking />
      <CompanyContact />
    </main>
    <footer className="border-t">
      <Container className="flex flex-col gap-6 py-10 md:flex-row md:items-center md:justify-between">
        <div className="flex flex-col gap-3">
          <a href="/" aria-label="Accueil Global-IT-SS" className="flex w-fit items-center gap-3">
            <Image src={`${homeAssets}/brand-gis/symbol.png`} alt="" width={40} height={40} className="size-10" />
            <BrandLockup />
          </a>
          <CompanyFooterExtras />
        </div>
        <nav aria-label="Navigation pied de page" className="flex flex-wrap gap-x-6 gap-y-2 text-sm text-muted-foreground">
          <a className="hover:text-foreground" href={docs}>Documentation</a>
          <a className="hover:text-foreground" href="#booking">Rendez-vous</a>
          <a className="hover:text-foreground" href={guide("01-getting-started/07-licences-credits")}>Licences et crédits</a>
        </nav>
      </Container>
      <Container className="border-t py-5 text-xs text-muted-foreground">© {new Date().getFullYear()} Global-IT-SS · Moteur IA GsKnora</Container>
    </footer>
  </div>;
}
