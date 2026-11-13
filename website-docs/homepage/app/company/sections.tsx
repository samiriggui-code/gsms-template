import Image from "next/image";
import { ArrowRight, CheckCircle2, Clock, ExternalLink, Mail, MapPin, Phone } from "lucide-react";
import { homeAssets } from "../../../shared/header";
import { company, POLES } from "./data";
import { BookingForm } from "./booking-form";
import { buttonVariants } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
import { Container, Section } from "@/components/site/section";
import { poleIcons } from "@/components/site/icons";
import { cn } from "@/lib/utils";

export function CompanyHero() {
  const h = company.hero;
  const titleBase = h.title.replace(h.titleHighlight, "").trim();
  return (
    <section id="top" aria-labelledby="gis-hero-title" className="relative overflow-hidden">
      {/* Halo de marque derrière le titre */}
      <div aria-hidden className="pointer-events-none absolute inset-0 -z-10">
        <div className="absolute -top-40 left-1/2 h-[520px] w-[900px] -translate-x-1/2 rounded-full bg-primary/15 blur-3xl dark:bg-primary/20" />
        <div className="absolute top-40 -right-40 h-[360px] w-[360px] rounded-full bg-brand-cyan/15 blur-3xl" />
        <div className="absolute inset-0 bg-[linear-gradient(to_right,var(--wk-rule-soft)_1px,transparent_1px),linear-gradient(to_bottom,var(--wk-rule-soft)_1px,transparent_1px)] bg-[size:48px_48px] [mask-image:radial-gradient(ellipse_at_top,black_30%,transparent_75%)]" />
      </div>
      <Container className="grid items-center gap-12 pt-14 pb-16 sm:pt-20 lg:grid-cols-[1.15fr_0.85fr] lg:pb-24">
        <div>
          <Badge variant="outline" className="mb-6 gap-2 rounded-full bg-background/70 px-3 py-1 text-xs backdrop-blur">
            <span className="size-1.5 rounded-full bg-primary" />
            {company.brandName} · {h.eyebrow}
          </Badge>
          <h1 id="gis-hero-title" className="text-4xl leading-[1.08] font-bold text-balance sm:text-5xl lg:text-6xl">
            {titleBase}{" "}
            <span className="bg-gradient-to-r from-primary via-brand-cyan to-primary bg-clip-text text-transparent">{h.titleHighlight}</span>
          </h1>
          <p className="mt-6 max-w-xl text-lg leading-relaxed text-pretty text-muted-foreground">{h.subtitle}</p>
          <div className="mt-8 flex flex-col gap-3 sm:flex-row">
            <a className={buttonVariants({ size: "lg" })} href="#booking">{h.primary} <ArrowRight /></a>
            <a className={buttonVariants({ size: "lg", variant: "outline" })} href="#poles">{h.secondary}</a>
          </div>
          <dl className="mt-10 grid max-w-lg grid-cols-3 divide-x rounded-xl border bg-card/70 backdrop-blur">
            {h.stats.map(st => (
              <div key={st.label} className="px-4 py-4 text-center">
                <dt className="font-display text-2xl font-bold text-foreground sm:text-3xl">{st.value}</dt>
                <dd className="mt-1 text-xs text-muted-foreground sm:text-sm">{st.label}</dd>
              </div>
            ))}
          </dl>
        </div>
        <div className="relative mx-auto w-full max-w-md" aria-hidden>
          <div className="absolute inset-6 rounded-full bg-gradient-to-br from-primary/30 to-brand-cyan/30 blur-3xl" />
          <Image src={`${homeAssets}/brand-gis/symbol.png`} alt="" width={420} height={420} priority className="relative mx-auto h-auto w-1/2 drop-shadow-2xl sm:w-3/4 lg:w-full" />
        </div>
      </Container>
    </section>
  );
}

export function CompanyPoles() {
  const p = company.poles;
  return (
    <Section id="poles" eyebrow={p.eyebrow} title={p.title} subtitle={p.subtitle} tinted>
      <ul className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
        {POLES.map((pole, i) => {
          const PoleIcon = poleIcons[pole.slug];
          return (
            <li key={pole.slug}>
              <a href="#booking" className="group block h-full">
                <Card className="h-full gap-4 transition-all group-hover:-translate-y-0.5 group-hover:border-primary/40 group-hover:shadow-md">
                  <CardHeader className="flex flex-row items-center justify-between">
                    <span className="flex size-10 items-center justify-center rounded-lg bg-primary/10 text-primary">
                      {PoleIcon && <PoleIcon className="size-5" />}
                    </span>
                    <span className="font-mono text-xs text-muted-foreground">{String(i + 1).padStart(2, "0")}</span>
                  </CardHeader>
                  <CardContent className="flex flex-1 flex-col gap-2">
                    <CardTitle className="text-lg">{pole.name}</CardTitle>
                    <CardDescription className="text-[15px] leading-relaxed">{pole.description}</CardDescription>
                    <span className="mt-auto inline-flex items-center gap-1.5 pt-3 text-sm font-medium text-primary">
                      {p.cta} <ArrowRight className="size-4 transition-transform group-hover:translate-x-0.5" />
                    </span>
                  </CardContent>
                </Card>
              </a>
            </li>
          );
        })}
      </ul>
    </Section>
  );
}

