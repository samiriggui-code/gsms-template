import type { ClassValue } from "clsx"
import { clsx } from "clsx"
import { twMerge } from "tailwind-merge"

/** Fusionne des classes Tailwind (utilisé par les composants shadcn-vue de `@/components/ui`). */
export function cn(...inputs: ClassValue[]) {
  return twMerge(clsx(inputs))
}
