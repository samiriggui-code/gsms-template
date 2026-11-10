"use client";
import { BrandLockup, BrandLogo } from "./brand-logo";
import { useRef, useState, useSyncExternalStore } from "react";
import { getThemeSnapshot, subscribeToTheme, toggleTheme } from "./theme";
import { siteNavigation, proAppUrl, headerIcons } from "../../shared/header";
function HeaderIcon({ name }: { name: string }) {
  return <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.4" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true"><path d={headerIcons[name]} /></svg>;
}
function ThemeToggle() {
  const dark = useSyncExternalStore(subscribeToTheme, getThemeSnapshot, () => false);
  const label = dark ? "Passer en mode clair" : "Passer en mode sombre";
  return <button className="wk-theme-toggle" type="button" role="switch" aria-checked={dark} aria-label={label} title={label} onClick={toggleTheme}><HeaderIcon name={dark ? "moon" : "sun"} /></button>;
}
export function Header() {
  const [open, setOpen] = useState(false);
  const menu = useRef<HTMLButtonElement>(null);
  return <header className="wk-header" onKeyDown={event => { if (event.key === "Escape" && open) { setOpen(false); menu.current?.focus(); } }}>
    <div className="wk-header-inner">
      <a className="wk-brand" href="/" target="_self" aria-label="Accueil Global-IT-SS"><BrandLogo priority /><BrandLockup /></a>
      <nav id="main-navigation" className={`wk-navigation ${open ? "is-open" : ""}`} aria-label="Navigation principale" onClick={() => setOpen(false)}>
        {siteNavigation.map(item => {
          if (item.children?.length) {
            return (
              <div key={item.href} className="wk-nav-menu">
                <a href={item.href}>{item.label}{item.badge && <span className="wk-new-label">{item.badge}</span>}</a>
                <button type="button" className="wk-nav-caret" aria-label={`Rubrique ${item.label}`}><HeaderIcon name="chevron" /></button>
                <div className="wk-nav-dropdown">
                  {item.children.map(child => <a key={child.href} href={child.href}>{child.label}</a>)}
                </div>
              </div>
            );
          }
          return <a key={item.href} href={item.href}>{item.label}{item.badge && <span className="wk-new-label">{item.badge}</span>}</a>;
        })}
      </nav>
      <ThemeToggle />
      <a className="wk-header-github" href={proAppUrl} target="_blank" rel="noreferrer" title="Espace pro"><HeaderIcon name="external" /><span>Espace pro</span></a>
      <button ref={menu} type="button" className="wk-menu-toggle" aria-label={open ? "Fermer le menu" : "Ouvrir le menu"} aria-expanded={open} aria-controls="main-navigation" onClick={() => setOpen(!open)}><HeaderIcon name={open ? "close" : "menu"} /></button>
    </div>
  </header>;
}
