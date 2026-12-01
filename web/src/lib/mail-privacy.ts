const IMG_TAG_RE = /<img\b[^>]*>/gi;
const IMG_SRC_RE = /\bsrc\s*=\s*(?:"([^"]*)"|'([^']*)'|([^\s>]+))/i;
const IMG_WIDTH_TINY_RE = /(?:\bwidth\s*=\s*["']?\s*[01](?:px)?\s*["']?|\bwidth\s*:\s*[01](?:px)?\b)/i;
const IMG_HEIGHT_TINY_RE = /(?:\bheight\s*=\s*["']?\s*[01](?:px)?\s*["']?|\bheight\s*:\s*[01](?:px)?\b)/i;
const IMG_HIDDEN_RE = /\b(?:display\s*:\s*none|visibility\s*:\s*hidden|opacity\s*:\s*0(?:\.0+)?(?:\s*!important)?\s*[;"'])\b/i;
const TRACKING_SRC_RE =
  /(?:\/wf\/open\b|\/track\/open\b|\/open\?(?:[^"']*&)?(?:upn|id|token|uid)=|awstrack\.me\/I0\/|mandrillapp\.com\/track\/open|list-manage\.com\/track\/open|sendgrid\.net\/wf\/open|\/email-open\b|\/pixel(?:\.gif|\.png|\?)|\/beacon(?:\.gif|\.png|\?))/i;

const REMOTE_ASSET_RE =
  /(?:<img\b[^>]*\bsrc\s*=\s*["']?\s*https?:\/\/|url\(\s*["']?\s*https?:\/\/|<link\b[^>]*\bhref\s*=\s*["']?\s*https?:\/\/|@import\s+(?:url\()?\s*["']?\s*https?:\/\/)/i;

const MAGIC_LINK_RE =
  /https:\/\/(?:claude\.ai|platform\.claude\.com|console\.anthropic\.com)\/magic-link#[^\s"'<>]+/gi;

function extractImgSrc(tag: string): string {
  const m = tag.match(IMG_SRC_RE);
  if (!m) return "";
  return (m[1] || m[2] || m[3] || "").trim();
}

function isTrackingPixelTag(tag: string): boolean {
  const src = extractImgSrc(tag).toLowerCase();
  if (!src || src.startsWith("data:") || src.startsWith("cid:")) {
    return false;
  }
  if (TRACKING_SRC_RE.test(src)) {
    return true;
  }
  if (IMG_WIDTH_TINY_RE.test(tag) && IMG_HEIGHT_TINY_RE.test(tag)) {
    return true;
  }
  if (IMG_HIDDEN_RE.test(tag) && (src.startsWith("http://") || src.startsWith("https://"))) {
    return true;
  }
  return false;
}

export interface SanitizedEmailHTML {
  html: string;
  strippedTrackers: number;
  hasRemoteAssets: boolean;
}

export function sanitizeEmailHTML(rawHtml: string): SanitizedEmailHTML {
  if (!rawHtml) {
    return { html: "", strippedTrackers: 0, hasRemoteAssets: false };
  }
  let strippedTrackers = 0;
  const cleaned = rawHtml.replace(IMG_TAG_RE, (tag) => {
    if (isTrackingPixelTag(tag)) {
      strippedTrackers += 1;
      return "";
    }
    return tag;
  });
  const hasRemoteAssets = REMOTE_ASSET_RE.test(cleaned);
  return { html: cleaned, strippedTrackers, hasRemoteAssets };
}

function decodeHtmlAttrEntities(value: string): string {
  return value
    .replace(/&amp;/gi, "&")
    .replace(/&#38;/g, "&")
    .replace(/&#x26;/gi, "&");
}

export function extractQuickLoginLinks(html?: string, text?: string): string[] {
  const sources = [html || "", text || ""];
  const seen = new Set<string>();
  const out: string[] = [];
  for (const src of sources) {
    if (!src) continue;
    const matches = src.match(MAGIC_LINK_RE);
    if (!matches) continue;
    for (const raw of matches) {
      const cleaned = decodeHtmlAttrEntities(raw).replace(/[.,;!?)]+$/, "");
      if (!cleaned || seen.has(cleaned)) continue;
      seen.add(cleaned);
      out.push(cleaned);
    }
  }
  return out;
}
