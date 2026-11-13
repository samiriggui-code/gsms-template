import type { Metadata } from "next";
import { Inter, Montserrat } from "next/font/google";
import "./globals.css";
import { themeInitializationScript } from "./theme";
import { SiteChat } from "./site-chat";

const montserrat = Montserrat({
  subsets: ["latin"],
  weight: ["600", "700", "800"],
  variable: "--font-montserrat",
  display: "swap",
});
const inter = Inter({
  subsets: ["latin"],
  variable: "--font-inter",
  display: "swap",
});

export const metadata: Metadata = {
  title: "Global-IT-SS — Services informatiques & moteur IA GsKnora",
  description:
    "Global-IT-SS : infogérance, réseau, cybersécurité, cloud, développement, IA, domotique, dépannage et formation. Moteur de connaissances GsKnora (RAG, agents, pilotage), hébergé en France ou en déploiement privé.",
  icons: { icon: "/docs/_home/brand-gis/icon.png" },
};

export default function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  return (
    <html lang="fr" className={`h-full antialiased ${montserrat.variable} ${inter.variable}`} suppressHydrationWarning>
      <head><script dangerouslySetInnerHTML={{ __html: themeInitializationScript }} /></head>
      <body className="min-h-full flex flex-col">{children}<SiteChat /></body>
    </html>
  );
}
