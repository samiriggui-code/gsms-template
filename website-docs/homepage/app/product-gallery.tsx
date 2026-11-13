"use client";

import Image from "next/image";
import { useEffect, useRef, useState, type CSSProperties, type ReactNode } from "react";
import { ArrowRight, ExternalLink, Github } from "lucide-react";
import { iconFor } from "@/components/site/icons";
import { cn } from "@/lib/utils";
import { homeAssets } from "../../shared/header";

export type GalleryShot = { label?: string; icon?: string; image: string; alt: string; available: boolean };
export type GallerySlide = {
  name: string;
  icon: string;
  title: string;
  description: ReactNode;
  /** One screenshot, or several views of the same capability switched inside the figure. */
  shots: GalleryShot[];
  link?: string;
  /** Optional external reference shown beside "En savoir plus", e.g. an upstream repository. */
  external?: { label: string; href: string; logo?: string };
};

// The showcase plays itself once it is on screen: every screenshot stays for
// STEP_MS, and multi-view items walk through their views before moving on.
// Keyboard focus pauses it; any click stops it for good.
const STEP_MS = 4000;
const AUTO_ROUNDS = 2;

/** Feature descriptions beside a shared screenshot; each item switches its corresponding view. */
export function ProductGallery({ id, label, slides }: { id: string; label: string; slides: GallerySlide[] }) {
  const root = useRef<HTMLDivElement>(null);
  const [item, setItem] = useState(0);
  const [shot, setShot] = useState(0);
  const [auto, setAuto] = useState(true);
  const [steps, setSteps] = useState(0);
  const [visible, setVisible] = useState(false);
  const [paused, setPaused] = useState(false);
  const totalSteps = slides.reduce((count, slide) => count + slide.shots.length, 0);
  const active = slides[item];
  const activeShot = active.shots[shot];

  useEffect(() => {
    const element = root.current;
    if (!element) return;
    const observer = new IntersectionObserver(([entry]) => setVisible(entry.isIntersecting), { threshold: 0.4 });
    observer.observe(element);
    return () => observer.disconnect();
  }, []);

  const running = auto && visible && !paused;
  useEffect(() => {
    if (!running || window.matchMedia("(prefers-reduced-motion: reduce)").matches) return;
    const timer = window.setTimeout(() => {
      const lastView = shot + 1 >= slides[item].shots.length;
      setShot(lastView ? 0 : shot + 1);
      if (lastView) setItem((item + 1) % slides.length);
      setSteps(steps + 1);
      if (steps + 1 >= totalSteps * AUTO_ROUNDS) setAuto(false);
    }, STEP_MS);
    return () => window.clearTimeout(timer);
  }, [running, item, shot, steps, slides, totalSteps]);

  function selectItem(index: number) {
    setAuto(false);
    setItem(index);
    setShot(0);
  }

  function selectView(index: number, view: number) {
    setAuto(false);
    setItem(index);
    setShot(view);
  }

  const ActiveIcon = iconFor(activeShot.icon ?? active.icon);
  return <div id={id} ref={root} className="grid items-start gap-6 lg:grid-cols-[minmax(0,380px)_minmax(0,1fr)]" onFocus={() => setPaused(true)} onBlur={() => setPaused(false)}>
    <div className="flex flex-col gap-2" aria-label={`Fonctionnalités ${label}`}>
      {slides.map((slide, index) => {
        const current = index === item;
        const SlideIcon = iconFor(slide.icon);
        return <div key={slide.name} data-active={current} onClick={() => { if (!current) selectItem(index); }}
          className={cn("rounded-xl border p-4 transition-all", current ? "border-primary/40 bg-card shadow-sm ring-1 ring-primary/15" : "cursor-pointer border-transparent hover:bg-card/60")}>
          <h3><button type="button" aria-pressed={current} className="flex w-full flex-col items-start gap-1 text-left" onClick={event => { event.stopPropagation(); selectItem(index); }}>
            <span className={cn("flex items-center gap-2 text-sm font-semibold", current ? "text-primary" : "text-muted-foreground")}><SlideIcon className="size-4" />{slide.name}</span>
            <span className="text-base font-semibold text-foreground">{slide.title}</span>
          </button></h3>
          {current && <div className="mt-2 flex flex-col gap-3">
            <p className="text-[15px] leading-relaxed text-muted-foreground">{slide.description}</p>
            {slide.shots.length > 1 && <div className="flex flex-wrap gap-2" aria-label={`Captures ${slide.name}`}>
              {slide.shots.map((entry, view) => {
                const on = view === shot;
                const ViewIcon = iconFor(entry.icon ?? slide.icon);
                return <button key={entry.image} type="button" aria-pressed={on} onClick={event => { event.stopPropagation(); selectView(index, view); }}
                  className={cn("relative inline-flex items-center gap-1.5 overflow-hidden rounded-md border px-2.5 py-1 text-xs", on ? "border-primary/40 bg-primary/10 text-primary" : "text-muted-foreground")}>
                  <ViewIcon className="size-3.5" />{entry.label}
                </button>;
              })}
            </div>}
            {auto && <span key={`${item}-${shot}-${steps}-${running}`} aria-hidden="true" className="block h-0.5 overflow-hidden rounded-full bg-muted">
              <span className="block h-full origin-left bg-primary" style={{ animation: running ? `gallery-progress ${STEP_MS}ms linear forwards` : "none", transform: running ? undefined : "scaleX(0)" } as CSSProperties} />
            </span>}
            {(slide.link || slide.external) && <div className="flex flex-wrap gap-4">
              {slide.link && <a className="inline-flex items-center gap-1.5 text-sm font-medium text-primary hover:underline" href={slide.link}>En savoir plus <ArrowRight className="size-4" /></a>}
              {slide.external && <a className="inline-flex items-center gap-1.5 text-sm font-medium hover:underline" href={slide.external.href} target="_blank" rel="noreferrer">{slide.external.logo && <Image src={`${homeAssets}/brands/${slide.external.logo}`} alt="" aria-hidden="true" width={16} height={16} />}{slide.external.label}<Github className="size-4" /></a>}
            </div>}
          </div>}
        </div>;
      })}
    </div>
    <figure className="overflow-hidden rounded-xl border bg-card shadow-lg">
      <div className="flex items-center justify-between gap-3 border-b bg-muted/60 px-4 py-2.5 text-sm">
        <span className="flex min-w-0 items-center gap-2 font-medium"><ActiveIcon className="size-4 text-primary" /><span className="truncate">{active.name}{active.shots.length > 1 && activeShot.label && <em className="font-normal text-muted-foreground not-italic"> · {activeShot.label}</em>}</span></span>
        {activeShot.available
          ? <a className="inline-flex shrink-0 items-center gap-1 text-xs text-muted-foreground hover:text-foreground" href={`${homeAssets}/product/${activeShot.image}.png`} target="_blank" rel="noreferrer" aria-label={`Voir l’image originale de ${active.name} (nouvel onglet)`}><span className="max-sm:hidden">Image originale</span> <ExternalLink className="size-3.5" /></a>
          : <span className="text-xs text-muted-foreground">À compléter</span>}
      </div>
      {/* Toutes les captures restent montées dans la même cellule : fondu sans changement de taille. */}
      <div className="grid">
        {slides.flatMap((slide, index) => slide.shots.map((entry, shotIndex) => {
          const current = index === item && shotIndex === shot;
          return <div key={entry.image} data-active={current} aria-hidden={!current} className={cn("col-start-1 row-start-1 transition-opacity duration-500", current ? "opacity-100" : "pointer-events-none opacity-0")}>
            {entry.available
              ? <Image src={`${homeAssets}/product/${entry.image}.png`} alt={entry.alt} width={3840} height={2112} sizes="(min-width: 1100px) 60vw, 100vw" className="h-auto w-full" />
              : <div className="flex aspect-[16/9] flex-col items-center justify-center gap-2 bg-muted p-6 text-center text-sm text-muted-foreground" role="img" aria-label={entry.alt}><span>Capture à compléter</span><code className="text-xs break-all">{`website-docs/homepage/public${homeAssets}/product/${entry.image}.png`}</code></div>}
          </div>;
        }))}
      </div>
    </figure>
  </div>;
}
