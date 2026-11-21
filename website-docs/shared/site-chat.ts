// Shows the chat bubble on the shipped site when Settings > Web embed assigns a
// channel to this page. No token or channel id lives in the site's files.
export type SitePlacement = 'homepage' | 'docs';

type SiteWidget = { init: (options: Record<string, unknown>) => void };

let started = false;

function loadWidget(src: string): Promise<void> {
  return new Promise((resolve, reject) => {
    const script = document.createElement('script');
    script.src = src;
    script.onload = () => resolve();
    script.onerror = () => reject(new Error('widget unavailable'));
    document.body.appendChild(script);
  });
}

export async function mountSiteChat(placement: SitePlacement, appUrl: string): Promise<void> {
  if (started || typeof window === 'undefined') return;
  started = true;
  const endpoint = `${appUrl}/api/v1/site-widget/${placement}`;
  try {
    const response = await fetch(endpoint, { credentials: 'include' });
    if (!response.ok) return;
    const config = await response.json();
    if (!config.enabled) return;
    await loadWidget(`${appUrl}/weknora-widget.js`);
    (window as unknown as { WeKnora: SiteWidget }).WeKnora.init({
      channel: config.channel,
      tokenEndpoint: endpoint,
      baseUrl: appUrl,
      position: config.position,
      primaryColor: config.primaryColor,
      title: config.title,
      avatar: config.avatar,
    });
  } catch {
    // The chat is optional: the page must keep working without it.
  }
}