export function CompanyEngineIntro() {
  const e = company.engine;
  return (
    <Section id="engine" eyebrow={e.eyebrow} title={e.title} subtitle={e.subtitle}
      action={<a className={buttonVariants({ variant: "outline" })} href={e.productAnchor}>{e.cta} <ArrowRight /></a>}>
      <ul className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
        {e.features.map((f, i) => (
          <li key={f.title}>
            <Card className="h-full gap-3">
              <CardHeader>
                <span className="font-mono text-xs text-primary">0{i + 1}</span>
                <CardTitle className="text-lg">{f.title}</CardTitle>
              </CardHeader>
              <CardContent><p className="text-[15px] leading-relaxed text-muted-foreground">{f.text}</p></CardContent>
            </Card>
          </li>
        ))}
      </ul>
    </Section>
  );
}

export function CompanyTrust() {
  const t = company.trust;
  return (
    <Section id="trust" eyebrow={t.eyebrow} title={t.title} subtitle={t.subtitle} tinted>
      <ul className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
        {t.values.map(v => (
          <li key={v.title} className="flex gap-3 rounded-xl border bg-card p-5 shadow-sm">
            <CheckCircle2 className="mt-0.5 size-5 shrink-0 text-primary" />
            <div>
              <h3 className="font-semibold">{v.title}</h3>
              <p className="mt-2 text-[15px] leading-relaxed text-muted-foreground">{v.text}</p>
            </div>
          </li>
        ))}
      </ul>
    </Section>
  );
}

export function CompanyBooking() {
  const b = company.booking;
  return (
    <Section id="booking" eyebrow={b.eyebrow} title={b.title} subtitle={b.subtitle}>
      <div className="grid gap-6 lg:grid-cols-[1.4fr_1fr]">
        <Card><CardContent><BookingForm /></CardContent></Card>
        <aside className="rounded-xl border bg-muted/60 p-6">
          <h3 className="text-lg font-semibold">{b.side.title}</h3>
          <ol className="mt-5 space-y-5">
            {b.side.steps.map((step, i) => (
              <li key={step} className="flex gap-3">
                <span className="flex size-7 shrink-0 items-center justify-center rounded-full bg-primary text-xs font-semibold text-primary-foreground">{i + 1}</span>
                <p className="pt-0.5 text-[15px] leading-relaxed text-muted-foreground">{step}</p>
              </li>
            ))}
          </ol>
        </aside>
      </div>
    </Section>
  );
}

export function CompanyContact() {
  const c = company.contact;
  const rows = [
    { icon: Mail, label: c.email, value: c.emailValue, href: `mailto:${c.emailValue}` },
    ...(c.phoneValue ? [{ icon: Phone, label: c.phone, value: c.phoneValue, href: `tel:${c.phoneValue.replace(/\s/g, "")}` }] : []),
    { icon: Clock, label: c.hours, value: c.hoursValue, href: undefined as string | undefined },
    { icon: MapPin, label: c.zone, value: c.zoneValue, href: undefined as string | undefined },
  ];
  return (
    <Section id="contact" eyebrow={c.eyebrow} title={c.title} tinted>
      <ul className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
        {rows.map(row => (
          <li key={row.label} className="flex items-start gap-4 rounded-xl border bg-card p-5 shadow-sm">
            <span className="flex size-10 shrink-0 items-center justify-center rounded-lg bg-primary/10 text-primary"><row.icon className="size-5" /></span>
            <div className="min-w-0">
              <p className="text-sm text-muted-foreground">{row.label}</p>
              {row.href
                ? <a className="mt-1 block font-medium break-words text-foreground hover:text-primary" href={row.href}>{row.value}</a>
                : <p className="mt-1 font-medium">{row.value}</p>}
            </div>
          </li>
        ))}
      </ul>
    </Section>
  );
}

export function CompanyFooterExtras({ className }: { className?: string }) {
  const f = company.footer;
  const appUrl = (process.env.NEXT_PUBLIC_APP_URL ?? "https://app.global-it-ss.com").replace(/\/$/, "");
  return (
    <p className={cn("text-sm text-muted-foreground", className)}>
      {f.tagline}{" "}
      <a className="font-medium text-foreground hover:text-primary" href="#product">{f.engineCredit}</a>
      {" · "}
      <a className="inline-flex items-center gap-1 font-medium text-foreground hover:text-primary" href={appUrl} target="_blank" rel="noreferrer">{f.proSpace} <ExternalLink className="size-3.5" /></a>
    </p>
  );
}
