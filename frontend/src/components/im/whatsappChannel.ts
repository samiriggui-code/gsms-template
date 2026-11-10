// WhatsApp Business Platform (Cloud API) channel helpers.
// The backend validates the webhook and owns every rule; these helpers only
// drive the settings form (required fields, verify token, setup guide).

export const WHATSAPP_REQUIRED_FIELDS = [
  'phone_number_id',
  'access_token',
  'app_secret',
  'verify_token',
] as const;

export type WhatsAppRequiredField = (typeof WHATSAPP_REQUIRED_FIELDS)[number];

/** Steps of the Meta setup guide, rendered from agentEditor.im.whatsappSteps.<key>. */
export const WHATSAPP_SETUP_STEPS = [
  'createApp',
  'addProduct',
  'testNumber',
  'phoneNumberId',
  'permanentToken',
  'appSecret',
  'verifyToken',
  'webhookUrl',
  'subscribeMessages',
] as const;

export function missingWhatsAppFields(credentials: Record<string, unknown> | null | undefined): WhatsAppRequiredField[] {
  const creds = credentials || {};
  return WHATSAPP_REQUIRED_FIELDS.filter((key) => String(creds[key] ?? '').trim() === '');
}

/** Random verify token (32 hex characters) the owner pastes into Meta's webhook form. */
export function generateVerifyToken(fillRandom: (bytes: Uint8Array<ArrayBuffer>) => void = (b) => {
  crypto.getRandomValues(b);
}): string {
  const bytes = new Uint8Array(16);
  fillRandom(bytes);
  return Array.from(bytes, (b) => b.toString(16).padStart(2, '0')).join('');
}
