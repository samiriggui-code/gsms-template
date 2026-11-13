<script setup lang="ts">
import { ref } from 'vue'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { NativeSelect, NativeSelectOption } from '@/components/ui/native-select'
import { Textarea } from '@/components/ui/textarea'
import { API_URL, company, POLES } from '@/data/company'
import { cn } from '@/lib/utils'

type Mode = 'appointment' | 'quote' | 'question'
const t = company.booking
const modes = Object.keys(t.tabs) as Mode[]
const mode = ref<Mode>('appointment')
const status = ref<'idle' | 'sending' | 'done' | 'error'>('idle')
const error = ref('')

function isoDate(offsetDays = 0) {
  const d = new Date()
  d.setDate(d.getDate() + offsetDays)
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
}

function selectMode(m: Mode) {
  mode.value = m
  status.value = 'idle'
  error.value = ''
}

async function onSubmit(event: Event) {
  const form = event.currentTarget as HTMLFormElement
  const f = new FormData(form)
  const get = (k: string) => String(f.get(k) ?? '').trim()
  const m = mode.value
  const date = m === 'appointment' ? get('date') : isoDate(1)
  const time = m === 'appointment' ? get('time') : '10:00'
  const subject = m === 'appointment' ? get('subject') : `${t.notePrefix[m]} — ${get('subject') || get('name')}`
  const poleSlug = get('pole')
  const notes = [get('message'), poleSlug ? `Pôle : ${poleSlug}` : ''].filter(Boolean).join('\n\n')

  status.value = 'sending'
  error.value = ''
  try {
    const res = await fetch(`${API_URL}/api/v1/public/appointments`, {
      method: 'POST',
      headers: { Accept: 'application/json', 'Content-Type': 'application/json' },
      body: JSON.stringify({
        contact_name: get('name'),
        contact_email: get('email'),
        subject,
        notes: notes || undefined,
        pole_id: null,
        starts_at: `${date}T${time}:00`,
        duration_minutes: Number(get('duration')) || 60,
      }),
    })
    if (!res.ok) {
      let msg = `Erreur ${res.status}`
      try {
        const body = await res.json()
        if (typeof body.detail === 'string') msg = body.detail
      } catch { /* réponse non JSON */ }
      throw new Error(msg)
    }
    status.value = 'done'
    form.reset()
  } catch (err) {
    status.value = 'error'
    error.value = err instanceof Error ? err.message : t.errorGeneric
  }
}
</script>

<template>
  <form class="grid gap-5" @submit.prevent="onSubmit">
    <div class="inline-flex w-full rounded-lg bg-muted p-1 sm:w-fit" role="tablist" aria-label="Type de demande">
      <button v-for="m in modes" :key="m" type="button" role="tab" :aria-selected="mode === m"
        :class="cn('flex-1 rounded-md px-4 py-1.5 text-sm font-medium transition-colors sm:flex-none',
                   mode === m ? 'bg-background text-foreground shadow-sm' : 'text-muted-foreground hover:text-foreground')"
        @click="selectMode(m)">
        {{ t.tabs[m] }}
      </button>
    </div>
    <div class="grid gap-5 sm:grid-cols-2">
      <div class="grid gap-2"><Label for="bk-name">{{ t.fields.name }}</Label><Input id="bk-name" name="name" required autocomplete="name" /></div>
      <div class="grid gap-2"><Label for="bk-email">{{ t.fields.email }}</Label><Input id="bk-email" name="email" type="email" required autocomplete="email" /></div>
    </div>
    <div class="grid gap-2">
      <Label for="bk-pole">{{ t.fields.pole }}</Label>
      <NativeSelect id="bk-pole" name="pole" model-value="">
        <NativeSelectOption value="">{{ t.fields.poleAny }}</NativeSelectOption>
        <NativeSelectOption v-for="p in POLES" :key="p.slug" :value="p.slug">{{ p.name }}</NativeSelectOption>
      </NativeSelect>
    </div>
    <div v-if="mode === 'appointment'" class="grid gap-5 sm:grid-cols-3">
      <div class="grid gap-2"><Label for="bk-date">{{ t.fields.date }}</Label><Input id="bk-date" name="date" type="date" required :min="isoDate(0)" :default-value="isoDate(1)" /></div>
      <div class="grid gap-2"><Label for="bk-time">{{ t.fields.time }}</Label><Input id="bk-time" name="time" type="time" required default-value="10:00" /></div>
      <div class="grid gap-2">
        <Label for="bk-duration">{{ t.fields.duration }}</Label>
        <NativeSelect id="bk-duration" name="duration" model-value="60">
          <NativeSelectOption v-for="(label, minutes) in t.durations" :key="minutes" :value="minutes">{{ label }}</NativeSelectOption>
        </NativeSelect>
      </div>
    </div>
    <div class="grid gap-2"><Label for="bk-subject">{{ t.fields.subject }}</Label><Input id="bk-subject" name="subject" required /></div>
    <div class="grid gap-2"><Label for="bk-message">{{ t.fields.message }}</Label><Textarea id="bk-message" name="message" :rows="4" /></div>
    <Button type="submit" size="lg" class="w-full sm:w-fit" :disabled="status === 'sending'">
      {{ status === 'sending' ? t.sending : t.submit[mode] }}
    </Button>
    <p v-if="status === 'done'" role="status" class="rounded-md border border-emerald-500/30 bg-emerald-500/10 px-4 py-3 text-sm text-emerald-700 dark:text-emerald-300">{{ t.success }}</p>
    <p v-if="status === 'error'" role="alert" class="rounded-md border border-destructive/30 bg-destructive/10 px-4 py-3 text-sm text-destructive">{{ error || t.errorGeneric }}</p>
  </form>
</template>
