"use client";

import { FormEvent, useState } from "react";
import { API_URL, company, POLES } from "./data";
import { Button } from "@/components/ui/button";
import { Input, Label, NativeSelect, Textarea } from "@/components/ui/input";
import { cn } from "@/lib/utils";

type Mode = "appointment" | "quote" | "question";

function isoDate(offsetDays = 0) {
  const d = new Date();
  d.setDate(d.getDate() + offsetDays);
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, "0")}-${String(d.getDate()).padStart(2, "0")}`;
}

export function BookingForm() {
  const t = company.booking;
  const [mode, setMode] = useState<Mode>("appointment");
  const [status, setStatus] = useState<"idle" | "sending" | "done" | "error">("idle");
  const [error, setError] = useState("");

  async function onSubmit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const form = e.currentTarget;
    const f = new FormData(form);
    const get = (k: string) => String(f.get(k) ?? "").trim();

    const date = mode === "appointment" ? get("date") : isoDate(1);
    const time = mode === "appointment" ? get("time") : "10:00";
    const subject = mode === "appointment" ? get("subject") : `${t.notePrefix[mode]} — ${get("subject") || get("name")}`;
    const poleSlug = get("pole");
    const notes = [get("message"), poleSlug ? `Pôle : ${poleSlug}` : ""].filter(Boolean).join("\n\n");

    setStatus("sending");
    setError("");
    try {
      const starts_at = `${date}T${time}:00`;
      const res = await fetch(`${API_URL}/api/v1/public/appointments`, {
        method: "POST",
        headers: { Accept: "application/json", "Content-Type": "application/json" },
        body: JSON.stringify({
          contact_name: get("name"),
          contact_email: get("email"),
          subject,
          notes: notes || undefined,
          pole_id: null,
          starts_at,
          duration_minutes: Number(get("duration")) || 60,
        }),
      });
      if (!res.ok) {
        let msg = `Erreur ${res.status}`;
        try {
          const body = await res.json();
          if (typeof body.detail === "string") msg = body.detail;
        } catch { /* ignore */ }
        throw new Error(msg);
      }
      setStatus("done");
      form.reset();
    } catch (err) {
      setStatus("error");
      setError(err instanceof Error ? err.message : t.errorGeneric);
    }
  }

  return (
    <form className="grid gap-5" onSubmit={onSubmit}>
      <div className="inline-flex w-full rounded-lg bg-muted p-1 sm:w-fit" role="tablist" aria-label="Type de demande">
        {(Object.keys(t.tabs) as Mode[]).map(m => (
          <button
            key={m}
            type="button"
            role="tab"
            aria-selected={mode === m}
            className={cn(
              "flex-1 rounded-md px-4 py-1.5 text-sm font-medium transition-colors sm:flex-none",
              mode === m ? "bg-background text-foreground shadow-sm" : "text-muted-foreground hover:text-foreground",
            )}
            onClick={() => { setMode(m); setStatus("idle"); setError(""); }}
          >
            {t.tabs[m]}
          </button>
        ))}
      </div>
      <div className="grid gap-5 sm:grid-cols-2">
        <Label>{t.fields.name}<Input name="name" required autoComplete="name" /></Label>
        <Label>{t.fields.email}<Input name="email" type="email" required autoComplete="email" /></Label>
      </div>
      <Label>{t.fields.pole}
        <NativeSelect name="pole" defaultValue="">
          <option value="">{t.fields.poleAny}</option>
          {POLES.map(p => <option key={p.slug} value={p.slug}>{p.name}</option>)}
        </NativeSelect>
      </Label>
      {mode === "appointment" && (
        <div className="grid gap-5 sm:grid-cols-3">
          <Label>{t.fields.date}<Input name="date" type="date" required min={isoDate(0)} defaultValue={isoDate(1)} /></Label>
          <Label>{t.fields.time}<Input name="time" type="time" required defaultValue="10:00" /></Label>
          <Label>{t.fields.duration}
            <NativeSelect name="duration" defaultValue="60">
              {Object.entries(t.durations).map(([k, v]) => <option key={k} value={k}>{v}</option>)}
            </NativeSelect>
          </Label>
        </div>
      )}
      <Label>{t.fields.subject}<Input name="subject" required /></Label>
      <Label>{t.fields.message}<Textarea name="message" rows={4} /></Label>
      <Button type="submit" size="lg" className="w-full sm:w-fit" disabled={status === "sending"}>
        {status === "sending" ? t.sending : t.submit[mode]}
      </Button>
      {status === "done" && <p className="rounded-md border border-emerald-500/30 bg-emerald-500/10 px-4 py-3 text-sm text-emerald-700 dark:text-emerald-300" role="status">{t.success}</p>}
      {status === "error" && <p className="rounded-md border border-destructive/30 bg-destructive/10 px-4 py-3 text-sm text-destructive" role="alert">{error || t.errorGeneric}</p>}
    </form>
  );
}
