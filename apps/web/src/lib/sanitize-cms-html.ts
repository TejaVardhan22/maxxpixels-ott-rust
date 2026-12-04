import DOMPurify from 'dompurify';

export function sanitizeCmsHtml(html: string): string {
  if (typeof window === 'undefined') return '';
  return DOMPurify.sanitize(html, {
    ALLOWED_TAGS: [
      'a', 'b', 'blockquote', 'br', 'caption', 'code', 'dd', 'div', 'dl', 'dt',
      'em', 'h1', 'h2', 'h3', 'h4', 'h5', 'h6', 'hr', 'i', 'img', 'li', 'ol',
      'p', 'pre', 's', 'span', 'strong', 'table', 'tbody', 'td', 'th', 'thead',
      'tr', 'u', 'ul',
    ],
    ALLOWED_ATTR: ['alt', 'colspan', 'href', 'rowspan', 'src', 'title'],
    ALLOWED_URI_REGEXP: /^(?:https?:\/\/|mailto:|tel:|#|\/(?![\/\\]))/i,
    ALLOW_DATA_ATTR: false,
  });
}
