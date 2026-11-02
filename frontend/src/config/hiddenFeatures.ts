// Features of upstream WeKnora that Global-IT-SS hides from the interface.
// The backend code stays, unused, so upstream updates merge cleanly.
//
// - WeKnora Cloud: Tencent's hosted model and document parsing service.
// - MinerU Cloud and PaddleOCR-VL Cloud: hosted parsing APIs in China
//   (OpenDataLab, Baidu AI Studio); documents would leave the EU. Their
//   self-hosted versions stay available.
// - Claw Skill: a help page for a third-party OpenClaw skill published on
//   ClawHub; the MCP server and the API cover external agents.
export const WEKNORA_CLOUD_ID = 'weknoracloud'

const HIDDEN_PARSER_ENGINES = new Set([WEKNORA_CLOUD_ID, 'mineru_cloud', 'paddleocr_vl_cloud'])

const HIDDEN_INTEGRATIONS = new Set(['claw'])

export function isHiddenProvider(id: string | null | undefined): boolean {
  return id === WEKNORA_CLOUD_ID
}

export function isHiddenParserEngine(name: string | null | undefined): boolean {
  return !!name && HIDDEN_PARSER_ENGINES.has(name)
}

export function isHiddenIntegration(key: string): boolean {
  return HIDDEN_INTEGRATIONS.has(key)
}

// Only the screens where an engine is chosen or configured hide it. Upload
// checks keep the full list: a rule stored before the hiding still parses.
export function selectableParserEngines<T extends { Name: string }>(engines: T[] | null | undefined): T[] {
  return (engines ?? []).filter((e) => !isHiddenParserEngine(e.Name))
}
