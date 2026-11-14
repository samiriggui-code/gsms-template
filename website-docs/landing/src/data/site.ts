/** Réglages de la landing GsKnora : adresse de l'application (variable d'environnement au build). */
export const APP_URL = (import.meta.env.NEXT_PUBLIC_APP_URL ?? "https://app.global-it-ss.com").replace(/\/$/, "");
