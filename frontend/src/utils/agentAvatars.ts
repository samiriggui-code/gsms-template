// Portraits 3D proposés comme avatar d'agent (frontend/public/media/avatars/assistants).
// L'avatar choisi s'affiche dans le chat, dans le panneau du chat web et dans le bouton de la bulle du site.
export const AGENT_AVATAR_LIBRARY: readonly string[] = ['conseillere', 'accueil', 'formatrice', 'coach'].map(
  (name) => `/media/avatars/assistants/${name}.png`,
)
