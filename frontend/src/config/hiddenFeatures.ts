// Global-IT-SS does not use WeKnora Cloud, Tencent's hosted model and
// document parsing service. It is hidden from the interface: its settings
// page, its model provider and its parser engine. The backend code stays,
// unused without credentials, so upstream updates merge cleanly.
export const WEKNORA_CLOUD_ID = 'weknoracloud'

export function isHiddenProvider(id: string | null | undefined): boolean {
  return id === WEKNORA_CLOUD_ID
}

export function isHiddenParserEngine(name: string | null | undefined): boolean {
  return name === WEKNORA_CLOUD_ID
}
