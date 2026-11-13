import type { ReactNode } from "react";
import { cn } from "@/lib/utils";
import { Badge } from "@/components/ui/badge";

/** Conteneur de page : largeur max et marges latérales (16 px sur mobile). */
export function Container({ className, children }: { className?: string; children: ReactNode }) {
  return <div className={cn("mx-auto w-full max-w-7xl px-4 sm:px-6 lg:px-8", className)}>{children}</div>;
}

/** Section de la landing : fond alterné, titre, sous-titre et contenu. */
export function Section({ id, eyebrow, title, subtitle, action, tinted, className, children }: {
  id: string;
  eyebrow?: string;
  title: ReactNode;
  subtitle?: ReactNode;
  action?: ReactNode;
  tinted?: boolean;
  className?: string;
  children: ReactNode;
}) {
  return (
    <section id={id} aria-labelledby={`${id}-title`} className={cn("py-16 sm:py-24", tinted && "border-y bg-muted/60", className)}>
      <Container>
        <div className="mb-10 flex flex-col gap-4 sm:mb-14 md:flex-row md:items-end md:justify-between md:gap-10">
          <div className="max-w-2xl">
            {eyebrow && <Badge variant="info" className="mb-4 rounded-full px-3 py-1 tracking-wide uppercase">{eyebrow}</Badge>}
            <h2 id={`${id}-title`} className="text-3xl font-bold text-balance sm:text-4xl">{title}</h2>
            {subtitle && <p className="mt-4 text-base leading-relaxed text-pretty text-muted-foreground sm:text-lg">{subtitle}</p>}
          </div>
          {action && <div className="shrink-0">{action}</div>}
        </div>
        {children}
      </Container>
    </section>
  );
}
