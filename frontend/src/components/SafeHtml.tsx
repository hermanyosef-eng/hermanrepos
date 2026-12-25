import DOMPurify from "isomorphic-dompurify";

const EMBED_HOSTS = ["www.youtube.com", "www.youtube-nocookie.com", "player.vimeo.com"];
const URL_ATTRS = ["href", "src"];
const SAFE_URL = /^(?:https?:\/\/|mailto:|tel:|\/(?!\/)|#)/i;

DOMPurify.addHook("uponSanitizeAttribute", (_node, data) => {
  // Aturan bawaan DOMPurify masih menerima data: di gambar.
  if (URL_ATTRS.includes(data.attrName) && !SAFE_URL.test(data.attrValue.trim())) data.keepAttr = false;
});
DOMPurify.addHook("uponSanitizeElement", (node, data) => {
  if (data.tagName !== "iframe") return;
  const src = (node as Element).getAttribute("src") ?? "";
  if (!URL.canParse(src) || !EMBED_HOSTS.includes(new URL(src).hostname)) node.parentNode?.removeChild(node);
});

export const sanitize = (html: string) =>
  DOMPurify.sanitize(html, {
    USE_PROFILES: { html: true },
    ADD_TAGS: ["iframe"],
    ADD_ATTR: ["target", "allowfullscreen"],
    FORBID_TAGS: ["style", "form", "input", "button", "textarea", "select"],
  });

/**
 * Satu-satunya tempat yang memakai dangerouslySetInnerHTML (dijaga tests/security.test.tsx). Isinya sudah dibersihkan backend
 * atau lib/wordpress; DOMPurify adalah lapisan kedua, tepat sebelum HTML masuk ke halaman.
 */
export function SafeHtml({ html }: { html: string }) {
  return <div dir="auto" className="rich-text" dangerouslySetInnerHTML={{ __html: sanitize(html) }} />;
}
